import type {
  ExtensionBlockSupport,
  ExtensionBlockType,
  ExtensionSettingField,
} from "$lib/api/extensions";

export type SupportedExtensionBlockStyle = "callout" | "button";
export type ExtensionBlockSupportLevel = "complete" | "partial" | "unsupported";
export type ExtensionBlockSupportMode = "native" | "fallback" | "summary" | "raw_json" | "none";
export type ExtensionBlockSupportSurface = keyof ExtensionBlockSupport;

const SUPPORTED_STYLE_FIELDS: Record<SupportedExtensionBlockStyle, Set<string>> = {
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

export function isSupportedExtensionBlockStyle(style: string): style is SupportedExtensionBlockStyle {
  return style === "callout" || style === "button";
}

export function extensionBlockSupportLevel(block: ExtensionBlockType): ExtensionBlockSupportLevel {
  if (block.support?.level) {
    return block.support.level;
  }
  if (!isSupportedExtensionBlockStyle(block.style)) {
    return "unsupported";
  }
  const allowedFields = SUPPORTED_STYLE_FIELDS[block.style];
  const fields = block.fields ?? [];
  if (fields.every((field) => allowedFields.has(field.key))) {
    return "complete";
  }
  return "partial";
}

export function extensionBlockSupportMode(
  block: ExtensionBlockType,
  surface: ExtensionBlockSupportSurface,
): ExtensionBlockSupportMode {
  const support = block.support;
  if (support && surface in support && surface !== "level") {
    return support[surface] as ExtensionBlockSupportMode;
  }
  const level = extensionBlockSupportLevel(block);
  if (surface === "canonical_schema") return "native";
  if (surface === "plain_text") return level === "complete" ? "native" : "summary";
  if (surface === "source_mode") return level === "complete" ? "native" : "raw_json";
  if (surface === "inspector_config") return level === "complete" ? "native" : "none";
  return level === "complete" ? "native" : "fallback";
}

export function extensionBlockSupportModeLabel(mode: ExtensionBlockSupportMode): string {
  switch (mode) {
    case "native":
      return "Native";
    case "fallback":
      return "Fallback";
    case "summary":
      return "Summary";
    case "raw_json":
      return "Raw JSON";
    default:
      return "None";
  }
}

export function extensionBlockDisplayName(
  blockType: string,
  customBlocks: ExtensionBlockType[] = [],
): string {
  const definition = resolveExtensionBlockType(blockType, customBlocks);
  return definition?.editor_label || definition?.name || blockType;
}

export function extensionBlockSupportLabel(level: ExtensionBlockSupportLevel): string {
  switch (level) {
    case "complete":
      return "Editor-complete";
    case "partial":
      return "Partial support";
    default:
      return "Unsupported";
  }
}

export function extensionBlockSupportInfo(
  blockType: string,
  customBlocks: ExtensionBlockType[] = [],
): {
  level: ExtensionBlockSupportLevel;
  label: string;
  definition: ExtensionBlockType | null;
  style: SupportedExtensionBlockStyle | null;
} {
  const definition = resolveExtensionBlockType(blockType, customBlocks);
  const style = extensionBlockStyleForType(blockType, customBlocks);
  const level = definition ? extensionBlockSupportLevel(definition) : style ? "complete" : "unsupported";
  return {
    level,
    label: extensionBlockSupportLabel(level),
    definition,
    style,
  };
}

export function resolveExtensionBlockType(
  blockType: string,
  customBlocks: ExtensionBlockType[] = [],
): ExtensionBlockType | null {
  return customBlocks.find((block) => block.key === blockType) ?? null;
}

export function extensionBlockStyleForType(
  blockType: string,
  customBlocks: ExtensionBlockType[] = [],
): SupportedExtensionBlockStyle | null {
  const definition = resolveExtensionBlockType(blockType, customBlocks);
  if (definition && isSupportedExtensionBlockStyle(definition.style)) {
    return definition.style;
  }
  if (isSupportedExtensionBlockStyle(blockType)) {
    return blockType;
  }
  return null;
}

export function extensionBlockDefaults(
  block: ExtensionBlockType,
): Record<string, unknown> {
  const data = Object.fromEntries(
    (block.fields ?? []).map((field) => [field.key, defaultFieldValue(field)]),
  );

  if (block.style === "callout") {
    return {
      tone: "info",
      title: block.editor_label || block.name || "",
      body: block.editor_prompt || "",
      ...data,
    };
  }

  if (block.style === "button") {
    return {
      label: block.editor_prompt || block.editor_label || block.name || "Learn more",
      url: "/",
      variant: "primary",
      ...data,
    };
  }

  return data;
}

export function renderExtensionBlockHtml(
  blockType: string,
  data: Record<string, unknown> = {},
  customBlocks: ExtensionBlockType[] = [],
): string | null {
  const style = extensionBlockStyleForType(blockType, customBlocks);
  if (!style) return null;

  const extensionKey = stringValue(blockType).trim();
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

export function renderExtensionBlockPlaceholderHtml(
  blockType: string,
  data: Record<string, unknown> = {},
  customBlocks: ExtensionBlockType[] = [],
): string {
  const support = extensionBlockSupportInfo(blockType, customBlocks);
  const title = escapeHtml(extensionBlockDisplayName(blockType, customBlocks));
  const description = escapeHtml(extensionPlaceholderDescription(support.level));
  const encodedData = escapeHtml(serializeExtensionBlockData(data));
  return `<div class="dhi-extension-block-placeholder dhi-extension-block-placeholder--${support.level}" data-extension-block-placeholder="true" data-extension-key="${escapeHtml(blockType)}" data-extension-support-level="${support.level}" data-extension-label="${title}" data-extension-description="${description}" data-extension-data="${encodedData}"><p class="dhi-extension-block-placeholder__eyebrow">Extension block</p><strong class="dhi-extension-block-placeholder__title">${title}</strong><p class="dhi-extension-block-placeholder__description">${description}</p></div>`;
}

export function parseExtensionBlockElement(
  element: Element,
): { type: string; data: Record<string, unknown> } | null {
  const tag = element.tagName.toLowerCase();

  if (tag === "div" && element.getAttribute("data-extension-block-placeholder") === "true") {
    return {
      type: element.getAttribute("data-extension-key")?.trim() || "extension",
      data: parseSerializedExtensionBlockData(element.getAttribute("data-extension-data")),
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

export function serializeExtensionBlockData(data: Record<string, unknown> = {}): string {
  try {
    return encodeURIComponent(JSON.stringify(data));
  } catch {
    return encodeURIComponent("{}");
  }
}

export function parseSerializedExtensionBlockData(payload: string | null | undefined): Record<string, unknown> {
  if (!payload) return {};
  try {
    const parsed = JSON.parse(decodeURIComponent(payload));
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? parsed as Record<string, unknown> : {};
  } catch {
    return {};
  }
}

export function extensionPlaceholderDescription(level: ExtensionBlockSupportLevel): string {
  switch (level) {
    case "complete":
      return "This extension block is supported in the editor.";
    case "partial":
      return "This extension block uses fields the editor cannot safely modify yet. It stays read-only so its data is preserved.";
    default:
      return "This extension block is not supported in the editor yet. It stays read-only so its data is preserved.";
  }
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}
