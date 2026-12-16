import { isSensitiveField, normalizeKey } from "./data";
import type { ContentMessage, ControlType, FieldDefinition, Inspection, PageMessage } from "./types";

declare global {
  interface Window {
    __webformDraftContentReady?: boolean;
  }
}

if (!window.__webformDraftContentReady) {
  window.__webformDraftContentReady = true;
  chrome.runtime.onMessage.addListener((message: unknown, _sender, sendResponse) => {
    if (!isPageMessage(message)) {
      return false;
    }

    try {
      sendResponse(message.type === "inspect-page"
        ? { type: "inspect-page-result", inspection: inspectPage() }
        : fillPage(message.fields, message.values, message.expectedOrigin, message.expectedPageKey, message.expectedSignature));
    } catch (error) {
      sendResponse({
        type: "page-error",
        message: error instanceof Error ? error.message : "Could not process this page.",
      });
    }
    return false;
  });
}

function isPageMessage(message: unknown): message is PageMessage {
  return Boolean(message && typeof message === "object" && "type" in message
    && ((message as { type?: unknown }).type === "inspect-page"
      || (message as { type?: unknown }).type === "fill-page"));
}

function inspectPage(): Inspection {
  const controls = Array.from(document.querySelectorAll<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>(
    "input, select, textarea",
  ));
  const grouped = new Map<string, typeof controls>();
  const values: Record<string, string> = {};
  let excludedSensitiveCount = 0;

  controls.forEach((element, index) => {
    if (!isVisible(element) || element.disabled) {
      return;
    }
    const rawType = element instanceof HTMLInputElement ? element.type.toLowerCase() : "";
    const label = labelFor(element);
    const name = element.name.trim();
    if (rawType === "password" || isSensitiveField({
      key: `${name} ${element.id} ${element.getAttribute("autocomplete") ?? ""}`,
      label,
      type: rawType === "file" ? "file" : "text",
    })) {
      excludedSensitiveCount += 1;
      return;
    }
    const type = controlType(element);
    if (!type) {
      return;
    }
    const identity = name ? `name:${element.tagName}:${name}:${type}` : element.id
      ? `id:${element.id}` : `index:${index}`;
    if (type === "radio" || (type === "checkbox" && name)) {
      const groupKey = `${identity}:${type}`;
      grouped.set(groupKey, [...(grouped.get(groupKey) ?? []), element]);
    } else {
      grouped.set(`${identity}:${index}`, [element]);
    }
    if (isSensitiveField({ key: name || element.id || label, label, type })) {
      excludedSensitiveCount += 1;
    }
  });

  const seenKeys = new Map<string, number>();
  const fields: FieldDefinition[] = [];
  for (const [groupKey, elements] of grouped) {
    const first = elements[0];
    if (!first) {
      continue;
    }
    const type = controlType(first);
    const label = groupLabel(elements);
    if (!type || isSensitiveField({ key: first.name || first.id || label, label, type })) {
      continue;
    }
    const baseKey = normalizeKey(first.name || label || first.id, `field_${fields.length + 1}`);
    const count = (seenKeys.get(baseKey) ?? 0) + 1;
    seenKeys.set(baseKey, count);
    const key = count === 1 ? baseKey : `${baseKey}_${count}`;
    const selectOptions = type === "select" && first instanceof HTMLSelectElement
      ? Array.from(first.options).filter((option) => option.value)
      : [];
    const field: FieldDefinition = {
      key,
      label: label || `Field ${fields.length + 1}`,
      type,
      required: elements.some((element) => element.required || element.getAttribute("aria-required") === "true"),
      locator: locatorFor(first, controls.indexOf(first), elements.length > 1
        && (type === "radio" || type === "checkbox")),
      multiple: first instanceof HTMLSelectElement ? first.multiple : undefined,
      options: type === "select"
        ? selectOptions.map((option) => option.value)
        : type === "radio" || type === "checkbox" && elements.length > 1
        ? elements.flatMap((element) => element instanceof HTMLSelectElement
          ? Array.from(element.options).filter((option) => option.value).map((option) => option.value)
          : [element.value || element.id || labelFor(element)]).filter(Boolean)
        : undefined,
      optionLabels: type === "select"
        ? selectOptions.map((option) => option.getAttribute("label")?.trim()
          || option.textContent?.trim() || option.value)
        : undefined,
    };
    fields.push(field);
    values[key] = currentValue(elements, type);
  }

  const signature = fields.map((field) => JSON.stringify([
    field.key,
    field.label,
    field.type,
    field.required,
    field.locator,
    field.multiple,
    field.options,
    field.optionLabels,
  ])).sort().join("|");
  return {
    origin: window.location.origin,
    pageKey: `${window.location.origin}${window.location.pathname}`,
    title: document.title,
    fields,
    values,
    excludedSensitiveCount,
    signature,
  };
}

function currentValue(
  elements: Array<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>,
  type: ControlType,
): string {
  if (type === "file") {
    return "";
  }
  if (type === "radio") {
    return elements.find((element) => element instanceof HTMLInputElement && element.checked)?.value ?? "";
  }
  if (type === "checkbox") {
    const selected = elements.filter((element): element is HTMLInputElement =>
      element instanceof HTMLInputElement && element.checked).map((element) => element.value);
    return elements.length > 1 ? selected.join(",") : selected.length ? "true" : "false";
  }
  const first = elements[0];
  if (!first) {
    return "";
  }
  if (first instanceof HTMLSelectElement && first.multiple) {
    return Array.from(first.selectedOptions).map((option) => option.value).join(",");
  }
  return first.value;
}

function controlType(element: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement): ControlType | undefined {
  if (element instanceof HTMLTextAreaElement) {
    return "textarea";
  }
  if (element instanceof HTMLSelectElement) {
    return "select";
  }
  const type = element.type.toLowerCase();
  if (["hidden", "submit", "button", "reset", "image"].includes(type)) {
    return undefined;
  }
  if (type === "password") {
    return undefined;
  }
  if (type === "checkbox" || type === "radio" || type === "file") {
    return type;
  }
  if (["text", "search", "email", "tel", "url", "number", "date", "datetime-local", "time", "month", "week"].includes(type)) {
    return type as ControlType;
  }
  return undefined;
}

function isVisible(element: HTMLElement): boolean {
  const style = window.getComputedStyle(element);
  return element.getClientRects().length > 0 && style.visibility !== "hidden" && style.display !== "none";
}

function labelFor(element: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement): string {
  const labels = element.labels ? Array.from(element.labels).map((label) => label.textContent?.trim() ?? "").filter(Boolean) : [];
  const ariaLabel = element.getAttribute("aria-label")?.trim();
  const labelledBy = element.getAttribute("aria-labelledby")
    ?.split(/\s+/)
    .map((id) => document.getElementById(id)?.textContent?.trim() ?? "")
    .filter(Boolean)
    .join(" ");
  return labels[0] || ariaLabel || labelledBy || element.getAttribute("title")?.trim()
    || element.getAttribute("placeholder")?.trim() || element.name || element.id || "";
}

function groupLabel(elements: Array<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>): string {
  const first = elements[0];
  if (!first) {
    return "";
  }
  if ((first.type === "radio" || first.type === "checkbox") && first.name) {
    const fieldsetLegend = first.closest("fieldset")?.querySelector("legend")?.textContent?.trim();
    if (fieldsetLegend) {
      return fieldsetLegend;
    }
    return labelFor(first) || first.name;
  }
  return labelFor(first);
}

function locatorFor(
  element: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement,
  index: number,
  grouped: boolean,
): NonNullable<FieldDefinition["locator"]> {
  if (element.name) {
    const inputType = element instanceof HTMLInputElement ? element.type.toLowerCase() : undefined;
    const sameName = Array.from(document.getElementsByName(element.name))
      .filter((candidate) => candidate.tagName === element.tagName
        && (inputType === undefined || candidate instanceof HTMLInputElement && candidate.type === inputType));
    const groupIndex = sameName.length > 1 && !grouped ? sameName.indexOf(element) : undefined;
    return { kind: "name", value: element.name, tag: element.tagName.toLowerCase(), inputType, groupIndex };
  }
  if (element.id) {
    return { kind: "id", value: element.id, tag: element.tagName.toLowerCase() };
  }
  return { kind: "index", value: String(index), tag: element.tagName.toLowerCase() };
}

function fillPage(
  fields: FieldDefinition[],
  values: Record<string, string>,
  expectedOrigin: string,
  expectedPageKey: string,
  expectedSignature: string,
) {
  const inspection = inspectPage();
  if (window.location.origin !== expectedOrigin || inspection.pageKey !== expectedPageKey
    || inspection.signature !== expectedSignature) {
    return {
      type: "page-error" as const,
      message: "The page changed after inspection. Inspect it again before filling.",
    };
  }
  const results = fields.filter((field) => !field.excluded).map((field) => {
    if (isSensitiveField(field)) {
      return { key: field.key, status: "skipped" as const, message: "Sensitive-looking fields are not filled." };
    }
    const value = values[field.key] ?? "";
    if (field.type === "file") {
      return { key: field.key, status: "skipped" as const, message: "Choose this file manually on the page." };
    }
    if (!field.locator) {
      return { key: field.key, status: "skipped" as const, message: "This field has not been mapped to a page control." };
    }
    if (!value.trim() && field.required) {
      return { key: field.key, status: "skipped" as const, message: "A required value is missing." };
    }
    if (!value) {
      return { key: field.key, status: "skipped" as const, message: "No value was provided." };
    }

    const targets = findTargets(field.locator, field.type);
    if (targets.length === 0) {
      return { key: field.key, status: "failed" as const, message: "The mapped control is no longer on the page." };
    }
    if (targets.some((element) => element instanceof HTMLInputElement && element.type === "password")) {
      return { key: field.key, status: "skipped" as const, message: "Password controls are not filled." };
    }
    const result = fillTargets(field, targets, value);
    return { key: field.key, ...result };
  });
  return { type: "fill-page-result" as const, results };
}

function findTargets(locator: NonNullable<FieldDefinition["locator"]>, expectedType: ControlType): HTMLElement[] {
  let elements: Element[];
  if (locator.kind === "name") {
    elements = Array.from(document.getElementsByName(locator.value))
      .filter((element) => element.tagName.toLowerCase() === locator.tag);
    if (locator.groupIndex !== undefined) {
      const target = elements[locator.groupIndex];
      elements = target ? [target] : [];
    }
  } else if (locator.kind === "id") {
    const element = document.getElementById(locator.value);
    elements = element ? [element] : [];
  } else {
    const element = document.querySelectorAll("input, select, textarea").item(Number(locator.value));
    elements = element ? [element] : [];
  }
  return elements.filter((element): element is HTMLElement =>
    element instanceof HTMLElement
    && element.tagName.toLowerCase() === locator.tag
    && (!(element instanceof HTMLInputElement) || element.type === (locator.inputType ?? expectedType))
    && isVisible(element));
}

function fillTargets(field: FieldDefinition, targets: HTMLElement[], value: string) {
  const inputTargets = targets.filter((target): target is HTMLInputElement => target instanceof HTMLInputElement);
  if (field.type === "radio") {
    const matching = inputTargets.find((input) => input.value === value);
    if (!matching) {
      return { status: "failed" as const, message: "The selected value is not an available radio option." };
    }
    for (const input of inputTargets) {
      input.checked = input === matching;
      dispatchChanges(input);
    }
    return { status: "filled" as const, message: "Radio choice filled." };
  }
  if (field.type === "checkbox") {
    const selected = new Set(value.split(",").map((part) => part.trim()));
    if (inputTargets.length > 1) {
      for (const input of inputTargets) {
        input.checked = selected.has(input.value);
        dispatchChanges(input);
      }
    } else if (inputTargets[0]) {
      inputTargets[0].checked = value.toLowerCase() === "true" || value === "1";
      dispatchChanges(inputTargets[0]);
    } else {
      return { status: "failed" as const, message: "The mapped control is not a checkbox." };
    }
    return { status: "filled" as const, message: "Checkbox value filled." };
  }
  if (targets.length > 1) {
    return { status: "failed" as const, message: "The mapping matches multiple controls; inspect and map it again." };
  }
  const target = targets[0];
  if (!target) {
    return { status: "failed" as const, message: "The mapped control is no longer on the page." };
  }
  if (target instanceof HTMLSelectElement) {
    if (target.multiple) {
      const selectedValues = new Set(value.split(",").map((part) => part.trim()).filter(Boolean));
      const availableValues = new Set(Array.from(target.options).map((option) => option.value));
      if (Array.from(selectedValues).some((selected) => !availableValues.has(selected))) {
        return { status: "failed" as const, message: "One or more values are not available select options." };
      }
      for (const option of Array.from(target.options)) {
        option.selected = selectedValues.has(option.value);
      }
    } else {
      if (!Array.from(target.options).some((option) => option.value === value)) {
        return { status: "failed" as const, message: "The value is not an available select option." };
      }
      target.value = value;
    }
  } else if (target instanceof HTMLTextAreaElement || target instanceof HTMLInputElement) {
    if (target instanceof HTMLInputElement && target.type === "file") {
      return { status: "skipped" as const, message: "Choose this file manually on the page." };
    }
    if (target.readOnly) {
      return { status: "skipped" as const, message: "This control is read-only." };
    }
    const prototype = target instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    const setter = Object.getOwnPropertyDescriptor(prototype, "value")?.set;
    if (!setter) {
      return { status: "failed" as const, message: "The control value cannot be set safely." };
    }
    setter.call(target, value);
  } else {
    return { status: "failed" as const, message: "The mapped control type is not supported." };
  }
  dispatchChanges(target);
  return { status: "filled" as const, message: "Value filled." };
}

function dispatchChanges(element: HTMLElement): void {
  element.dispatchEvent(new Event("input", { bubbles: true }));
  element.dispatchEvent(new Event("change", { bubbles: true }));
}
