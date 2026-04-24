import { api } from "./client";

export interface ExtensionSettingField {
  key: string;
  label: string;
  description?: string;
  type: "text" | "textarea" | "boolean" | "select" | "number" | "url";
  required?: boolean;
  options?: string[];
  default?: unknown;
  placeholder?: string;
  secret?: boolean;
}

export interface ExtensionFieldType {
  key: string;
  name: string;
  description: string;
  base_type: string;
  admin_ui: string;
  category?: string;
  placeholder?: string;
  config_fields?: ExtensionSettingField[];
}

export interface ExtensionNodeType {
  key: string;
  name: string;
  description: string;
  style: string;
  icon?: string;
  editor_label?: string;
  editor_prompt?: string;
  fields?: ExtensionSettingField[];
  support?: ExtensionNodeSupport;
}

export interface ExtensionNodeSupport {
  level: "complete" | "partial" | "unsupported";
  canonical_schema: "native" | "fallback" | "summary" | "raw_json" | "none";
  editor_node_view: "native" | "fallback" | "summary" | "raw_json" | "none";
  inspector_config: "native" | "fallback" | "summary" | "raw_json" | "none";
  read_only: "native" | "fallback" | "summary" | "raw_json" | "none";
  public_render: "native" | "fallback" | "summary" | "raw_json" | "none";
  diff: "native" | "fallback" | "summary" | "raw_json" | "none";
  restore: "native" | "fallback" | "summary" | "raw_json" | "none";
  export: "native" | "fallback" | "summary" | "raw_json" | "none";
  localization: "native" | "fallback" | "summary" | "raw_json" | "none";
  plain_text: "native" | "fallback" | "summary" | "raw_json" | "none";
  source_mode: "native" | "fallback" | "summary" | "raw_json" | "none";
}

export type ExtensionBlockType = ExtensionNodeType;
export type ExtensionBlockSupport = ExtensionNodeSupport;

export interface ExtensionActionType {
  key: string;
  name: string;
  description: string;
  handler: string;
  category?: string;
  config_fields?: ExtensionSettingField[];
  defaults?: Record<string, unknown>;
}

export interface Extension {
  key: string;
  name: string;
  description: string;
  author: string;
  version: string;
  website?: string;
  category?: string;
  icon?: string;
  tags?: string[];
  lifecycle_hooks?: string[];
  settings_fields?: ExtensionSettingField[];
  settings?: Record<string, unknown>;
  field_types?: ExtensionFieldType[];
  node_types?: ExtensionNodeType[];
  action_types?: ExtensionActionType[];
  installed: boolean;
  enabled: boolean;
  installed_version?: string;
  installed_at?: string;
  updated_at?: string;
}

export const extensionsApi = {
  list: (space: string) =>
    api.get<{ extensions: Extension[] }>(`/spaces/${space}/extensions`),

  install: (space: string, key: string) =>
    api.post<{ extension: Extension }>(`/spaces/${space}/extensions/${key}/install`),

  update: (
    space: string,
    key: string,
    data: { enabled: boolean; settings: Record<string, unknown> },
  ) => api.put<{ extension: Extension }>(`/spaces/${space}/extensions/${key}`, data),

  uninstall: (space: string, key: string) =>
    api.delete<{ status: string }>(`/spaces/${space}/extensions/${key}`),
};
