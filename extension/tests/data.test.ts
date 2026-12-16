import { describe, expect, it } from "vitest";
import {
  isSensitiveField,
  mergeInspectedData,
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

  it("adds fields from later tab scans, keeps earlier locators, and preserves draft values", () => {
    const firstTabField = {
      ...field("first_tab"),
      locator: { kind: "name" as const, value: "firstTab", tag: "input" },
    };
    const secondTabField = {
      ...field("second_tab"),
      locator: { kind: "name" as const, value: "secondTab", tag: "input" },
    };
    const merged = mergeInspectedData(
      [firstTabField],
      { first_tab: "saved draft" },
      [secondTabField],
      { second_tab: "page default" },
    );

    expect(merged.fields).toEqual([firstTabField, secondTabField]);
    expect(merged.values).toEqual({
      first_tab: "saved draft",
      second_tab: "page default",
    });
  });

  it("uses page values only when a profile does not already have a draft value", () => {
    const savedField = {
      ...field("first_tab"),
      locator: { kind: "name" as const, value: "firstTab", tag: "input" },
    };
    const inspectedField = { ...savedField, label: "Updated label" };

    const merged = mergeInspectedData(
      [savedField],
      { first_tab: "saved draft" },
      [inspectedField],
      { first_tab: "current page value" },
    );

    expect(merged.values).toEqual({ first_tab: "saved draft" });
    expect(merged.fields[0]?.label).toBe("first_tab");
  });

  it("keeps same-key controls from different tabs as separate fields", () => {
    const first = {
      ...field("answer"),
      locator: { kind: "id" as const, value: "first-answer", tag: "input" },
    };
    const second = {
      ...field("answer"),
      locator: { kind: "id" as const, value: "second-answer", tag: "input" },
    };
    const merged = mergeInspectedData([first], { answer: "first" }, [second], { answer: "second" });

    expect(merged.fields.map((item) => item.key)).toEqual(["answer", "answer_2"]);
    expect(merged.values).toEqual({ answer: "first", answer_2: "second" });
  });
});
