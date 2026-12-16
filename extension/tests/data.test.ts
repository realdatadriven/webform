import { describe, expect, it } from "vitest";
import {
  isSensitiveField,
  mergeInspectedFields,
  normalizeKey,
  validateFields,
  validateTransfer,
} from "../src/data";
import type { FieldDefinition } from "../src/types";

const field = (key: string, label = key): FieldDefinition => ({
  key,
  label,
  type: "text",
  required: false,
});

describe("field data validation", () => {
  it("normalizes field names into stable keys", () => {
    expect(normalizeKey("First and Last Name", "field_1")).toBe("first_and_last_name");
    expect(normalizeKey("  ", "field_1")).toBe("field_1");
  });

  it("recognizes sensitive-looking field names and labels", () => {
    expect(isSensitiveField(field("account_password"))).toBe(true);
    expect(isSensitiveField(field("contact", "Credit card number"))).toBe(true);
    expect(isSensitiveField(field("full_name", "Full name"))).toBe(false);
  });

  it("validates and normalizes versioned value-only transfer files", () => {
    expect(validateTransfer('{"version":1,"values":{"firstName":"A","country":"NZ"}}'))
      .toEqual({ version: 1, values: { firstName: "A", country: "NZ" } });
  });

  it.each([
    ["invalid JSON", "{"],
    ["wrong version", '{"version":2,"values":{}}'],
    ["array values", '{"version":1,"values":[]}'],
    ["non-text value", '{"version":1,"values":{"age":2}}'],
    ["reserved object key", '{"version":1,"values":{"__proto__":"bad"}}'],
    ["sensitive values", '{"version":1,"values":{"account_password":"secret"}}'],
  ])("rejects %s", (_reason, content) => {
    expect(() => validateTransfer(content)).toThrow();
  });

  it("rejects duplicate or blank field keys before saving", () => {
    expect(() => validateFields([field("name"), field("name")])).toThrow(/used more than once/);
    expect(() => validateFields([field(" ", "Name")])).toThrow(/needs a name/);
    expect(() => validateFields([field("__proto__")])).toThrow(/reserved/);
  });

  it("refreshes target metadata while preserving explicit required overrides and unbound values", () => {
    const existing = [
      {
        ...field("phone", "Preferred phone"),
        required: false,
        requiredOverride: true,
        excluded: true,
        locator: { kind: "name" as const, value: "phone", tag: "input" },
      },
      { ...field("orphaned", "Imported value"), required: false },
    ];
    const discovered = [
      {
        ...field("phone", "Phone number"),
        required: true,
        locator: { kind: "name" as const, value: "phone", tag: "input" },
      },
    ];

    expect(mergeInspectedFields(existing, discovered)).toEqual([
      {
        ...discovered[0],
        label: "Preferred phone",
        excluded: true,
        required: false,
        requiredOverride: true,
      },
      { ...existing[1], locator: undefined },
    ]);
  });
});
