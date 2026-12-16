import { readFile, stat } from "node:fs/promises";
import { resolve } from "node:path";

const requiredEnvironment = [
  "CWS_CLIENT_ID",
  "CWS_CLIENT_SECRET",
  "CWS_REFRESH_TOKEN",
  "CWS_PUBLISHER_ID",
  "CWS_EXTENSION_ID",
  "CWS_RELEASE_TAG",
];

for (const name of requiredEnvironment) {
  if (!process.env[name]?.trim()) {
    throw new Error(`Required environment variable ${name} is missing.`);
  }
}

const packagePath = resolve(process.argv[2] ?? "chrome-extension.zip");
const manifestPath = resolve("extension/dist/manifest.json");
const manifest = JSON.parse(await readFile(manifestPath, "utf8"));
if (!/^\d+(?:\.\d+){1,3}$/.test(manifest.version)) {
  throw new Error(`Invalid extension version in manifest: ${manifest.version}`);
}
if (process.env.CWS_RELEASE_TAG !== `extension-v${manifest.version}`) {
  throw new Error(`Release tag ${process.env.CWS_RELEASE_TAG} does not match extension-v${manifest.version}.`);
}

const fileInfo = await stat(packagePath);
if (!fileInfo.isFile() || fileInfo.size === 0) {
  throw new Error(`Extension package is missing or empty: ${packagePath}`);
}

const publisherId = encodeURIComponent(process.env.CWS_PUBLISHER_ID);
const extensionId = encodeURIComponent(process.env.CWS_EXTENSION_ID);
const itemName = `publishers/${publisherId}/items/${extensionId}`;
const accessToken = await refreshAccessToken();
const packageBytes = await readFile(packagePath);
const upload = await apiRequest(`https://chromewebstore.googleapis.com/upload/v2/${itemName}:upload`, {
  method: "POST",
  headers: { "Content-Type": "application/zip" },
  body: packageBytes,
}, accessToken);

let uploadState = upload.uploadState;
if (uploadState === "IN_PROGRESS") {
  uploadState = await waitForUpload(itemName, accessToken);
}
if (uploadState !== "SUCCEEDED") {
  throw new Error(`Chrome Web Store upload did not succeed (state: ${uploadState ?? "unknown"}).`);
}
if (upload.crxVersion && upload.crxVersion !== manifest.version) {
  throw new Error(`Uploaded version ${upload.crxVersion} does not match manifest version ${manifest.version}.`);
}

const submission = await apiRequest(`https://chromewebstore.googleapis.com/v2/${itemName}:publish`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ blockOnWarnings: true }),
}, accessToken);
console.log(`Submitted Chrome extension ${manifest.version} for store review (state: ${submission.state ?? "unknown"}).`);

async function refreshAccessToken() {
  const body = new URLSearchParams({
    client_id: process.env.CWS_CLIENT_ID,
    client_secret: process.env.CWS_CLIENT_SECRET,
    refresh_token: process.env.CWS_REFRESH_TOKEN,
    grant_type: "refresh_token",
  });
  const response = await fetch("https://oauth2.googleapis.com/token", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body,
  });
  const result = await readJson(response, "OAuth token refresh");
  if (!result.access_token || typeof result.access_token !== "string") {
    throw new Error("OAuth token refresh did not return an access token.");
  }
  return result.access_token;
}

async function waitForUpload(name, token) {
  const attempts = 30;
  for (let attempt = 0; attempt < attempts; attempt += 1) {
    await new Promise((resolveWait) => setTimeout(resolveWait, 10_000));
    const status = await apiRequest(
      `https://chromewebstore.googleapis.com/v2/${name}:fetchStatus`,
      { method: "GET" },
      token,
    );
    const state = status.lastAsyncUploadState;
    if (state === "SUCCEEDED" || state === "FAILED") {
      return state;
    }
    if (state !== "IN_PROGRESS") {
      throw new Error(`Unexpected Chrome Web Store upload state: ${state ?? "unknown"}.`);
    }
  }
  throw new Error("Chrome Web Store upload did not finish within five minutes.");
}

async function apiRequest(url, options, token) {
  const response = await fetch(url, {
    ...options,
    headers: {
      ...options.headers,
      Authorization: `Bearer ${token}`,
    },
  });
  return readJson(response, `Chrome Web Store request ${new URL(url).pathname}`);
}

async function readJson(response, operation) {
  const body = await response.text();
  let result;
  try {
    result = body ? JSON.parse(body) : {};
  } catch {
    throw new Error(`${operation} returned a non-JSON response (HTTP ${response.status}).`);
  }
  if (!result || typeof result !== "object" || Array.isArray(result)) {
    throw new Error(`${operation} returned an invalid response (HTTP ${response.status}).`);
  }
  if (!response.ok) {
    const reason = typeof result.error?.message === "string" ? result.error.message : "request rejected";
    throw new Error(`${operation} failed (HTTP ${response.status}): ${reason}`);
  }
  return result;
}
