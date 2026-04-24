import type { ExtensionBlockType } from "$lib/api/extensions";
import { flattenDocumentNodes } from "./document-schema";
import {
  extensionBlockSupportInfo,
  extensionBlockSupportMode,
  extensionBlockSupportModeLabel,
  type ExtensionBlockSupportLevel,
  type ExtensionBlockSupportMode,
} from "./extension-blocks";

export type DocumentCompatibilitySurface =
  | "editor"
  | "read_only"
  | "preview"
  | "diff"
  | "restore"
  | "export"
  | "localization"
  | "source_mode";

export interface DocumentCompatibilityIssue {
  type: string;
  label: string;
  level: ExtensionBlockSupportLevel;
  count: number;
  mode: ExtensionBlockSupportMode;
}

export function documentCompatibilitySurfaceTitle(
  surface: DocumentCompatibilitySurface,
): string {
  switch (surface) {
    case "read_only":
      return "Read-only support";
    case "preview":
      return "Preview support";
    case "diff":
      return "Diff support";
    case "restore":
      return "Restore support";
    case "export":
      return "Export support";
    case "localization":
      return "Localization support";
    case "source_mode":
      return "Source mode support";
    default:
      return "Editor support";
  }
}

export function documentCompatibilityIssueLabel(
  issue: DocumentCompatibilityIssue,
): string {
  return `${issue.label}: ${extensionBlockSupportModeLabel(issue.mode)}${issue.count > 1 ? ` (${issue.count})` : ""}`;
}

export function documentExtensionCompatibilityIssues(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentCompatibilitySurface = "editor",
): DocumentCompatibilityIssue[] {
  const counts = new Map<string, DocumentCompatibilityIssue>();
  for (const node of flattenDocumentNodes(value)) {
    if (!isExtensionNode(node.type)) continue;
    const support = extensionBlockSupportInfo(node.type, customBlocks);
    const mode = support.definition
      ? extensionBlockSupportMode(support.definition, compatibilitySurfaceToSupportKey(surface))
      : support.style
        ? "native"
        : "fallback";
    if (mode === "native") continue;
    const issueKey = `${node.type}:${mode}`;
    const existing = counts.get(issueKey);
    if (existing) {
      existing.count += 1;
      continue;
    }
    counts.set(issueKey, {
      type: node.type,
      level: support.level,
      count: 1,
      label: support.definition?.editor_label || support.definition?.name || node.type,
      mode,
    });
  }
  return Array.from(counts.values());
}

export function documentExtensionCompatibilitySummary(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentCompatibilitySurface = "editor",
): string | null {
  const issues = documentExtensionCompatibilityIssues(value, customBlocks, surface);
  if (!issues.length) return null;
  const modeCounts = new Map<ExtensionBlockSupportMode, number>();
  for (const issue of issues) {
    modeCounts.set(issue.mode, (modeCounts.get(issue.mode) ?? 0) + issue.count);
  }
  const parts: string[] = [];
  for (const mode of ["fallback", "summary", "raw_json", "none"] as ExtensionBlockSupportMode[]) {
    const count = modeCounts.get(mode) ?? 0;
    if (!count) continue;
    parts.push(`${count} ${extensionBlockSupportModeLabel(mode).toLowerCase()}`);
  }
  return parts.length ? parts.join(" • ") : null;
}

function compatibilitySurfaceToSupportKey(
  surface: DocumentCompatibilitySurface,
): "editor_node_view" | "read_only" | "public_render" | "diff" | "restore" | "export" | "localization" | "source_mode" {
  switch (surface) {
    case "read_only":
      return "read_only";
    case "preview":
      return "public_render";
    case "diff":
      return "diff";
    case "restore":
      return "restore";
    case "export":
      return "export";
    case "localization":
      return "localization";
    case "source_mode":
      return "source_mode";
    default:
      return "editor_node_view";
  }
}

function isExtensionNode(nodeType: string): boolean {
  return ![
    "paragraph",
    "heading",
    "quote",
    "code",
    "list",
    "listItem",
    "divider",
    "table",
    "tableRow",
    "tableCell",
    "grid",
    "gridColumn",
    "image",
    "text",
  ].includes(nodeType);
}
