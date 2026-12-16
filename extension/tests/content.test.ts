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
      <label for="country">Country</label>
      <select id="country" name="country" required>
        <option value="">Choose one</option><option value="NZ">New Zealand</option>
      </select>
      <fieldset>
        <legend>Contact method</legend>
        <label><input type="radio" name="contact" value="email"> Email</label>
        <label><input type="radio" name="contact" value="phone"> Phone</label>
      </fieldset>
      <label for="duplicate-one">First duplicate</label>
      <input id="duplicate-one" name="duplicate">
      <label for="duplicate-two">Second duplicate</label>
      <input id="duplicate-two" name="duplicate">
      <label for="same-name-checkbox">Same-name checkbox</label>
      <input id="same-name-checkbox" type="checkbox" name="duplicate" value="checked">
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
  it("inspects visible controls without collecting their current values", async () => {
    const response = await send({ type: "inspect-page" }) as {
      type: string;
      inspection: {
        origin: string;
        pageKey: string;
        fields: Array<{
          key: string;
          type: string;
          required: boolean;
          options?: string[];
          locator?: { groupIndex?: number };
        }>;
        excludedSensitiveCount: number;
      };
    };

    expect(response.type).toBe("inspect-page-result");
    expect(response.inspection.origin).toBe("http://localhost:3000");
    expect(response.inspection.pageKey).toBe("http://localhost:3000/apply");
    expect(response.inspection.fields.map((field) => field.key)).toEqual([
      "fullname", "country", "contact", "duplicate", "duplicate_2", "duplicate_3", "languages", "attachment",
    ]);
    expect(response.inspection.fields.find((field) => field.key === "contact")?.options).toEqual(["email", "phone"]);
    expect(response.inspection.fields.find((field) => field.key === "fullname")?.required).toBe(true);
    expect(response.inspection.fields.find((field) => field.key === "duplicate")?.locator?.groupIndex).toBe(0);
    expect(response.inspection.fields.find((field) => field.key === "duplicate_2")?.locator?.groupIndex).toBe(1);
    expect(response.inspection.excludedSensitiveCount).toBe(1);
    expect(JSON.stringify(response.inspection)).not.toContain("value already on page");
    expect(JSON.stringify(response.inspection)).not.toContain("secret-token");
  });

  it("fills supported controls, reports files for manual selection, and does not submit", async () => {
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
      expectedOrigin: inspected.inspection.origin,
      expectedPageKey: inspected.inspection.pageKey,
      expectedSignature: inspected.inspection.signature,
    }) as { type: string; results: Array<{ key: string; status: string }> };

    expect(response.type).toBe("fill-page-result");
    expect((document.getElementById("full-name") as HTMLInputElement).value).toBe("Alex Example");
    expect((document.getElementById("country") as HTMLSelectElement).value).toBe("NZ");
    expect((document.querySelector('input[name="contact"][value="phone"]') as HTMLInputElement).checked).toBe(true);
    expect((document.getElementById("duplicate-one") as HTMLInputElement).value).toBe("first value");
    expect((document.getElementById("duplicate-two") as HTMLInputElement).value).toBe("second value");
    expect((document.getElementById("same-name-checkbox") as HTMLInputElement).checked).toBe(true);
    expect(Array.from((document.getElementById("languages") as HTMLSelectElement).selectedOptions)
      .map((option) => option.value)).toEqual(["en", "fr"]);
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
      expectedOrigin: inspected.inspection.origin,
      expectedPageKey: inspected.inspection.pageKey,
      expectedSignature: inspected.inspection.signature,
    }) as { type: string; message: string };
    expect(response.type).toBe("page-error");
    expect(response.message).toMatch(/changed after inspection/);
  });
});
