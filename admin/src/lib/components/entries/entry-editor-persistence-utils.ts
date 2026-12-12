import { toDateTimeInput, fromDateTimeInput } from "$lib/regional/index.svelte";
import type { CollectionField } from "$lib/api/spaces";
import { normalizeDocumentValue } from "$lib/editor/document-schema";
export function documentValueSnapshot(value: unknown): string {
  return JSON.stringify(normalizeDocumentValue(value));
}
export function formatDateTimeLocalValue(value: string | null | undefined): string {
  return toDateTimeInput(value);
}
export function serializeScheduledAtValue(scheduledAt: string): string | null {
  try {
    return scheduledAt ? fromDateTimeInput(scheduledAt) : null;
  } catch {
    return null;
  }
}

export function buildEditorSnapshot(options: {
  data: Record<string, unknown>;
  status: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string | null | undefined;
  locale: string;
  writableEntryData: (data: Record<string, unknown>) => Record<string, unknown>;
}): string {
  // Snapshots also run while the user is typing; retain invalid input until validation on save.
  let normalizedScheduledAt: string | null = options.scheduledAt || null;
  if (options.scheduledAt) {
    try {
      normalizedScheduledAt = fromDateTimeInput(options.scheduledAt);
    } catch {}
  }
  return JSON.stringify({
    data: options.writableEntryData(options.data),
    status: options.status,
    comment_mode: options.commentMode,
    scheduled_at: normalizedScheduledAt,
    locale: options.locale,
  });
}
export function documentStoredValue(field: CollectionField, document: unknown): unknown {
  return normalizeDocumentValue(document);
}
