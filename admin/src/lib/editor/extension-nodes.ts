import type {
  ExtensionNodeSupport,
  ExtensionNodeType,
  ExtensionSettingField,
} from "$lib/api/extensions";

export type SupportedExtensionNodeStyle = "callout" | "button";
export type ExtensionNodeSupportLevel = "complete" | "partial" | "unsupported";
export type ExtensionNodeSupportMode = "native" | "fallback" | "summary" | "raw_json" | "none";
export type ExtensionNodeSupportSurface = Exclude<keyof ExtensionNodeSupport, "level">;

const SUPPORTED_STYLE_FIELDS: Record<SupportedExtensionNodeStyle, Set<string>> = {
  callout: new Set(["tone", "title", "body"]),
  button: new Set(["label", "url", "variant"]),
};

function stringValue(value: unknown, fallback = ""): string {
  return typeof value === "string" ? value : value == null ? fallback : String(value);
}

function defaultFieldValue(field: ExtensionSettingField): unknown {
  if (field.default !== undefined) return field.default;
  switch (field.type) {
    case "boolean":
      return false;
    case "number":
      return 0;
    default:
      return "";
  }
}

export function isSupportedExtensionNodeStyle(style: string): style is SupportedExtensionNodeStyle {
  return style === "callout" || style === "button";
}

export function extensionNodeSupportLevel(node: ExtensionNodeType): ExtensionNodeSupportLevel {
  if (node.support?.level) {
    return node.support.level;
  }
  if (!isSupportedExtensionNodeStyle(node.style)) {
    return "unsupported";
  }
  const allowedFields = SUPPORTED_STYLE_FIELDS[node.style];
  const fields = node.fields ?? [];
  if (fields.every((field) => allowedFields.has(field.key))) {
    return "complete";
  }
  return "partial";
}

export function extensionNodeSupportMode(
  node: ExtensionNodeType,
  surface: ExtensionNodeSupportSurface,
): ExtensionNodeSupportMode {
  const support = node.support;
  if (support && surface in support) {
    return support[surface] as ExtensionNodeSupportMode;
  }
  const level = extensionNodeSupportLevel(node);
  if (surface === "canonical_schema") return "native";
  if (surface === "plain_text") return level === "complete" ? "native" : "summary";
  if (surface === "source_mode") return level === "complete" ? "native" : "raw_json";
  if (surface === "inspector_config") return level === "complete" ? "native" : "none";
  return level === "complete" ? "native" : "fallback";
}

export function extensionNodeSupportModeLabel(mode: ExtensionNodeSupportMode): string {
  switch (mode) {
    case "native":
      return "Native";
    case "fallback":
      return "Placeholder";
    case "summary":
      return "Summary only";
    case "raw_json":
      return "Raw JSON";
    default:
      return "None";
  }
}

export function extensionNodeDisplayName(
  nodeType: string,
  customNodes: ExtensionNodeType[] = [],
): string {
  const definition = resolveExtensionNodeType(nodeType, customNodes);
  return definition?.editor_label || definition?.name || nodeType;
}

export function extensionNodeSupportLabel(level: ExtensionNodeSupportLevel): string {
  switch (level) {
    case "complete":
      return "Fully supported";
    case "partial":
      return "Partially supported";
    default:
      return "Unsupported";
  }
}

export function extensionNodeSupportInfo(
  nodeType: string,
  customNodes: ExtensionNodeType[] = [],
): {
  level: ExtensionNodeSupportLevel;
  label: string;
  definition: ExtensionNodeType | null;
  style: SupportedExtensionNodeStyle | null;
} {
  const definition = resolveExtensionNodeType(nodeType, customNodes);
  const style = extensionNodeStyleForType(nodeType, customNodes);
  const level = definition ? extensionNodeSupportLevel(definition) : style ? "complete" : "unsupported";
  return {
    level,
    label: extensionNodeSupportLabel(level),
    definition,
    style,
  };
}

export function resolveExtensionNodeType(
  nodeType: string,
  customNodes: ExtensionNodeType[] = [],
): ExtensionNodeType | null {
  return customNodes.find((node) => node.key === nodeType) ?? null;
}

export function extensionNodeStyleForType(
  nodeType: string,
  customNodes: ExtensionNodeType[] = [],
): SupportedExtensionNodeStyle | null {
  const definition = resolveExtensionNodeType(nodeType, customNodes);
  if (definition && isSupportedExtensionNodeStyle(definition.style)) {
    return definition.style;
  }
  if (isSupportedExtensionNodeStyle(nodeType)) {
    return nodeType;
  }
  return null;
}

export function extensionNodeDefaults(
  node: ExtensionNodeType,
): Record<string, unknown> {
  const data = Object.fromEntries(
    (node.fields ?? []).map((field) => [field.key, defaultFieldValue(field)]),
  );

  if (node.style === "callout") {
    return {
      tone: "info",
      title: node.editor_label || node.name || "",
      body: node.editor_prompt || "",
      ...data,
    };
  }

  if (node.style === "button") {
    return {
      label: node.editor_prompt || node.editor_label || node.name || "Learn more",
      url: "/",
      variant: "primary",
      ...data,
    };
  }

  return data;
}

export function renderExtensionNodeHtml(
  nodeType: string,
  data: Record<string, unknown> = {},
  customNodes: ExtensionNodeType[] = [],
): string | null {
  const style = extensionNodeStyleForType(nodeType, customNodes);
  if (!style) return null;

  const extensionKey = stringValue(nodeType).trim();
  if (style === "callout") {
    const tone = escapeHtml(stringValue(data.tone, "info") || "info");
    const title = escapeHtml(stringValue(data.title));
    const body = escapeHtml(stringValue(data.body));
    return `<aside data-extension-block="callout" data-extension-key="${escapeHtml(extensionKey)}" data-tone="${tone}">${title ? `<strong>${title}</strong>` : ""}${body ? `<p>${body}</p>` : "<p></p>"}</aside>`;
  }

  const label = escapeHtml(stringValue(data.label, "Learn more") || "Learn more");
  const url = escapeHtml(stringValue(data.url, "/") || "/");
  const variant = escapeHtml(stringValue(data.variant, "primary") || "primary");
  return `<p data-extension-block-wrapper="button"><a data-extension-block="button" data-extension-key="${escapeHtml(extensionKey)}" data-variant="${variant}" href="${url}">${label}</a></p>`;
}

export function renderExtensionNodePlaceholderHtml(
  nodeType: string,
  data: Record<string, unknown> = {},
  customNodes: ExtensionNodeType[] = [],
): string {
  const support = extensionNodeSupportInfo(nodeType, customNodes);
  const title = escapeHtml(extensionNodeDisplayName(nodeType, customNodes));
  const description = escapeHtml(extensionPlaceholderDescription(support.level));
  const encodedData = escapeHtml(serializeExtensionNodeData(data));
  return `<div class="dhi-extension-block-placeholder dhi-extension-block-placeholder--${support.level}" data-extension-block-placeholder="true" data-extension-key="${escapeHtml(nodeType)}" data-extension-support-level="${support.level}" data-extension-label="${title}" data-extension-description="${description}" data-extension-data="${encodedData}"><p class="dhi-extension-block-placeholder__eyebrow">Extension node</p><strong class="dhi-extension-block-placeholder__title">${title}</strong><p class="dhi-extension-block-placeholder__description">${description}</p></div>`;
}

export function parseExtensionNodeElement(
  element: Element,
): { type: string; data: Record<string, unknown> } | null {
  const tag = element.tagName.toLowerCase();

  if (tag === "div" && element.getAttribute("data-extension-block-placeholder") === "true") {
    return {
      type: element.getAttribute("data-extension-key")?.trim() || "extension",
      data: parseSerializedExtensionNodeData(element.getAttribute("data-extension-data")),
    };
  }

  if (tag === "aside" && element.getAttribute("data-extension-block") === "callout") {
    return {
      type: element.getAttribute("data-extension-key")?.trim() || "callout",
      data: {
        tone: element.getAttribute("data-tone") ?? "info",
        title: element.querySelector("strong")?.textContent?.trim() ?? "",
        body: element.querySelector("p")?.textContent?.trim() ?? element.textContent?.trim() ?? "",
      },
    };
  }

  if (tag === "p") {
    const action = element.querySelector('a[data-extension-block="button"]');
    if (action) {
      return {
        type: action.getAttribute("data-extension-key")?.trim() || "button",
        data: {
          label: action.textContent?.trim() ?? "",
          url: action.getAttribute("href") ?? "",
          variant: action.getAttribute("data-variant") ?? "primary",
        },
      };
    }
  }

  return null;
}

export function serializeExtensionNodeData(data: Record<string, unknown> = {}): string {
  try {
    return encodeURIComponent(JSON.stringify(data));
  } catch {
    return encodeURIComponent("{}");
  }
}

export function parseSerializedExtensionNodeData(payload: string | null | undefined): Record<string, unknown> {
  if (!payload) return {};
  try {
    const parsed = JSON.parse(decodeURIComponent(payload));
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? parsed as Record<string, unknown> : {};
  } catch {
    return {};
  }
}

export function extensionPlaceholderDescription(level: ExtensionNodeSupportLevel): string {
  switch (level) {
    case "complete":
      return "This extension node is supported here.";
    case "partial":
      return "This extension node is preserved, but this surface cannot safely edit every field yet.";
    default:
      return "This extension node is preserved, but this surface does not support it yet.";
  }
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}
