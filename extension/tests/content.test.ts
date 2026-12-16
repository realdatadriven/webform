// @vitest-environment happy-dom
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";

type ContentListener = (
  message: unknown,
  sender: unknown,
  sendResponse: (response: unknown) => void,
) => boolean;

let contentListener: ContentListener | undefined;

beforeAll(async () => {
  vi.stubGlobal("chrome", {
    runtime: {
      onMessage: {
        addListener(callback: ContentListener) {
          contentListener = callback;
        },
      },
    },
  });
  await import("../src/content");
});

beforeEach(() => {
  window.history.replaceState({}, "", "/apply");
  document.body.innerHTML = `
    <form>
      <label for="full-name">Full name</label>
      <input id="full-name" name="fullName" required value="value already on page">
      <input name="titleOnly" title="Title fallback" value="title default">
      <input name="placeholderOnly" placeholder="Placeholder fallback" value="placeholder default">
      <input name="nameOnly" value="name default">
      <label for="country">Country</label>
      <select id="country" name="country" required>
        <option value="">Choose one</option><option value="NZ" selected>New Zealand</option>
      </select>
      <fieldset>
        <legend>Contact method</legend>
        <label><input type="radio" name="contact" value="email"> Email</label>
        <label><input type="radio" name="contact" value="phone" checked> Phone</label>
      </fieldset>
      <label for="duplicate-one">First duplicate</label>
      <input id="duplicate-one" name="duplicate">
      <label for="duplicate-two">Second duplicate</label>
      <input id="duplicate-two" name="duplicate">
      <label for="same-name-checkbox">Same-name checkbox</label>
      <input id="same-name-checkbox" type="checkbox" name="duplicate" value="checked" checked>
      <label for="languages">Languages</label>
      <select id="languages" name="languages" multiple>
        <option value="en">English</option><option value="fr">French</option><option value="es">Spanish</option>
      </select>
      <input type="password" name="accountPassword">
      <input type="hidden" name="csrf" value="secret-token">
      <label for="attachment">Attachment</label>
      <input id="attachment" name="attachment" type="file">
    </form>`;
  for (const element of document.querySelectorAll("input, select, textarea")) {
    Object.defineProperty(element, "getClientRects", { value: () => ({ length: 1 }) });
  }
});

afterEach(() => {
  vi.restoreAllMocks();
});

function send(message: unknown): Promise<unknown> {
  return new Promise((resolve) => {
    if (!contentListener) {
      throw new Error("Content listener was not registered.");
    }
    contentListener(message, {}, resolve);
  });
}

describe("page inspection and filling", () => {
  it("uses label fallbacks and captures defaults from visible supported controls", async () => {
    const response = await send({ type: "inspect-page" }) as {
      type: string;
      inspection: {
        origin: string;
        pageKey: string;
        fields: Array<{
          key: string;
          label: string;
          type: string;
          required: boolean;
          options?: string[];
          optionLabels?: string[];
          locator?: { groupIndex?: number };
        }>;
        values: Record<string, string>;
        excludedSensitiveCount: number;
        signature: string;
      };
    };

    expect(response.type).toBe("inspect-page-result");
    expect(response.inspection.origin).toBe("http://localhost:3000");
    expect(response.inspection.pageKey).toBe("http://localhost:3000/apply");
    expect(response.inspection.fields.map((field) => field.key)).toEqual([
      "fullname", "titleonly", "placeholderonly", "nameonly", "country", "contact",
      "duplicate", "duplicate_2", "duplicate_3", "languages", "attachment",
    ]);
    expect(response.inspection.fields.find((field) => field.key === "titleonly")?.label).toBe("Title fallback");
    expect(response.inspection.fields.find((field) => field.key === "placeholderonly")?.label)
      .toBe("Placeholder fallback");
    expect(response.inspection.fields.find((field) => field.key === "nameonly")?.label).toBe("nameOnly");
    expect(response.inspection.fields.find((field) => field.key === "contact")?.options).toEqual(["email", "phone"]);
    expect(response.inspection.fields.find((field) => field.key === "country")?.options).toEqual(["NZ"]);
    expect(response.inspection.fields.find((field) => field.key === "country")?.optionLabels)
      .toEqual(["New Zealand"]);
    expect(response.inspection.fields.find((field) => field.key === "fullname")?.required).toBe(true);
    expect(response.inspection.fields.find((field) => field.key === "duplicate")?.locator?.groupIndex).toBe(0);
    expect(response.inspection.fields.find((field) => field.key === "duplicate_2")?.locator?.groupIndex).toBe(1);
    expect(response.inspection.values).toMatchObject({
      fullname: "value already on page",
      titleonly: "title default",
      placeholderonly: "placeholder default",
      nameonly: "name default",
      country: "NZ",
      contact: "phone",
      duplicate_3: "true",
    });
    expect(response.inspection.excludedSensitiveCount).toBe(1);
    expect(JSON.stringify(response.inspection)).not.toContain("secret-token");
    expect(response.inspection.fields.some((field) => field.key === "csrf")).toBe(false);

    (document.getElementById("full-name") as HTMLInputElement).value = "changed after inspection";
    const updated = await send({ type: "inspect-page" }) as typeof response;
    expect(updated.inspection.signature).toBe(response.inspection.signature);
  });

  it("scans only the currently visible form tab", async () => {
    document.body.innerHTML = `
      <section id="first-tab"><input name="firstTab" value="first value"></section>
      <section id="second-tab" style="display:none"><input name="secondTab" value="second value"></section>`;
    for (const element of document.querySelectorAll("input")) {
      Object.defineProperty(element, "getClientRects", {
        value: () => element.closest("section")?.getAttribute("style") === "display:none"
          ? { length: 0 }
          : { length: 1 },
      });
    }

    const first = await send({ type: "inspect-page" }) as {
      inspection: { fields: Array<{ key: string }>; values: Record<string, string> };
    };
    expect(first.inspection.fields.map((field) => field.key)).toEqual(["firsttab"]);
    expect(first.inspection.values).toEqual({ firsttab: "first value" });

    document.getElementById("first-tab")?.setAttribute("style", "display:none");
    document.getElementById("second-tab")?.removeAttribute("style");
    const second = await send({ type: "inspect-page" }) as typeof first;
    expect(second.inspection.fields.map((field) => field.key)).toEqual(["secondtab"]);
    expect(second.inspection.values).toEqual({ secondtab: "second value" });
  });

  it("copies a user-selected page file into a size-bounded local payload", async () => {
    const selectedFile = new File(["selected document"], "document.txt", { type: "text/plain" });
    Object.defineProperty(document.getElementById("attachment"), "files", {
      configurable: true,
      value: [selectedFile],
    });

    const response = await send({ type: "inspect-page" }) as {
      type: string;
      inspection: {
        files: Record<string, Array<{ name: string; type: string; size: number; data: string }>>;
        fileErrors: Record<string, string>;
      };
    };

    expect(response.type).toBe("inspect-page-result");
    expect(response.inspection.files.attachment?.[0]).toMatchObject({
      name: "document.txt",
      type: "text/plain",
      size: selectedFile.size,
    });
    expect(atob(response.inspection.files.attachment?.[0]?.data ?? "")).toBe("selected document");
    expect(response.inspection.fileErrors).toEqual({});
  });

  it("reports selected files that exceed the storage limit without reading their contents", async () => {
    const oversizedFile = new File([new Uint8Array(10 * 1024 * 1024 + 1)], "large.bin");
    Object.defineProperty(document.getElementById("attachment"), "files", {
      configurable: true,
      value: [oversizedFile],
    });

    const response = await send({ type: "inspect-page" }) as {
      inspection: {
        files: Record<string, unknown>;
        fileErrors: Record<string, string>;
      };
    };

    expect(response.inspection.files).not.toHaveProperty("attachment");
    expect(response.inspection.fileErrors.attachment).toMatch(/10 MB/);
  });

  it("restores a saved file payload to the mapped file input", async () => {
    const inspected = await send({ type: "inspect-page" }) as {
      inspection: {
        origin: string;
        pageKey: string;
        signature: string;
        fields: Array<{ key: string; type: string }>;
      };
    };
    const contents = "saved file contents";
    const response = await send({
      type: "fill-page",
      fields: inspected.inspection.fields.filter((field) => field.type === "file"),
      values: {},
      files: {
        attachment: [{
          name: "saved.txt",
          type: "text/plain",
          size: contents.length,
          lastModified: 1,
          data: btoa(contents),
        }],
      },
      expectedOrigin: inspected.inspection.origin,
      expectedPageKey: inspected.inspection.pageKey,
      expectedSignature: inspected.inspection.signature,
    }) as { type: string; results: Array<{ key: string; status: string }> };

    expect(response.type).toBe("fill-page-result");
    expect(response.results.find((result) => result.key === "attachment")?.status).toBe("filled");
    const selected = (document.getElementById("attachment") as HTMLInputElement).files?.[0];
    expect(selected?.name).toBe("saved.txt");
    expect(await selected?.text()).toBe(contents);
  });

  it("fills supported controls, reports unsaved files, and does not submit", async () => {
    const inspected = await send({ type: "inspect-page" }) as {
      inspection: {
        origin: string;
        pageKey: string;
        signature: string;
        fields: Array<{ key: string; required: boolean }>;
      };
    };
    let submitCount = 0;
    document.querySelector("form")?.addEventListener("submit", () => { submitCount += 1; });

    const response = await send({
      type: "fill-page",
      fields: [...inspected.inspection.fields, {
        key: "account_password",
        label: "Account password",
        type: "text",
        required: false,
        locator: { kind: "name", value: "fullName", tag: "input" },
      }],
      values: {
        fullname: "Alex Example",
        account_password: "do not fill",
        country: "NZ",
        contact: "phone",
        duplicate: "first value",
        duplicate_2: "second value",
        duplicate_3: "true",
        languages: "en,fr",
      },
      files: {},
      expectedOrigin: inspected.inspection.origin,
      expectedPageKey: inspected.inspection.pageKey,
      expectedSignature: inspected.inspection.signature,
    }) as { type: string; results: Array<{ key: string; status: string }> };

    expect(response.type).toBe("fill-page-result");
    expect(response.results.find((result) => result.key === "languages")?.status).toBe("filled");
    expect((document.getElementById("full-name") as HTMLInputElement).value).toBe("Alex Example");
    expect((document.getElementById("country") as HTMLSelectElement).value).toBe("NZ");
    expect((document.querySelector('input[name="contact"][value="phone"]') as HTMLInputElement).checked).toBe(true);
    expect((document.getElementById("duplicate-one") as HTMLInputElement).value).toBe("first value");
    expect((document.getElementById("duplicate-two") as HTMLInputElement).value).toBe("second value");
    expect((document.getElementById("same-name-checkbox") as HTMLInputElement).checked).toBe(true);
    expect(Array.from((document.getElementById("languages") as HTMLSelectElement).options)
      .filter((option) => option.selected).map((option) => option.value)).toEqual(["en", "fr"]);
    expect(response.results.find((result) => result.key === "attachment")?.status).toBe("skipped");
    expect(response.results.find((result) => result.key === "account_password")?.status).toBe("skipped");
    expect((document.getElementById("full-name") as HTMLInputElement).value).toBe("Alex Example");
    expect(submitCount).toBe(0);
  });

  it("rejects a page whose controls changed after inspection", async () => {
    const inspected = await send({ type: "inspect-page" }) as {
      inspection: { origin: string; pageKey: string; signature: string; fields: [] };
    };
    document.querySelector("input[name='fullName']")?.remove();
    const response = await send({
      type: "fill-page",
      fields: inspected.inspection.fields,
      values: {},
      files: {},
      expectedOrigin: inspected.inspection.origin,
      expectedPageKey: inspected.inspection.pageKey,
      expectedSignature: inspected.inspection.signature,
    }) as { type: string; message: string };
    expect(response.type).toBe("page-error");
    expect(response.message).toMatch(/changed after inspection/);
  });
});
