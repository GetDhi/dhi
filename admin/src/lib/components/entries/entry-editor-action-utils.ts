import { contentApi, type Entry, type TranslationInfo } from "$lib/api/content";

export async function saveEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  isNew: boolean;
  entryId: string;
  payload: {
    data: Record<string, unknown>;
    status: string;
    locale?: string;
    comment_mode: "inherit" | "disabled" | "open" | "closed";
    scheduled_at: string | null;
  };
  expectedVersion?: number;
}): Promise<{ created: boolean; entry: Entry }> {
  if (options.isNew) {
    const res = await contentApi.create(options.spaceSlug, options.collectionName, options.payload);
    return { created: true, entry: res.entry };
  }
  const res = await contentApi.update(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    { ...options.payload, expected_version: options.expectedVersion },
  );
  return { created: false, entry: res.entry };
}

export async function scheduleEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  scheduledAt: string;
  expectedVersion: number;
}): Promise<Entry> {
  const res = await contentApi.schedule(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    options.scheduledAt,
    options.expectedVersion,
  );
  return res.entry;
}

export async function deleteEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
}): Promise<void> {
  await contentApi.delete(options.spaceSlug, options.collectionName, options.entryId);
}

export async function changeStatusAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  newStatus: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string | null;
  expectedVersion: number;
}): Promise<Entry> {
  const res = await contentApi.patch(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    {
      status: options.newStatus,
      comment_mode: options.commentMode,
      scheduled_at: options.newStatus === "scheduled" ? options.scheduledAt : null,
      expected_version: options.expectedVersion,
    },
  );
  return res.entry;
}

export async function duplicateEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  data: Record<string, unknown>;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  locale?: string;
}): Promise<Entry> {
  const res = await contentApi.create(
    options.spaceSlug,
    options.collectionName,
    { data: options.data, status: "draft", locale: options.locale, comment_mode: options.commentMode, scheduled_at: null },
  );
  return res.entry;
}

export async function createTranslationAction(options: {
  spaceSlug: string;
  collectionName: string;
  sourceEntryId: string;
  locale: string;
}): Promise<Entry> {
  const res = await contentApi.createTranslation(
    options.spaceSlug,
    options.collectionName,
    {
      source_entry_id: options.sourceEntryId,
      locale: options.locale,
      status: "draft",
    },
  );
  return res.entry;
}

export function toggleSelectedId(currentIds: string[], id: string, checked: boolean): string[] {
  const next = new Set(currentIds);
  if (checked) {
    next.add(id);
  } else {
    next.delete(id);
  }
  return Array.from(next);
}

export function openTranslationComparePickerLocale(
  baseLocaleTranslation: TranslationInfo | null,
  currentLocale: string,
  compareableTranslations: TranslationInfo[],
): string {
  return baseLocaleTranslation?.locale && baseLocaleTranslation.locale !== currentLocale
    ? baseLocaleTranslation.locale
    : compareableTranslations[0]?.locale ?? "";
}
