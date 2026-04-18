import type { Entry, EntryReviewState } from "$lib/api/content";
import type { EntryLease } from "$lib/api/collaboration";
import type { Collection, CollectionField } from "$lib/api/spaces";
import { createEmptyDocument } from "$lib/editor/document-schema";

type SnapshotBuilder = (
  data: Record<string, unknown>,
  entryStatus: string,
  entryCommentMode: "inherit" | "disabled" | "open" | "closed",
  entryScheduledAt: string | null | undefined,
  entryLocale: string,
) => string;

export type EntryEditorLoadedState = {
  formData: Record<string, unknown>;
  status: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string;
  currentLocale: string;
  lastSavedData: string;
  reviewState: EntryReviewState | null;
};

export function inferEntryTitle(target: Entry): string {
  const title = target.data?.title;
  if (typeof title === "string" && title.trim()) return title.trim();
  const name = target.data?.name;
  if (typeof name === "string" && name.trim()) return name.trim();
  return target.slug || target.id;
}

export function entryLeaseFromEditingState(
  target: Entry | null,
  collectionName: string,
  fallbackTime = new Date().toISOString(),
): EntryLease | null {
  const editingState = target?.editing_state;
  if (!target || !editingState?.active) return null;
  return {
    space_id: target.space_id,
    collection_name: collectionName,
    entry_id: target.id,
    entry_title: inferEntryTitle(target),
    slug: target.slug,
    user_id: editingState.user_id ?? "",
    user_name: editingState.user_name ?? "Another editor",
    user_email: editingState.user_email ?? "",
    session_id: "",
    acquired_at: editingState.acquired_at ?? fallbackTime,
    renewed_at: editingState.renewed_at ?? editingState.acquired_at ?? fallbackTime,
    expires_at: editingState.expires_at ?? editingState.renewed_at ?? editingState.acquired_at ?? fallbackTime,
    is_current: editingState.current_user,
  };
}

export function buildLoadedEntryEditorState(options: {
  entry: Entry;
  defaultLocale: string;
  formatDateTimeLocal: (value: string | null | undefined) => string;
  editorSnapshot: SnapshotBuilder;
}): EntryEditorLoadedState {
  const currentLocale = options.entry.locale || options.defaultLocale;
  const commentMode = options.entry.comment_mode ?? "inherit";
  return {
    formData: { ...options.entry.data },
    status: options.entry.status,
    commentMode,
    scheduledAt: options.formatDateTimeLocal(options.entry.scheduled_at),
    currentLocale,
    lastSavedData: options.editorSnapshot(
      options.entry.data,
      options.entry.status,
      commentMode,
      options.entry.scheduled_at,
      currentLocale,
    ),
    reviewState: options.entry.review_state ?? null,
  };
}

export function buildSavedEntryEditorState(options: {
  entry: Entry;
  currentLocale: string;
  formatDateTimeLocal: (value: string | null | undefined) => string;
  editorSnapshot: SnapshotBuilder;
}): EntryEditorLoadedState {
  const nextLocale = options.entry.locale || options.currentLocale;
  const commentMode = options.entry.comment_mode ?? "inherit";
  return {
    formData: { ...options.entry.data },
    status: options.entry.status,
    commentMode,
    scheduledAt: options.formatDateTimeLocal(options.entry.scheduled_at),
    currentLocale: nextLocale,
    lastSavedData: options.editorSnapshot(
      options.entry.data,
      options.entry.status,
      commentMode,
      options.entry.scheduled_at,
      nextLocale,
    ),
    reviewState: options.entry.review_state ?? null,
  };
}

function buildDefaultFieldValue(field: CollectionField): unknown {
  if (field.default !== undefined) return field.default;
  if (field.type === "boolean") return false;
  if (field.type === "document") return createEmptyDocument();
  return "";
}

export function buildNewEntryEditorState(options: {
  collection: Collection;
  defaultLocale: string;
  editorSnapshot: SnapshotBuilder;
}): EntryEditorLoadedState {
  const formData: Record<string, unknown> = {};
  for (const field of options.collection.schema?.fields ?? []) {
    formData[field.name] = buildDefaultFieldValue(field);
  }
  return {
    formData,
    status: "draft",
    commentMode: "inherit",
    scheduledAt: "",
    currentLocale: options.defaultLocale,
    lastSavedData: options.editorSnapshot(
      formData,
      "draft",
      "inherit",
      "",
      options.defaultLocale,
    ),
    reviewState: null,
  };
}
