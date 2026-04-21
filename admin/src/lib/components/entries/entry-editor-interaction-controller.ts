import { navigate } from "$lib/router";
import { toast } from "$lib/stores/toast.svelte";
import { ApiError } from "$lib/api/client";
import { contentApi, type Entry, type EntryReviewState, type ReviewThread, type ReviewThreadAnchor, type TranslationInfo } from "$lib/api/content";
import type { DocumentSessionState, EntryLease, SaveConflictError } from "$lib/api/collaboration";
import type { CollectionField } from "$lib/api/spaces";
import type { ReviewThreadTargetSummary } from "$lib/api/content";
import type { FieldAccessLevel } from "$lib/api/permissions";
import {
  buildReviewSuggestionApplication,
  canApplyReviewSuggestion as isReviewSuggestionApplicable,
  commitSourceDraftState,
  nextApplicableSuggestionThreadForField as selectNextApplicableSuggestionThreadForField,
  type ReviewSuggestionApplication,
  resetSourceDraftState,
  reviewThreadById as findReviewThreadById,
  reviewThreadFilterForThread,
  syncSourceDraftState,
  updateSourceDraftState,
} from "$lib/components/entries/entry-editor-interaction-utils";
import { buildSourceDraftMaps } from "$lib/components/entries/entry-editor-source-utils";
import {
  documentStoredValue,
  documentValueSnapshot,
  handleEntrySaveConflict,
  mergeDocumentCollaborationFieldState,
} from "$lib/components/entries/entry-editor-persistence-utils";
import { buildSavedEntryEditorState } from "$lib/components/entries/entry-editor-entry-state-utils";
import { openTranslationComparePickerLocale, toggleSelectedId } from "$lib/components/entries/entry-editor-action-utils";
import { reviewThreadFilterHintForTarget } from "$lib/components/entries/entry-editor-navigation-utils";
import { reviewRecoverySummaryLabel as describeReviewRecoverySummary, firstVisibleBlockingCompareField as readFirstVisibleBlockingCompareField, preferredCompareField as resolvePreferredCompareField, reviewSuggestionKind as readReviewSuggestionKind } from "$lib/components/entries/entry-editor-review-utils";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
import {
  clearDocumentSessionError,
  withAppliedDocumentSessionState,
  withDismissedPendingDocumentSessionState,
} from "$lib/components/entries/entry-editor-document-session-utils";

type WorkspacePreset = EntryEditorWorkspacePreset;
type CommentMode = "inherit" | "disabled" | "open" | "closed";

type InteractionControllerOptions = {
  getSpaceSlug: () => string;
  getCollectionName: () => string;
  getEntryId: () => string;
  getIsNew: () => boolean;
  getEntry: () => Entry | null;
  setEntry: (entry: Entry | null) => void;
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getVisibleFields: () => CollectionField[];
  getDocumentFields: () => CollectionField[];
  getDocumentEditingMode: () => "visual" | "source";
  setDocumentEditingModeState: (mode: "visual" | "source") => void;
  getFieldAccessLevel: (field: CollectionField) => FieldAccessLevel;
  getFormData: () => Record<string, unknown>;
  setFormData: (data: Record<string, unknown>) => void;
  setField: (name: string, value: unknown) => void;
  getSourceDraftState: () => {
    drafts: Record<string, string>;
    liveDrafts: Record<string, string>;
    errors: Record<string, string>;
    liveDrift: Record<string, boolean>;
  };
  setSourceDraftState: (state: {
    drafts: Record<string, string>;
    liveDrafts: Record<string, string>;
    errors: Record<string, string>;
    liveDrift: Record<string, boolean>;
  }) => void;
  sourceLiveDraftValue: (field: CollectionField) => string;
  sourceDraftValue: (field: CollectionField) => string;
  sourceDraftDirty: (field: CollectionField) => boolean;
  sourceDraftNeedsRecovery: (field: CollectionField) => boolean;
  readySourceFields: () => CollectionField[];
  writableSourceFields: () => CollectionField[];
  currentDraftReviewSnapshot: () => { locale: string } | null;
  getReviewThreads: () => ReviewThread[];
  setReviewThreads: (threads: ReviewThread[]) => void;
  getOpenSuggestionThreads: () => ReviewThread[];
  getNextApplicableSuggestionThread: () => ReviewThread | null;
  getSelectedReviewField: () => string;
  setSelectedReviewField: (fieldName: string) => void;
  getFocusedReviewThreadId: () => string;
  setFocusedReviewThreadId: (threadId: string) => void;
  getReviewThreadFilterHint: () => "all" | "pending_suggestions" | "applied_suggestions" | "comments";
  setReviewThreadFilterHint: (filter: "all" | "pending_suggestions" | "applied_suggestions" | "comments") => void;
  getCompareFocusedField: () => string;
  setCompareFocusedField: (fieldName: string) => void;
  getHighlightedField: () => string;
  setHighlightedField: (fieldName: string) => void;
  getFieldHighlightTimer: () => ReturnType<typeof setTimeout> | undefined;
  setFieldHighlightTimer: (timer: ReturnType<typeof setTimeout> | undefined) => void;
  getDocumentReviewFocus: () => Record<string, { from: number; to: number; requestKey: string } | null>;
  setDocumentReviewFocus: (next: Record<string, { from: number; to: number; requestKey: string } | null>) => void;
  getDocumentReviewSelections: () => Record<string, { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null>;
  setDocumentReviewSelections: (next: Record<string, { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null>) => void;
  getDocumentSuggestionApplications: () => Record<string, ReviewSuggestionApplication | null>;
  setDocumentSuggestionApplications: (next: Record<string, ReviewSuggestionApplication | null>) => void;
  getDocumentAcceptSuggestionRequests: () => Record<string, { threadId: string; requestKey: string } | null>;
  setDocumentAcceptSuggestionRequests: (next: Record<string, { threadId: string; requestKey: string } | null>) => void;
  getDocumentRejectSuggestionRequests: () => Record<string, { threadId: string; requestKey: string } | null>;
  setDocumentRejectSuggestionRequests: (next: Record<string, { threadId: string; requestKey: string } | null>) => void;
  touchDocumentPresenceField: (fieldName: string) => void;
  applyWorkspacePreset: (preset: WorkspacePreset) => void;
  getWorkspacePreset: () => WorkspacePreset;
  setRightRailOpen: (open: boolean) => void;
  getEmphasizedCompareFields: () => string[];
  getRelationPickerFieldDefinition: () => CollectionField | null;
  getRelationPickerField: () => string;
  relationAllowsMultiple: (field: CollectionField) => boolean;
  setRelationPickerOpen: (open: boolean) => void;
  setRelationPickerField: (fieldName: string) => void;
  setRelationPickerTarget: (target: string) => void;
  setAssetPickerOpen: (open: boolean) => void;
  getAssetPickerField: () => string;
  setAssetPickerField: (fieldName: string) => void;
  setCommentMode: (mode: CommentMode) => void;
  setScheduledAt: (value: string) => void;
  setShowTranslateDialog: (open: boolean) => void;
  setTranslateTargetLocale: (locale: string) => void;
  getBaseLocaleTranslation: () => TranslationInfo | null;
  getCompareableTranslations: () => TranslationInfo[];
  getCurrentLocaleValue: () => string;
  setShowSideBySide: (open: boolean) => void;
  setSideBySideLocale: (locale: string) => void;
  setReviewLayout: (layout: "side-by-side" | "stacked") => void;
  openVersionCompare: (leftVersion: number, rightVersion: number) => Promise<void>;
  openDraftToLiveCompare: (fieldName?: string) => Promise<void>;
  openTranslationCompare: (locale: string) => Promise<void>;
  reloadReviewState: (entryId: string) => Promise<void>;
  getCanReviewEntries: () => boolean;
  getCanResolveReviewThreads: () => boolean;
  getCanEditCurrentEntry: () => boolean;
  getCanUseSourceMode: () => boolean;
  getCanApproveEntries: () => boolean;
  getReviewState: () => EntryReviewState | null;
  setReviewDecisionNote: (note: string) => void;
  setPendingReviewDecision: (status: EntryReviewState["status"] | null) => void;
  setShowReviewDecisionDialog: (open: boolean) => void;
  setShowSharedDraftResetDialog?: (open: boolean) => void;
  setSharedDraftResetTargetField?: (field: CollectionField | null) => void;
  getLatestChangesRequestedDecisionNote: () => string;
  getOpenReviewTargets: () => NonNullable<EntryReviewState["open_thread_targets"]>;
  fieldDefinition: (fieldName: string) => CollectionField | null;
  getHasLiveBaseline: () => boolean;
  getAppliedSuggestionBlockerCount: () => number;
  getSelectedReviewerIds: () => string[];
  setSelectedReviewerIds: (ids: string[]) => void;
  setShowReviewerDialog?: (open: boolean) => void;
  getReviewStateAssignees: () => { user_id: string }[];
  buildSavedEntryState: (saved: Entry) => {
    formData: Record<string, unknown>;
    status: string;
    commentMode: CommentMode;
    currentLocale: string;
    scheduledAt: string;
    reviewState: EntryReviewState | null;
    lastSavedData: string;
  };
  syncLeaseStateFromEntry: (entry: Entry | null) => void;
  setLastSavedData: (snapshot: string) => void;
  setStaleConflict: (conflict: SaveConflictError | null) => void;
  documentSessionMaps: () => {
    states: Record<string, DocumentSessionState | null>;
    pendingStates: Record<string, DocumentSessionState | null>;
    loading: Record<string, boolean>;
    saving: Record<string, boolean>;
    syncErrors: Record<string, string>;
    syncedSnapshots: Record<string, string>;
    loadTokens: Record<string, string>;
  };
  applyDocumentSessionMaps: (maps: ReturnType<InteractionControllerOptions["documentSessionMaps"]>) => void;
  documentFieldLocale: (field: CollectionField) => string;
  entryDocumentFieldSnapshot: (fieldName: string) => string;
  pendingDocumentSessionStateForField: (fieldName: string) => DocumentSessionState | null;
  documentSessionStateForField: (fieldName: string) => DocumentSessionState | null;
  mergeDocumentCollaborationFieldStateEntry: (params: {
    entry: Entry | null;
    field: CollectionField;
    locale: string;
    state: DocumentSessionState;
    entryDocumentSnapshot: string;
  }) => Entry | null;
  setReviewStateFromConflict: (state: EntryReviewState | null) => void;
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  setReviewThreadReloadNonce: (updater: (value: number) => number) => void;
  reviewTargetSummaryFromTargets: (targets: ReviewThreadTargetSummary[] | undefined) => string;
  loadEntryForReload?: (requestKey: string) => Promise<void>;
  inspectLeaseForReload?: () => Promise<void>;
  setLoadRequestedKey?: (key: string) => void;
};

export function createEntryEditorInteractionController(options: InteractionControllerOptions) {
  function syncSourceDraft(fieldName: string, value: unknown) {
    const state = options.getSourceDraftState();
    const nextState = syncSourceDraftState({
      fieldName,
      value,
      documentEditingMode: options.getDocumentEditingMode(),
      state: {
        sourceDrafts: state.drafts,
        sourceLiveDrafts: state.liveDrafts,
        sourceErrors: state.errors,
        sourceLiveDrift: state.liveDrift,
      },
    });
    options.setSourceDraftState({
      drafts: nextState.sourceDrafts,
      liveDrafts: nextState.sourceLiveDrafts,
      errors: nextState.sourceErrors,
      liveDrift: nextState.sourceLiveDrift,
    });
  }

  function setDocumentField(field: CollectionField, value: unknown, config?: { skipSharedDraftSave?: boolean }) {
    if (options.getFieldAccessLevel(field) !== "write") return;
    const stored = documentStoredValue(field, value);
    options.setField(field.name, stored);
  }

  function updateDocumentReviewSelection(field: CollectionField, anchor: ReviewThreadAnchor | null) {
    options.touchDocumentPresenceField(field.name);
    const locale = field.localized ? options.getCurrentLocale() || options.getDefaultLocale() : "";
    const current = options.getDocumentReviewSelections()[field.name] ?? null;
    const nextSelection = anchor ? { field_name: field.name, locale: locale || undefined, anchor } : null;
    if (
      current?.field_name === nextSelection?.field_name &&
      (current?.locale ?? "") === (nextSelection?.locale ?? "") &&
      (current?.anchor?.kind ?? "") === (nextSelection?.anchor?.kind ?? "") &&
      (current?.anchor?.from ?? -1) === (nextSelection?.anchor?.from ?? -1) &&
      (current?.anchor?.to ?? -1) === (nextSelection?.anchor?.to ?? -1) &&
      (current?.anchor?.quote ?? "") === (nextSelection?.anchor?.quote ?? "")
    ) {
      return;
    }
    options.setDocumentReviewSelections({
      ...options.getDocumentReviewSelections(),
      [field.name]: nextSelection,
    });
  }

  function clearDocumentReviewSelection(fieldName: string) {
    if (!options.getDocumentReviewSelections()[fieldName]) {
      return;
    }
    options.setDocumentReviewSelections({
      ...options.getDocumentReviewSelections(),
      [fieldName]: null,
    });
  }

  function clearFieldReviewFocus() {
    options.setSelectedReviewField("");
    options.setFocusedReviewThreadId("");
    options.setReviewThreadFilterHint("all");
  }

  function highlightField(fieldName: string) {
    options.setHighlightedField(fieldName);
    const existing = options.getFieldHighlightTimer();
    if (existing) {
      clearTimeout(existing);
    }
    const timer = setTimeout(() => {
      if (options.getHighlightedField() === fieldName) {
        options.setHighlightedField("");
      }
    }, 2200);
    options.setFieldHighlightTimer(timer);
  }

  function openFieldReview(fieldName: string) {
    options.touchDocumentPresenceField(fieldName);
    options.setSelectedReviewField(fieldName);
    options.setFocusedReviewThreadId("");
    options.setReviewThreadFilterHint("all");
    options.setCompareFocusedField(fieldName);
    options.setRightRailOpen(true);
    if (options.getWorkspacePreset() === "fullscreen") {
      options.applyWorkspacePreset("write");
    }
  }

  function focusComparedField(fieldName: string, mode: "focus" | "review" = "focus") {
    options.touchDocumentPresenceField(fieldName);
    options.setCompareFocusedField(fieldName);
    highlightField(fieldName);
    if (mode === "review") {
      openFieldReview(fieldName);
    }
    requestAnimationFrame(() => {
      document.getElementById(`field-section-${fieldName}`)?.scrollIntoView({
        behavior: "smooth",
        block: "center",
      });
    });
  }

  function focusReviewThread(thread: ReviewThread) {
    options.setFocusedReviewThreadId(thread.id);
    const nextFilter = reviewThreadFilterForThread(thread);
    options.setReviewThreadFilterHint(nextFilter);
    if (!thread.field_name) {
      clearFieldReviewFocus();
      options.setReviewThreadFilterHint(nextFilter);
      options.setFocusedReviewThreadId(thread.id);
      options.setRightRailOpen(true);
      return;
    }
    focusComparedField(thread.field_name, "review");
    options.touchDocumentPresenceField(thread.field_name);
    options.setReviewThreadFilterHint(nextFilter);
    if (thread.anchor) {
      if (options.getDocumentEditingMode() !== "visual") {
        setDocumentEditingMode("visual");
      }
      options.setDocumentReviewFocus({
        ...options.getDocumentReviewFocus(),
        [thread.field_name]: {
          from: thread.anchor.from,
          to: thread.anchor.to,
          requestKey: `${thread.id}:${thread.updated_at}`,
        },
      });
    }
  }

  function canApplyReviewSuggestion(thread: ReviewThread): boolean {
    return isReviewSuggestionApplicable({
      thread,
      field: options.getVisibleFields().find((item) => item.name === thread.field_name) ?? null,
      fieldAccessLevel: options.getFieldAccessLevel,
      isDocumentField: (field) => field.type === "document",
      currentLocale: options.getCurrentLocale(),
    });
  }

  function isTextSuggestion(thread: ReviewThread): boolean {
    const kind = readReviewSuggestionKind(thread);
    return kind === "insert" || kind === "delete" || kind === "replace";
  }

  function applyReviewSuggestion(thread: ReviewThread, resolveAfterApply = false) {
    if (!thread.field_name) return;
    if (!canApplyReviewSuggestion(thread)) {
      toast.error("You cannot apply this suggestion in the current editing context.");
      return;
    }
    focusReviewThread(thread);
    if (options.getDocumentEditingMode() !== "visual") {
      setDocumentEditingMode("visual");
    }

    // Text suggestions (insert/delete/replace) are materialized as marks.
    // Accept them by operating on marks directly.
    if (isTextSuggestion(thread)) {
      const requestKey = `${thread.id}:${thread.updated_at}:mark-accept`;
      options.setDocumentAcceptSuggestionRequests({
        ...options.getDocumentAcceptSuggestionRequests(),
        [thread.field_name]: { threadId: thread.id, requestKey },
      });
      // Persist the applied state after mark operations complete
      void persistAppliedSuggestion(thread.id, resolveAfterApply);
      return;
    }

    // Format suggestions use the existing replacement-based flow
    const nextApplication = buildReviewSuggestionApplication(thread, resolveAfterApply);
    if (!nextApplication) return;
    options.setDocumentSuggestionApplications({
      ...options.getDocumentSuggestionApplications(),
      [thread.field_name]: nextApplication,
    });
  }

  function reviewThreadById(threadId: string): ReviewThread | null {
    return findReviewThreadById(options.getReviewThreads(), threadId);
  }

  function nextApplicableSuggestionThreadForField(fieldName: string): ReviewThread | null {
    return selectNextApplicableSuggestionThreadForField(options.getOpenSuggestionThreads(), fieldName);
  }

  function applyReviewSuggestionById(threadId: string, resolveAfterApply = false) {
    const thread = reviewThreadById(threadId);
    if (!thread) {
      toast.error("The selected review thread could not be found.");
      return;
    }
    applyReviewSuggestion(thread, resolveAfterApply);
  }

  function applyNextSuggestionForField(fieldName: string, resolveAfterApply = false) {
    const thread = nextApplicableSuggestionThreadForField(fieldName);
    if (!thread) {
      toast.error("No applicable open suggestions are available for this field.");
      return;
    }
    applyReviewSuggestion(thread, resolveAfterApply);
  }

  function applyNextReviewSuggestion() {
    const thread = options.getNextApplicableSuggestionThread();
    if (!thread) {
      toast.error("No applicable open suggestions are available in this editor context.");
      return;
    }
    applyReviewSuggestion(thread);
  }

  function applyAndResolveReviewSuggestion(thread: ReviewThread) {
    applyReviewSuggestion(thread, true);
  }

  function handleDocumentReviewAnchorClick(fieldName: string, threadId: string) {
    options.touchDocumentPresenceField(fieldName);
    const thread = reviewThreadById(threadId);
    if (thread?.field_name === fieldName) {
      focusReviewThread(thread);
      return;
    }
    openFieldReview(fieldName);
  }

  async function persistAppliedSuggestion(threadId: string, resolveAfterApply = false) {
    const spaceSlug = options.getSpaceSlug();
    const entryId = options.getEntryId();
    if (!spaceSlug || !entryId) return;
    try {
      const res = await contentApi.updateReviewThread(spaceSlug, options.getCollectionName(), entryId, threadId, {
        suggestion_applied: true,
        ...(resolveAfterApply ? { status: "resolved" as const } : {}),
      });
      options.setReviewThreads(options.getReviewThreads().map((thread) => (thread.id === threadId ? res.thread : thread)));
      options.setReviewThreadReloadNonce((value) => value + 1);
      if (!options.getIsNew() && entryId) {
        void options.reloadReviewState(entryId);
      }
      toast.success(resolveAfterApply
        ? "Suggestion applied and thread resolved. Save when you’re ready."
        : "Suggestion applied to the draft. Save when you’re ready.");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Suggestion was applied locally, but review state could not be updated.");
      options.setReviewThreadReloadNonce((value) => value + 1);
    }
  }

  async function updateReviewThread(threadId: string, payload: Partial<Pick<ReviewThread, "status">> & { suggestion_applied?: boolean }, messages: {
    success: string;
    fallback: string;
  }) {
    const spaceSlug = options.getSpaceSlug();
    const entryId = options.getEntryId();
    if (!spaceSlug || !entryId) return;
    try {
      const res = await contentApi.updateReviewThread(
        spaceSlug,
        options.getCollectionName(),
        entryId,
        threadId,
        payload,
      );
      options.setReviewThreads(
        options.getReviewThreads().map((thread) => (thread.id === threadId ? res.thread : thread)),
      );
      options.setReviewThreadReloadNonce((value) => value + 1);
      if (!options.getIsNew() && entryId) {
        void options.reloadReviewState(entryId);
      }
      toast.success(messages.success);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : messages.fallback);
      options.setReviewThreadReloadNonce((value) => value + 1);
    }
  }

  async function resolveReviewThread(threadId: string) {
    await updateReviewThread(
      threadId,
      { status: "resolved" },
      {
        success: "Review thread resolved.",
        fallback: "Failed to resolve review thread.",
      },
    );
  }

  async function reopenReviewThread(threadId: string) {
    await updateReviewThread(
      threadId,
      { status: "open" },
      {
        success: "Review thread reopened.",
        fallback: "Failed to reopen review thread.",
      },
    );
  }

  async function rejectReviewSuggestion(threadId: string) {
    // For text suggestions materialized as marks, reject via mark operations
    const thread = reviewThreadById(threadId);
    if (thread?.field_name && isTextSuggestion(thread)) {
      const requestKey = `${thread.id}:${thread.updated_at}:mark-reject`;
      options.setDocumentRejectSuggestionRequests({
        ...options.getDocumentRejectSuggestionRequests(),
        [thread.field_name]: { threadId: thread.id, requestKey },
      });
    }
    await updateReviewThread(
      threadId,
      { status: "resolved" },
      {
        success: "Suggestion rejected and thread resolved.",
        fallback: "Failed to reject suggestion.",
      },
    );
  }

  async function markSuggestionPending(threadId: string) {
    await updateReviewThread(
      threadId,
      { suggestion_applied: false },
      {
        success: "Suggestion moved back to pending.",
        fallback: "Failed to move suggestion back to pending.",
      },
    );
  }

  function handleSuggestionApplyResult(fieldName: string, result: { requestKey: string; success: boolean; message?: string }) {
    const pendingApplication = options.getDocumentSuggestionApplications()[fieldName] ?? null;
    options.setDocumentSuggestionApplications({
      ...options.getDocumentSuggestionApplications(),
      [fieldName]: null,
    });
    if (!result.success) {
      toast.error(result.message ?? "Failed to apply suggestion.");
      return;
    }
    if (!options.getSpaceSlug() || !options.getEntryId() || !pendingApplication?.threadId) {
      toast.success("Suggestion applied to the draft. Save when you’re ready.");
      return;
    }
    void persistAppliedSuggestion(pendingApplication.threadId, Boolean(pendingApplication.resolveAfterApply));
  }

  function setDocumentEditingMode(nextMode: "visual" | "source") {
    if (nextMode === "source" && options.getDocumentEditingMode() !== "source") {
      const nextMaps = buildSourceDraftMaps(options.getDocumentFields(), options.getFormData());
      options.setSourceDraftState({
        drafts: nextMaps.drafts,
        liveDrafts: nextMaps.liveDrafts,
        errors: {},
        liveDrift: {},
      });
    }
    options.setDocumentEditingModeState(nextMode);
  }

  function updateSourceDraft(field: CollectionField, raw: string) {
    const state = options.getSourceDraftState();
    const nextState = updateSourceDraftState({
      fieldName: field.name,
      raw,
      state: {
        sourceDrafts: state.drafts,
        sourceLiveDrafts: state.liveDrafts,
        sourceErrors: state.errors,
        sourceLiveDrift: state.liveDrift,
      },
    });
    options.setSourceDraftState({
      drafts: nextState.sourceDrafts,
      liveDrafts: state.liveDrafts,
      errors: nextState.sourceErrors,
      liveDrift: state.liveDrift,
    });
  }

  function resetSourceDraftToLive(field: CollectionField) {
    const state = options.getSourceDraftState();
    const nextState = resetSourceDraftState({
      fieldName: field.name,
      nextDraft: options.sourceLiveDraftValue(field),
      state: {
        sourceDrafts: state.drafts,
        sourceLiveDrafts: state.liveDrafts,
        sourceErrors: state.errors,
        sourceLiveDrift: state.liveDrift,
      },
    });
    options.setSourceDraftState({
      drafts: nextState.sourceDrafts,
      liveDrafts: state.liveDrafts,
      errors: nextState.sourceErrors,
      liveDrift: nextState.sourceLiveDrift,
    });
  }

  function commitSourceDraft(field: CollectionField, config?: { silent?: boolean }) {
    if (options.getFieldAccessLevel(field) !== "write") return;
    const raw = options.sourceDraftValue(field);
    const state = options.getSourceDraftState();
    try {
      const parsed = JSON.parse(raw);
      setDocumentField(field, parsed);
      const nextState = commitSourceDraftState({
        fieldName: field.name,
        parsed,
        state: {
          sourceDrafts: state.drafts,
          sourceLiveDrafts: state.liveDrafts,
          sourceErrors: state.errors,
          sourceLiveDrift: state.liveDrift,
        },
      });
      options.setSourceDraftState({
        drafts: nextState.sourceDrafts,
        liveDrafts: nextState.sourceLiveDrafts,
        errors: nextState.sourceErrors,
        liveDrift: nextState.sourceLiveDrift,
      });
      if (!config?.silent) {
        toast.success(`Committed ${field.label} source changes to the live draft.`);
      }
    } catch (err) {
      options.setSourceDraftState({
        drafts: state.drafts,
        liveDrafts: state.liveDrafts,
        errors: {
          ...state.errors,
          [field.name]: err instanceof Error ? err.message : "Invalid JSON",
        },
        liveDrift: state.liveDrift,
      });
      if (!config?.silent) {
        toast.error(`Fix the JSON in ${field.label} before committing it to the live draft.`);
      }
    }
  }

  function commitReadySourceDrafts() {
    const fields = options.readySourceFields();
    if (fields.length === 0) {
      toast.error("No valid source changes are ready to commit.");
      return;
    }
    for (const field of fields) {
      commitSourceDraft(field, { silent: true });
    }
    toast.success(`Committed ${fields.length} source document ${fields.length === 1 ? "field" : "fields"} to the live draft.`);
  }

  function resetAllSourceDraftsToLive() {
    const state = options.getSourceDraftState();
    const fields = options.writableSourceFields().filter((field) =>
      options.sourceDraftDirty(field) || Boolean(state.errors[field.name]) || options.sourceDraftNeedsRecovery(field),
    );
    if (fields.length === 0) {
      toast.success("Source workspace is already aligned with the live draft.");
      return;
    }
    for (const field of fields) {
      resetSourceDraftToLive(field);
    }
    toast.success("Reset local source edits back to the current live draft.");
  }

  async function maybeOpenRequestedTranslationCompare(locale: string, openTranslationCompare: (locale: string) => Promise<void>) {
    if (!locale) return;
    if (!options.getCurrentLocale()) {
      // noop, just continue
    }
    if (locale === options.getCurrentLocale()) return;
    await openTranslationCompare(locale);
  }

  function openReviewDecisionDialog(nextStatus: EntryReviewState["status"]) {
    options.setPendingReviewDecision(nextStatus);
    options.setReviewDecisionNote("");
    options.setShowReviewDecisionDialog(true);
  }

  function closeReviewDecisionDialog() {
    options.setShowReviewDecisionDialog(false);
    options.setPendingReviewDecision(null);
    options.setReviewDecisionNote("");
  }

  function firstVisibleBlockingCompareField(): string {
    return readFirstVisibleBlockingCompareField(options.getEmphasizedCompareFields(), options.getVisibleFields());
  }

  function preferredCompareField(focusFieldName = ""): string {
    return resolvePreferredCompareField({
      focusFieldName,
      compareFocusedField: options.getCompareFocusedField(),
      selectedReviewField: options.getSelectedReviewField(),
      emphasizedCompareFields: options.getEmphasizedCompareFields(),
      visibleFields: options.getVisibleFields(),
    });
  }

  function focusFirstCompareBlocker(mode: "focus" | "review" = "focus") {
    const fieldName = firstVisibleBlockingCompareField();
    if (!fieldName) return;
    focusComparedField(fieldName, mode);
  }

  function openFocusedCompareReview() {
    const emphasizedCompareFields = options.getEmphasizedCompareFields();
    const fieldName = options.getCompareFocusedField();
    if (fieldName && emphasizedCompareFields.includes(fieldName)) {
      focusComparedField(fieldName, "review");
      return;
    }
    focusFirstCompareBlocker("review");
  }

  function openFocusedReviewThread() {
    const focusedThread = options.getFocusedReviewThreadId()
      ? options.getReviewThreads().find((thread) => thread.id === options.getFocusedReviewThreadId())
      : null;
    if (!focusedThread) {
      openFocusedCompareReview();
      return;
    }
    focusReviewThread(focusedThread);
  }

  function reviewRecoverySummaryLabel(): string {
    return describeReviewRecoverySummary({
      openReviewTargets: options.getOpenReviewTargets(),
      fieldDefinition: options.fieldDefinition,
      latestChangesRequestedNote: options.getReviewState()?.status === "changes_requested"
        ? (options.getLatestChangesRequestedDecisionNote() || "Work through the requested changes and send the draft back for review when it is ready.")
        : "",
      hasLiveBaseline: options.getHasLiveBaseline(),
      appliedSuggestionBlockerCount: options.getAppliedSuggestionBlockerCount(),
    });
  }

  function openReviewerDialog() {
    options.setSelectedReviewerIds(options.getReviewStateAssignees().map((assignee) => assignee.user_id));
    options.setShowReviewerDialog?.(true);
  }

  function closeSharedDraftResetDialog(
    setOpen?: (open: boolean) => void,
    setTarget?: (field: CollectionField | null) => void,
  ) {
    (options.setShowSharedDraftResetDialog ?? setOpen)?.(false);
    (options.setSharedDraftResetTargetField ?? setTarget)?.(null);
  }

  function handleAssetPickerSelection(assetId: string) {
    options.setField(options.getAssetPickerField(), assetId);
    options.setAssetPickerOpen(false);
  }

  function handleRelationPickerSelection(ids: string[]) {
    const field = options.getRelationPickerFieldDefinition();
    if (!field) return;
    options.setField(options.getRelationPickerField(), options.relationAllowsMultiple(field) ? ids : (ids[0] ?? ""));
  }

  function openTranslationComparePicker() {
    options.setShowSideBySide(true);
    options.setSideBySideLocale(
      openTranslationComparePickerLocale(options.getBaseLocaleTranslation(), options.getCurrentLocaleValue(), options.getCompareableTranslations()),
    );
  }

  function toggleReviewerSelection(userId: string, checked: boolean) {
    options.setSelectedReviewerIds(toggleSelectedId(
      options.getSelectedReviewerIds(),
      userId,
      checked,
    ));
  }

  function applySavedEntry(saved: Entry) {
    options.setEntry(saved);
    const savedState = options.buildSavedEntryState(saved);
    options.setFormData(savedState.formData);
    options.setSelectedReviewerIds([]);
    options.syncLeaseStateFromEntry(saved);
    options.setLastSavedData(savedState.lastSavedData);
    options.setStaleConflict(null);
    options.setSourceDraftState({
      drafts: {},
      liveDrafts: {},
      errors: {},
      liveDrift: {},
    });
  }

  function applyDocumentSessionState(field: CollectionField, state: DocumentSessionState) {
    const stored = documentStoredValue(field, state.document);
    options.setFormData({
      ...options.getFormData(),
      [field.name]: stored,
    });
    syncSourceDraft(field.name, stored);
    options.applyDocumentSessionMaps(
      clearDocumentSessionError(
        withAppliedDocumentSessionState(options.documentSessionMaps(), field.name, state, documentValueSnapshot(stored)),
        field.name,
      ),
    );
    options.setEntry(
      options.mergeDocumentCollaborationFieldStateEntry({
        entry: options.getEntry(),
        field,
        locale: options.documentFieldLocale(field) || "",
        state,
        entryDocumentSnapshot: options.entryDocumentFieldSnapshot(field.name),
      }),
    );
  }

  function requestSharedDraftReset(field: CollectionField) {
    options.setSharedDraftResetTargetField?.(field);
    options.setShowSharedDraftResetDialog?.(true);
  }

  function acceptRemoteDocumentSession(field: CollectionField) {
    const pending = options.pendingDocumentSessionStateForField(field.name);
    if (!pending) return;
    applyDocumentSessionState(field, pending);
  }

  function dismissRemoteDocumentSession(fieldName: string) {
    options.applyDocumentSessionMaps(withDismissedPendingDocumentSessionState(options.documentSessionMaps(), fieldName));
  }

  function handleSaveError(err: unknown, fallback = "Save failed") {
    let staleConflict: SaveConflictError | null = null;
    if (err instanceof ApiError && err.status === 409 && (err.data as { code?: string }).code === "stale_version") {
      staleConflict = ((err.data as { conflict?: SaveConflictError }).conflict ?? null);
      options.setStaleConflict(staleConflict);
    }
    if (handleEntrySaveConflict({
      err,
      reviewState: options.getReviewState(),
      workspacePreset: options.getWorkspacePreset(),
      reviewTargetSummaryFromTargets: options.reviewTargetSummaryFromTargets,
      applyWorkspacePreset: options.applyWorkspacePreset,
      focusComparedField,
      setReviewState: options.setReviewStateFromConflict,
      setLeaseBlockedBy: options.setLeaseBlockedBy,
      setCurrentLease: options.setCurrentLease,
      setRightRailOpen: options.setRightRailOpen,
      setFocusedReviewThreadId: options.setFocusedReviewThreadId,
      setReviewThreadFilterHint: options.setReviewThreadFilterHint,
      toastError: (message) => toast.error(message),
    })) {
      return;
    }
    toast.error(err instanceof Error ? err.message : fallback);
  }

  async function reloadFromServer() {
    const requestKey = options.getSpaceSlug() && options.getCollectionName()
      ? `${options.getSpaceSlug()}:${options.getCollectionName()}:${options.getEntryId()}`
      : "";
    if (!requestKey) return;
    options.setLoadRequestedKey?.(requestKey);
    await options.loadEntryForReload?.(requestKey);
    await options.inspectLeaseForReload?.();
  }

  function promptCreateTranslation(locale: string) {
    options.setTranslateTargetLocale(locale);
    options.setShowTranslateDialog(true);
  }

  function openDocumentCollabFieldState(fieldName: string) {
    focusComparedField(fieldName, "focus");
    options.setRightRailOpen(true);
  }

  function touchDocumentPresenceField(fieldName: string) {
    if (!options.getDocumentFields().some((field) => field.name === fieldName)) return;
    options.touchDocumentPresenceField(fieldName);
  }

  function focusReviewTarget(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]) {
    const nextFilter = reviewThreadFilterHintForTarget(target);
    options.setReviewThreadFilterHint(nextFilter);
    if (target.field_name?.trim()) {
      focusComparedField(target.field_name, "review");
      options.setReviewThreadFilterHint(nextFilter);
      if (target.anchor_from && target.anchor_to) {
        if (options.getDocumentEditingMode() !== "visual") {
          setDocumentEditingMode("visual");
        }
        options.setDocumentReviewFocus({
          ...options.getDocumentReviewFocus(),
          [target.field_name]: {
            from: target.anchor_from,
            to: target.anchor_to,
            requestKey: `blocker:${target.field_name}:${target.anchor_from}:${target.anchor_to}:${target.locale ?? ""}`,
          },
        });
      }
      return;
    }
    options.setSelectedReviewField("");
    options.setReviewThreadFilterHint(nextFilter);
    options.setRightRailOpen(true);
    if (options.getWorkspacePreset() === "fullscreen") {
      options.applyWorkspacePreset("write");
    }
  }

  function moveFieldReviewAnchor(fieldName: string, offset: -1 | 1, fieldAnchoredOpenThreads: (fieldName: string) => ReviewThread[], activeAnchoredReviewThreadIndex: (fieldName: string) => number) {
    const threads = fieldAnchoredOpenThreads(fieldName);
    if (threads.length === 0) return;
    const currentIndex = activeAnchoredReviewThreadIndex(fieldName);
    const nextIndex = currentIndex < 0 ? 0 : (currentIndex + offset + threads.length) % threads.length;
    focusReviewThread(threads[nextIndex]);
  }

  function handleLocaleSwitcherSelection(locale: string) {
    const translation = (options.getEntry()?.translations ?? []).find((item) => item.locale === locale);
    if (translation) {
      navigate(`/content/${options.getCollectionName()}/${translation.entry_id}`);
      return;
    }
    promptCreateTranslation(locale);
  }

  function handleLeftRailLocaleSelection(locale: string) {
    if (locale === options.getCurrentLocaleValue()) return;
    handleLocaleSwitcherSelection(locale);
  }

  function clearActiveReviewSelection() {
    if (options.getSelectedReviewField()) {
      clearDocumentReviewSelection(options.getSelectedReviewField());
    }
  }

  function handleReviewThreadsChanged() {
    if (!options.getIsNew() && options.getEntryId()) {
      void options.reloadReviewState(options.getEntryId());
    }
  }

  function openLocaleCompareFromSwitcher() {
    if (options.getCompareableTranslations().length === 0) return;
    options.setShowSideBySide(true);
    const base = options.getBaseLocaleTranslation();
    const currentLocale = options.getCurrentLocaleValue();
    options.setSideBySideLocale(
      base?.locale && base.locale !== currentLocale ? base.locale : options.getCompareableTranslations()[0]?.locale ?? "",
    );
  }

  function handleReviewSurfaceThreadOpen(threadId: string) {
    options.setFocusedReviewThreadId(threadId);
    openFocusedReviewThread();
  }

  function handleVersionCompareSelection(payload: { leftVersion: number; rightVersion: number }) {
    void options.openVersionCompare(payload.leftVersion, payload.rightVersion);
  }

  return {
    syncSourceDraft,
    setDocumentField,
    updateDocumentReviewSelection,
    clearDocumentReviewSelection,
    clearFieldReviewFocus,
    highlightField,
    openFieldReview,
    focusComparedField,
    focusReviewThread,
    canApplyReviewSuggestion,
    applyReviewSuggestion,
    reviewThreadById,
    nextApplicableSuggestionThreadForField,
    applyReviewSuggestionById,
    applyNextSuggestionForField,
    applyNextReviewSuggestion,
    applyAndResolveReviewSuggestion,
    handleDocumentReviewAnchorClick,
    persistAppliedSuggestion,
    resolveReviewThread,
    reopenReviewThread,
    rejectReviewSuggestion,
    markSuggestionPending,
    handleSuggestionApplyResult,
    setDocumentEditingMode,
    updateSourceDraft,
    resetSourceDraftToLive,
    commitSourceDraft,
    commitReadySourceDrafts,
    resetAllSourceDraftsToLive,
    maybeOpenRequestedTranslationCompare,
    openReviewDecisionDialog,
    closeReviewDecisionDialog,
    firstVisibleBlockingCompareField,
    preferredCompareField,
    focusFirstCompareBlocker,
    openFocusedCompareReview,
    openFocusedReviewThread,
    reviewRecoverySummaryLabel,
    openReviewerDialog,
    closeSharedDraftResetDialog,
    handleAssetPickerSelection,
    handleRelationPickerSelection,
    openTranslationComparePicker,
    toggleReviewerSelection,
    applySavedEntry,
    applyDocumentSessionState,
    requestSharedDraftReset,
    acceptRemoteDocumentSession,
    dismissRemoteDocumentSession,
    handleSaveError,
    reloadFromServer,
    promptCreateTranslation,
    openDocumentCollabFieldState,
    touchDocumentPresenceField,
    focusReviewTarget,
    moveFieldReviewAnchor,
    handleLocaleSwitcherSelection,
    handleLeftRailLocaleSelection,
    clearActiveReviewSelection,
    handleReviewThreadsChanged,
    openLocaleCompareFromSwitcher,
    handleReviewSurfaceThreadOpen,
    handleVersionCompareSelection,
  };
}
