import { ApiError } from "$lib/api/client";
import type { DocumentSessionState, EntryLease, SaveConflictError } from "$lib/api/collaboration";
import type { Entry, EntryReviewState, ReviewThreadTargetSummary } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import { documentToBlocks, normalizeDocumentValue } from "$lib/editor/document-schema";
import {
  reviewThreadFilterHintForTarget,
  type EntryEditorReviewFilter,
} from "$lib/components/entries/entry-editor-navigation-utils";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";

type ReviewConflictPayload = SaveConflictError & {
  review_state?: EntryReviewState["status"];
  open_thread_count?: number;
  open_thread_targets?: ReviewThreadTargetSummary[];
  policy?: string;
  missing_locales?: string[];
  non_live_locales?: string[];
};

type SaveConflictPayload = {
  code?: string;
  conflict?: ReviewConflictPayload;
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
  const normalized = normalizeDocumentValue(document);
  return field.type === "blocks" ? documentToBlocks(normalized) : normalized;
}

export function sharedDraftResetValue(field: CollectionField, savedValue: unknown): unknown {
  if (typeof savedValue !== "undefined") return savedValue;
  return field.type === "blocks"
    ? documentToBlocks(normalizeDocumentValue(undefined))
    : normalizeDocumentValue(undefined);
}

export function handleEntrySaveConflict(options: {
  err: unknown;
  reviewState: EntryReviewState | null;
  workspacePreset: EntryEditorWorkspacePreset;
  reviewTargetSummaryFromTargets: (targets: ReviewThreadTargetSummary[] | undefined) => string;
  applyWorkspacePreset: (preset: EntryEditorWorkspacePreset) => void;
  focusComparedField: (fieldName: string, mode?: "focus" | "review") => void;
  setReviewState: (state: EntryReviewState) => void;
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  setRightRailOpen: (open: boolean) => void;
  setFocusedReviewThreadId: (threadId: string) => void;
  setReviewThreadFilterHint: (filter: EntryEditorReviewFilter) => void;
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
  if (data.code === "review_required") {
    if (options.reviewState && data.conflict?.review_state) {
      options.setReviewState({
        ...options.reviewState,
        status: data.conflict.review_state,
      });
    }
    options.toastError("This collection requires an approved review before content can go live.");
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
  if (data.code === "review_assignees_required") {
    options.toastError("Assign at least one reviewer before moving this entry into review.");
    return true;
  }
  if (data.code === "review_approvers_required") {
    options.toastError("Assign enough approval-capable reviewers before moving this entry into review.");
    return true;
  }
  if (data.code === "review_assignment_required") {
    options.toastError("Only assigned reviewers can approve or request changes for this entry.");
    return true;
  }
  if (data.code === "open_review_threads") {
    if (options.reviewState && typeof data.conflict?.open_thread_count === "number") {
      options.setReviewState({
        ...options.reviewState,
        open_thread_count: data.conflict.open_thread_count,
        open_thread_targets: data.conflict.open_thread_targets ?? options.reviewState.open_thread_targets,
      });
    }
    const blocker = (data.conflict?.open_thread_targets ?? []).find((target) => target.field_name?.trim());
    options.setRightRailOpen(true);
    if (options.workspacePreset === "fullscreen") {
      options.applyWorkspacePreset("write");
    }
    if (blocker?.field_name) {
      options.focusComparedField(blocker.field_name, "review");
    }
    if (blocker?.thread_id) {
      options.setFocusedReviewThreadId(blocker.thread_id);
    }
    options.setReviewThreadFilterHint(
      blocker ? reviewThreadFilterHintForTarget(blocker) : "comments",
    );
    const count = data.conflict?.open_thread_count ?? 0;
    const summary = options.reviewTargetSummaryFromTargets(data.conflict?.open_thread_targets);
    options.toastError(
      summary
        ? count === 1
          ? `Resolve the remaining open review thread in ${summary} before approving or sending this entry live.`
          : `Resolve ${count} open review threads across ${summary} before approving or sending this entry live.`
        : count === 1
          ? "Resolve the remaining open review thread before approving or sending this entry live."
          : count > 1
            ? `Resolve ${count} open review threads before approving or sending this entry live.`
            : "Resolve all open review threads before approving or sending this entry live.",
    );
    return true;
  }
  return false;
}
