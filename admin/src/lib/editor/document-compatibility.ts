import type { ExtensionNodeType } from "$lib/api/extensions";
import { flattenDocumentNodes } from "./document-schema";
import {
  extensionNodeSupportInfo,
  extensionNodeSupportMode,
  extensionNodeSupportModeLabel,
  type ExtensionNodeSupportLevel,
  type ExtensionNodeSupportMode,
} from "./extension-nodes";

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
  level: ExtensionNodeSupportLevel;
  count: number;
  mode: ExtensionNodeSupportMode;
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
  return `${issue.label}: ${extensionNodeSupportModeLabel(issue.mode)}${issue.count > 1 ? ` (${issue.count})` : ""}`;
}

export function documentExtensionCompatibilityIssues(
  value: unknown,
  customNodes: ExtensionNodeType[] = [],
  surface: DocumentCompatibilitySurface = "editor",
): DocumentCompatibilityIssue[] {
  const counts = new Map<string, DocumentCompatibilityIssue>();
  for (const node of flattenDocumentNodes(value)) {
    if (!isExtensionNode(node.type)) continue;
    const support = extensionNodeSupportInfo(node.type, customNodes);
    const mode = support.definition
      ? extensionNodeSupportMode(support.definition, compatibilitySurfaceToSupportKey(surface))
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
  customNodes: ExtensionNodeType[] = [],
  surface: DocumentCompatibilitySurface = "editor",
): string | null {
  const issues = documentExtensionCompatibilityIssues(value, customNodes, surface);
  if (!issues.length) return null;
  const modeCounts = new Map<ExtensionNodeSupportMode, number>();
  for (const issue of issues) {
    modeCounts.set(issue.mode, (modeCounts.get(issue.mode) ?? 0) + issue.count);
  }
  const parts: string[] = [];
  for (const mode of ["fallback", "summary", "raw_json", "none"] as ExtensionNodeSupportMode[]) {
    const count = modeCounts.get(mode) ?? 0;
    if (!count) continue;
    parts.push(`${count} ${extensionNodeSupportModeLabel(mode).toLowerCase()}`);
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
