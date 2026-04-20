import type { EntryVersion, ReviewSuggestionPayload, ReviewThread } from "$lib/api/content";
import type { FieldAccessLevel } from "$lib/api/permissions";
import type { CollectionField } from "$lib/api/spaces";
import { normalizeSourceDocument } from "$lib/components/entries/entry-editor-source-utils";
import { threadHasSuggestion } from "$lib/components/entries/entry-editor-review-utils";

export type SourceDraftState = {
  sourceDrafts: Record<string, string>;
  sourceLiveDrafts: Record<string, string>;
  sourceErrors: Record<string, string>;
  sourceLiveDrift: Record<string, boolean>;
};

export type ReviewSuggestionApplication = {
  threadId: string;
  resolveAfterApply?: boolean;
  from: number;
  to: number;
  kind: "text" | "format";
  text?: string;
  suggestionPayload?: ReviewSuggestionPayload;
  expectedQuote?: string;
  requestKey: string;
};

export type CompareState = {
  compareFocusedField: string;
  reviewFields: CollectionField[];
  reviewCompareMode: "versions" | "draft_live" | "translation";
  reviewStaticCompareSnapshot: EntryVersion | null;
  reviewDraftCompareSide: "left" | "right" | "";
  reviewDraftCompareLabel: string;
  reviewLeftVersion: EntryVersion;
  reviewRightVersion: EntryVersion;
  reviewLeftLabel: string;
  reviewRightLabel: string;
};

export function reviewThreadFilterForThread(
  thread: Pick<ReviewThread, "suggestion_kind" | "suggested_text" | "suggestion_payload" | "suggestion_applied_at">,
): "pending_suggestions" | "applied_suggestions" | "comments" {
  return threadHasSuggestion(thread)
    ? (thread.suggestion_applied_at ? "applied_suggestions" : "pending_suggestions")
    : "comments";
}

export function canApplyReviewSuggestion(options: {
  thread: ReviewThread;
  field: CollectionField | null;
  fieldAccessLevel: (field: CollectionField) => FieldAccessLevel;
  isDocumentField: (field: CollectionField) => boolean;
  currentLocale: string;
}): boolean {
  const { thread, field } = options;
  if (
    !thread.field_name
    || !thread.anchor
    || !threadHasSuggestion(thread)
    || thread.status !== "open"
    || Boolean(thread.suggestion_applied_at)
  ) {
    return false;
  }
  if (!field || options.fieldAccessLevel(field) !== "write" || !options.isDocumentField(field)) {
    return false;
  }
  if (field.localized) {
    const locale = thread.locale?.trim();
    if (locale && locale !== options.currentLocale) return false;
  }
  return true;
}

export function buildReviewSuggestionApplication(
  thread: ReviewThread,
  resolveAfterApply = false,
): ReviewSuggestionApplication | null {
  if (!thread.field_name || !thread.anchor) return null;
  if (thread.suggestion_payload) {
    return {
      threadId: thread.id,
      resolveAfterApply,
      from: thread.anchor.from,
      to: thread.anchor.to,
      kind: "format",
      suggestionPayload: thread.suggestion_payload,
      expectedQuote: thread.anchor.quote,
      requestKey: `${thread.id}:${thread.updated_at}:format-suggestion`,
    };
  }
  if (!threadHasSuggestion(thread)) return null;
  if (thread.suggestion_payload) {
    return null;
  }
  return {
    threadId: thread.id,
    resolveAfterApply,
    from: thread.anchor.from,
    to: thread.anchor.to,
    kind: "text",
    text: thread.suggested_text,
    expectedQuote: thread.anchor.quote,
    requestKey: `${thread.id}:${thread.updated_at}:suggestion`,
  };
}

export function reviewThreadById(reviewThreads: ReviewThread[], threadId: string): ReviewThread | null {
  return reviewThreads.find((thread) => thread.id === threadId) ?? null;
}

export function nextApplicableSuggestionThreadForField(
  openSuggestionThreads: ReviewThread[],
  fieldName: string,
): ReviewThread | null {
  return openSuggestionThreads.find((thread) => thread.field_name === fieldName) ?? null;
}

export function syncSourceDraftState(options: {
  fieldName: string;
  value: unknown;
  documentEditingMode: "visual" | "source";
  state: SourceDraftState;
}): SourceDraftState {
  const nextDraft = normalizeSourceDocument(options.value);
  const previousLiveDraft = options.state.sourceLiveDrafts[options.fieldName];
  const currentLocalDraft = options.state.sourceDrafts[options.fieldName];
  const preserveLocalSourceDraft =
    options.documentEditingMode === "source"
    && typeof currentLocalDraft === "string"
    && typeof previousLiveDraft === "string"
    && currentLocalDraft !== previousLiveDraft;

  const nextState: SourceDraftState = {
    sourceDrafts: { ...options.state.sourceDrafts },
    sourceLiveDrafts: {
      ...options.state.sourceLiveDrafts,
      [options.fieldName]: nextDraft,
    },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };

  if (preserveLocalSourceDraft) {
    nextState.sourceLiveDrift[options.fieldName] = currentLocalDraft !== nextDraft;
    return nextState;
  }

  nextState.sourceDrafts[options.fieldName] = nextDraft;
  delete nextState.sourceLiveDrift[options.fieldName];
  delete nextState.sourceErrors[options.fieldName];
  return nextState;
}

export function updateSourceDraftState(options: {
  fieldName: string;
  raw: string;
  state: SourceDraftState;
}): SourceDraftState {
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: options.raw,
    },
    sourceLiveDrafts: { ...options.state.sourceLiveDrafts },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  try {
    JSON.parse(options.raw);
    delete nextState.sourceErrors[options.fieldName];
  } catch (err) {
    nextState.sourceErrors[options.fieldName] = err instanceof Error ? err.message : "Invalid JSON";
  }
  return nextState;
}

export function resetSourceDraftState(options: {
  fieldName: string;
  nextDraft: string;
  state: SourceDraftState;
}): SourceDraftState {
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: options.nextDraft,
    },
    sourceLiveDrafts: { ...options.state.sourceLiveDrafts },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  delete nextState.sourceErrors[options.fieldName];
  delete nextState.sourceLiveDrift[options.fieldName];
  return nextState;
}

export function commitSourceDraftState(options: {
  fieldName: string;
  parsed: unknown;
  state: SourceDraftState;
}): SourceDraftState {
  const normalized = normalizeSourceDocument(options.parsed);
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: normalized,
    },
    sourceLiveDrafts: {
      ...options.state.sourceLiveDrafts,
      [options.fieldName]: normalized,
    },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  delete nextState.sourceErrors[options.fieldName];
  delete nextState.sourceLiveDrift[options.fieldName];
  return nextState;
}

export function buildVersionCompareState(options: {
  leftVersion: EntryVersion;
  rightVersion: EntryVersion;
  visibleFields: CollectionField[];
  focusedFieldName: string;
}): CompareState {
  return {
    compareFocusedField: options.focusedFieldName,
    reviewFields: [...options.visibleFields],
    reviewCompareMode: "versions",
    reviewStaticCompareSnapshot: null,
    reviewDraftCompareSide: "",
    reviewDraftCompareLabel: "",
    reviewLeftVersion: options.leftVersion,
    reviewRightVersion: options.rightVersion,
    reviewLeftLabel: `v${options.leftVersion.version}`,
    reviewRightLabel: `v${options.rightVersion.version}`,
  };
}

export function buildDraftLiveCompareState(options: {
  liveVersion: EntryVersion;
  draftSnapshot: EntryVersion;
  visibleFields: CollectionField[];
  focusedFieldName: string;
}): CompareState {
  return {
    compareFocusedField: options.focusedFieldName,
    reviewFields: [...options.visibleFields],
    reviewCompareMode: "draft_live",
    reviewStaticCompareSnapshot: options.liveVersion,
    reviewDraftCompareSide: "right",
    reviewDraftCompareLabel: "Current draft",
    reviewLeftVersion: options.liveVersion,
    reviewRightVersion: options.draftSnapshot,
    reviewLeftLabel: `Live v${options.liveVersion.version}`,
    reviewRightLabel: "Current draft",
  };
}

export function buildTranslationCompareState(options: {
  currentSnapshot: EntryVersion;
  targetSnapshot: EntryVersion;
  currentLocaleLabel: string;
  targetLocaleLabel: string;
  targetStatusLabel: string;
  visibleFields: CollectionField[];
  focusedFieldName: string;
  defaultLocale: string;
}): CompareState {
  const compareToBaseLocale = options.targetSnapshot.locale === options.defaultLocale && options.currentSnapshot.locale !== options.defaultLocale;
  return {
    compareFocusedField: options.focusedFieldName,
    reviewFields: [...options.visibleFields],
    reviewCompareMode: "translation",
    reviewStaticCompareSnapshot: options.targetSnapshot,
    reviewDraftCompareSide: compareToBaseLocale ? "right" : "left",
    reviewDraftCompareLabel: `${options.currentLocaleLabel} · Current draft`,
    reviewLeftVersion: compareToBaseLocale ? options.targetSnapshot : options.currentSnapshot,
    reviewRightVersion: compareToBaseLocale ? options.currentSnapshot : options.targetSnapshot,
    reviewLeftLabel: compareToBaseLocale
      ? `${options.targetLocaleLabel} · ${options.targetStatusLabel}`
      : `${options.currentLocaleLabel} · Current draft`,
    reviewRightLabel: compareToBaseLocale
      ? `${options.currentLocaleLabel} · Current draft`
      : `${options.targetLocaleLabel} · ${options.targetStatusLabel}`,
  };
}

export function syncLiveCompareState(options: {
  reviewCompareMode: "" | "draft_live" | "translation" | "versions";
  reviewDraftCompareSide: "" | "left" | "right";
  reviewDraftCompareLabel: string;
  reviewStaticCompareSnapshot: EntryVersion | null;
  draftSnapshot: EntryVersion | null;
  getLocaleLabel: (code: string) => string;
  translationStatusLabel: (statusValue: string) => string;
}): Pick<CompareState, "reviewLeftVersion" | "reviewRightVersion" | "reviewLeftLabel" | "reviewRightLabel"> | null {
  if (options.reviewCompareMode === "" || options.reviewDraftCompareSide === "" || !options.draftSnapshot || !options.reviewStaticCompareSnapshot) {
    return null;
  }
  if (options.reviewCompareMode === "draft_live") {
    return {
      reviewLeftVersion: options.reviewDraftCompareSide === "left" ? options.draftSnapshot : options.reviewStaticCompareSnapshot,
      reviewRightVersion: options.reviewDraftCompareSide === "right" ? options.draftSnapshot : options.reviewStaticCompareSnapshot,
      reviewLeftLabel: options.reviewDraftCompareSide === "left" ? options.reviewDraftCompareLabel : `Live v${options.reviewStaticCompareSnapshot.version}`,
      reviewRightLabel: options.reviewDraftCompareSide === "right" ? options.reviewDraftCompareLabel : `Live v${options.reviewStaticCompareSnapshot.version}`,
    };
  }
  if (options.reviewCompareMode === "translation") {
    const translationLabel = `${options.getLocaleLabel(options.reviewStaticCompareSnapshot.locale)} · ${options.translationStatusLabel(options.reviewStaticCompareSnapshot.status)}`;
    return {
      reviewLeftVersion: options.reviewDraftCompareSide === "left" ? options.draftSnapshot : options.reviewStaticCompareSnapshot,
      reviewRightVersion: options.reviewDraftCompareSide === "right" ? options.draftSnapshot : options.reviewStaticCompareSnapshot,
      reviewLeftLabel: options.reviewDraftCompareSide === "left" ? options.reviewDraftCompareLabel : translationLabel,
      reviewRightLabel: options.reviewDraftCompareSide === "right" ? options.reviewDraftCompareLabel : translationLabel,
    };
  }
  return null;
}
