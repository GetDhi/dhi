import { ApiError } from "$lib/api/client";
import type { DocumentSessionState, EntryLease, SaveConflictError } from "$lib/api/collaboration";
import type { Entry } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import { normalizeDocumentValue } from "$lib/editor/document-schema";

type SaveConflictPayload = {
  code?: string;
  conflict?: SaveConflictError & {
    policy?: string;
    missing_locales?: string[];
    non_live_locales?: string[];
    lease?: EntryLease | null;
  };
};

export function documentValueSnapshot(value: unknown): string {
  return JSON.stringify(normalizeDocumentValue(value));
}

export function formatDateTimeLocalValue(value: string | null | undefined): string {
  if (!value) return "";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return "";
  const local = new Date(parsed.getTime() - parsed.getTimezoneOffset() * 60_000);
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

export function mergeDocumentCollaborationFieldState(options: {
  entry: Entry | null;
  field: CollectionField;
  locale: string;
  state: DocumentSessionState | null;
  entryDocumentSnapshot: string;
}): Entry | null {
  const { entry, field, locale, state, entryDocumentSnapshot } = options;
  if (!entry?.document_collaboration) return entry;
  const currentStates = entry.document_collaboration.field_states ?? [];
  const nextStates = currentStates.filter((item) => item.field_name !== field.name || (item.locale ?? "") !== locale);
  if (state) {
    const normalizedSnapshot = JSON.stringify(normalizeDocumentValue(state.document));
    nextStates.unshift({
      key: state.key,
      field_name: field.name,
      locale,
      shared: !locale,
      version: state.version,
      updated_by: state.updated_by,
      updated_by_name: state.updated_by_name,
      updated_at: state.updated_at,
      diverged_from_entry: normalizedSnapshot !== entryDocumentSnapshot,
    });
  }
  nextStates.sort((left, right) => new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime());
  return {
    ...entry,
    document_collaboration: {
      ...entry.document_collaboration,
      field_states: nextStates,
      persisted_state_count: nextStates.length,
      diverged_field_count: nextStates.filter((item) => item.diverged_from_entry).length,
    },
  };
}

export function resolveLoadedDocumentSession(options: {
  state: DocumentSessionState;
  currentState: DocumentSessionState | null;
  currentSnapshot: string;
  entrySnapshot: string;
  previousSyncedSnapshot: string;
}): "apply" | "pending" {
  const nextSnapshot = JSON.stringify(normalizeDocumentValue(options.state.document));
  const isNewer = !options.currentState
    || options.state.version > options.currentState.version
    || options.state.updated_at !== options.currentState.updated_at;
  const canApplyDirectly =
    options.currentSnapshot === nextSnapshot
    || options.currentSnapshot === options.entrySnapshot
    || options.currentSnapshot === options.previousSyncedSnapshot;

  if (canApplyDirectly) return "apply";
  if (isNewer && options.currentSnapshot !== nextSnapshot) return "pending";
  return "apply";
}

export function documentStoredValue(field: CollectionField, document: unknown): unknown {
  return normalizeDocumentValue(document);
}

export function sharedDraftResetValue(field: CollectionField, savedValue: unknown): unknown {
  if (typeof savedValue !== "undefined") return savedValue;
  return normalizeDocumentValue(undefined);
}

export function handleEntrySaveConflict(options: {
  err: unknown;
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  toastError: (message: string) => void;
}): boolean {
  const { err } = options;
  if (!(err instanceof ApiError) || err.status !== 409) return false;
  const data = err.data as SaveConflictPayload;
  if (data.code === "stale_version" && data.conflict) {
    options.setLeaseBlockedBy(data.conflict.lease ?? null);
    options.toastError("This entry changed on the server. Reload before saving again.");
    return true;
  }
  if (data.code === "lease_conflict") {
    options.setLeaseBlockedBy(data.conflict?.lease ?? null);
    options.setCurrentLease(null);
    options.toastError("Another user is actively editing this entry.");
    return true;
  }
  if (data.code === "translation_completion_required") {
    const missing = data.conflict?.missing_locales?.length ?? 0;
    const nonLive = data.conflict?.non_live_locales?.length ?? 0;
    if (missing > 0 && nonLive > 0) {
      options.toastError(
        `This collection requires complete locale coverage before going live: ${missing} missing and ${nonLive} not yet live.`,
      );
      return true;
    }
    if (missing > 0) {
      options.toastError(
        missing === 1
          ? "This collection requires the remaining locale to be created before going live."
          : `This collection requires ${missing} missing locales to be created before going live.`,
      );
      return true;
    }
    if (nonLive > 0) {
      options.toastError(
        nonLive === 1
          ? "This collection requires the remaining locale to be published or scheduled before going live."
          : `This collection requires ${nonLive} locales to be published or scheduled before going live.`,
      );
      return true;
    }
    options.toastError("This collection requires complete locale coverage before content can go live.");
    return true;
  }
  return false;
}
