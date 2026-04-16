import type { ExtensionBlockType } from "$lib/api/extensions";
import { documentToBlocks, normalizeDocumentValue } from "./document-schema";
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
  | "review"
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

export function documentExtensionCompatibilityIssues(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentCompatibilitySurface = "editor",
): DocumentCompatibilityIssue[] {
  const counts = new Map<string, DocumentCompatibilityIssue>();
  for (const block of documentToBlocks(normalizeDocumentValue(value))) {
    const support = extensionBlockSupportInfo(block.type, customBlocks);
    const mode = support.definition
      ? extensionBlockSupportMode(support.definition, compatibilitySurfaceToSupportKey(surface))
      : support.style
        ? "native"
        : "fallback";
    if (mode === "native") continue;
    const issueKey = `${block.type}:${mode}`;
    const existing = counts.get(issueKey);
    if (existing) {
      existing.count += 1;
      continue;
    }
    counts.set(issueKey, {
      type: block.type,
      level: support.level,
      count: 1,
      label: support.definition?.editor_label || support.definition?.name || block.type,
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
): "editor_node_view" | "read_only" | "public_render" | "diff" | "review" | "restore" | "export" | "localization" | "source_mode" {
  switch (surface) {
    case "read_only":
      return "read_only";
    case "preview":
      return "public_render";
    case "diff":
      return "diff";
    case "review":
      return "review";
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
