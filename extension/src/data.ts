import type { FieldDefinition, TransferFile } from "./types";

const MAX_IMPORT_BYTES = 1_000_000;
const MAX_FIELDS = 500;
const MAX_VALUE_LENGTH = 100_000;
export const MAX_SAVED_FILE_BYTES = 10 * 1024 * 1024;
const sensitiveWords = /password|passwd|passcode|otp|one.?time|verification.?code|credit.?card|cc.?number|cc.?num|cc.?name|cc.?exp|cc.?csc|card.?number|cvv|cvc|security.?code|payment|bank.?account|routing.?number|social.?security|ssn/i;

export function bytesToBase64(bytes: Uint8Array): string {
  const chunks: string[] = [];
  for (let offset = 0; offset < bytes.length; offset += 0x8000) {
    chunks.push(String.fromCharCode(...bytes.subarray(offset, offset + 0x8000)));
  }
  return btoa(chunks.join(""));
}

export function base64ToBytes(data: string): Uint8Array {
  const binary = atob(data);
  const bytes = new Uint8Array(binary.length);
  for (let index = 0; index < binary.length; index += 1) {
    bytes[index] = binary.charCodeAt(index);
  }
  return bytes;
}

export function isSensitiveField(field: Pick<FieldDefinition, "key" | "label" | "type">): boolean {
  return sensitiveWords.test(`${field.key} ${field.label}`);
}

export function normalizeKey(label: string, fallback: string): string {
  const key = label
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-zA-Z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .replace(/_+/g, "_")
    .toLowerCase();
  return key || fallback;
}

export function validateTransfer(text: string): TransferFile {
  if (new TextEncoder().encode(text).byteLength > MAX_IMPORT_BYTES) {
    throw new Error("The JSON file is larger than 1 MB.");
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch {
    throw new Error("The selected file is not valid JSON.");
  }

  if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
    throw new Error("The JSON document must be an object.");
  }

  const candidate = parsed as Record<string, unknown>;
  if (candidate.version !== 1 || !candidate.values || typeof candidate.values !== "object" || Array.isArray(candidate.values)) {
    throw new Error("Unsupported JSON format. Expected version 1 with a values object.");
  }

  const entries = Object.entries(candidate.values as Record<string, unknown>);
  if (entries.length > MAX_FIELDS) {
    throw new Error(`The JSON file contains more than ${MAX_FIELDS} fields.`);
  }

  const values: Record<string, string> = Object.create(null) as Record<string, string>;
  for (const [key, value] of entries) {
    if (!key.trim() || key.length > 200 || ["__proto__", "constructor", "prototype"].includes(key)
      || typeof value !== "string") {
      throw new Error("Each value must have a non-empty field name and a text value.");
    }
    if (isSensitiveField({ key, label: key, type: "text" })) {
      throw new Error(`Sensitive-looking field "${key}" cannot be imported.`);
    }
    if (value.length > MAX_VALUE_LENGTH) {
      throw new Error(`The value for "${key}" is too long.`);
    }
    values[key] = value;
  }
  return { version: 1, values };
}

export function validateFields(fields: FieldDefinition[]): void {
  if (fields.length > MAX_FIELDS) {
    throw new Error(`A profile cannot contain more than ${MAX_FIELDS} fields.`);
  }
  const keys = new Set<string>();
  for (const field of fields) {
    if (!field.key.trim() || !field.label.trim()) {
      throw new Error("Every included field needs a name and a label.");
    }
    if (["__proto__", "constructor", "prototype"].includes(field.key)) {
      throw new Error(`The field name "${field.key}" is reserved.`);
    }
    if (keys.has(field.key)) {
      throw new Error(`The field name "${field.key}" is used more than once.`);
    }
    keys.add(field.key);
  }
}

export function fieldLocatorId(locator: NonNullable<FieldDefinition["locator"]>): string {
  return `${locator.kind}:${locator.tag}:${locator.inputType ?? ""}:${locator.value}:${locator.groupIndex ?? ""}`;
}

export function mergeInspectedFields(
  existingFields: FieldDefinition[],
  inspectedFields: FieldDefinition[],
): FieldDefinition[] {
  const existingByKey = new Map(existingFields.map((field) => [field.key, field]));
  const existingByLocator = new Map<string, FieldDefinition>();
  for (const field of existingFields) {
    if (field.locator) {
      existingByLocator.set(fieldLocatorId(field.locator), field);
    }
  }

  const mergedKeys = new Set(existingFields.map((field) => field.key));
  const updatedByKey = new Map<string, FieldDefinition>();
  const added: FieldDefinition[] = [];
  for (const field of inspectedFields) {
    const locatorMatch = field.locator ? existingByLocator.get(fieldLocatorId(field.locator)) : undefined;
    const keyMatch = existingByKey.get(field.key);
    const existing = locatorMatch ?? (keyMatch && (!keyMatch.locator || !field.locator
      || fieldLocatorId(keyMatch.locator) === fieldLocatorId(field.locator)) ? keyMatch : undefined);
    if (!existing) {
      let key = field.key;
      let suffix = 2;
      while (mergedKeys.has(key)) {
        key = `${field.key}_${suffix}`;
        suffix += 1;
      }
      mergedKeys.add(key);
      added.push({ ...field, key });
      continue;
    }
    updatedByKey.set(existing.key, {
      ...field,
      key: existing.key,
      label: existing.label,
      excluded: existing.excluded,
      required: existing.requiredOverride ? existing.required : field.required,
      requiredOverride: existing.requiredOverride,
    });
  }
  return [...existingFields.map((field) => updatedByKey.get(field.key) ?? field), ...added];
}

export function mergeInspectedData(
  existingFields: FieldDefinition[],
  existingValues: Record<string, string>,
  inspectedFields: FieldDefinition[],
  inspectedValues: Record<string, string>,
): { fields: FieldDefinition[]; values: Record<string, string> } {
  const fields = mergeInspectedFields(existingFields, inspectedFields);
  const values = { ...existingValues };
  for (const inspectedField of inspectedFields) {
    const profileField = fields.find((field) =>
      field.locator && inspectedField.locator
        ? fieldLocatorId(field.locator) === fieldLocatorId(inspectedField.locator)
        : field.key === inspectedField.key);
    if (profileField && !Object.hasOwn(values, profileField.key)) {
      values[profileField.key] = inspectedValues[inspectedField.key] ?? "";
    }
  }
  return { fields, values };
}
