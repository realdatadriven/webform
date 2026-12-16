import type { ContentMessage, PageMessage } from "./types";

chrome.runtime.onInstalled.addListener(() => {
  void chrome.sidePanel.setPanelBehavior({ openPanelOnActionClick: true });
});

chrome.runtime.onMessage.addListener((message: unknown, _sender, sendResponse) => {
  if (!isPageMessage(message)) {
    return false;
  }

  void handlePageRequest(message)
    .then(sendResponse)
    .catch((error: unknown) => sendResponse({
      type: "page-error",
      message: error instanceof Error ? error.message : "The page request failed.",
    }));
  return true;
});

function isPageMessage(message: unknown): message is PageMessage {
  if (!message || typeof message !== "object" || !("type" in message)) {
    return false;
  }
  const candidate = message as Record<string, unknown>;
  if (candidate.type === "inspect-page") {
    return true;
  }
  return candidate.type === "fill-page"
    && Array.isArray(candidate.fields)
    && candidate.fields.every((field) => field && typeof field === "object"
      && typeof (field as Record<string, unknown>).key === "string")
    && candidate.values !== null
    && typeof candidate.values === "object"
    && !Array.isArray(candidate.values)
    && typeof candidate.expectedOrigin === "string"
    && typeof candidate.expectedPageKey === "string"
    && typeof candidate.expectedSignature === "string";
}

async function handlePageRequest(message: PageMessage): Promise<ContentMessage> {
  const [tab] = await chrome.tabs.query({ active: true, lastFocusedWindow: true });
  if (!tab?.id) {
    throw new Error("No active browser tab was found.");
  }
  if (!tab.url || !/^https?:\/\//i.test(tab.url)) {
    throw new Error("This page cannot be inspected. Open a regular http or https page first.");
  }
  if (message.type === "fill-page") {
    const activeURL = new URL(tab.url);
    if (activeURL.origin !== message.expectedOrigin
      || `${activeURL.origin}${activeURL.pathname}` !== message.expectedPageKey) {
      throw new Error("The active page changed after inspection. Inspect it again before filling.");
    }
  }

  await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ["content.js"] });
  const result = await chrome.tabs.sendMessage(tab.id, message);
  if (!isContentMessage(result)) {
    throw new Error("The page returned an invalid response. Try inspecting it again.");
  }
  return result;
}

function isContentMessage(message: unknown): message is ContentMessage {
  return Boolean(message && typeof message === "object" && "type" in message
    && ["inspect-page-result", "fill-page-result", "page-error"].includes(String(message.type)));
}
