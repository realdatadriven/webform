import "./styles.css";
import {
  base64ToBytes,
  bytesToBase64,
  fieldLocatorId,
  isSensitiveField,
  MAX_SAVED_FILE_BYTES,
  mergeInspectedData,
  validateFields,
  validateTransfer,
} from "./data";
import { profileStorage } from "./storage";
import type {
  ContentMessage,
  FieldDefinition,
  FilePayload,
  Inspection,
  Profile,
  StoredFile,
  TransferFile,
} from "./types";

const byId = <T extends HTMLElement>(id: string): T => {
  const element = document.getElementById(id);
  if (!element) {
    throw new Error(`Missing side panel element: ${id}`);
  }
  return element as T;
};

const profileSelect = byId<HTMLSelectElement>("profile-select");
const profileName = byId<HTMLInputElement>("profile-name");
const fieldList = byId<HTMLDivElement>("fields");
const status = byId<HTMLParagraphElement>("status");
const context = byId<HTMLParagraphElement>("page-context");
const editor = byId<HTMLElement>("profile-editor");
const importFile = byId<HTMLInputElement>("import-file");
const importDialog = byId<HTMLDialogElement>("import-dialog");
const importPreview = byId<HTMLParagraphElement>("import-preview");
const fillButton = byId<HTMLButtonElement>("fill");

let profiles: Profile[] = [];
let current: Profile | undefined;
let inspection: Inspection | undefined;
let pendingImport: TransferFile | undefined;
let autosaveTimer: number | undefined;

void initialize();

async function initialize(): Promise<void> {
  try {
    profiles = await profileStorage.list();
    renderProfileOptions();
    const savedId = await chrome.storage.local.get("selectedProfileId");
    const selected = profiles.find((profile) => profile.id === savedId.selectedProfileId);
    if (selected) {
      selectProfile(selected.id);
    }
  } catch (error) {
    showError(error);
  }
}

function renderProfileOptions(): void {
  profileSelect.replaceChildren(new Option("Select a profile", ""));
  for (const profile of profiles) {
    profileSelect.add(new Option(profile.name, profile.id));
  }
}

function selectProfile(id: string): void {
  current = profiles.find((profile) => profile.id === id);
  profileSelect.value = current?.id ?? "";
  profileName.value = current?.name ?? "";
  editor.hidden = !current;
  renderFields();
  updateContext();
  if (current) {
    void chrome.storage.local.set({ selectedProfileId: current.id }).catch(showError);
  }
}

function renderFields(): void {
  fieldList.replaceChildren();
  if (!current) {
    return;
  }
  const profile = current;
  profile.fields.forEach((field, index) => {
    if (isSensitiveField(field)) {
      return;
    }
    const row = document.createElement("article");
    row.className = "field-row";
    row.dataset.index = String(index);
    const matched = inspection?.fields.find((candidate) =>
      field.locator && candidate.locator
      && fieldLocatorId(candidate.locator) === fieldLocatorId(field.locator));
    const mappedOnAnotherTab = Boolean(field.locator && inspection && !matched);

    const title = document.createElement("div");
    title.className = "field-row-title";
    title.textContent = `${field.label} · ${field.type}${mappedOnAnotherTab ? " · another tab" : field.locator ? "" : " · unmapped"}${field.excluded ? " · excluded" : ""}`;
    row.append(title);

    const keyLabel = createLabelledInput("Field key", "text", field.key, "field-key");
    const nameLabel = createLabelledInput("Display label", "text", field.label, "field-label");
    row.append(keyLabel.wrapper, nameLabel.wrapper);

    const includeWrap = document.createElement("label");
    includeWrap.className = "required-toggle";
    const include = document.createElement("input");
    include.type = "checkbox";
    include.className = "field-included";
    include.checked = !field.excluded;
    include.setAttribute("aria-label", `Include ${field.label}`);
    includeWrap.append(include, document.createTextNode("Include in this profile"));
    row.append(includeWrap);

    const requiredWrap = document.createElement("label");
    requiredWrap.className = "required-toggle";
    const required = document.createElement("input");
    required.type = "checkbox";
    required.className = "field-required";
    required.checked = field.required;
    required.setAttribute("aria-label", `Required: ${field.label}`);
    requiredWrap.append(required, document.createTextNode("Likely required"));
    row.append(requiredWrap);

    const valueLabel = document.createElement("label");
    valueLabel.className = "field-value-label";
    valueLabel.textContent = field.excluded
      ? "Draft value"
      : field.type === "file" ? "File selection" : "Draft value";
    const valueControl = field.excluded
      ? document.createTextNode("Excluded fields are not stored or filled.")
      : createValueControl(field, profile.values[field.key] ?? "", profile);
    valueLabel.append(valueControl);
    row.append(valueLabel);

    const mappingLabel = document.createElement("label");
    mappingLabel.textContent = "Page field on current tab";
    const mapping = document.createElement("select");
    mapping.className = "field-mapping";
    mapping.dataset.index = String(index);
    const mappingUnavailable = Boolean(field.locator && !matched);
    const emptyMappingLabel = mappedOnAnotherTab
      ? "Mapped on another tab"
      : field.locator && !inspection ? "Inspect a tab to edit mapping" : "Not mapped";
    mapping.add(new Option(emptyMappingLabel, ""));
    for (const candidate of inspection?.fields ?? []) {
      const option = new Option(`${candidate.label} (${candidate.key})`, candidate.key);
      const usedElsewhere = profile.fields.some((other, otherIndex) => otherIndex !== index
        && !other.excluded && other.locator && candidate.locator
        && fieldLocatorId(other.locator) === fieldLocatorId(candidate.locator));
      option.disabled = usedElsewhere;
      mapping.add(option);
    }
    mapping.value = matched?.key ?? "";
    mappingLabel.append(mapping);
    row.append(mappingLabel);
    for (const control of [keyLabel.input, nameLabel.input, required, mapping]) {
      control.disabled = Boolean(field.excluded);
    }
    mapping.disabled ||= mappingUnavailable;
    if (valueControl instanceof HTMLInputElement || valueControl instanceof HTMLSelectElement
      || valueControl instanceof HTMLButtonElement) {
      valueControl.disabled = Boolean(field.excluded);
    }
    if (valueControl instanceof HTMLElement) {
      for (const control of valueControl.querySelectorAll<HTMLInputElement | HTMLSelectElement | HTMLButtonElement>(
        "input, select, button",
      )) {
        control.disabled = Boolean(field.excluded);
      }
    }
    if (field.excluded) {
      row.classList.add("excluded");
    }

    const locatorNote = document.createElement("p");
    locatorNote.className = "field-locator";
    locatorNote.textContent = field.locator
      ? `${mappedOnAnotherTab ? "Mapped from another tab" : "Page match"}: ${field.locator.kind} ${field.locator.value || "(unnamed)"}`
      : "Inspect a matching form to map this imported field.";
    row.append(locatorNote);
    fieldList.append(row);
  });
  fillButton.disabled = !canFill();
}

function createLabelledInput(
  labelText: string,
  type: string,
  value: string,
  className: string,
): { wrapper: HTMLLabelElement; input: HTMLInputElement } {
  const wrapper = document.createElement("label");
  wrapper.textContent = labelText;
  const input = document.createElement("input");
  input.type = type;
  input.value = value;
  input.className = className;
  input.maxLength = className === "field-key" ? 200 : 500;
  input.autocomplete = "off";
  wrapper.append(input);
  return { wrapper, input };
}

function createValueControl(field: FieldDefinition, value: string, profile: Profile): HTMLElement {
  if (field.type === "file") {
    return createFileControl(field, profile);
  }
  if ((field.type === "select" || field.type === "radio") && field.options) {
    const select = document.createElement("select");
    select.className = "field-value";
    select.dataset.key = field.key;
    if (field.type === "select" && field.multiple) {
      select.multiple = true;
      select.size = Math.min(5, Math.max(2, field.options.length));
    }
    select.add(new Option("Choose a value", ""));
    for (const [index, option] of field.options.entries()) {
      select.add(new Option(field.optionLabels?.[index] ?? option, option));
    }
    if (select.multiple) {
      const selected = new Set(value.split(",").map((part) => part.trim()));
      for (const option of Array.from(select.options)) {
        option.selected = selected.has(option.value);
      }
    } else {
      select.value = value;
    }
    return select;
  }
  if (field.type === "checkbox" && field.options?.length) {
    const input = document.createElement("input");
    input.type = "text";
    input.className = "field-value";
    input.dataset.key = field.key;
    input.value = value;
    input.placeholder = `Comma-separated values: ${field.options.join(", ")}`;
    return input;
  }
  if (field.type === "checkbox") {
    const select = document.createElement("select");
    select.className = "field-value";
    select.dataset.key = field.key;
    select.add(new Option("Not selected", ""));
    select.add(new Option("Yes", "true"));
    select.add(new Option("No", "false"));
    select.value = value;
    return select;
  }
  const input = document.createElement("input");
  input.type = field.type === "number" ? "number" : "text";
  input.className = "field-value";
  input.dataset.key = field.key;
  input.value = value;
  input.autocomplete = "off";
  return input;
}

function createFileControl(field: FieldDefinition, profile: Profile): HTMLElement {
  const wrapper = document.createElement("div");
  wrapper.className = "file-control";
  const pageFiles = profile.pageFiles?.[field.key] ?? [];
  const fileOverrides = profile.fileOverrides?.[field.key] ?? [];
  const usingOverride = fileOverrides.length > 0;
  const activeFiles = usingOverride ? fileOverrides : pageFiles;

  const note = document.createElement("span");
  note.className = "file-note";
  note.textContent = activeFiles.length
    ? `Using ${usingOverride ? "replacement" : "file captured from form"}: ${activeFiles.map((file) => file.name).join(", ")}`
    : "No saved file. Choose one on the form and inspect again, or select a local replacement here.";
  wrapper.append(note);

  const picker = document.createElement("input");
  picker.type = "file";
  picker.className = "field-file";
  picker.dataset.key = field.key;
  picker.multiple = Boolean(field.multiple);
  picker.accept = field.accept ?? "";
  picker.setAttribute("aria-label", `Choose replacement file for ${field.label}`);
  wrapper.append(picker);

  if (usingOverride && pageFiles.length) {
    wrapper.append(createFileAction("Use file captured from form", "use-page", field.key));
  }
  if (activeFiles.length) {
    wrapper.append(createFileAction("Remove saved file", "remove", field.key));
  }
  return wrapper;
}

function createFileAction(label: string, action: string, key: string): HTMLButtonElement {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "file-action";
  button.dataset.action = action;
  button.dataset.key = key;
  button.textContent = label;
  return button;
}

byId<HTMLButtonElement>("new-profile").addEventListener("click", () => {
  current = {
    id: crypto.randomUUID(),
    name: "",
    origin: inspection?.origin ?? "",
    fields: [],
    values: {},
    pageFiles: {},
    fileOverrides: {},
    updatedAt: Date.now(),
  };
  profiles.push(current);
  renderProfileOptions();
  selectProfile(current.id);
  status.textContent = "New profile. Inspect a form to add fields.";
});

profileSelect.addEventListener("change", () => selectProfile(profileSelect.value));

byId<HTMLButtonElement>("inspect").addEventListener("click", async () => {
  setBusy(true);
  try {
    console.log("Requesting page inspection...");
    const response = await chrome.runtime.sendMessage({ type: "inspect-page" }) as ContentMessage;
    if (response.type === "page-error") {
      throw new Error(response.message);
    }
    if (response.type !== "inspect-page-result") {
      throw new Error("The page did not return form details.");
    }
    const inspectedPage = response.inspection;
    inspection = inspectedPage;
    const priorFieldCount = current?.fields.length ?? 0;
    if (!current) {
      current = {
        id: crypto.randomUUID(),
        name: "New profile",
        origin: inspectedPage.origin,
        fields: [],
        values: {},
        pageFiles: {},
        fileOverrides: {},
        updatedAt: Date.now(),
      };
      profiles.push(current);
      renderProfileOptions();
      selectProfile(current.id);
    }
    applyInspection(inspectedPage);
    renderFields();
    updateContext();
    const addedFieldCount = current.fields.length - priorFieldCount;
    const capturedFileCount = Object.values(inspectedPage.files).reduce((total, files) => total + files.length, 0);
    const fileErrorCount = Object.keys(inspectedPage.fileErrors).length;
    status.textContent = inspectedPage.fields.length
      ? `${inspectedPage.fields.length} field(s) found on this tab; ${addedFieldCount} new field(s) added. Inspect other tabs to add their fields too.`
      : "No visible fields found on this tab. The profile keeps fields discovered on other tabs.";
    status.textContent += " Review the labels and required hints before saving."
      + (inspectedPage.excludedSensitiveCount ? ` ${inspectedPage.excludedSensitiveCount} sensitive field(s) excluded.` : "");
    if (capturedFileCount) {
      status.textContent += ` ${capturedFileCount} selected file(s) copied into the profile; save the draft to keep them locally.`;
    }
    if (fileErrorCount) {
      const failedFieldLabels = Object.keys(inspectedPage.fileErrors).map((key) =>
        inspectedPage.fields.find((field) => field.key === key)?.label ?? key);
      status.textContent += ` Could not copy files for ${failedFieldLabels.join(", ")} because selected files exceeded the 10 MB limit. Any previously saved files were left unchanged.`;
    }
  } catch (error) {
    showError(error);
  } finally {
    setBusy(false);
  }
});

function applyInspection(result: Inspection): void {
  if (!current) {
    return;
  }
  const merged = mergeInspectedData(current.fields, current.values, result.fields, result.values);
  const pageFiles = { ...current.pageFiles };
  for (const inspectedField of result.fields.filter((field) => field.type === "file" && field.locator)) {
    const payloads = result.files[inspectedField.key];
    if (!payloads?.length || !inspectedField.locator) {
      continue;
    }
    const locator = inspectedField.locator;
    const profileField = merged.fields.find((field) =>
      field.locator && fieldLocatorId(field.locator) === fieldLocatorId(locator));
    if (profileField && !profileField.excluded) {
      pageFiles[profileField.key] = payloads.map(storedFileFromPayload);
    }
  }
  current = {
    ...current,
    origin: result.origin,
    pageKey: result.pageKey,
    signature: result.signature,
    fields: merged.fields,
    values: merged.values,
    pageFiles,
  };
  profiles = profiles.map((profile) => profile.id === current?.id ? current : profile);
}

function storedFileFromPayload(payload: FilePayload): StoredFile {
  const bytes = base64ToBytes(payload.data);
  if (payload.size > MAX_SAVED_FILE_BYTES || bytes.byteLength !== payload.size) {
    throw new Error("A selected page file could not be stored because its data was invalid or too large.");
  }
  const buffer = new ArrayBuffer(bytes.byteLength);
  new Uint8Array(buffer).set(bytes);
  return {
    name: payload.name,
    type: payload.type,
    size: payload.size,
    lastModified: payload.lastModified,
    blob: new Blob([buffer], { type: payload.type }),
  };
}

profileName.addEventListener("input", () => {
  if (current) {
    current.name = profileName.value.trim();
    scheduleAutosave();
  }
});

fieldList.addEventListener("input", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement) || !current) {
    return;
  }
  const row = target.closest<HTMLElement>(".field-row");
  const index = Number(row?.dataset.index);
  const field = current.fields[index];
  if (!field) {
    return;
  }
  if (target instanceof HTMLInputElement && target.classList.contains("field-key")) {
    const oldKey = field.key;
    field.key = target.value.trim();
    if (oldKey !== field.key) {
      current.values[field.key] = current.values[oldKey] ?? "";
      delete current.values[oldKey];
      for (const fileMap of [current.pageFiles, current.fileOverrides]) {
        if (fileMap && Object.hasOwn(fileMap, oldKey)) {
          fileMap[field.key] = fileMap[oldKey] ?? [];
          delete fileMap[oldKey];
        }
      }
    }
    for (const keyedElement of row?.querySelectorAll<HTMLElement>("[data-key]") ?? []) {
      keyedElement.dataset.key = field.key;
    }
  } else if (target instanceof HTMLInputElement && target.classList.contains("field-label")) {
    field.label = target.value.trim();
  } else if (target instanceof HTMLInputElement && target.classList.contains("field-required")) {
    field.required = target.checked;
    field.requiredOverride = true;
  } else if (target instanceof HTMLInputElement && target.classList.contains("field-included")) {
    field.excluded = !target.checked;
    renderFields();
    scheduleAutosave();
    return;
  } else if ((target instanceof HTMLInputElement || target instanceof HTMLSelectElement)
    && target.classList.contains("field-value")) {
    current.values[field.key] = readValue(target, field);
  } else {
    return;
  }
  if (target.classList.contains("field-key") || target.classList.contains("field-label")) {
    const title = row?.querySelector<HTMLElement>(".field-row-title");
    if (title) {
      title.textContent = `${field.label} · ${field.type}${field.locator ? "" : " · unmapped"}`;
    }
  }
  scheduleAutosave();
});

fieldList.addEventListener("change", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement) || !target.classList.contains("field-file") || !current) {
    return;
  }
  const key = target.dataset.key;
  const field = current.fields.find((candidate) => candidate.key === key);
  const selectedFiles = Array.from(target.files ?? []);
  if (!field || !selectedFiles.length) {
    return;
  }
  const totalSize = selectedFiles.reduce((total, file) => total + file.size, 0);
  if (totalSize > MAX_SAVED_FILE_BYTES) {
    target.value = "";
    showError(new Error("Selected files exceed the 10 MB per-field storage limit."));
    return;
  }
  current.fileOverrides ??= {};
  current.fileOverrides[field.key] = selectedFiles.map((file) => ({
    name: file.name,
    type: file.type,
    size: file.size,
    lastModified: file.lastModified,
    blob: file,
  }));
  renderFields();
  scheduleAutosave();
  status.textContent = "Replacement file selected locally. It will be used instead of the file captured from the form.";
});

fieldList.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement) || !current) {
    return;
  }
  const button = target.closest<HTMLButtonElement>(".file-action");
  if (!button?.dataset.key) {
    return;
  }
  const key = button.dataset.key;
  if (button.dataset.action === "use-page") {
    delete current.fileOverrides?.[key];
  } else {
    delete current.pageFiles?.[key];
    delete current.fileOverrides?.[key];
  }
  renderFields();
  scheduleAutosave();
  status.textContent = button.dataset.action === "use-page"
    ? "Using the file captured from the form."
    : "Saved file removed from this profile.";
});

fieldList.addEventListener("change", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLSelectElement) || !target.classList.contains("field-mapping") || !current) {
    return;
  }
  const index = Number(target.dataset.index);
  const field = current.fields[index];
  const targetField = inspection?.fields.find((candidate) => candidate.key === target.value);
  if (!field) {
    return;
  }
  if (target.value && !targetField) {
    showError(new Error("That page field is no longer available. Inspect the page again."));
    return;
  }
  field.locator = targetField?.locator;
  if (targetField) {
    field.type = targetField.type;
    field.options = targetField.options;
    field.optionLabels = targetField.optionLabels;
    field.multiple = targetField.multiple;
    field.accept = targetField.accept;
    if (!field.requiredOverride) {
      field.required = targetField.required;
    }
  }
  renderFields();
  scheduleAutosave();
});

fieldList.addEventListener("change", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement || target instanceof HTMLSelectElement) || !current) {
    return;
  }
  if (target.classList.contains("field-value")) {
    const key = target.dataset.key;
    if (key) {
      const field = current.fields.find((candidate) => candidate.key === key);
      if (field) {
        current.values[key] = readValue(target, field);
      }
      scheduleAutosave();
    }
  }
});

function readValue(control: HTMLInputElement | HTMLSelectElement, field: FieldDefinition): string {
  if (control instanceof HTMLSelectElement && field.type === "select" && field.multiple) {
    return Array.from(control.selectedOptions).map((option) => option.value).join(",");
  }
  return control.value;
}

function scheduleAutosave(): void {
  if (!current?.name.trim() || !current.fields.length) {
    return;
  }
  if (autosaveTimer !== undefined) {
    window.clearTimeout(autosaveTimer);
  }
  autosaveTimer = window.setTimeout(() => {
    void persistCurrent(true);
  }, 600);
}

byId<HTMLButtonElement>("save-profile").addEventListener("click", () => {
  void persistCurrent(false);
});

async function persistCurrent(automatic: boolean): Promise<void> {
  if (!current) {
    return;
  }
  try {
    current.name = profileName.value.trim();
    current.updatedAt = Date.now();
    if (!current.name) {
      throw new Error("Enter a profile name before saving.");
    }
    const included = current.fields.filter((field) => !field.excluded && !isSensitiveField(field));
    validateFields(included);
    current.values = Object.fromEntries(included
      .filter((field) => field.type !== "file")
      .map((field) => [field.key, current?.values[field.key] ?? ""]));
    const fileKeys = new Set(included.filter((field) => field.type === "file").map((field) => field.key));
    current.pageFiles = keepFilesForKeys(current.pageFiles, fileKeys);
    current.fileOverrides = keepFilesForKeys(current.fileOverrides, fileKeys);
    await profileStorage.save(current);
    profiles = profiles.map((profile) => profile.id === current?.id ? current : profile);
    renderProfileOptions();
    profileSelect.value = current.id;
    status.textContent = automatic ? "Draft saved locally." : "Profile and draft saved locally.";
  } catch (error) {
    showError(error);
  }
}

function keepFilesForKeys(
  files: Record<string, StoredFile[]> | undefined,
  keys: Set<string>,
): Record<string, StoredFile[]> {
  return Object.fromEntries(Object.entries(files ?? {}).filter(([key]) => keys.has(key)));
}

byId<HTMLButtonElement>("delete-profile").addEventListener("click", () => {
  if (!current || !window.confirm(`Delete "${current.name}" and its local draft?`)) {
    return;
  }
  const id = current.id;
  void profileStorage.delete(id).then(async () => {
    profiles = profiles.filter((profile) => profile.id !== id);
    current = undefined;
    inspection = undefined;
    editor.hidden = true;
    await chrome.storage.local.remove("selectedProfileId");
    renderProfileOptions();
    updateContext();
    status.textContent = "Profile and local draft deleted.";
  }).catch(showError);
});

byId<HTMLButtonElement>("fill").addEventListener("click", async () => {
  if (!current || !inspection) {
    status.textContent = "Inspect the current page before filling.";
    return;
  }
  if (current.origin !== inspection.origin || current.pageKey !== inspection.pageKey
    || current.signature !== inspection.signature) {
    status.textContent = "The saved profile does not match the inspected page. Inspect it again.";
    return;
  }
  const currentFields = fieldsForInspection(current.fields, inspection.fields);
  const missing = currentFields.filter((field) =>
    !field.excluded && !isSensitiveField(field) && !field.locator && field.required);
  const missingValues = currentFields.filter((field) =>
    !field.excluded && !isSensitiveField(field) && field.required
      && field.type !== "file" && !current?.values[field.key]?.trim());
  if (missing.length || missingValues.length) {
    status.textContent = `${missing.length + missingValues.length} required field(s) need mapping or a value before filling.`;
    return;
  }
  if (!window.confirm("Fill the inspected fields and any saved files on this page? The extension will not submit the form.")) {
    return;
  }
  setBusy(true);
  try {
    const files: Record<string, FilePayload[]> = {};
    for (const field of currentFields.filter((candidate) => candidate.type === "file")) {
      const replacements = current.fileOverrides?.[field.key] ?? [];
      const storedFiles = replacements.length ? replacements : current.pageFiles?.[field.key] ?? [];
      if (storedFiles.length) {
        files[field.key] = await Promise.all(storedFiles.map(async (file) => ({
          name: file.name,
          type: file.type,
          size: file.size,
          lastModified: file.lastModified,
          data: bytesToBase64(new Uint8Array(await file.blob.arrayBuffer())),
        })));
      }
    }
    const response = await chrome.runtime.sendMessage({
      type: "fill-page",
      fields: currentFields,
      values: current.values,
      files,
      expectedOrigin: inspection.origin,
      expectedPageKey: inspection.pageKey,
      expectedSignature: inspection.signature,
    }) as ContentMessage;
    if (response.type === "page-error") {
      throw new Error(response.message);
    }
    if (response.type !== "fill-page-result") {
      throw new Error("The page did not return fill results.");
    }
    const counts = response.results.reduce((total, result) => {
      total[result.status] += 1;
      return total;
    }, { filled: 0, skipped: 0, failed: 0 });
    status.textContent = `Filled ${counts.filled}; skipped ${counts.skipped}; failed ${counts.failed}. Review the page before submitting.`;
    renderResults(response.results);
  } catch (error) {
    showError(error);
  } finally {
    setBusy(false);
  }
});

function renderResults(results: Array<{ key: string; status: string; message: string }>): void {
  for (const result of results) {
    const field = Array.from(fieldList.querySelectorAll<HTMLElement>(".field-row"))
      .find((row) => row.querySelector<HTMLInputElement>(".field-key")?.value === result.key);
    if (!field) {
      continue;
    }
    let note = field.querySelector<HTMLElement>(".fill-result");
    if (!note) {
      note = document.createElement("p");
      note.className = "fill-result";
      field.append(note);
    }
    note.className = `fill-result ${result.status}`;
    note.textContent = `${result.status}: ${result.message}`;
  }
}

byId<HTMLButtonElement>("export").addEventListener("click", () => {
  if (!current) {
    status.textContent = "Choose or create a profile before exporting values.";
    return;
  }
  const transfer: TransferFile = {
    version: 1,
    values: Object.fromEntries(current.fields
      .filter((field) => !field.excluded && field.type !== "file" && !isSensitiveField(field))
      .map((field) => [field.key, current?.values[field.key] ?? ""])),
  };
  const blob = new Blob([JSON.stringify(transfer, null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = `${current.name.replace(/[^a-z0-9_-]+/gi, "-") || "webform-values"}.json`;
  document.body.append(anchor);
  anchor.click();
  anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  status.textContent = "JSON export created. It may contain personal data and is not encrypted.";
});

importFile.addEventListener("change", async () => {
  const file = importFile.files?.[0];
  importFile.value = "";
  if (!file) {
    return;
  }
  try {
    if (file.size > 1_000_000) {
      throw new Error("The JSON file is larger than 1 MB.");
    }
    pendingImport = validateTransfer(await file.text());
    const names = Object.keys(pendingImport.values);
    const destination = current?.name || "a new profile";
    const overwritten = names.filter((name) => current?.values[name] !== undefined).length;
    importPreview.textContent = `${names.length} value(s) will be merged into ${destination}; ${overwritten} existing value(s) will be replaced. Fields: ${names.slice(0, 8).join(", ")}${names.length > 8 ? ", …" : ""}.`;
    importDialog.showModal();
  } catch (error) {
    showError(error);
  }
});

byId<HTMLButtonElement>("cancel-import").addEventListener("click", () => {
  pendingImport = undefined;
  importDialog.close();
});

byId<HTMLButtonElement>("confirm-import").addEventListener("click", () => {
  if (!pendingImport) {
    return;
  }
  if (!current) {
    current = {
      id: crypto.randomUUID(),
      name: "Imported data",
      origin: inspection?.origin ?? "",
      fields: [],
      values: {},
      pageFiles: {},
      fileOverrides: {},
      updatedAt: Date.now(),
    };
    profiles.push(current);
    renderProfileOptions();
    profileSelect.value = current.id;
    profileName.value = current.name;
    editor.hidden = false;
    void chrome.storage.local.set({ selectedProfileId: current.id }).catch(showError);
  }
  const fields = new Map(current.fields.map((field) => [field.key, field]));
  for (const [key, value] of Object.entries(pendingImport.values)) {
    if (!fields.has(key)) {
      current.fields.push({
        key,
        label: key,
        type: "text",
        required: false,
      });
    }
    current.values[key] = value;
  }
  pendingImport = undefined;
  importDialog.close();
  renderFields();
  void persistCurrent(false);
});

function updateContext(): void {
  if (inspection) {
    context.textContent = `${inspection.title || inspection.origin} · ${inspection.origin}`;
    if (current && !profileMatchesInspection(current, inspection)) {
      context.textContent += " · inspect this profile on this page before filling";
    }
  } else if (current?.origin) {
    context.textContent = `Saved for ${current.origin}. Inspect the page to refresh its field mapping.`;
  } else {
    context.textContent = "Inspect a page to get started.";
  }
  fillButton.disabled = !canFill();
}

function setBusy(busy: boolean): void {
  byId<HTMLButtonElement>("inspect").disabled = busy;
  fillButton.disabled = busy || !canFill();
}

function profileMatchesInspection(profile: Profile, currentInspection: Inspection): boolean {
  return profile.origin === currentInspection.origin
    && profile.pageKey === currentInspection.pageKey
    && profile.signature === currentInspection.signature;
}

function fieldsForInspection(fields: FieldDefinition[], currentInspectionFields: FieldDefinition[]): FieldDefinition[] {
  const currentLocators = new Set(currentInspectionFields
    .flatMap((field) => field.locator ? [fieldLocatorId(field.locator)] : []));
  return fields.filter((field) => field.locator && currentLocators.has(fieldLocatorId(field.locator)));
}

function canFill(): boolean {
  return Boolean(current && inspection
    && profileMatchesInspection(current, inspection)
    && fieldsForInspection(current.fields, inspection.fields)
      .some((field) => !field.excluded && !isSensitiveField(field)));
}

function showError(error: unknown): void {
  status.textContent = error instanceof Error ? error.message : "Something went wrong.";
}
