<script lang="ts">
  import { onDestroy, untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { ApiError } from "$lib/api/client";
  import { type ExtensionBlockType, type ExtensionFieldType } from "$lib/api/extensions";
  import {
    canCreateCollectionEntries,
    canDeleteCollectionEntries,
    canUpdateCollectionEntries,
  } from "$lib/access";
  import {
    type DocumentSessionState,
    type EntryLease,
    type PresenceUser,
    type SaveConflictError,
  } from "$lib/api/collaboration";
  import {
    contentApi,
    type Entry,
    type EntryReviewState,
    type ReviewParticipant,
    type ReviewSuggestionKind,
    type ReviewThreadAnchor,
    type ReviewThreadTargetSummary,
    type ReviewThread,
    type TranslationInfo,
  } from "$lib/api/content";
  import { type RuntimeStatus } from "$lib/api/system";
  import { type Collection, type CollectionField, type CollectionSchema, type SiteSettings } from "$lib/api/spaces";
  import type { CollectionScope, FieldAccessLevel } from "$lib/api/permissions";
  import {
    documentOutline,
    documentSummary,
    documentToBlocks,
    normalizeDocumentValue,
  } from "$lib/editor/document-schema";
  import type { EditorViewportRect, SuggestionCaptureRequest } from "$lib/editor/tiptap-document-runtime";
  import EntryEditorDialogs from "$lib/components/entries/EntryEditorDialogs.svelte";
  import { createEntryEditorBoundFieldUtils } from "$lib/components/entries/entry-editor-bound-field-utils";
  import EntryEditorShellLayout from "$lib/components/entries/EntryEditorShellLayout.svelte";
  import { IsMobile } from "$lib/hooks/is-mobile.svelte";
  import {
    firstVisibleBlockingCompareField as readFirstVisibleBlockingCompareField,
    preferredCompareField as resolvePreferredCompareField,
    reviewDecisionBadge,
    reviewDecisionDescription,
    reviewDecisionLabel,
    reviewDecisionNoteRequired,
    reviewDecisionTimelineLabel,
    reviewRecoverySummaryLabel as describeReviewRecoverySummary,
    threadHasSuggestion,
  } from "$lib/components/entries/entry-editor-review-utils";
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
  import {
    buildSourceDraftMaps,
  } from "$lib/components/entries/entry-editor-source-utils";
  import {
    documentStoredValue,
    documentValueSnapshot,
    formatDateTimeLocalValue as formatDateTimeLocal,
    handleEntrySaveConflict,
    mergeDocumentCollaborationFieldState,
    resolveLoadedDocumentSession,
    sharedDraftResetValue,
  } from "$lib/components/entries/entry-editor-persistence-utils";
import {
  buildSavedEntryEditorState,
  entryLeaseFromEditingState as buildEntryLeaseFromEditingState,
} from "$lib/components/entries/entry-editor-entry-state-utils";
  import { createEntryEditorBoundCollabUtils } from "$lib/components/entries/entry-editor-bound-collab-utils";
  import { createEntryEditorBoundReviewUtils } from "$lib/components/entries/entry-editor-bound-review-utils";
  import { createEntryEditorBoundWorkspaceUtils } from "$lib/components/entries/entry-editor-bound-workspace-utils";
  import {
  clearDocumentSessionError,
    withAppliedDocumentSessionState,
    withDismissedPendingDocumentSessionState,
    withDocumentSessionLoadToken,
} from "$lib/components/entries/entry-editor-document-session-utils";
import {
  openTranslationComparePickerLocale,
} from "$lib/components/entries/entry-editor-action-utils";
import { createEntryEditorController } from "$lib/components/entries/entry-editor-controller";
import { createEntryEditorShellController } from "$lib/components/entries/entry-editor-shell-controller";
import { createEntryEditorInteractionController } from "$lib/components/entries/entry-editor-interaction-controller";
import { createEntryEditorPageController } from "$lib/components/entries/entry-editor-page-controller";
import {
  buildAvailableStatuses,
  buildPermissionViewModel,
  buildReviewThreadViewModel,
  buildTranslationViewModel,
  buildWorkflowViewModel,
  buildWorkspaceViewModel,
} from "$lib/components/entries/entry-editor-view-model-utils";
import { buildEntryEditorShellViewModel } from "$lib/components/entries/entry-editor-shell-view-model-utils";
import { type EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
import { collaborationActivityLabel as collaboratorActivityLabel } from "$lib/collaboration/presence";
import {
  DocumentCollabSession,
  type DocumentCollabSessionSnapshot,
} from "$lib/collaboration/document-collab";
import type { EntryVersion } from "$lib/api/content";

  type InlineDiscussionIntent = "comment" | "suggestion";
  type InlineDiscussionState = {
    fieldName: string;
    intent: InlineDiscussionIntent;
    threadId?: string;
    anchorRect: EditorViewportRect | null;
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
  } | null;
  type PendingTrackedSuggestion = {
    fieldName: string;
    locale?: string;
    anchor: ReviewThreadAnchor;
    suggestionKind: ReviewSuggestionKind;
    suggestedText: string;
    rect: EditorViewportRect | null;
    requestKey: string;
  };

  let {
    collectionName = "",
    entryId = "",
  }: { collectionName: string; entryId: string } = $props();

  let isNew = $derived(entryId === "new");

  let collection = $state<Collection | null>(null);
  let entry = $state<Entry | null>(null);
  let formData: Record<string, unknown> = $state({});
  let status: string = $state("draft");
  let commentMode = $state<"inherit" | "disabled" | "open" | "closed">("inherit");
  let loading = $state(true);
  let saving = $state(false);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let assetPickerOpen = $state(false);
  let assetPickerField = $state("");
  let relationPickerOpen = $state(false);
  let relationPickerField = $state("");
  let relationPickerTarget = $state("");
  let scheduledAt = $state("");
  let duplicating = $state(false);
  let lastSavedData = $state("");
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let schedulerStatusLoading = $state(false);
  let extensionFieldTypes = $state<ExtensionFieldType[]>([]);
  let extensionBlockTypes = $state<ExtensionBlockType[]>([]);

  // Localization state
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string; direction?: "ltr" | "rtl" }[]>([]);
  let defaultLocale = $state("en");
  let translations = $state<TranslationInfo[]>([]);
  let currentLocale = $state("");
  let showTranslateDialog = $state(false);
  let translateTargetLocale = $state("");
  let translateCopySource = $state(true);
  let creatingTranslation = $state(false);
  let currentLease = $state<EntryLease | null>(null);
  let leaseBlockedBy = $state<EntryLease | null>(null);
  let softWarningBy = $state<PresenceUser | null>(null);
  let activeDocumentPresenceField = $state("");
  let staleConflict = $state<SaveConflictError | null>(null);
  let showTakeoverConfirm = $state(false);
  let leaseRenewTimer: ReturnType<typeof setInterval> | undefined;
  let effectiveLeaseBlockedBy = $derived.by(() => {
    if (!leaseBlockedBy) return null;
    return leaseBlockedBy.user_id === (auth.user?.id ?? "") ? null : leaseBlockedBy;
  });

  let showSideBySide = $state(false);
  let sideBySideLocale = $state("");
  let loadingSideBySide = $state(false);
  let reviewSurfaceOpen = $state(false);
  let reviewLayout = $state<"side-by-side" | "stacked">("side-by-side");
  let reviewLoading = $state(false);
  let reviewFields = $state<CollectionField[]>([]);
  let reviewLeftVersion = $state<EntryVersion | null>(null);
  let reviewRightVersion = $state<EntryVersion | null>(null);
  let reviewLeftLabel = $state("Earlier");
  let reviewRightLabel = $state("Later");
  let reviewCompareMode = $state<"versions" | "draft_live" | "translation" | "">("");
  let reviewStaticCompareSnapshot = $state<EntryVersion | null>(null);
  let reviewDraftCompareSide = $state<"left" | "right" | "">("");
  let reviewDraftCompareLabel = $state("");
  let documentEditingMode = $state<"visual" | "source">("visual");
  let sourceDrafts = $state<Record<string, string>>({});
  let sourceLiveDrafts = $state<Record<string, string>>({});
  let sourceErrors = $state<Record<string, string>>({});
  let sourceLiveDrift = $state<Record<string, boolean>>({});
  let liveCompareLoading = $state(false);
  let reviewState = $state<EntryReviewState | null>(null);
  let reviewStateLoading = $state(false);
  let reviewStateMutating = $state(false);
  let reviewParticipants = $state<ReviewParticipant[]>([]);
  let reviewParticipantsLoading = $state(false);
  let reviewAssigneesMutating = $state(false);
  let reviewThreads = $state<ReviewThread[]>([]);
  let focusedReviewThreadId = $state("");
  let reviewThreadFilterHint = $state<"all" | "pending_suggestions" | "applied_suggestions" | "comments">("all");
  let documentReviewSelections = $state<Record<string, { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null>>({});
  let documentReviewSelectionRects = $state<Record<string, EditorViewportRect | null>>({});
  let documentReviewFocus = $state<Record<string, { from: number; to: number; requestKey: string } | null>>({});
  let documentSuggestionApplications = $state<Record<string, ReviewSuggestionApplication | null>>({});
  let trackedSuggestionDrafts = $state<Record<string, PendingTrackedSuggestion[]>>({});
  let inlineDiscussion = $state<InlineDiscussionState>(null);
  let selectedReviewField = $state("");
  let compareFocusedField = $state("");
  let highlightedField = $state("");
  let showReviewerDialog = $state(false);
  let showReviewDecisionDialog = $state(false);
  let showSharedDraftResetDialog = $state(false);
  let pendingReviewDecision = $state<EntryReviewState["status"] | null>(null);
  let reviewDecisionNote = $state("");
  let selectedReviewerIds = $state<string[]>([]);
  let sharedDraftResetTargetField = $state<CollectionField | null>(null);
  let sharedDraftResetSubmitting = $state(false);
  let reviewThreadReloadNonce = $state(0);
  let reviewerDirectoryKey = $state("");
  let loadRequestedKey = $state("");
  let runtimeRequestedSpace = $state("");
  let leaseBootstrapKey = $state("");
  let locationSignature = $state("");
  let documentSessionStates = $state<Record<string, DocumentSessionState | null>>({});
  let documentSessionPendingStates = $state<Record<string, DocumentSessionState | null>>({});
  let documentSessionLoading = $state<Record<string, boolean>>({});
  let documentSessionSaving = $state<Record<string, boolean>>({});
  let documentSessionSyncErrors = $state<Record<string, string>>({});
  let documentSessionSyncedSnapshots = $state<Record<string, string>>({});
  let documentSessionLoadTokens = $state<Record<string, string>>({});
  let documentCollabRuntimeState = $state<Record<string, DocumentCollabSessionSnapshot | null>>({});
  let fieldHighlightTimer: ReturnType<typeof setTimeout> | undefined;
  const documentSessionSaveTimers = new Map<string, ReturnType<typeof setTimeout>>();
  const documentSessionSavePromises = new Map<string, Promise<DocumentSessionState | null>>();
  const documentCollabRuntimeSessions = new Map<string, DocumentCollabSession>();
  const documentCollabRuntimeUnsubs = new Map<string, () => void>();
  let collaborationSettings = $state<SiteSettings["collaboration"]>({
    realtime_enabled: true,
    presence_enabled: true,
    activity_feed_enabled: true,
    entry_locking_mode: "lease_takeover",
    lease_timeout_seconds: 300,
    idle_timeout_seconds: 60,
  });

  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);
  type EntryEditorRightPanel = "details" | "comments";
  let workspacePreset = $state<EntryEditorWorkspacePreset>("write");
  let leftRailOpen = $state(true);
  let leftRailCollapsed = $state(false);
  let rightRailOpen = $state(true);
  let activeRightPanel = $state<EntryEditorRightPanel>("details");
  let documentSessionMode = $state<"edit" | "suggest" | "view">("edit");
  let discussionComposerMode = $state<"comment" | "suggestion">("comment");
  const compactShellViewport = new IsMobile(1100);
  let compactMode = $derived(compactShellViewport.current);
  let compactModePrimed = $state(false);
  let previewOpen = $state(true);
  let workspacePrefsLoaded = $state(false);

  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);
  let currentRoleName = $derived((app.currentSpace?.role ?? "").trim().toLowerCase());
  let currentCollectionScope = $derived<CollectionScope | null>(
    app.currentSpace?.current_role_scopes?.find((scope) => scope.collection === collectionName) ?? null,
  );
  let editorPolicy = $derived(collection?.settings?.editor ?? {
    workflow_profile: "editorial",
    source_modes: ["visual"],
    preview_mode: "split",
    locking_policy: "lease_takeover",
    review_policy: "optional",
    self_approval_policy: "allow",
    review_assignment_policy: "optional",
    required_approvals: 1,
    translation_completion_policy: "optional",
    node_whitelist: [],
  });
  let effectiveEntryLockingMode = $derived(
    (editorPolicy.locking_policy ?? "inherit") === "inherit"
      ? collaborationSettings.entry_locking_mode
      : (editorPolicy.locking_policy ?? "inherit"),
  );
  let visibleFields = $derived(
    fields.filter((field) => fieldAccessLevel(field) !== "hidden"),
  );
  let writableFields = $derived(
    visibleFields.filter((field) => fieldAccessLevel(field) === "write"),
  );
  let documentFields = $derived(visibleFields.filter((field) => field.type === "document"));
  let primaryDocumentField = $derived(documentFields[0] ?? null);
  let activePresenceDocumentField = $derived.by(() =>
    documentFields.find((field) => field.name === activeDocumentPresenceField) ?? primaryDocumentField ?? null,
  );
  let editorOutline = $derived(primaryDocumentField ? documentOutline(formData[primaryDocumentField.name]) : []);
  let editorSummary = $derived(primaryDocumentField ? documentSummary(formData[primaryDocumentField.name]) : "No document content yet");
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);
  let translationView = $derived.by(() => buildTranslationViewModel({
    localizationEnabled,
    collectionLocalized,
    availableLocales,
    visibleFields,
    entry,
    status,
    translations,
    currentLocale,
    defaultLocale,
    editorPolicy,
  }));
  let localizationActive = $derived(translationView.localizationActive);
  let localizedFields = $derived(translationView.localizedFields);
  let sharedFields = $derived(translationView.sharedFields);
  let compareableTranslations = $derived(translationView.compareableTranslations);
  let baseLocaleTranslation = $derived(translationView.baseLocaleTranslation);
  let availableStatuses = $derived(buildAvailableStatuses(collection));
  let missingLocales = $derived(translationView.missingLocales);
  let translationCompletionPolicy = $derived(translationView.translationCompletionPolicy);
  let publishedTranslationCount = $derived(translationView.publishedTranslationCount);
  let nonLiveTranslationCount = $derived(translationView.nonLiveTranslationCount);
  let translationTargetCount = $derived(translationView.translationTargetCount);
  let firstDraftTranslation = $derived(translationView.firstDraftTranslation);
  let firstMissingTranslationLocale = $derived(translationView.firstMissingTranslationLocale);
  let translationProgressLabel = $derived(translationView.translationProgressLabel);
  let entryCollaborators = $derived.by(() => {
    if (isNew || !entry) return [] as PresenceUser[];
    return collaboration.usersForEntry(collectionName, entry.id, auth.user?.id);
  });
  let documentCollaboration = $derived(entry?.document_collaboration ?? null);
  let documentCollaborationSessions = $derived(documentCollaboration?.field_sessions ?? []);
  let documentCollaborationFieldStates = $derived(documentCollaboration?.field_states ?? []);
  let documentCollaborationModesLabel = $derived.by(() => {
    const modes = documentCollaboration?.supported_modes ?? [];
    if (modes.length === 0) return "No live document modes available";
    return modes.map((mode) => mode.replace(/_/g, " ")).join(" · ");
  });
  let activeDocumentSessionState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    return documentSessionStates[activePresenceDocumentField.name] ?? null;
  });
  let activeDocumentRuntimeState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    return documentRuntimeStateForField(activePresenceDocumentField.name);
  });
  let activeDocumentPendingState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    if (!documentRuntimeUsesFallback(activePresenceDocumentField.name)) return null;
    return documentSessionPendingStates[activePresenceDocumentField.name] ?? null;
  });
  let translationReadyForLive = $derived(translationView.translationReadyForLive);
  let translationHealthMessage = $derived(translationView.translationHealthMessage);
  let localizedRichFields = $derived(translationView.localizedRichFields);
  let workspaceView = $derived.by(() => buildWorkspaceViewModel({
    spaceSlug: app.currentSpace?.slug ?? "",
    collectionName,
    workspacePreset,
    leftRailOpen,
    rightRailOpen,
    previewOpen,
    compactMode,
    editorPolicy,
  }));
  let defaultWorkspacePreset = $derived(workspaceView.defaultWorkspacePreset);
  let shellStorageKey = $derived(workspaceView.shellStorageKey);
  let shellContainerClass = $derived(workspaceView.shellContainerClass);
  let canUseSourceMode = $derived(workspaceView.canUseSourceMode);
  let previewEnabled = $derived(workspaceView.previewEnabled);
  let splitPreviewOpen = $derived(workspaceView.splitPreviewOpen);
  let inlinePreviewOpen = $derived(workspaceView.inlinePreviewOpen);
  let canvasWidthClass = $derived(workspaceView.canvasWidthClass);
  let previewModeLabel = $derived(workspaceView.previewModeLabel);
  let editorGridClass = $derived(workspaceView.editorGridClass);

  function setLeftRailOpen(next: boolean, options?: { collapsed?: boolean }) {
    leftRailOpen = next;
    if (typeof options?.collapsed === "boolean") {
      leftRailCollapsed = options.collapsed;
    }
    if (next && compactMode) {
      rightRailOpen = false;
    }
  }

  function setRightRailOpen(next: boolean) {
    rightRailOpen = next;
    if (next && compactMode) {
      leftRailOpen = false;
    }
  }

  function toggleLeftRailCollapsed() {
    if (!leftRailOpen) {
      setLeftRailOpen(true, { collapsed: true });
      return;
    }
    leftRailCollapsed = !leftRailCollapsed;
  }

  function setActiveRightPanel(panel: EntryEditorRightPanel) {
    activeRightPanel = panel;
    setRightRailOpen(true);
  }

  function toggleRightPanel(panel: EntryEditorRightPanel) {
    if (rightRailOpen && activeRightPanel === panel) {
      setRightRailOpen(false);
      return;
    }
    activeRightPanel = panel;
    setRightRailOpen(true);
  }

  function applyShellWorkspacePreset(preset: EntryEditorWorkspacePreset) {
    handleWorkspacePresetChange(preset);
    if (preset !== "fullscreen") {
      activeRightPanel = "details";
    }
    leftRailCollapsed = false;
  }

  $effect(() => {
    if (!compactMode) {
      compactModePrimed = false;
      return;
    }
    if (compactModePrimed) return;
    compactModePrimed = true;
    leftRailOpen = false;
    rightRailOpen = false;
  });
  let canReviewEntries = $derived(Boolean(app.currentSpace?.capabilities?.review_entries));
  let canResolveReviewThreads = $derived(Boolean(app.currentSpace?.capabilities?.resolve_reviews));
  let canApproveEntries = $derived(Boolean(app.currentSpace?.capabilities?.approve_entries));
  let canOverrideLocks = $derived(Boolean(app.currentSpace?.capabilities?.override_locks));
  let openReviewThreadCount = $derived(reviewState?.open_thread_count ?? 0);
  let openReviewTargets = $derived(reviewState?.open_thread_targets ?? []);
  function documentSessionMaps() {
    return {
      states: documentSessionStates,
      pendingStates: documentSessionPendingStates,
      loading: documentSessionLoading,
      saving: documentSessionSaving,
      syncErrors: documentSessionSyncErrors,
      syncedSnapshots: documentSessionSyncedSnapshots,
      loadTokens: documentSessionLoadTokens,
    };
  }

  function applyDocumentSessionMaps(next: ReturnType<typeof documentSessionMaps>) {
    documentSessionStates = next.states;
    documentSessionPendingStates = next.pendingStates;
    documentSessionLoading = next.loading;
    documentSessionSaving = next.saving;
    documentSessionSyncErrors = next.syncErrors;
    documentSessionSyncedSnapshots = next.syncedSnapshots;
    documentSessionLoadTokens = next.loadTokens;
  }
  const boundFieldUtils = createEntryEditorBoundFieldUtils({
    getFields: () => fields,
    getVisibleFields: () => visibleFields,
    getWritableFields: () => writableFields,
    getFormData: () => formData,
    setFormData: (data) => {
      formData = data;
    },
    getCurrentRoleName: () => currentRoleName,
    getCurrentCollectionScope: () => currentCollectionScope,
    getExtensionBlockTypes: () => extensionBlockTypes,
    getExtensionFieldTypes: () => extensionFieldTypes,
    getLocalizedRichFields: () => localizedRichFields,
    getAvailableLocales: () => availableLocales,
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getCollectionLocalized: () => collectionLocalized,
    getLocalizationActive: () => localizationActive,
    getEntryLocale: () => entry?.locale ?? "",
    rtlLocales: RTL_LOCALES,
  });
  const {
    roleMatches,
    isSystemRole,
    scopedFieldAccess,
    fieldAccessLevel,
    fieldReadOnly,
    fieldAccessLabel,
    fieldAccessVariant,
    writableEntryData,
    setField,
    fieldJsonValue,
    documentFieldHtml,
    fieldDocumentCompatibilityIssues,
    fieldDocumentCompatibilitySummary,
    fieldDocumentSourceCompatibilitySummary,
    fieldDocumentSourceCompatibilityIssues,
    fieldDocumentReadOnlyCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilityIssues,
    localizedDocumentCompatibilitySummaryForData,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
    relationAllowsMultiple,
    relationValues,
    generateSlug,
    getLocaleLabel,
    localeDirection,
    fieldInputDirection,
    fieldScopeLabel,
    fieldScopeVariant,
    fieldDefinition,
    documentFieldLocale,
  } = boundFieldUtils;
  const boundReviewUtils = createEntryEditorBoundReviewUtils({
    getReviewThreadsByField: () => reviewThreadsByField,
    getReviewThreads: () => reviewThreads,
    getVisibleFields: () => visibleFields,
    getOpenReviewTargets: () => openReviewTargets,
    getCurrentLocale: () => currentLocale,
    getDocumentReviewFocus: (fieldName) => documentReviewFocus[fieldName] ?? null,
    fieldDefinition,
  });
  const {
    threadAppliesToCurrentLocale,
    fieldReviewThreads,
    reviewTargetFieldLabel,
    reviewTargetScopeLabel,
    reviewTargetMatchesCurrentLocale,
    reviewTargetLocaleLabel,
    reviewBlockerSummary,
    primaryReviewBlocker,
    reviewTargetAnchorLabel,
    reviewTargetSuggestionLabel,
    reviewTargetAnchorQuote,
    reviewTargetSummaryFromTargets,
    fieldOpenThreadCount,
    fieldAnchoredOpenThreads,
    fieldAnchoredOpenThreadCount,
    fieldPendingSuggestionCount,
    fieldAppliedSuggestionCount,
    fieldReviewAnchors,
    activeAnchoredReviewThread,
    activeAnchoredReviewThreadIndex,
    fieldAnchoredThreadLabel,
    nextAnchoredReviewThread,
    fieldResolvedThreadCount,
    generalOpenThreadCount,
  } = boundReviewUtils;
  const boundCollabUtils = createEntryEditorBoundCollabUtils({
    getCollectionName: () => collectionName,
    getEntry: () => entry,
    getCurrentUserId: () => auth.user?.id,
    fieldDefinition,
    documentFieldLocale,
    getGetLocaleLabel: () => getLocaleLabel,
    getDocumentCollaboration: () => documentCollaboration,
    getDocumentCollaborationSessions: () => documentCollaborationSessions,
    getDocumentCollaborationFieldStates: () => documentCollaborationFieldStates,
    getDocumentRuntimeStateMap: () => documentCollabRuntimeState,
    getRuntimeSessionMap: () => documentCollabRuntimeSessions,
    getEntryCollaborators: () => entryCollaborators,
    getActivePresenceDocumentField: () => activePresenceDocumentField,
    getSelectedReviewField: () => selectedReviewField,
    getFocusedReviewThreadId: () => focusedReviewThreadId,
    getCompareFocusedField: () => compareFocusedField,
    getReviewSurfaceOpen: () => reviewSurfaceOpen,
    getWorkspacePreset: () => workspacePreset,
    getDocumentEditingMode: () => documentEditingMode,
    getReviewThreadById: (threadId) => reviewThreadById(threadId),
    sessionsForField: (nextCollectionName, nextEntryId, fieldName, locale) =>
      collaboration.sessionsForField(nextCollectionName, nextEntryId, fieldName, locale),
    sessionsForThread: (nextCollectionName, nextEntryId, threadId) =>
      collaboration.sessionsForThread(nextCollectionName, nextEntryId, threadId),
  });
  const {
    collaborationUserColor,
    documentFieldBootstrap,
    documentCollabFieldHealthTone,
    documentCollabFieldHealthLabel,
    documentFieldRecoveryAvailable,
    documentFieldRecoveryRecommended,
    documentFieldRecoveryMessage,
    documentCollaborationStateForField,
    documentCollabSessionsForField,
    documentCollabSessionScopeLabel,
    documentCollabSessionActivityLabel,
    documentCollabFieldStateScopeLabel,
    documentCollabFieldStateLabel,
    documentSessionForField,
    documentRuntimeSession,
    documentRuntimeStateForField,
    documentRuntimeUsesFallback,
    documentRuntimeRecoveredLocally,
    documentRuntimeStatusLabel,
    documentRuntimeStatusTone,
    documentRuntimeStatusMessage,
    documentFieldCollaborators,
    documentFieldIsActiveSession,
    activeDocumentSessionCollaborators,
    selectedReviewFieldCollaborators,
    focusedReviewThreadCollaborators,
    compareFieldCollaborators,
    collaboratorInitials,
    collaboratorScopeLabel,
    collaboratorCountByActivity,
    documentFieldCoordinationHint,
    activeDocumentSessionCoordinationHint,
    currentPresenceActivity,
  } = boundCollabUtils;
  const boundWorkspaceUtils = createEntryEditorBoundWorkspaceUtils({
    getEntry: () => entry,
    getDocumentFields: () => documentFields,
    getEditorPolicyNodeWhitelist: () => editorPolicy.node_whitelist,
    getFormData: () => formData,
    getStatus: () => status,
    getCommentMode: () => commentMode,
    getScheduledAt: () => scheduledAt,
    getCurrentLocale: () => currentLocale,
    getTranslations: () => translations,
    writableEntryData,
    fieldAccessLevel,
    getSourceDrafts: () => sourceDrafts,
    getSourceLiveDrafts: () => sourceLiveDrafts,
    getSourceErrors: () => sourceErrors,
    getSourceLiveDrift: () => sourceLiveDrift,
    getDocumentSessionMaps: () => documentSessionMaps(),
    fieldDefinition,
  });
  const {
    entryTitle,
    isDocumentField,
    editorAllowedBlocks,
    sourceLiveDraftValue,
    sourceDraftValue,
    sourceDraftDirty,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    writableSourceFields,
    readySourceFields,
    invalidSourceFields,
    driftedSourceFields,
    serializedScheduledAt,
    currentDraftReviewSnapshot,
    translationStatusLabel,
    entryToReviewSnapshot,
    editorSnapshot,
    documentSessionStateForField,
    pendingDocumentSessionStateForField,
    documentSessionSyncing,
    documentSessionLoadingField,
    documentSessionSyncError,
    documentFieldSnapshot,
    entryDocumentFieldSnapshot,
    documentSessionUpdatedLabel,
    documentSessionHasUnsyncedLocalChanges,
    getTranslationStatus,
    collaborationFieldLabel,
  } = boundWorkspaceUtils;
  let permissionView = $derived.by(() => buildPermissionViewModel({
    capabilities: app.currentSpace?.capabilities,
    collectionName,
    currentRoleScopes: app.currentSpace?.current_role_scopes,
    currentRoleName,
    entry,
    isNew,
    currentUserId: auth.user?.id ?? "",
    editorPolicy,
    reviewState,
    isSystemRole,
  }));
  let canCreateEntries = $derived(permissionView.canCreateEntries);
  let canUpdateEntries = $derived(permissionView.canUpdateEntries);
  let canDeleteEntries = $derived(permissionView.canDeleteEntries);
  let currentUserOwnsEntry = $derived(permissionView.currentUserOwnsEntry);
  let reviewPolicyRequired = $derived(permissionView.reviewPolicyRequired);
  let reviewAssignmentRequired = $derived(permissionView.reviewAssignmentRequired);
  let canEditCurrentEntry = $derived(permissionView.canEditCurrentEntry);
  let canDeleteCurrentEntry = $derived(permissionView.canDeleteCurrentEntry);
  let selfApprovalBlocked = $derived(permissionView.selfApprovalBlocked);
  let currentUserAssignedReviewer = $derived(permissionView.currentUserAssignedReviewer);
  let approvalCapableReviewerCount = $derived(permissionView.approvalCapableReviewerCount);
  let reviewThreadsByField = $derived.by(() => {
    const grouped = new Map<string, ReviewThread[]>();
    for (const thread of reviewThreads) {
      const key = thread.field_name?.trim() ?? "";
      const existing = grouped.get(key);
      if (existing) {
        existing.push(thread);
      } else {
        grouped.set(key, [thread]);
      }
    }
    return grouped;
  });
  let activeReviewSelection = $derived.by(() => {
    if (!selectedReviewField) return null;
    const selection = documentReviewSelections[selectedReviewField];
    if (!selection) return null;
    const field = visibleFields.find((item) => item.name === selectedReviewField);
    if (field?.localized) {
      const selectionLocale = selection.locale?.trim() ?? "";
      if (selectionLocale && selectionLocale !== currentLocale) {
        return null;
      }
    }
    return selection;
  });
  let reviewFocusFields = $derived.by(() =>
    [...visibleFields].sort((left, right) => {
      const openDiff = fieldOpenThreadCount(right.name) - fieldOpenThreadCount(left.name);
      if (openDiff !== 0) return openDiff;
      const resolvedDiff = fieldResolvedThreadCount(right.name) - fieldResolvedThreadCount(left.name);
      if (resolvedDiff !== 0) return resolvedDiff;
      return (left.label || left.name).localeCompare(right.label || right.name);
    }),
  );
  let requiredApprovalCount = $derived(reviewState?.required_approvals ?? editorPolicy.required_approvals ?? 1);
  let latestChangesRequestedDecision = $derived.by(() =>
    (reviewState?.decisions ?? []).find(
      (decision) => decision.to_status === "changes_requested" && Boolean(decision.note?.trim()),
    ) ?? null,
  );
  let reviewThreadView = $derived.by(() => buildReviewThreadViewModel({
    reviewState,
    reviewThreads,
    visibleFields,
    currentLocale,
    latestChangesRequestedDecision,
    entry,
  }));
  let openSuggestionThreads = $derived(reviewThreadView.openSuggestionThreads);
  let suggestionBlockerCount = $derived(reviewThreadView.suggestionBlockerCount);
  let appliedSuggestionBlockerCount = $derived(reviewThreadView.appliedSuggestionBlockerCount);
  let hasDocumentFields = $derived(documentFields.length > 0);
  let effectiveDocumentSessionMode = $derived(canEditCurrentEntry ? documentSessionMode : "view");
  let focusedReviewThread = $derived.by(() =>
    focusedReviewThreadId ? reviewThreads.find((thread) => thread.id === focusedReviewThreadId) ?? null : null,
  );

  function sameViewportRect(left: EditorViewportRect | null, right: EditorViewportRect | null): boolean {
    if (left === right) return true;
    if (!left || !right) return false;
    return left.top === right.top && left.left === right.left && left.right === right.right && left.bottom === right.bottom;
  }

  function trackedSuggestionDraftsForField(fieldName: string): PendingTrackedSuggestion[] {
    return trackedSuggestionDrafts[fieldName] ?? [];
  }

  function trackedSuggestionDraftForField(fieldName: string): PendingTrackedSuggestion | null {
    const drafts = trackedSuggestionDraftsForField(fieldName);
    return drafts.length > 0 ? drafts[drafts.length - 1] : null;
  }

  function normalizeReviewThread(thread: ReviewThread): ReviewThread {
    return {
      ...thread,
      messages: thread.messages ?? [],
    };
  }

  function updateTrackedSuggestionDraft(fieldName: string, draft: PendingTrackedSuggestion | null) {
    const nextDrafts = draft ? [draft] : [];
    trackedSuggestionDrafts = {
      ...trackedSuggestionDrafts,
      [fieldName]: nextDrafts,
    };
  }

  function replaceTrackedSuggestionDrafts(fieldName: string, drafts: PendingTrackedSuggestion[]) {
    trackedSuggestionDrafts = {
      ...trackedSuggestionDrafts,
      [fieldName]: drafts,
    };
  }

  function mergeTrackedSuggestionDraft(
    existing: PendingTrackedSuggestion | null,
    fieldName: string,
    locale: string | undefined,
    payload: Extract<SuggestionCaptureRequest, { kind: "text" }>,
  ): PendingTrackedSuggestion | null {
    const requestKey = `${fieldName}:${payload.anchor.from}:${payload.anchor.to}:${Date.now()}`;
    if (!existing) {
      if (!payload.suggestedText && payload.anchor.from === payload.anchor.to) return null;
      return {
        fieldName,
        locale,
        anchor: payload.anchor,
        suggestionKind: inferTrackedSuggestionKind(payload),
        suggestedText: payload.suggestedText,
        rect: payload.rect,
        requestKey,
      };
    }

    const sameAnchor =
      existing.anchor.from === payload.anchor.from
      && existing.anchor.to === payload.anchor.to
      && (existing.anchor.quote ?? "") === (payload.anchor.quote ?? "");

    if (
      existing.suggestionKind === "delete"
      && (payload.operation === "delete_backward" || payload.operation === "delete_forward")
      && payload.suggestedText.length === 0
    ) {
      if (payload.operation === "delete_backward" && payload.anchor.to === existing.anchor.from) {
        return {
          ...existing,
          anchor: {
            ...existing.anchor,
            from: payload.anchor.from,
            quote: `${payload.anchor.quote ?? ""}${existing.anchor.quote ?? ""}`,
          },
          rect: payload.rect ?? existing.rect,
          requestKey,
        };
      }
      if (payload.operation === "delete_forward" && payload.anchor.from === existing.anchor.to) {
        return {
          ...existing,
          anchor: {
            ...existing.anchor,
            to: payload.anchor.to,
            quote: `${existing.anchor.quote ?? ""}${payload.anchor.quote ?? ""}`,
          },
          rect: payload.rect ?? existing.rect,
          requestKey,
        };
      }
    }

    if (!sameAnchor) {
      if (!payload.suggestedText && payload.anchor.from === payload.anchor.to) return existing;
      return {
        fieldName,
        locale,
        anchor: payload.anchor,
        suggestionKind: inferTrackedSuggestionKind(payload),
        suggestedText: payload.suggestedText,
        rect: payload.rect,
        requestKey,
      };
    }

    if (payload.operation === "delete_backward" || payload.operation === "delete_forward") {
      if (existing.suggestedText.length > 0) {
        const nextText = existing.suggestedText.slice(0, -1);
        if (!nextText && existing.anchor.from === existing.anchor.to) {
          return null;
        }
        return {
          ...existing,
          suggestedText: nextText,
          rect: payload.rect ?? existing.rect,
          requestKey,
        };
      }
      return {
        ...existing,
        rect: payload.rect ?? existing.rect,
        requestKey,
      };
    }

    return {
      ...existing,
      suggestionKind: inferTrackedSuggestionKind(payload),
      suggestedText: `${existing.suggestedText}${payload.suggestedText}`,
      rect: payload.rect ?? existing.rect,
      requestKey,
    };
  }

  function canMergeTrackedSuggestionDraft(
    existing: PendingTrackedSuggestion | null,
    payload: Extract<SuggestionCaptureRequest, { kind: "text" }>,
  ): boolean {
    if (!existing) return false;

    const sameAnchor =
      existing.anchor.from === payload.anchor.from
      && existing.anchor.to === payload.anchor.to
      && (existing.anchor.quote ?? "") === (payload.anchor.quote ?? "");

    if (sameAnchor) return true;

    if (
      existing.suggestionKind === "delete"
      && (payload.operation === "delete_backward" || payload.operation === "delete_forward")
      && payload.suggestedText.length === 0
    ) {
      if (payload.operation === "delete_backward" && payload.anchor.to === existing.anchor.from) return true;
      if (payload.operation === "delete_forward" && payload.anchor.from === existing.anchor.to) return true;
    }

    return false;
  }

  async function commitTrackedSuggestionDraft(draft: PendingTrackedSuggestion) {
    if (!app.currentSpace?.slug || isNew || !entry?.id) return;
    try {
      const res = await contentApi.createReviewThread(app.currentSpace.slug, collectionName, entry.id, {
        field_name: draft.fieldName,
        locale: draft.locale,
        anchor: draft.anchor,
        suggestion_kind: draft.suggestionKind,
        suggested_text: draft.suggestedText,
        body: "",
      });
      const nextThread = normalizeReviewThread(res.thread);
      reviewThreads = [nextThread, ...reviewThreads.filter((thread) => thread.id !== nextThread.id)];
      replaceTrackedSuggestionDrafts(
        draft.fieldName,
        trackedSuggestionDraftsForField(draft.fieldName).filter((item) => item.requestKey !== draft.requestKey),
      );
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to save the suggestion.");
    }
  }

  async function commitTrackedSuggestion(fieldName: string) {
    const draft = trackedSuggestionDraftForField(fieldName);
    if (!draft) return;
    await commitTrackedSuggestionDraft(draft);
  }

  async function commitPendingTrackedSuggestions(fieldName?: string) {
    if (fieldName) {
      const drafts = [...trackedSuggestionDraftsForField(fieldName)];
      for (const draft of drafts) {
        await commitTrackedSuggestionDraft(draft);
      }
      return;
    }
    const pendingFieldNames = Object.keys(trackedSuggestionDrafts).filter((name) => trackedSuggestionDraftsForField(name).length > 0);
    for (const pendingFieldName of pendingFieldNames) {
      const drafts = [...trackedSuggestionDraftsForField(pendingFieldName)];
      for (const draft of drafts) {
        await commitTrackedSuggestionDraft(draft);
      }
    }
  }

  async function commitFormattingSuggestion(
    fieldName: string,
    payload: Extract<SuggestionCaptureRequest, { kind: "format" }>,
  ) {
    if (!app.currentSpace?.slug || isNew || !entry?.id) return;
    const field = visibleFields.find((item) => item.name === fieldName) ?? null;
    if (!field) return;
    const locale = field.localized ? currentLocale || defaultLocale : undefined;
    try {
      const res = await contentApi.createReviewThread(app.currentSpace.slug, collectionName, entry.id, {
        field_name: fieldName,
        locale,
        anchor: payload.anchor,
        suggestion_kind: "format",
        suggestion_payload: payload.payload,
        body: "",
      });
      const nextThread = normalizeReviewThread(res.thread);
      reviewThreads = [nextThread, ...reviewThreads.filter((thread) => thread.id !== nextThread.id)];
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to save the formatting suggestion.");
    }
  }

  function handleTrackedSuggestionCapture(fieldName: string, payload: SuggestionCaptureRequest) {
    const field = visibleFields.find((item) => item.name === fieldName) ?? null;
    if (!field) return;
    touchDocumentPresenceField(fieldName);
    if (payload.kind === "format") {
      selectedReviewField = fieldName;
      discussionComposerMode = "suggestion";
      void commitFormattingSuggestion(fieldName, payload);
      return;
    }
    const locale = field.localized ? currentLocale || defaultLocale : undefined;
    const existingDraft = trackedSuggestionDraftForField(fieldName);
    if (existingDraft && !canMergeTrackedSuggestionDraft(existingDraft, payload)) {
      void commitTrackedSuggestionDraft(existingDraft);
    }
    const nextDraft = mergeTrackedSuggestionDraft(
      existingDraft && canMergeTrackedSuggestionDraft(existingDraft, payload) ? existingDraft : null,
      fieldName,
      locale,
      payload,
    );
    if (existingDraft && canMergeTrackedSuggestionDraft(existingDraft, payload)) {
      replaceTrackedSuggestionDrafts(
        fieldName,
        trackedSuggestionDraftsForField(fieldName).map((draft) =>
          draft.requestKey === existingDraft.requestKey && nextDraft ? nextDraft : draft
        ),
      );
    } else if (nextDraft) {
      replaceTrackedSuggestionDrafts(fieldName, [...trackedSuggestionDraftsForField(fieldName), nextDraft]);
    }
    if (!nextDraft) {
      if (inlineDiscussion?.fieldName === fieldName && !inlineDiscussion.threadId) {
        inlineDiscussion = null;
      }
      return;
    }
    selectedReviewField = fieldName;
    discussionComposerMode = "suggestion";
    if (inlineDiscussion?.fieldName === fieldName && inlineDiscussion.intent === "suggestion" && !inlineDiscussion.threadId) {
      inlineDiscussion = null;
    }
  }

  function fieldReviewAnchorsWithTrackedDraft(fieldName: string) {
    const anchors = fieldReviewAnchors(fieldName);
    const drafts = trackedSuggestionDraftsForField(fieldName);
    if (drafts.length === 0) return anchors;
    return [
      ...anchors,
      ...drafts.map((draft, index) => ({
        id: `draft:${fieldName}:${draft.requestKey}`,
        from: draft.anchor.from,
        to: draft.anchor.to,
        status: "open" as const,
        suggestionState: "pending" as const,
        active: index === drafts.length - 1,
        quote: draft.anchor.quote,
        suggestionKind: draft.suggestionKind,
        suggestedText: draft.suggestedText,
        transient: true,
      })),
    ];
  }

  function setDocumentSessionMode(mode: "edit" | "suggest" | "view") {
    if (documentSessionMode === "suggest" && mode !== "suggest") {
      void commitPendingTrackedSuggestions();
    }
    documentSessionMode = mode;
    if (mode !== "edit" && documentEditingMode === "source") {
      documentEditingMode = "visual";
    }
    discussionComposerMode = mode === "suggest" ? "suggestion" : "comment";
  }

  function inferTrackedSuggestionKind(
    payload: Extract<SuggestionCaptureRequest, { kind: "text" }>,
  ): ReviewSuggestionKind {
    if (payload.anchor.from === payload.anchor.to) return "insert";
    if (payload.suggestedText.length === 0) return "delete";
    return "replace";
  }

  function openCommentsPanel(intent: "comment" | "suggestion" = "comment") {
    discussionComposerMode = intent;
    setActiveRightPanel("comments");
  }

  function openDiscussionPanel(fieldName: string, intent: InlineDiscussionIntent = "comment") {
    openFieldReview(fieldName);
    openCommentsPanel(intent);
  }

  function setDocumentReviewSelectionRect(fieldName: string, rect: EditorViewportRect | null) {
    const current = documentReviewSelectionRects[fieldName] ?? null;
    if (sameViewportRect(current, rect)) return;
    documentReviewSelectionRects = {
      ...documentReviewSelectionRects,
      [fieldName]: rect,
    };
  }

  function openInlineDiscussion(fieldName: string, intent: InlineDiscussionIntent = "comment") {
    if (intent === "suggestion" && effectiveDocumentSessionMode !== "suggest") {
      setDocumentSessionMode("suggest");
    }
    selectedReviewField = fieldName;
    discussionComposerMode = intent;
    inlineDiscussion = {
      fieldName,
      intent,
      anchorRect: documentReviewSelectionRects[fieldName] ?? null,
      selectionAnchor: documentReviewSelections[fieldName] ?? null,
    };
  }

  function closeInlineDiscussion() {
    if (inlineDiscussion?.threadId) {
      focusedReviewThreadId = "";
    }
    inlineDiscussion = null;
  }

  function clearInlineReviewSelection() {
    clearActiveReviewSelection();
    if (inlineDiscussion && !inlineDiscussion.threadId) {
      inlineDiscussion = null;
    }
  }

  function focusReviewThreadInline(thread: ReviewThread) {
    focusReviewThread(thread);
    inlineDiscussion = {
      fieldName: thread.field_name ?? selectedReviewField,
      intent: threadHasSuggestion(thread) ? "suggestion" : "comment",
      threadId: thread.id,
      anchorRect: inlineDiscussion?.threadId === thread.id
        ? inlineDiscussion.anchorRect
        : documentReviewSelectionRects[thread.field_name ?? ""] ?? null,
      selectionAnchor: thread.anchor
        ? {
            field_name: thread.field_name ?? "",
            locale: thread.locale || undefined,
            anchor: thread.anchor,
          }
        : null,
    };
  }

  function handleInlineDocumentReviewAnchorClick(
    fieldName: string,
    payload: { threadId: string; rect: EditorViewportRect | null },
  ) {
    handleDocumentReviewAnchorClick(fieldName, payload.threadId);
    const thread = reviewThreads.find((item) => item.id === payload.threadId) ?? null;
    inlineDiscussion = {
      fieldName,
      intent: thread && threadHasSuggestion(thread) ? "suggestion" : "comment",
      threadId: payload.threadId,
      anchorRect: payload.rect,
      selectionAnchor: thread?.anchor
        ? {
            field_name: fieldName,
            locale: thread.locale || undefined,
            anchor: thread.anchor,
          }
        : null,
    };
  }

  let emphasizedCompareFields = $derived(reviewThreadView.emphasizedCompareFields);
  let workflowView = $derived.by(() => buildWorkflowViewModel({
    entry,
    status,
    reviewState,
    editorPolicy,
    requiredApprovalCount,
    openReviewThreadCount,
    translationReadyForLive,
    translationCompletionPolicy,
    missingLocales,
    nonLiveTranslationCount,
    reviewBlockerSummary,
  }));
  let approvalCount = $derived(workflowView.approvalCount);
  let currentUserApprovedReview = $derived(workflowView.currentUserApprovedReview);
  let remainingApprovals = $derived(workflowView.remainingApprovals);
  let approvalProgressLabel = $derived(workflowView.approvalProgressLabel);
  let reviewReadyForLive = $derived(workflowView.reviewReadyForLive);
  let reviewGateMessage = $derived(workflowView.reviewGateMessage);
  let reviewStateLabel = $derived(workflowView.reviewStateLabel);
  let reviewStateVariant = $derived(workflowView.reviewStateVariant);
  let liveState = $derived(workflowView.liveState);
  let hasLiveBaseline = $derived(workflowView.hasLiveBaseline);

  function entryLeaseFromEditingState(target: Entry | null): EntryLease | null {
    return buildEntryLeaseFromEditingState(target, collectionName);
  }

  function syncLeaseStateFromEntry(target: Entry | null) {
    if (effectiveEntryLockingMode === "soft_warning") {
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    const editingState = target?.editing_state;
    if (!target || !editingState?.active) {
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    if (editingState.blocked_by_other) {
      leaseBlockedBy = entryLeaseFromEditingState(target);
      if (currentLease?.entry_id === target.id) {
        currentLease = null;
      }
      return;
    }
    leaseBlockedBy = null;
  }

  let entryEditorPageController!: ReturnType<typeof createEntryEditorPageController>;

  const entryEditorShellController = createEntryEditorShellController({
    getSpaceSlug: () => app.currentSpace?.slug ?? "",
    getCollectionName: () => collectionName,
    getEntryId: () => entryId,
    getIsNew: () => isNew,
    getCanReviewEntries: () => canReviewEntries,
    getCanApproveEntries: () => canApproveEntries,
    getCanOverrideLocks: () => canOverrideLocks,
    getEffectiveEntryLockingMode: () => effectiveEntryLockingMode,
    getCollectionLocalized: () => collectionLocalized,
    getLocalizationActive: () => localizationActive,
    getDocumentCollaborationRealtimeEnabled: () => Boolean(documentCollaboration?.realtime_enabled),
    getDocumentCollaborationCrdtEnabled: () => Boolean(documentCollaboration?.crdt_enabled),
    getDocumentFields: () => documentFields,
    getDocumentFieldLocale: (field) => documentFieldLocale(field as CollectionField),
    getActivePresenceDocumentField: () => activePresenceDocumentField,
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getEntry: () => entry,
    setEntry: (nextEntry) => {
      entry = nextEntry;
    },
    setCollection: (nextCollection) => {
      collection = nextCollection;
    },
    setExtensionFieldTypes: (types) => {
      extensionFieldTypes = types;
    },
    setExtensionBlockTypes: (types) => {
      extensionBlockTypes = types;
    },
    setLocalizationEnabled: (enabled) => {
      localizationEnabled = enabled;
    },
    setAvailableLocales: (locales) => {
      availableLocales = locales;
    },
    setDefaultLocale: (locale) => {
      defaultLocale = locale;
    },
    setCollaborationSettings: (settings) => {
      collaborationSettings = {
        ...collaborationSettings,
        ...settings,
      };
    },
    setFormData: (data) => {
      formData = data;
    },
    setStatus: (nextStatus) => {
      status = nextStatus;
    },
    setCommentMode: (mode) => {
      commentMode = mode;
    },
    setScheduledAt: (value) => {
      scheduledAt = value;
    },
    setCurrentLocale: (locale) => {
      currentLocale = locale;
    },
    setReviewState: (state) => {
      reviewState = state;
    },
    setCurrentLease: (lease) => {
      currentLease = lease;
    },
    setLeaseBlockedBy: (lease) => {
      leaseBlockedBy = lease;
    },
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
    },
    applyDocumentSessionMaps,
    setTranslations: (nextTranslations) => {
      translations = nextTranslations;
    },
    setSourceDrafts: (drafts) => {
      sourceDrafts = drafts;
    },
    setSourceLiveDrafts: (drafts) => {
      sourceLiveDrafts = drafts;
    },
    setSourceErrors: (errors) => {
      sourceErrors = errors;
    },
    setSourceLiveDrift: (drift) => {
      sourceLiveDrift = drift;
    },
    setLoading: (value) => {
      loading = value;
    },
    setRuntimeStatus: (nextStatus) => {
      runtimeStatus = nextStatus;
    },
    setSchedulerStatusLoading: (value) => {
      schedulerStatusLoading = value;
    },
    getRuntimeRequestedSpace: () => runtimeRequestedSpace,
    setRuntimeRequestedSpace: (space) => {
      runtimeRequestedSpace = space;
    },
    getLoadRequestedKey: () => loadRequestedKey,
    setLoadRequestedKey: (key) => {
      loadRequestedKey = key;
    },
    getLeaseBootstrapKey: () => leaseBootstrapKey,
    setLeaseBootstrapKey: (key) => {
      leaseBootstrapKey = key;
    },
    getEntryTitle: () => entryTitle(),
    formatDateTimeLocal,
    editorSnapshot,
    syncLeaseStateFromEntry,
    maybeOpenRequestedTranslationCompare: (locale) =>
      entryEditorInteractionController.maybeOpenRequestedTranslationCompare(locale, openTranslationCompare),
    maybeOpenRequestedCollaborationFocus: (request) =>
      entryEditorPageController.syncRequestedCollaborationFocus(request),
    maybeOpenRequestedReviewFocus: (request) =>
      entryEditorPageController.syncRequestedReviewFocus(request),
    setWorkspacePreset: (preset) => {
      workspacePreset = preset;
    },
    getEditorDefaultWorkspace: () => defaultWorkspacePreset,
    availableWorkspacePresetValues: () => ["write", "fullscreen"],
    getCurrentLease: () => currentLease,
    getLeaseRenewTimer: () => leaseRenewTimer,
    setLeaseRenewTimer: (timer) => {
      leaseRenewTimer = timer;
    },
    collaborationSetLocation: (location) => {
      collaboration.setLocation(location);
    },
    getDocumentSessionForField: (field) => documentSessionForField(field as CollectionField),
    getCurrentPresenceActivity: () => currentPresenceActivity(),
    getLocationSignature: () => locationSignature,
    setLocationSignature: (signature) => {
      locationSignature = signature;
    },
    getGetLocaleLabel: () => getLocaleLabel,
    getEntryCollaborators: () => entryCollaborators,
    setSoftWarningBy: (user) => {
      softWarningBy = user as PresenceUser | null;
    },
    getShellStorageKey: () => shellStorageKey,
    getWorkspacePrefsLoaded: () => workspacePrefsLoaded,
    setWorkspacePrefsLoaded: (loaded) => {
      workspacePrefsLoaded = loaded;
    },
    getLeftRailOpen: () => leftRailOpen,
    setLeftRailOpen,
    getRightRailOpen: () => rightRailOpen,
    setRightRailOpen,
    getPreviewOpen: () => previewOpen,
    setPreviewOpen: (open) => {
      previewOpen = open;
    },
    getReviewSurfaceOpen: () => reviewSurfaceOpen,
    setReviewSurfaceOpen: (open) => {
      reviewSurfaceOpen = open;
    },
    getReviewLayout: () => reviewLayout,
    setReviewLayout: (layout) => {
      reviewLayout = layout;
    },
    getWorkspacePreset: () => workspacePreset,
    getDocumentEditingMode: () => documentEditingMode,
    setDocumentEditingMode: (mode) => {
      documentEditingMode = mode;
    },
    getCanUseSourceMode: () => canUseSourceMode,
    getPreviewEnabled: () => previewEnabled,
    getPreviewMode: () => editorPolicy.preview_mode,
    getLocalStorage: () => (typeof localStorage === "undefined" ? null : localStorage),
    getDocumentSessionSaveTimers: () => documentSessionSaveTimers,
    getDocumentSessionSavePromises: () => documentSessionSavePromises,
    destroyAllDocumentRuntimeSessions: () => {
      for (const fieldName of [...documentCollabRuntimeSessions.keys()]) {
        const unsubscribe = documentCollabRuntimeUnsubs.get(fieldName);
        if (unsubscribe) {
          unsubscribe();
          documentCollabRuntimeUnsubs.delete(fieldName);
        }
        const session = documentCollabRuntimeSessions.get(fieldName);
        if (session) {
          session.destroy();
          documentCollabRuntimeSessions.delete(fieldName);
        }
        documentCollabRuntimeState = {
          ...documentCollabRuntimeState,
          [fieldName]: null,
        };
      }
    },
    getDocumentRuntimeUsesFallback: (fieldName) => documentRuntimeUsesFallback(fieldName),
    getDocumentRuntimeSessions: () => documentCollabRuntimeSessions,
    getDocumentRuntimeUnsubs: () => documentCollabRuntimeUnsubs,
    setDocumentRuntimeState: (state) => {
      documentCollabRuntimeState = state;
    },
    getDocumentRuntimeState: () => documentCollabRuntimeState,
    collaborationLatestDocumentStateNotice: (sessionKey) => collaboration.latestDocumentStateNotice(sessionKey),
    getDocumentSessionStates: () => documentSessionStates,
    getDocumentSessionLoadTokens: () => documentSessionLoadTokens,
    documentSessionMaps,
    withDocumentSessionLoadToken,
    loadDocumentSession: (field) => loadDocumentSession(field as CollectionField),
    createDocumentRuntimeSession: (field, sessionKey) => {
      const activeEntry = entry;
      const spaceSlug = app.currentSpace?.slug;
      if (!activeEntry || !spaceSlug) return null;
      const userName = auth.user?.name?.trim() || auth.user?.email?.trim() || "Collaborator";
      const session = new DocumentCollabSession({
        spaceSlug,
        collection: collectionName,
        entryId: activeEntry.id,
        fieldName: field.name,
        locale: documentFieldLocale(field as CollectionField) || undefined,
        sessionKey,
        user: {
          name: userName,
          color: collaborationUserColor(auth.user?.email || auth.user?.id || userName),
        },
      });
      const unsubscribe = session.subscribe((snapshot) => {
        documentCollabRuntimeState = {
          ...documentCollabRuntimeState,
          [field.name]: snapshot,
        };
      });
      return { session, unsubscribe };
    },
  });
  const {
    applyWorkspacePreset,
    loadRuntimeStatus,
    load,
    loadReviewState,
    loadReviewParticipants,
    inspectLease,
    acquireLease,
    startLeaseRenewal,
    stopLeaseRenewal,
    releaseLease,
    takeoverEditing,
    syncActivePresenceField,
    maybeQueueFallbackDocumentSessionLoad,
    syncDocumentRuntimeSessions,
    syncCollaborationLocation,
    syncLeaseFromCollaboration,
    syncSoftWarning,
    loadWorkspacePrefs,
    persistWorkspacePrefs,
    enforceWorkspaceAvailability,
    enforceVisualModeWhenSourceDisabled,
    maybeOpenPreviewByPolicy,
    cleanupOnDestroy,
  } = entryEditorShellController;

  const entryEditorController = createEntryEditorController({
    getSpaceSlug: () => app.currentSpace?.slug ?? "",
    getCollectionName: () => collectionName,
    getEntryId: () => entryId,
    getIsNew: () => isNew,
    getEntry: () => entry,
    setEntry: (nextEntry) => {
      entry = nextEntry;
    },
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getLocalizationActive: () => localizationActive,
    getCompareableTranslations: () => compareableTranslations,
    getLocalizedFields: () => localizedFields,
    getVisibleFields: () => visibleFields,
    getWorkspacePreset: () => workspacePreset,
    applyWorkspacePreset,
    getReviewSurfaceOpen: () => reviewSurfaceOpen,
    setReviewSurfaceOpen: (open) => {
      reviewSurfaceOpen = open;
    },
    setReviewLoading: (nextLoading) => {
      reviewLoading = nextLoading;
    },
    setLiveCompareLoading: (nextLoading) => {
      liveCompareLoading = nextLoading;
    },
    setLoadingSideBySide: (nextLoading) => {
      loadingSideBySide = nextLoading;
    },
    setShowSideBySide: (open) => {
      showSideBySide = open;
    },
    applyCompareState: (nextState) => {
      compareFocusedField = nextState.compareFocusedField;
      reviewFields = nextState.reviewFields;
      reviewCompareMode = nextState.reviewCompareMode;
      reviewStaticCompareSnapshot = nextState.reviewStaticCompareSnapshot;
      reviewDraftCompareSide = nextState.reviewDraftCompareSide;
      reviewDraftCompareLabel = nextState.reviewDraftCompareLabel;
      reviewLeftVersion = nextState.reviewLeftVersion;
      reviewRightVersion = nextState.reviewRightVersion;
      reviewLeftLabel = nextState.reviewLeftLabel;
      reviewRightLabel = nextState.reviewRightLabel;
    },
    currentDraftReviewSnapshot,
    preferredCompareField: (focusFieldName = "") =>
      entryEditorInteractionController.preferredCompareField(focusFieldName),
    entryToReviewSnapshot,
    translationStatusLabel,
    getLocaleLabel,
    setCompareFocusedField: (fieldName) => {
      compareFocusedField = fieldName;
    },
    getReviewStaticCompareSnapshot: () => reviewStaticCompareSnapshot,
    getReviewDraftCompareSide: () => reviewDraftCompareSide,
    getReviewDraftCompareLabel: () => reviewDraftCompareLabel,
    getReviewCompareMode: () => reviewCompareMode,
    syncCompareState: (nextState) => {
      if (!nextState) return;
      reviewLeftVersion = nextState.reviewLeftVersion;
      reviewRightVersion = nextState.reviewRightVersion;
      reviewLeftLabel = nextState.reviewLeftLabel;
      reviewRightLabel = nextState.reviewRightLabel;
    },
    getPendingReviewDecisionNote: () => reviewDecisionNote,
    setReviewState: (nextState) => {
      reviewState = nextState;
    },
    getReviewState: () => reviewState,
    setReviewStateMutating: (value) => {
      reviewStateMutating = value;
    },
    getRequiredApprovalCount: () => requiredApprovalCount,
    setShowReviewDecisionDialog: (open) => {
      showReviewDecisionDialog = open;
    },
    setPendingReviewDecision: (value) => {
      pendingReviewDecision = value;
    },
    setReviewDecisionNote: (value) => {
      reviewDecisionNote = value;
    },
    getReviewParticipantsSelectedIds: () => selectedReviewerIds,
    getCanReviewEntries: () => canReviewEntries,
    getCanApproveEntries: () => canApproveEntries,
    getReviewStateAssigneesCount: () => reviewState?.assignees?.length ?? 0,
    getReviewAssigneesMutating: () => reviewAssigneesMutating,
    setReviewAssigneesMutating: (value) => {
      reviewAssigneesMutating = value;
    },
    setShowReviewerDialog: (open) => {
      showReviewerDialog = open;
    },
    documentSessionMaps,
    applyDocumentSessionMaps,
    documentFieldSnapshot,
    entryDocumentFieldSnapshot,
    documentFieldLocale,
    getDocumentCollaborationRealtimeEnabled: () => Boolean(documentCollaboration?.realtime_enabled),
    getDocumentSessionStates: () => documentSessionStates,
    applyDocumentSessionState: (field, state) =>
      entryEditorInteractionController.applyDocumentSessionState(field as CollectionField, state),
    getFormData: () => formData,
    setFormData: (data) => {
      formData = data;
    },
    syncSourceDraft: (fieldName, value) =>
      entryEditorInteractionController.syncSourceDraft(fieldName, value),
    getDocumentFields: () => documentFields,
    getFieldAccessLevel: fieldAccessLevel,
    getDocumentSessionSaveTimers: () => documentSessionSaveTimers,
    getDocumentSessionSavePromises: () => documentSessionSavePromises,
    setSharedDraftResetSubmitting: (value) => {
      sharedDraftResetSubmitting = value;
    },
    getSharedDraftResetTargetField: () => sharedDraftResetTargetField,
    setShowSharedDraftResetDialog: (open) => {
      showSharedDraftResetDialog = open;
    },
    setSharedDraftResetTargetField: (field) => {
      sharedDraftResetTargetField = field;
    },
    pendingDocumentSessionStateForField,
    documentSessionStateForField,
    onReloadFromServer: () => entryEditorInteractionController.reloadFromServer(),
    setSaving: (value) => {
      saving = value;
    },
    getSaving: () => saving,
    getCurrentLease: () => currentLease,
    applySavedEntry: (saved) => entryEditorInteractionController.applySavedEntry(saved),
    onSaveError: (err, fallback) => entryEditorInteractionController.handleSaveError(err, fallback),
    writableEntryData,
    getStatus: () => status,
    getCommentMode: () => commentMode,
    serializedScheduledAt,
    getCanEditCurrentEntry: () => canEditCurrentEntry,
    getCanDeleteCurrentEntry: () => canDeleteCurrentEntry,
    getCanCreateEntries: () => canCreateEntries,
    setDeleting: (value) => {
      deleting = value;
    },
    setDuplicating: (value) => {
      duplicating = value;
    },
    getReviewReadyForLive: () => reviewReadyForLive,
    getTranslateTargetLocale: () => translateTargetLocale,
    setCreatingTranslation: (value) => {
      creatingTranslation = value;
    },
    setShowTranslateDialog: (open) => {
      showTranslateDialog = open;
    },
    setTranslateTargetLocale: (locale) => {
      translateTargetLocale = locale;
    },
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
    },
    editorSnapshot,
    getScheduledAtRaw: () => scheduledAt,
    getCurrentLocaleForSnapshot: () => currentLocale,
  });
  const {
    openVersionCompare,
    openDraftToLiveCompare,
    syncLiveCompareSnapshot,
    openTranslationCompare,
    updateEntryReviewState,
    saveReviewAssignees,
    loadDocumentSession,
    flushDocumentSessionMaterialization,
    confirmSharedDraftReset,
    inspectPersistedSharedDraft,
    handleSave,
    handleDelete,
    changeStatus,
    handleDuplicate,
    createTranslation,
    handleSchedule,
  } = entryEditorController;
  const entryEditorInteractionController = createEntryEditorInteractionController({
    getSpaceSlug: () => app.currentSpace?.slug ?? "",
    getCollectionName: () => collectionName,
    getEntryId: () => entryId,
    getIsNew: () => isNew,
    getEntry: () => entry,
    setEntry: (nextEntry) => {
      entry = nextEntry;
    },
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getVisibleFields: () => visibleFields,
    getDocumentFields: () => documentFields,
    getDocumentEditingMode: () => documentEditingMode,
    setDocumentEditingModeState: (mode) => {
      documentEditingMode = mode;
    },
    getFieldAccessLevel: fieldAccessLevel,
    getFormData: () => formData,
    setFormData: (data) => {
      formData = data;
    },
    setField,
    getSourceDraftState: () => ({
      drafts: sourceDrafts,
      liveDrafts: sourceLiveDrafts,
      errors: sourceErrors,
      liveDrift: sourceLiveDrift,
    }),
    setSourceDraftState: (state) => {
      sourceDrafts = state.drafts;
      sourceLiveDrafts = state.liveDrafts;
      sourceErrors = state.errors;
      sourceLiveDrift = state.liveDrift;
    },
    sourceLiveDraftValue,
    sourceDraftValue,
    sourceDraftDirty,
    sourceDraftNeedsRecovery,
    readySourceFields,
    writableSourceFields,
    currentDraftReviewSnapshot,
    getReviewThreads: () => reviewThreads,
    setReviewThreads: (threads) => {
      reviewThreads = threads;
    },
    getOpenSuggestionThreads: () => openSuggestionThreads,
    getNextApplicableSuggestionThread: () => nextApplicableSuggestionThread,
    getSelectedReviewField: () => selectedReviewField,
    setSelectedReviewField: (fieldName) => {
      selectedReviewField = fieldName;
    },
    getFocusedReviewThreadId: () => focusedReviewThreadId,
    setFocusedReviewThreadId: (threadId) => {
      focusedReviewThreadId = threadId;
    },
    getReviewThreadFilterHint: () => reviewThreadFilterHint,
    setReviewThreadFilterHint: (filter) => {
      reviewThreadFilterHint = filter;
    },
    getCompareFocusedField: () => compareFocusedField,
    setCompareFocusedField: (fieldName) => {
      compareFocusedField = fieldName;
    },
    getHighlightedField: () => highlightedField,
    setHighlightedField: (fieldName) => {
      highlightedField = fieldName;
    },
    getFieldHighlightTimer: () => fieldHighlightTimer,
    setFieldHighlightTimer: (timer) => {
      fieldHighlightTimer = timer;
    },
    getDocumentReviewFocus: () => documentReviewFocus,
    setDocumentReviewFocus: (next) => {
      documentReviewFocus = next;
    },
    getDocumentReviewSelections: () => documentReviewSelections,
    setDocumentReviewSelections: (next) => {
      documentReviewSelections = next;
    },
    getDocumentSuggestionApplications: () => documentSuggestionApplications,
    setDocumentSuggestionApplications: (next) => {
      documentSuggestionApplications = next;
    },
    touchDocumentPresenceField: (fieldName) => {
      activeDocumentPresenceField = fieldName;
    },
    applyWorkspacePreset,
    getWorkspacePreset: () => workspacePreset,
    setRightRailOpen,
    getEmphasizedCompareFields: () => emphasizedCompareFields,
    getRelationPickerFieldDefinition: () => relationPickerFieldDefinition,
    getRelationPickerField: () => relationPickerField,
    relationAllowsMultiple,
    setRelationPickerOpen: (open) => {
      relationPickerOpen = open;
    },
    setRelationPickerField: (fieldName) => {
      relationPickerField = fieldName;
    },
    setRelationPickerTarget: (target) => {
      relationPickerTarget = target;
    },
    setAssetPickerOpen: (open) => {
      assetPickerOpen = open;
    },
    getAssetPickerField: () => assetPickerField,
    setAssetPickerField: (fieldName) => {
      assetPickerField = fieldName;
    },
    setCommentMode: (mode) => {
      commentMode = mode;
    },
    setScheduledAt: (value) => {
      scheduledAt = value;
    },
    setShowTranslateDialog: (open) => {
      showTranslateDialog = open;
    },
    setTranslateTargetLocale: (locale) => {
      translateTargetLocale = locale;
    },
    getBaseLocaleTranslation: () => baseLocaleTranslation,
    getCompareableTranslations: () => compareableTranslations,
    getCurrentLocaleValue: () => currentLocale,
    setShowSideBySide: (open) => {
      showSideBySide = open;
    },
    setSideBySideLocale: (locale) => {
      sideBySideLocale = locale;
    },
    setReviewLayout: (layout) => {
      reviewLayout = layout;
    },
    openVersionCompare,
    openDraftToLiveCompare,
    openTranslationCompare,
    reloadReviewState: (targetEntryId) => entryEditorPageController.reloadReviewStateWithStatus(targetEntryId),
    getCanReviewEntries: () => canReviewEntries,
    getCanResolveReviewThreads: () => canResolveReviewThreads,
    getCanEditCurrentEntry: () => canEditCurrentEntry,
    getCanUseSourceMode: () => canUseSourceMode,
    getCanApproveEntries: () => canApproveEntries,
    getReviewState: () => reviewState,
    setReviewDecisionNote: (note) => {
      reviewDecisionNote = note;
    },
    setPendingReviewDecision: (status) => {
      pendingReviewDecision = status;
    },
    setShowReviewDecisionDialog: (open) => {
      showReviewDecisionDialog = open;
    },
    setShowSharedDraftResetDialog: (open) => {
      showSharedDraftResetDialog = open;
    },
    setSharedDraftResetTargetField: (field) => {
      sharedDraftResetTargetField = field;
    },
    getLatestChangesRequestedDecisionNote: () => latestChangesRequestedDecision?.note ?? "",
    getOpenReviewTargets: () => openReviewTargets,
    fieldDefinition,
    getHasLiveBaseline: () => hasLiveBaseline,
    getAppliedSuggestionBlockerCount: () => appliedSuggestionBlockerCount,
    getSelectedReviewerIds: () => selectedReviewerIds,
    setSelectedReviewerIds: (ids) => {
      selectedReviewerIds = ids;
    },
    setShowReviewerDialog: (open) => {
      showReviewerDialog = open;
    },
    getReviewStateAssignees: () => reviewState?.assignees ?? [],
    buildSavedEntryState: (saved) => buildSavedEntryEditorState({
      entry: saved,
      currentLocale,
      formatDateTimeLocal,
      editorSnapshot,
    }),
    syncLeaseStateFromEntry,
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
    },
    setStaleConflict: (conflict) => {
      staleConflict = conflict;
    },
    documentSessionMaps,
    applyDocumentSessionMaps,
    documentFieldLocale,
    entryDocumentFieldSnapshot,
    pendingDocumentSessionStateForField,
    documentSessionStateForField,
    mergeDocumentCollaborationFieldStateEntry: ({ entry, field, locale, state, entryDocumentSnapshot }) =>
      mergeDocumentCollaborationFieldState({ entry, field, locale, state, entryDocumentSnapshot }),
    setReviewStateFromConflict: (state) => {
      reviewState = state;
    },
    setLeaseBlockedBy: (lease) => {
      leaseBlockedBy = lease;
    },
    setCurrentLease: (lease) => {
      currentLease = lease;
    },
    setReviewThreadReloadNonce: (updater) => {
      reviewThreadReloadNonce = updater(reviewThreadReloadNonce);
    },
    reviewTargetSummaryFromTargets,
    loadEntryForReload: load,
    inspectLeaseForReload: inspectLease,
    setLoadRequestedKey: (key) => {
      loadRequestedKey = key;
    },
  });
  const {
    syncSourceDraft,
    setDocumentField,
    updateDocumentReviewSelection,
    clearDocumentReviewSelection,
    clearFieldReviewFocus,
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
    resolveReviewThread,
    reopenReviewThread,
    rejectReviewSuggestion,
    markSuggestionPending,
    handleDocumentReviewAnchorClick,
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
  } = entryEditorInteractionController;
  entryEditorPageController = createEntryEditorPageController({
    getSpaceSlug: () => app.currentSpace?.slug ?? "",
    getCollectionName: () => collectionName,
    getEntryId: () => entryId,
    getIsNew: () => isNew,
    getLoading: () => loading,
    getEntry: () => entry,
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getVisibleFields: () => visibleFields,
    getCompareableTranslations: () => compareableTranslations,
    getCanReviewEntries: () => canReviewEntries,
    getCanApproveEntries: () => canApproveEntries,
    getEffectiveEntryLockingMode: () => effectiveEntryLockingMode,
    getWorkspacePreset: () => workspacePreset,
    getCurrentLease: () => currentLease,
    getLeaseBlockedBy: () => leaseBlockedBy,
    getReviewSurfaceOpen: () => reviewSurfaceOpen,
    getReviewCompareMode: () => reviewCompareMode,
    getSelectedReviewField: () => selectedReviewField,
    getCompareFocusedField: () => compareFocusedField,
    getHighlightedField: () => highlightedField,
    getActiveDocumentPresenceField: () => activeDocumentPresenceField,
    getDocumentFields: () => documentFields,
    getShellStorageKey: () => shellStorageKey,
    getCollectionLoaded: () => Boolean(collection),
    getCurrentLocaleDocumentCompatibilitySummary: () => currentLocaleDocumentCompatibilitySummary ?? "",
    getCollectionLocalized: () => collectionLocalized,
    getHasLiveBaseline: () => hasLiveBaseline,
    getReviewThreads: () => reviewThreads,
    getReviewThreadId: () => focusedReviewThreadId,
    getOpenSuggestionThreadsCount: () => openSuggestionThreads.length,
    getLeaseBootstrapKey: () => leaseBootstrapKey,
    getLoadRequestedKey: () => loadRequestedKey,
    getRuntimeRequestedSpace: () => runtimeRequestedSpace,
    getReviewerDirectoryKey: () => reviewerDirectoryKey,
    setReviewerDirectoryKey: (value) => {
      reviewerDirectoryKey = value;
    },
    setReviewParticipants: (participants) => {
      reviewParticipants = participants as ReviewParticipant[];
    },
    setReviewParticipantsLoading: (value) => {
      reviewParticipantsLoading = value;
    },
    setLoadRequestedKey: (value) => {
      loadRequestedKey = value;
    },
    setRuntimeRequestedSpace: (value) => {
      runtimeRequestedSpace = value;
    },
    setLeaseBootstrapKey: (value) => {
      leaseBootstrapKey = value;
    },
    setCurrentLease: (lease) => {
      currentLease = lease;
    },
    setLeaseBlockedBy: (lease) => {
      leaseBlockedBy = lease;
    },
    setSelectedReviewField: (value) => {
      selectedReviewField = value;
    },
    setCompareFocusedField: (value) => {
      compareFocusedField = value;
    },
    setHighlightedField: (value) => {
      highlightedField = value;
    },
    setActiveDocumentPresenceField: (value) => {
      activeDocumentPresenceField = value;
    },
    setReviewStateLoading: (value) => {
      reviewStateLoading = value;
    },
    setReviewThreads: (threads) => {
      reviewThreads = threads;
    },
    setShowSideBySide: (value) => {
      showSideBySide = value;
    },
    setSideBySideLocale: (value) => {
      sideBySideLocale = value;
    },
    setScheduledAt: (value) => {
      scheduledAt = value;
    },
    setReviewLayout: (value) => {
      reviewLayout = value;
    },
    setCommentMode: (value) => {
      commentMode = value;
    },
    setRelationPickerField: (value) => {
      relationPickerField = value;
    },
    setRelationPickerTarget: (value) => {
      relationPickerTarget = value;
    },
    setRelationPickerOpen: (value) => {
      relationPickerOpen = value;
    },
    setAssetPickerField: (value) => {
      assetPickerField = value;
    },
    setAssetPickerOpen: (value) => {
      assetPickerOpen = value;
    },
    setFocusedReviewThreadId: (value) => {
      focusedReviewThreadId = value;
    },
    setRightRailOpen,
    setDocumentReviewFocus: (updater) => {
      documentReviewFocus = updater(documentReviewFocus);
    },
    setReviewThreadFilterHint: (value) => {
      reviewThreadFilterHint = value;
    },
    resolveField: (fieldName) => visibleFields.find((item) => item.name === fieldName) ?? null,
    syncLiveCompareSnapshot,
    loadReviewParticipants,
    load,
    loadRuntimeStatus,
    inspectLease,
    startLeaseRenewal,
    stopLeaseRenewal,
    syncActivePresenceField,
    maybeQueueFallbackDocumentSessionLoad,
    syncDocumentRuntimeSessions,
    syncCollaborationLocation,
    syncLeaseFromCollaboration,
    syncSoftWarning,
    loadWorkspacePrefs,
    enforceWorkspaceAvailability,
    enforceVisualModeWhenSourceDisabled,
    maybeOpenPreviewByPolicy,
    persistWorkspacePrefs,
    openTranslationCompare,
    openDraftToLiveCompare,
    focusComparedField,
    setDocumentEditingMode,
    applyWorkspacePreset,
    inspectPersistedSharedDraft,
    openFocusedReviewThread,
    applyNextSuggestionForField,
    applyReviewSuggestionById,
    documentSessionUpdatedLabel: (state) => documentSessionUpdatedLabel(state ?? null),
    reloadReviewState: (targetEntryId) => entryEditorPageController.reloadReviewStateWithStatus(targetEntryId),
    getCollaborationLeases: () => collaboration.leases,
  });
  const {
    syncRequestedReviewFocus,
    syncRequestedCollaborationFocus,
    syncReviewSurfaceCompare,
    syncReviewerDirectoryRequest,
    syncLoadRequest,
    syncRuntimeRequest,
    syncLeaseBootstrap,
    syncLeaseRenewal,
    syncPresenceAndSessions,
    syncLeaseFromCollaboration: syncPageLeaseFromCollaboration,
    syncWorkspaceChrome,
    reloadReviewStateWithStatus,
    syncSelectedReviewFieldVisibility,
    syncCompareFieldVisibility,
    updateScheduledAtValue,
    handleWorkspacePresetChange,
    handleDocumentEditingModeChange,
    handleReviewLayoutChange,
    handleCompareFieldSelection,
    handleCompareFieldOpen,
    handleCompareFieldReview,
    handleCompareFieldApplyNextSuggestion,
    handleCompareFieldApplyNextSuggestionAndResolve,
    handleCompareThreadSuggestion,
    handleCompareThreadSuggestionAndResolve,
    handleDocumentSessionUpdatedLabel,
    handleOpenRelationPicker,
    handleOpenAssetPicker,
    handleCommentModeChange,
    handleReviewThreadsLoaded,
    handleOpenDraftTranslation,
    loadSideBySideEntry,
  } = entryEditorPageController;

  $effect(() => {
    shellStorageKey;
    workspacePrefsLoaded = false;
  });

  $effect(() => {
    app.currentSpace?.slug;
    collectionName;
    canReviewEntries;
    canApproveEntries;
    untrack(syncReviewerDirectoryRequest);
  });

  $effect(() => {
    app.currentSpace?.slug;
    collectionName;
    entryId;
    untrack(syncLoadRequest);
  });

  $effect(() => {
    app.currentSpace?.slug;
    untrack(syncRuntimeRequest);
  });

  $effect(() => {
    app.currentSpace?.slug;
    isNew;
    entryId;
    loading;
    entry?.id;
    effectiveEntryLockingMode;
    untrack(syncLeaseBootstrap);
  });

  $effect(() => {
    syncLeaseRenewal();
    return () => {
      stopLeaseRenewal();
    };
  });

  $effect(() => {
    app.currentSpace?.slug;
    entry?.id;
    currentLocale;
    activeDocumentPresenceField;
    workspacePreset;
    documentEditingMode;
    reviewSurfaceOpen;
    selectedReviewField;
    compareFocusedField;
    focusedReviewThreadId;
    reviewCompareMode;
    documentFields.map((field) => `${field.name}:${field.localized ? "localized" : "shared"}`).join("|");
    untrack(syncPresenceAndSessions);
  });

  $effect(() => {
    syncPageLeaseFromCollaboration();
  });

  $effect(() => {
    syncSoftWarning();
  });

  $effect(() => {
    shellStorageKey;
    collection?.id;
    workspacePreset;
    canUseSourceMode;
    previewEnabled;
    editorPolicy.preview_mode;
    compactMode;
    untrack(syncWorkspaceChrome);
  });

  onDestroy(() => {
    if (fieldHighlightTimer) {
      clearTimeout(fieldHighlightTimer);
    }
    cleanupOnDestroy();
  });

  $effect(() => {
    syncReviewSurfaceCompare();
  });

  let nextApplicableSuggestionThread = $derived.by(() => {
    if (openSuggestionThreads.length === 0) return null;
    return openSuggestionThreads.find((thread) => {
      if (!thread.field_name) return false;
      const field = visibleFields.find((item) => item.name === thread.field_name) ?? null;
      return threadAppliesToCurrentLocale(thread, field);
    }) ?? openSuggestionThreads[0];
  });

  let currentLocaleDocumentCompatibilitySummary = $derived(
    localizedDocumentCompatibilitySummaryForData(formData),
  );

  let relationPickerFieldDefinition = $derived(fields.find((item) => item.name === relationPickerField) ?? null);
  let relationPickerSelected = $derived(relationPickerFieldDefinition ? relationValues(relationPickerFieldDefinition) : []);
  let relationPickerIsMultiple = $derived(relationPickerFieldDefinition ? relationAllowsMultiple(relationPickerFieldDefinition) : false);
  let shellViewModel = $derived.by(() => buildEntryEditorShellViewModel({
    collectionName,
    collection,
    entry,
    entryId,
    isNew,
    formData,
    status,
    commentMode,
    scheduledAt,
    currentLocale,
    defaultLocale,
    collectionLocalized,
    localizationActive,
    availableLocales,
    rtlLocales: RTL_LOCALES,
    translations,
    compareableTranslations,
    missingLocales,
    firstMissingTranslationLocale,
    firstDraftTranslation,
    translationProgressLabel,
    translationReadyForLive,
    translationHealthMessage,
    translationStatusLabel,
    getTranslationStatus,
    getLocaleLabel,
    localizedFieldsCount: localizedFields.length,
    sharedFieldsCount: sharedFields.length,
    nonLiveTranslationCount,
    baseLocaleTranslation,
    translationCompletionPolicy,
    loading,
    saving,
    deleting,
    duplicating,
    staleConflict,
    canOverrideLocks,
    canCreateEntries,
    canDeleteCurrentEntry,
    canEditCurrentEntry,
    canUseSourceMode,
    canReviewEntries,
    canApproveEntries,
    canResolveReviewThreads,
    reviewStateLoading,
    reviewStateMutating,
    reviewParticipantsLoading,
    reviewAssigneesMutating,
    requiredApprovalCount,
    remainingApprovals,
    approvalCapableReviewerCount,
    reviewReadyForLive,
    reviewGateMessage,
    reviewState,
    reviewStateVariant,
    reviewStateLabel,
    liveState,
    openReviewThreadCount,
    suggestionBlockerCount,
    appliedSuggestionBlockerCount,
    latestChangesRequestedDecisionNote: reviewState?.status === "changes_requested" ? (latestChangesRequestedDecision?.note ?? "") : "",
    reviewRecoverySummary: reviewRecoverySummaryLabel(),
    primaryReviewBlocker: primaryReviewBlocker(),
    nextApplicableSuggestionThread,
    openReviewTargets,
    latestChangesRequestedDecision,
    reviewTargetMatchesCurrentLocale,
    reviewTargetScopeLabel,
    reviewTargetLocaleLabel,
    reviewTargetAnchorLabel,
    reviewTargetSuggestionLabel,
    reviewTargetAnchorQuote,
    reviewFocusFields,
    generalOpenThreadCount: generalOpenThreadCount(),
    openFieldReview,
    clearFieldReviewFocus,
    selfApprovalBlocked,
    currentUserAssignedReviewer,
    currentUserApprovedReview,
    reviewPolicyRequired,
    reviewAssignmentRequired,
    workflowProfile: editorPolicy.workflow_profile,
    effectiveEntryLockingMode,
    approvalProgressLabel,
    visibleFields,
    fieldsCount: fields.length,
    documentFields,
    formPreviewSlug: typeof formData.slug === "string" ? formData.slug : entry?.slug || "",
    previewLocale: currentLocale || entry?.locale || defaultLocale,
    editorSummary,
    compactMode,
    editorOutline,
    workspacePreset,
    leftRailOpen,
    leftRailCollapsed,
    rightRailOpen,
    activeRightPanel,
    hasDocumentFields,
    previewOpen,
    previewEnabled,
    previewModeLabel,
    editorGridClass,
    documentEditingMode,
    documentSessionMode: effectiveDocumentSessionMode,
    inlinePreviewOpen,
    splitPreviewOpen,
    reviewSurfaceOpen,
    reviewCompareMode,
    reviewLayout,
    reviewLoading,
    reviewLeftVersion,
    reviewRightVersion,
    reviewFields,
    reviewLeftLabel,
    reviewRightLabel,
    reviewThreads,
    reviewThreadReloadNonce,
    discussionComposerMode,
    selectedReviewField,
    compareFocusedField,
    highlightedField,
    focusedReviewThreadId,
    focusedReviewThread,
    reviewThreadFilterHint,
    emphasizedCompareFields,
    extensionBlockTypes,
    selectedFieldCollaborators: compareFieldCollaborators(),
    focusedThreadCollaborators: focusedReviewThreadCollaborators(),
    documentReviewFocus,
    documentSuggestionApplications,
    documentReviewSelections,
    documentReviewSelectionRects,
    inlineDiscussion,
    fieldReadOnly,
    fieldScopeVariant,
    fieldScopeLabel,
    fieldAccessLabel,
    fieldAccessVariant,
    fieldOpenThreadCount,
    fieldResolvedThreadCount,
    fieldInputDirection,
    setField,
    isDocumentField,
    sourceErrors,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    sourceDraftDirty,
    commitSourceDraft,
    resetSourceDraftToLive,
    openDraftToLiveCompare,
    documentRuntimeSession,
    documentRuntimeStatusTone,
    documentRuntimeStatusLabel,
    documentRuntimeRecoveredLocally,
    fieldAnchoredOpenThreads,
    documentRuntimeStateForField,
    documentRuntimeStatusMessage,
    fieldDocumentSourceCompatibilitySummary,
    fieldDocumentSourceCompatibilityIssues,
    sourceDraftValue,
    updateSourceDraft,
    touchDocumentPresenceField,
    setDocumentField,
    syncSourceDraft,
    updateDocumentReviewSelection,
    setDocumentReviewSelectionRect,
    handleTrackedSuggestionCapture,
    commitPendingTrackedSuggestions,
    handleSuggestionApplyResult,
    handleDocumentReviewAnchorClick: handleInlineDocumentReviewAnchorClick,
    editorAllowedBlocks,
    fieldReviewAnchors: fieldReviewAnchorsWithTrackedDraft,
    documentFieldHtml,
    documentFieldCollaborators,
    documentFieldIsActiveSession,
    documentFieldLocale,
    documentFieldCoordinationHint,
    documentSessionStateForField,
    documentSessionLoadingField,
    documentSessionSyncing,
    documentSessionHasUnsyncedLocalChanges,
    pendingDocumentSessionStateForField,
    collaboratorCountByActivity,
    collaboratorInitials,
    collaboratorScopeLabel,
    collaboratorActivityLabel,
    documentSessionUpdatedLabel: handleDocumentSessionUpdatedLabel,
    documentCollaboration,
    documentCollaborationModesLabel,
    documentCollaborationSessions,
    documentCollaborationFieldStates,
    documentCollaborationStateForField,
    documentFieldRecoveryAvailable,
    documentFieldRecoveryRecommended,
    requestSharedDraftReset,
    documentRuntimeUsesFallback,
    inspectPersistedSharedDraft,
    documentFieldRecoveryMessage,
    acceptRemoteDocumentSession,
    dismissRemoteDocumentSession,
    documentSessionSyncError,
    fieldAnchoredOpenThreadCount,
    fieldPendingSuggestionCount,
    fieldAppliedSuggestionCount,
    nextAnchoredReviewThread,
    moveFieldReviewAnchor,
    activeAnchoredReviewThreadIndex,
    fieldAnchoredThreadLabel,
    canApplyReviewSuggestion,
    applyReviewSuggestion,
    applyAndResolveReviewSuggestion,
    resolveReviewThread,
    reopenReviewThread,
    rejectReviewSuggestion,
    markSuggestionPending,
    focusReviewThread: focusReviewThreadInline,
    fieldDocumentCompatibilityIssues,
    fieldDocumentCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilityIssues,
    fieldJsonValue,
    relationValues,
    relationAllowsMultiple,
    openRelationPicker: handleOpenRelationPicker,
    openAssetPicker: handleOpenAssetPicker,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
    onOpenSchemaBuilder: () => navigate(`/settings/collections/${collectionName}`),
    availableStatuses,
    onchangestatus: changeStatus,
    onsetcommentmode: handleCommentModeChange,
    schedulerStatusLoading,
    runtimeStatus,
    onupdatescheduledat: updateScheduledAtValue,
    onhandleschedule: handleSchedule,
    collaborationFieldLabel,
    documentCollabFieldHealthTone,
    documentCollabFieldHealthLabel,
    documentCollabSessionScopeLabel,
    documentCollabSessionActivityLabel,
    documentCollabFieldStateScopeLabel,
    documentCollabFieldStateLabel,
    openDocumentCollabFieldState,
    entryCollaborators,
    activePresenceDocumentField,
    activeDocumentSessionCollaborators: activeDocumentSessionCollaborators(),
    activeDocumentSessionCoordinationHint: activeDocumentSessionCoordinationHint(),
    activeDocumentSessionState,
    activeDocumentPendingState,
    activeDocumentRuntimeTone: activePresenceDocumentField ? documentRuntimeStatusTone(activePresenceDocumentField.name) : "outline",
    activeDocumentRuntimeLabel: activePresenceDocumentField ? documentRuntimeStatusLabel(activePresenceDocumentField.name) : "",
    activeDocumentRuntimeMessage: activePresenceDocumentField ? documentRuntimeStatusMessage(activePresenceDocumentField.name) : "",
    activeDocumentFieldHealthTone: activePresenceDocumentField ? documentCollabFieldHealthTone(activePresenceDocumentField.name) : "outline",
    activeDocumentFieldHealthLabel: activePresenceDocumentField ? documentCollabFieldHealthLabel(activePresenceDocumentField.name) : "",
    activeDocumentFieldHealthMessage: activePresenceDocumentField ? (documentFieldBootstrap(activePresenceDocumentField.name)?.health_message ?? "") : "",
    activeDocumentFieldCheckpointSeq: activePresenceDocumentField ? (documentFieldBootstrap(activePresenceDocumentField.name)?.checkpoint_last_seq ?? 0) : 0,
    activeDocumentFieldHasCheckpoint: Boolean(activePresenceDocumentField && documentFieldBootstrap(activePresenceDocumentField.name)?.checkpoint_updated_at),
    activeDocumentFieldRecoveryAvailable: Boolean(activePresenceDocumentField && documentFieldRecoveryAvailable(activePresenceDocumentField.name)),
    activeDocumentFieldRecoveryRecommended: Boolean(activePresenceDocumentField && documentFieldRecoveryRecommended(activePresenceDocumentField.name)),
    activeDocumentFieldRecoveryMessage: activePresenceDocumentField ? documentFieldRecoveryMessage(activePresenceDocumentField.name) : "",
    activeDocumentFieldAheadOfSaved: Boolean(activePresenceDocumentField && documentCollaborationStateForField(activePresenceDocumentField.name)?.diverged_from_entry),
    activeDocumentFieldLocalDraftDiffers: Boolean(activePresenceDocumentField && documentSessionHasUnsyncedLocalChanges(activePresenceDocumentField.name)),
    activeDocumentFieldUsesFallback: Boolean(activePresenceDocumentField && documentRuntimeUsesFallback(activePresenceDocumentField.name)),
    activeDocumentFieldSessionCount: activePresenceDocumentField ? documentCollabSessionsForField(activePresenceDocumentField.name).length : 0,
    activeDocumentScopeLabel: activePresenceDocumentField
      ? (documentFieldLocale(activePresenceDocumentField)
        ? getLocaleLabel(documentFieldLocale(activePresenceDocumentField))
        : "Shared")
      : "Shared",
    activeReviewerCount:
      collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_thread") +
      collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_field"),
    activeCompareCount: collaboratorCountByActivity(activeDocumentSessionCollaborators(), "compare_field"),
    activeSourceCount: collaboratorCountByActivity(activeDocumentSessionCollaborators(), "source_field"),
    activeDocumentSessionUpdatedLabel: activeDocumentSessionState ? documentSessionUpdatedLabel(activeDocumentSessionState) : "",
    activeDocumentSessionLoading: Boolean(activePresenceDocumentField && documentSessionLoadingField(activePresenceDocumentField.name)),
    activeDocumentSessionSyncing: Boolean(activePresenceDocumentField && documentSessionSyncing(activePresenceDocumentField.name)),
    onrequestshareddraftreset: () => activePresenceDocumentField && requestSharedDraftReset(activePresenceDocumentField),
    oninspectpersisteddraft: () => activePresenceDocumentField && void inspectPersistedSharedDraft(activePresenceDocumentField),
    oncomparetolive: () => activePresenceDocumentField && void openDraftToLiveCompare(activePresenceDocumentField.name),
    onacceptremotedraft: () => activePresenceDocumentField && acceptRemoteDocumentSession(activePresenceDocumentField),
    ondismissremotedraft: () => activePresenceDocumentField && dismissRemoteDocumentSession(activePresenceDocumentField.name),
    reviewPolicy: editorPolicy.review_policy,
    selectionAnchor: activeReviewSelection,
    onclearselectionanchor: clearInlineReviewSelection,
    onthreadfocus: focusReviewThreadInline,
    onapplysuggestion: applyReviewSuggestion,
    onapplyandresolveworkflow: applyAndResolveReviewSuggestion,
    onresolvereviewthread: resolveReviewThread,
    onreopenreviewthread: reopenReviewThread,
    onrejectreviewsuggestion: rejectReviewSuggestion,
    onmarksuggestionpending: markSuggestionPending,
    onthreadschange: handleReviewThreadsChanged,
    onthreadsloaded: handleReviewThreadsLoaded,
    onopendiscussionpanel: openDiscussionPanel,
    onopeninlinediscussion: openInlineDiscussion,
    oncloseinlinediscussion: closeInlineDiscussion,
    onclearactivereviewselection: clearInlineReviewSelection,
    openreviewerdialog: openReviewerDialog,
    openreviewdecisiondialog: openReviewDecisionDialog,
    focusreviewtarget: focusReviewTarget,
    onapplynextreviewsuggestion: applyNextReviewSuggestion,
    onopendrafttolivecompare: () => void openDraftToLiveCompare(),
    onopentranslationcompare: () => void openTranslationCompare(defaultLocale),
    onopenbaselocale: () => navigate(`/content/${collectionName}/${baseLocaleTranslation!.entry_id}`),
    onpromptcreatetranslation: promptCreateTranslation,
    onopendrafttranslation: handleOpenDraftTranslation,
    onopencomparepicker: openTranslationComparePicker,
    onrestored: () => void reloadFromServer(),
    oncompareversions: handleVersionCompareSelection,
    showDeleteDialog,
    onshowdeletedialogchange: (open: boolean) => {
      showDeleteDialog = open;
    },
    ondelete: handleDelete,
    showSharedDraftResetDialog,
    onshowshareddraftresetdialogchange: (open: boolean) => {
      showSharedDraftResetDialog = open;
    },
    sharedDraftResetTargetLabel: sharedDraftResetTargetField?.label ?? "",
    sharedDraftResetSubmitting,
    oncloseshareddraftreset: closeSharedDraftResetDialog,
    onconfirmshareddraftreset: () => void confirmSharedDraftReset(),
    assetPickerOpen,
    onassetpickeropenchange: (open: boolean) => {
      assetPickerOpen = open;
    },
    onselectasset: handleAssetPickerSelection,
    relationPickerOpen,
    onrelationpickeropenchange: (open: boolean) => {
      relationPickerOpen = open;
    },
    relationPickerTarget,
    relationPickerSelected,
    relationPickerMultiple: relationPickerIsMultiple,
    onchangerelation: handleRelationPickerSelection,
    showTranslateDialog,
    onshowtranslatedialogchange: (open: boolean) => {
      showTranslateDialog = open;
    },
    translateTargetLocale,
    ontranslatetargetlocalechange: (locale: string) => {
      translateTargetLocale = locale;
    },
    translateCopySource,
    ontranslatecopysourcechange: (value: boolean) => {
      translateCopySource = value;
    },
    currentLocaleDocumentCompatibilitySummary: currentLocaleDocumentCompatibilitySummary ?? "",
    creatingTranslation,
    oncreatetranslation: () => void createTranslation(),
    showReviewDecisionDialog,
    onshowreviewdecisiondialogchange: (open: boolean) => {
      showReviewDecisionDialog = open;
    },
    pendingReviewDecision,
    reviewDecisionNote,
    onreviewdecisionnotechange: (note: string) => {
      reviewDecisionNote = note;
    },
    reviewDecisionLabel,
    reviewDecisionDescription,
    reviewDecisionNoteRequired,
    onclosereviewdecision: closeReviewDecisionDialog,
    onsubmitreviewdecision: () => pendingReviewDecision && void updateEntryReviewState(pendingReviewDecision),
    showReviewerDialog,
    onshowreviewerdialogchange: (open: boolean) => {
      showReviewerDialog = open;
    },
    reviewParticipants,
    selectedReviewerIds,
    ontogglereviewerselection: toggleReviewerSelection,
    onsavereviewers: () => void saveReviewAssignees(),
    showSideBySide,
    onshowsidebysidechange: (open: boolean) => {
      showSideBySide = open;
    },
    sideBySideLocale,
    onsidebysidelocalechange: (locale: string) => {
      sideBySideLocale = locale;
    },
    showTakeoverConfirm,
    onshowtakeoverconfirmchange: (open: boolean) => {
      showTakeoverConfirm = open;
    },
    takeoverUserName: effectiveLeaseBlockedBy?.user_name ?? "",
    ontakeoverediting: () => void takeoverEditing(),
    shellContainerClass,
    lastSavedData,
    editorSnapshot,
    currentLease,
    softWarningBy,
    leaseBlockedBy: effectiveLeaseBlockedBy,
    onreload: reloadFromServer,
    entryTitle: entryTitle(),
    onback: () => navigate(`/content/${collectionName}`),
    onsetleftrailopen: setLeftRailOpen,
    onsetrightrailopen: setRightRailOpen,
    ontoggleleftrail: () => setLeftRailOpen(!leftRailOpen),
    ontoggleleftrailcollapse: toggleLeftRailCollapsed,
    onshowleftrail: () => setLeftRailOpen(true, { collapsed: false }),
    ontogglerightrail: () => setRightRailOpen(!rightRailOpen),
    ontogglerightpanel: toggleRightPanel,
    onselectrightpanel: setActiveRightPanel,
    ontogglefullscreen: () => applyShellWorkspacePreset(workspacePreset === "fullscreen" ? "write" : "fullscreen"),
    onsetdocumentsessionmode: setDocumentSessionMode,
    readySourceCount: readySourceFields().length,
    invalidSourceCount: invalidSourceFields().length,
    driftedSourceCount: driftedSourceFields().length,
    oncommitreadysource: commitReadySourceDrafts,
    onresetsource: resetAllSourceDraftsToLive,
    ontogglepreview: () => (previewOpen = !previewOpen),
    onopencommentspanel: () => openCommentsPanel(effectiveDocumentSessionMode === "suggest" ? "suggestion" : "comment"),
    onopenhistorypanel: undefined,
    onselectlocale: handleLocaleSwitcherSelection,
    oncomparelocale: openLocaleCompareFromSwitcher,
    onfocusfirstblocker: focusFirstCompareBlocker,
    onopenblockerreview: openFocusedCompareReview,
    onopenfocusedthread: openFocusedReviewThread,
    onsetlayout: handleReviewLayoutChange,
    onselectfield: handleCompareFieldSelection,
    onopenfield: handleCompareFieldOpen,
    onreviewfield: handleCompareFieldReview,
    onapplynextsuggestionforfield: handleCompareFieldApplyNextSuggestion,
    onapplynextsuggestionandresolveforfield: handleCompareFieldApplyNextSuggestionAndResolve,
    onapplythreadsuggestion: handleCompareThreadSuggestion,
    onapplythreadsuggestionandresolve: handleCompareThreadSuggestionAndResolve,
    onopenthread: handleReviewSurfaceThreadOpen,
    onselectleftlocale: handleLeftRailLocaleSelection,
    liveCompareLoading,
    onduplicate: handleDuplicate,
    onsave: handleSave,
  }));
  let shellLayoutProps = $derived(shellViewModel.shellLayoutProps);
  let dialogProps = $derived(shellViewModel.dialogProps);

  // Auto-fill slug fields when title changes
  $effect(() => {
    const titleField = fields.find((f) => f.name === "title" || f.name === "name");
    if (!titleField) return;
    const titleValue = String(formData[titleField.name] ?? "").trim();
    if (!titleValue) return;
    let nextData: Record<string, unknown> | null = null;
    for (const field of fields) {
      if (field.type !== "slug") continue;
      if (fieldAccessLevel(field) !== "write") continue;
      const currentSlug = formData[field.name];
      if (!currentSlug || currentSlug === "") {
        nextData = nextData ?? { ...formData };
        nextData[field.name] = generateSlug(titleValue);
      }
    }
    if (nextData) {
      formData = nextData;
    }
  });

  $effect(() => {
    syncSelectedReviewFieldVisibility();
  });

  $effect(() => {
    syncCompareFieldVisibility();
  });

</script>

<EntryEditorShellLayout {...shellLayoutProps} />

<EntryEditorDialogs {...dialogProps} />
