import { MAX_SAVED_FILE_BYTES } from "./data";
import type { ContentMessage, PageMessage } from "./types";

chrome.action.onClicked.addListener((tab) => {
  if (tab.id === undefined) {
    console.error("[WebForm Draft Filler] The action click did not include a tab ID.");
    return;
  }
  console.debug("[WebForm Draft Filler] Extension action invoked.", {
    tabId: tab.id,
    urlAvailable: Boolean(tab.url),
  });
  void chrome.sidePanel.open({ tabId: tab.id }).catch((error: unknown) => {
    console.error("[WebForm Draft Filler] Could not open the side panel.", error);
  });
});

chrome.runtime.onMessage.addListener((message: unknown, _sender, sendResponse) => {
  if (!isPageMessage(message)) {
    return false;
  }

  void handlePageRequest(message)
    .then(sendResponse)
    .catch((error: unknown) => {
      console.error("[WebForm Draft Filler] Active tab request failed.", error);
      sendResponse({
        type: "page-error",
        message: error instanceof Error ? error.message : "The page request failed.",
      });
    });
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
    && isFilePayloadMap(candidate.files)
    && typeof candidate.expectedOrigin === "string"
    && typeof candidate.expectedPageKey === "string"
    && typeof candidate.expectedSignature === "string";
}

function isFilePayloadMap(value: unknown): value is Extract<PageMessage, { type: "fill-page" }>["files"] {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    return false;
  }
  return Object.values(value).every((payloads) => Array.isArray(payloads)
    && payloads.every((payload) => payload && typeof payload === "object"
      && typeof payload.name === "string"
      && typeof payload.type === "string"
      && typeof payload.size === "number"
      && Number.isSafeInteger(payload.size)
      && payload.size >= 0
      && payload.size <= MAX_SAVED_FILE_BYTES
      && typeof payload.lastModified === "number"
      && Number.isFinite(payload.lastModified)
      && typeof payload.data === "string"
      && payload.data.length <= Math.ceil(MAX_SAVED_FILE_BYTES / 3) * 4));
}

async function handlePageRequest(message: PageMessage): Promise<ContentMessage> {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  console.debug("[WebForm Draft Filler] Active tab found.", {
    tabId: tab?.id,
    urlAvailable: Boolean(tab?.url),
  });
  if (tab?.id === undefined) {
    throw new Error("No active tab was found in this window. Select a page and try again.");
  }
  console.debug("[WebForm Draft Filler] Sending page request to active tab.", {
    tabId: tab.id,
    requestType: message.type,
  });
  let result: unknown;
  try {
    await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ["content.js"] });
    result = await chrome.tabs.sendMessage(tab.id, message);
  } catch (error) {
    const detail = error instanceof Error ? ` Details: ${error.message}` : "";
    throw new Error(`Chrome could not access the active tab. Confirm it is a regular http or https page and that extension access is allowed.${detail}`, {
      cause: error,
    });
  }
  if (!isContentMessage(result)) {
    throw new Error("The page returned an invalid response. Try inspecting it again.");
  }
  console.debug("[WebForm Draft Filler] Active tab response received.", {
    tabId: tab.id,
    responseType: result.type,
    origin: result.type === "inspect-page-result" ? result.inspection.origin : undefined,
  });
  if (message.type === "inspect-page" && result.type === "inspect-page-result"
    && !isHttpOrigin(result.inspection?.origin)) {
    throw new Error("This page cannot be inspected because Chrome restricts extensions on browser and extension pages. Open a regular http or https page first.");
  }
  return result;
}

function isHttpOrigin(origin: unknown): origin is string {
  if (typeof origin !== "string") {
    return false;
  }
  try {
    const protocol = new URL(origin).protocol;
    return protocol === "http:" || protocol === "https:";
  } catch {
    return false;
  }
}

function isContentMessage(message: unknown): message is ContentMessage {
  return Boolean(message && typeof message === "object" && "type" in message
    && ["inspect-page-result", "fill-page-result", "page-error"].includes(String(message.type)));
}
