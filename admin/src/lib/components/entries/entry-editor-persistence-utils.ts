import type { CollectionField } from "$lib/api/spaces";
import { normalizeDocumentValue } from "$lib/editor/document-schema";
export function documentValueSnapshot(value: unknown): string {
  return JSON.stringify(normalizeDocumentValue(value));
}
export function formatDateTimeLocalValue(value: string | null | undefined): string {
  if (!value) return "";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return "";
  const local = new Date(parsed.getTime() - parsed.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 16);
}
export function serializeScheduledAtValue(scheduledAt: string): string | null {
  if (!scheduledAt) return null;
  const parsed = new Date(scheduledAt);
  if (Number.isNaN(parsed.getTime())) return null;
  return parsed.toISOString();
}
export function buildEditorSnapshot(options: {
  data: Record<string, unknown>;
  status: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string | null | undefined;
  locale: string;
  writableEntryData: (data: Record<string, unknown>) => Record<string, unknown>;
}): string {
  let normalizedScheduledAt: string | null = null;
  if (options.scheduledAt) {
    const parsed = new Date(options.scheduledAt);
    if (!Number.isNaN(parsed.getTime())) {
      normalizedScheduledAt = parsed.toISOString();
    }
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
