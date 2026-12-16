export type ControlType =
  | "text"
  | "search"
  | "email"
  | "tel"
  | "url"
  | "number"
  | "date"
  | "datetime-local"
  | "time"
  | "month"
  | "week"
  | "textarea"
  | "select"
  | "checkbox"
  | "radio"
  | "file";

export interface FieldDefinition {
  key: string;
  label: string;
  type: ControlType;
  required: boolean;
  requiredOverride?: boolean;
  locator?: {
    kind: "name" | "id" | "index";
    value: string;
    tag: string;
    inputType?: string;
    groupIndex?: number;
  };
  options?: string[];
  optionLabels?: string[];
  multiple?: boolean;
  accept?: string;
  sensitive?: boolean;
  excluded?: boolean;
}

export interface StoredFile {
  name: string;
  type: string;
  size: number;
  lastModified: number;
  blob: Blob;
}

export interface FilePayload {
  name: string;
  type: string;
  size: number;
  lastModified: number;
  data: string;
}

export interface Profile {
  id: string;
  name: string;
  origin: string;
  pageKey?: string;
  signature?: string;
  fields: FieldDefinition[];
  values: Record<string, string>;
  pageFiles?: Record<string, StoredFile[]>;
  fileOverrides?: Record<string, StoredFile[]>;
  updatedAt: number;
}

export interface Inspection {
  origin: string;
  pageKey: string;
  title: string;
  fields: FieldDefinition[];
  values: Record<string, string>;
  files: Record<string, FilePayload[]>;
  fileErrors: Record<string, string>;
  excludedSensitiveCount: number;
  signature: string;
}

export interface FillResult {
  key: string;
  status: "filled" | "skipped" | "failed";
  message: string;
}

export interface TransferFile {
  version: 1;
  values: Record<string, string>;
}

export type PageMessage =
  | { type: "inspect-page" }
  | {
      type: "fill-page";
      fields: FieldDefinition[];
      values: Record<string, string>;
      files: Record<string, FilePayload[]>;
      expectedOrigin: string;
      expectedPageKey: string;
      expectedSignature: string;
    };

export type ContentMessage =
  | { type: "inspect-page-result"; inspection: Inspection }
  | { type: "fill-page-result"; results: FillResult[] }
  | { type: "page-error"; message: string };
