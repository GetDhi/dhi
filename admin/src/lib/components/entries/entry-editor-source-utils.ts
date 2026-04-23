import type { Entry, EntryVersion } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import { normalizeDocumentValue } from "$lib/editor/document-schema";

type SourceDraftMaps = {
  drafts: Record<string, string>;
  liveDrafts: Record<string, string>;
};

export function normalizeSourceDocument(value: unknown): string {
  return JSON.stringify(normalizeDocumentValue(value), null, 2);
}

export function buildSourceDraftMaps(
  documentFields: CollectionField[],
  formData: Record<string, unknown>,
): SourceDraftMaps {
  const drafts: Record<string, string> = {};
  const liveDrafts: Record<string, string> = {};
  for (const field of documentFields) {
    const normalized = normalizeSourceDocument(formData[field.name]);
    drafts[field.name] = normalized;
    liveDrafts[field.name] = normalized;
  }
  return { drafts, liveDrafts };
}

export function sourceLiveDraftValue(
  fieldName: string,
  sourceLiveDrafts: Record<string, string>,
  formData: Record<string, unknown>,
): string {
  return sourceLiveDrafts[fieldName] ?? normalizeSourceDocument(formData[fieldName]);
}

export function sourceDraftValue(
  fieldName: string,
  sourceDrafts: Record<string, string>,
  sourceLiveDrafts: Record<string, string>,
  formData: Record<string, unknown>,
): string {
  return sourceDrafts[fieldName] ?? sourceLiveDraftValue(fieldName, sourceLiveDrafts, formData);
}

export function sourceDraftDirty(
  fieldName: string,
  sourceDrafts: Record<string, string>,
  sourceLiveDrafts: Record<string, string>,
  formData: Record<string, unknown>,
): boolean {
  return sourceDraftValue(fieldName, sourceDrafts, sourceLiveDrafts, formData)
    !== sourceLiveDraftValue(fieldName, sourceLiveDrafts, formData);
}

export function sourceDraftReadyToCommit(
  isWritable: boolean,
  isDirty: boolean,
  errorMessage: string | undefined,
): boolean {
  return isWritable && isDirty && !errorMessage;
}

export function sourceDraftNeedsRecovery(
  fieldName: string,
  sourceLiveDrift: Record<string, boolean>,
): boolean {
  return Boolean(sourceLiveDrift[fieldName]);
}

export function currentDraftCompareSnapshot(options: {
  entry: Entry | null;
  formData: Record<string, unknown>;
  status: string;
  currentLocale: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string | null;
}): EntryVersion | null {
  const { entry, formData, status, currentLocale, commentMode, scheduledAt } = options;
  if (!entry) return null;
  return {
    id: `draft-${entry.id}`,
    entry_id: entry.id,
    version: entry.current_version,
    translation_key: entry.translation_key,
    data: { ...formData },
    status,
    locale: currentLocale || entry.locale,
    slug: typeof formData.slug === "string" ? formData.slug : entry.slug,
    comment_mode: commentMode,
    scheduled_at: scheduledAt,
    published_at: entry.published_at,
    created_by: entry.updated_by,
    created_at: entry.updated_at,
  };
}

export function translationStatusLabel(statusValue: string): string {
  switch (statusValue) {
    case "published":
      return "Published";
    case "scheduled":
      return "Scheduled";
    case "draft":
      return "Draft";
    case "archived":
      return "Archived";
    default:
      return statusValue || "Draft";
  }
}

export function entryToCompareSnapshot(source: Entry): EntryVersion {
  return {
    id: `translation-${source.id}`,
    entry_id: source.id,
    version: source.current_version,
    translation_key: source.translation_key,
    data: { ...source.data },
    status: source.status,
    locale: source.locale,
    slug: source.slug,
    comment_mode: source.comment_mode,
    scheduled_at: source.scheduled_at,
    published_at: source.published_at,
    created_by: source.updated_by,
    created_at: source.updated_at,
  };
}
