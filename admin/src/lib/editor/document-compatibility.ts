import type { ExtensionBlockType } from "$lib/api/extensions";
import { documentToBlocks, normalizeDocumentValue } from "./document-schema";
import { extensionBlockSupportInfo } from "./extension-blocks";

export interface DocumentCompatibilityIssue {
  type: string;
  label: string;
  level: "partial" | "unsupported";
  count: number;
}

export function documentExtensionCompatibilityIssues(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
): DocumentCompatibilityIssue[] {
  const counts = new Map<string, DocumentCompatibilityIssue>();
  for (const block of documentToBlocks(normalizeDocumentValue(value))) {
    const support = extensionBlockSupportInfo(block.type, customBlocks);
    if (support.level !== "partial" && support.level !== "unsupported") continue;
    const existing = counts.get(block.type);
    if (existing) {
      existing.count += 1;
      continue;
    }
    counts.set(block.type, {
      type: block.type,
      level: support.level,
      count: 1,
      label: support.definition?.editor_label || support.definition?.name || block.type,
    });
  }
  return Array.from(counts.values());
}

export function documentExtensionCompatibilitySummary(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
): string | null {
  const issues = documentExtensionCompatibilityIssues(value, customBlocks);
  if (!issues.length) return null;
  const partialCount = issues.filter((item) => item.level === "partial").reduce((sum, item) => sum + item.count, 0);
  const unsupportedCount = issues.filter((item) => item.level === "unsupported").reduce((sum, item) => sum + item.count, 0);
  const parts: string[] = [];
  if (partialCount) parts.push(`${partialCount} partial`);
  if (unsupportedCount) parts.push(`${unsupportedCount} unsupported`);
  return parts.length ? parts.join(" • ") : null;
}
