import { beforeEach, describe, expect, it, vi } from "vitest";

type MessageListener = (
  message: unknown,
  sender: unknown,
  sendResponse: (response: unknown) => void,
) => boolean;

type ActionListener = (tab: { id?: number; url?: string }) => void;

describe("active tab requests", () => {
  let listener: MessageListener | undefined;
  let actionListener: ActionListener | undefined;
  let query: ReturnType<typeof vi.fn>;
  let executeScript: ReturnType<typeof vi.fn>;
  let sendMessage: ReturnType<typeof vi.fn>;
  let openPanel: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    listener = undefined;
    actionListener = undefined;
    query = vi.fn().mockResolvedValue([{ id: 17 }]);
    executeScript = vi.fn().mockResolvedValue([]);
    sendMessage = vi.fn().mockResolvedValue({
      type: "inspect-page-result",
      inspection: { origin: "https://example.test" },
    });
    openPanel = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal("chrome", {
      action: {
        onClicked: {
          addListener(callback: ActionListener) {
            actionListener = callback;
          },
        },
      },
      runtime: {
        onMessage: {
          addListener(callback: MessageListener) {
            listener = callback;
          },
        },
      },
      sidePanel: { open: openPanel },
      tabs: { query, sendMessage },
      scripting: { executeScript },
    });
    vi.resetModules();
    await import("../src/background");
  });

  it("sends inspection to the active tab in the current window", async () => {
    const response = await request({ type: "inspect-page" });

    expect(query).toHaveBeenCalledWith({ active: true, currentWindow: true });
    expect(executeScript).toHaveBeenCalledWith({
      target: { tabId: 17 },
      files: ["content.js"],
    });
    expect(sendMessage).toHaveBeenCalledWith(17, { type: "inspect-page" });
    expect(response).toEqual({
      type: "inspect-page-result",
      inspection: { origin: "https://example.test" },
    });
  });

  it("forwards valid saved-file payloads in fill requests", async () => {
    const message = {
      type: "fill-page",
      fields: [],
      values: {},
      files: {
        attachment: [{
          name: "saved.txt",
          type: "text/plain",
          size: 4,
          lastModified: 1,
          data: "dGVzdA==",
        }],
      },
      expectedOrigin: "https://example.test",
      expectedPageKey: "https://example.test/form",
      expectedSignature: "signature",
    };
    sendMessage.mockResolvedValue({ type: "fill-page-result", results: [] });

    const response = await request(message);

    expect(sendMessage).toHaveBeenCalledWith(17, message);
    expect(response).toEqual({ type: "fill-page-result", results: [] });
  });

  it("opens the side panel for the tab that invoked the extension action", () => {
    actionListener?.({ id: 23, url: "https://example.test/form" });

    expect(openPanel).toHaveBeenCalledWith({ tabId: 23 });
  });

  it("reports Chrome injection failures with actionable details", async () => {
    executeScript.mockRejectedValue(new Error("Cannot access contents of url"));

    const response = await request({ type: "inspect-page" }) as { type: string; message: string };

    expect(response.type).toBe("page-error");
    expect(response.message).toMatch(/Chrome could not access the active tab/);
    expect(response.message).toMatch(/Cannot access contents of url/);
  });

  it("rejects non-web origins returned by the inspected page", async () => {
    sendMessage.mockResolvedValue({
      type: "inspect-page-result",
      inspection: { origin: "chrome://extensions" },
    });

    const response = await request({ type: "inspect-page" }) as { type: string; message: string };

    expect(response.type).toBe("page-error");
    expect(response.message).toMatch(/Chrome restricts extensions/);
  });

  function request(message: unknown): Promise<unknown> {
    return new Promise((resolve, reject) => {
      if (!listener) {
        reject(new Error("Background message listener was not registered."));
        return;
      }
      listener(message, {}, resolve);
    });
  }
});
