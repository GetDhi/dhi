export type BuiltinDocumentNodeSurface =
  | "editor"
  | "preview"
  | "read_only"
  | "diff"
  | "restore"
  | "export";

export interface BuiltinDocumentNodeDefinition {
  key: string;
  label: string;
  description: string;
}

export const BUILTIN_DOCUMENT_NODE_SURFACES: Array<{
  key: BuiltinDocumentNodeSurface;
  label: string;
}> = [
  { key: "editor", label: "Edit" },
  { key: "preview", label: "Preview" },
  { key: "read_only", label: "Read-only" },
  { key: "diff", label: "Diff" },
  { key: "restore", label: "Restore" },
  { key: "export", label: "Export" },
];

export const BUILTIN_DOCUMENT_NODE_DEFINITIONS: BuiltinDocumentNodeDefinition[] = [
  { key: "paragraph", label: "Paragraph", description: "Body copy block for standard text content." },
  { key: "heading", label: "Heading", description: "Section heading with an explicit level from 1 to 6." },
  { key: "quote", label: "Quote", description: "Quoted text with an optional citation." },
  { key: "code", label: "Code", description: "Preformatted code sample with an optional language hint." },
  { key: "list", label: "List", description: "Ordered, unordered, or checklist block with normalized items." },
  { key: "divider", label: "Divider", description: "Visual section break." },
  { key: "table", label: "Table", description: "Structured rows and columns with an optional header row." },
  { key: "grid", label: "Grid", description: "Responsive layout container with two to four columns of nested nodes." },
  { key: "image", label: "Image", description: "Media block referencing an uploaded asset with optional alt text and caption." },
  { key: "audio", label: "Audio", description: "Embedded audio player backed by an uploaded asset or remote source URL." },
  { key: "file", label: "Attachment", description: "Downloadable file card that references an uploaded asset." },
  { key: "embed", label: "Embed", description: "Provider-aware external embed block for approved services such as CodePen and GitHub Gist." },
  { key: "details", label: "Details", description: "Expandable summary and nested content block." },
  { key: "youtube", label: "YouTube", description: "Embedded YouTube video with saved dimensions and start time." },
  { key: "twitch", label: "Twitch", description: "Embedded Twitch video, clip, or channel player." },
  { key: "mermaid", label: "Mermaid", description: "Diagram block rendered from Mermaid source text." },
  { key: "blockMath", label: "Math block", description: "Display LaTeX mathematics as a standalone block." },
];

const BUILTIN_DOCUMENT_NODE_KEYS = new Set(
  BUILTIN_DOCUMENT_NODE_DEFINITIONS.map((node) => node.key.toLowerCase()),
);

export function isBuiltinDocumentNodeType(value: string): boolean {
  return BUILTIN_DOCUMENT_NODE_KEYS.has(value.trim().toLowerCase());
}

export function builtinDocumentNodeDefinition(
  value: string,
): BuiltinDocumentNodeDefinition | undefined {
  const key = value.trim().toLowerCase();
  return BUILTIN_DOCUMENT_NODE_DEFINITIONS.find((node) => node.key.toLowerCase() === key);
}

export function builtinDocumentNodeLabel(value: string): string {
  return builtinDocumentNodeDefinition(value)?.label ?? value;
}

export function builtinDocumentNodeSurfaceSummary(): string {
  return `Native across ${BUILTIN_DOCUMENT_NODE_SURFACES.map((surface) => surface.label.toLowerCase()).join(", ")}`;
}

export function allowedBuiltinDocumentNodeDefinitions(
  allowed: string[] | undefined,
): BuiltinDocumentNodeDefinition[] {
  if (!Array.isArray(allowed) || allowed.length === 0) {
    return BUILTIN_DOCUMENT_NODE_DEFINITIONS;
  }
  return allowed
    .map((value) => builtinDocumentNodeDefinition(value))
    .filter(Boolean) as BuiltinDocumentNodeDefinition[];
}

export function nonBuiltinAllowedNodeKeys(
  allowed: string[] | undefined,
): string[] {
  if (!Array.isArray(allowed)) return [];
  const seen = new Set<string>();
  const values: string[] = [];
  for (const value of allowed) {
    const normalized = value.trim().toLowerCase();
    if (!normalized || isBuiltinDocumentNodeType(normalized) || seen.has(normalized)) continue;
    seen.add(normalized);
    values.push(normalized);
  }
  return values;
}
