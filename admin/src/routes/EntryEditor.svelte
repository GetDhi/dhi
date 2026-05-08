<script lang="ts">
  import { onDestroy, untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { ApiError } from "$lib/api/client";
  import { type ExtensionNodeType, type ExtensionFieldType } from "$lib/api/extensions";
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
    type EntryDiff,
    type Entry,
    type EntryRelationDisplayItem,
    type EntryProposal,
    type EntryProposalEvent,
    type EntryProposalConflictResolution,
    type TranslationInfo,
  } from "$lib/api/content";
  import { assetsApi, type Asset } from "$lib/api/assets";
  import { type RuntimeStatus } from "$lib/api/system";
  import { type Collection, type CollectionField, type CollectionSchema, type SiteSettings } from "$lib/api/spaces";
  import type { CollectionScope, FieldAccessLevel } from "$lib/api/permissions";
  import {
    documentOutline,
    documentSummary,
    normalizeDocumentValue,
  } from "$lib/editor/document-schema";
  import EntryEditorDialogs from "$lib/components/entries/EntryEditorDialogs.svelte";
  import { createEntryEditorBoundFieldUtils } from "$lib/components/entries/entry-editor-bound-field-utils";
  import EntryEditorShellLayout from "$lib/components/entries/EntryEditorShellLayout.svelte";
  import { IsMobile } from "$lib/hooks/is-mobile.svelte";
  import {
    commitSourceDraftState,
    resetSourceDraftState,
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
  buildTranslationViewModel,
  buildWorkflowViewModel,
  buildWorkspaceViewModel,
} from "$lib/components/entries/entry-editor-view-model-utils";
import { buildEntryEditorShellViewModel } from "$lib/components/entries/entry-editor-shell-view-model-utils";
import { type EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
import { fieldDisplayLabel } from "$lib/components/entries/entry-editor-layout-utils";
import { collaborationActivityLabel as collaboratorActivityLabel } from "$lib/collaboration/presence";
import {
  DocumentCollabSession,
  type DocumentCollabSessionSnapshot,
} from "$lib/collaboration/document-collab";

  let {
    collectionName = "",
    entryId = "",
    proposalId = "",
  }: { collectionName: string; entryId: string; proposalId?: string } = $props();

  let isNew = $derived(entryId === "new");
  let isProposalRoute = $derived(Boolean(proposalId) && !entryId);

  function collectionReturnPath(): string {
    const fallback = `/content/${collectionName}`;
    const raw = new URLSearchParams(window.location.search).get("return_to");
    const fromQuery = validCollectionReturnPath(raw, fallback);
    if (fromQuery) return fromQuery;
    try {
      const stored = sessionStorage.getItem(`dhi:entry-list-return:${collectionName}`);
      return validCollectionReturnPath(stored, fallback) ?? fallback;
    } catch {
      return fallback;
    }
  }

  function validCollectionReturnPath(raw: string | null, fallback: string): string | null {
    if (!raw) return null;
    try {
      const parsed = new URL(raw, window.location.origin);
      const pathname = parsed.pathname.startsWith("/admin")
        ? parsed.pathname.slice("/admin".length) || "/"
        : parsed.pathname;
      if (pathname !== fallback) return null;
      return `${pathname}${parsed.search}${parsed.hash}`;
    } catch {
      return null;
    }
  }

  function withCollectionReturn(path: string): string {
    const separator = path.includes("?") ? "&" : "?";
    return `${path}${separator}return_to=${encodeURIComponent(collectionReturnPath())}`;
  }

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
  let workspaceEditedByUser = $state(false);
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let schedulerStatusLoading = $state(false);
  let extensionFieldTypes = $state<ExtensionFieldType[]>([]);
  let extensionNodeTypes = $state<ExtensionNodeType[]>([]);
  let assetDisplayCache = $state<Record<string, Asset>>({});
  let assetDisplayLoading = $state<Record<string, boolean>>({});
  let assetDisplayUnavailable = $state<Record<string, boolean>>({});
  let relationDisplayCache = $state<Record<string, EntryRelationDisplayItem[]>>({});
  let relationEntryDisplayCache = $state<Record<string, EntryRelationDisplayItem>>({});
  let relationEntryDisplayLoading = $state<Record<string, boolean>>({});
  let relationEntryDisplayUnavailable = $state<Record<string, boolean>>({});

  // Localization state
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string; direction?: "ltr" | "rtl" }[]>([]);
  let defaultLocale = $state("en");
  let translations = $state<TranslationInfo[]>([]);
  let currentLocale = $state("");
  let sourceLocale = $derived.by(() => {
    if (isNew) return currentLocale || defaultLocale;
    const rawSourceLocale = entry?.source_locale || entry?.locale || defaultLocale;
    const currentEntryLocale = entry?.locale || currentLocale || defaultLocale;
    if (rawSourceLocale === currentEntryLocale) return rawSourceLocale;
    if (translations.some((translation) => translation.locale === rawSourceLocale)) return rawSourceLocale;
    return currentEntryLocale;
  });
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
  let documentEditingMode = $state<"visual" | "source">("visual");
  let sourceDrafts = $state<Record<string, string>>({});
  let sourceLiveDrafts = $state<Record<string, string>>({});
  let sourceErrors = $state<Record<string, string>>({});
  let sourceLiveDrift = $state<Record<string, boolean>>({});
  let liveCompareLoading = $state(false);
  let compareFocusedField = $state("");
  let highlightedField = $state("");
  let showSharedDraftResetDialog = $state(false);
  let sharedDraftResetTargetField = $state<CollectionField | null>(null);
  let sharedDraftResetSubmitting = $state(false);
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
    entry_locking_mode: "soft_warning",
    lease_timeout_seconds: 300,
    idle_timeout_seconds: 60,
  });

  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);
  type EntryEditorRightPanel = "workflow" | "details" | "comments" | "proposals" | "versions" | "localization" | "activity";
  type EntryEditorWorkspaceSurface = "entry" | "proposal_review" | "localization";
  let workspacePreset = $state<EntryEditorWorkspacePreset>("fullscreen");
  let leftRailOpen = $state(false);
  let leftRailCollapsed = $state(false);
  let rightRailOpen = $state(false);
  let activeRightPanel = $state<EntryEditorRightPanel>("workflow");
  let workspaceSurface = $state<EntryEditorWorkspaceSurface>("entry");
  let documentSessionMode = $state<"edit" | "view">("edit");
  let entryProposals = $state<EntryProposal[]>([]);
  let activeProposalId = $state("");
  let activeProposal = $state<EntryProposal | null>(null);
  let proposalDiff = $state<EntryDiff | null>(null);
  let proposalDiffError = $state("");
  let proposalEvents = $state<EntryProposalEvent[]>([]);
  let proposalEventsError = $state("");
  let proposalConflictResolutions = $state<Record<string, "current" | "proposal" | "custom">>({});
  let proposalsLoading = $state(false);
  let proposalDetailsLoading = $state(false);
  let proposalBusyAction = $state("");
  let proposalDraftTitle = $state("");
  let proposalDraftNote = $state("");
  let proposalSelectionPrimed = $state(false);
  const compactShellViewport = new IsMobile(1100);
  let compactMode = $derived(compactShellViewport.current);
  let compactModePrimed = $state(false);
  let workspacePrefsLoaded = $state(false);
  let newEntryProposalChromePrimed = $state(false);

  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);
  let currentRoleName = $derived((app.currentSpace?.role ?? "").trim().toLowerCase());
  let currentCollectionScope = $derived<CollectionScope | null>(
    app.currentSpace?.current_role_scopes?.find((scope) => scope.collection === collectionName) ?? null,
  );
  let editorPolicy = $derived(collection?.settings?.editor ?? {
    source_modes: ["visual"],
    locking_policy: "soft_warning",
    proposal_mode: "trusted_only",
    translation_completion_policy: "optional",
    node_whitelist: [],
  });
  let versioningMode = $derived(collection?.settings?.versioning?.mode ?? "timeline_plus_live");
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

  $effect(() => {
    const space = app.currentSpace?.slug ?? "";
    if (!space) return;
    const assetIds = visibleFields
      .filter((field) => field.type === "asset")
      .map((field) => String(formData[field.name] ?? "").trim())
      .filter(Boolean);
    const missing = Array.from(new Set(assetIds)).filter((assetId) =>
      !assetDisplayCache[assetId] && !assetDisplayLoading[assetId] && !assetDisplayUnavailable[assetId],
    );
    if (missing.length === 0) return;

    assetDisplayLoading = {
      ...assetDisplayLoading,
      ...Object.fromEntries(missing.map((assetId) => [assetId, true])),
    };

    for (const assetId of missing) {
      void assetsApi.get(space, assetId)
        .then((response) => {
          assetDisplayCache = {
            ...assetDisplayCache,
            [assetId]: response.asset,
          };
        })
        .catch(() => {
          assetDisplayUnavailable = {
            ...assetDisplayUnavailable,
            [assetId]: true,
          };
        })
        .finally(() => {
          assetDisplayLoading = {
            ...assetDisplayLoading,
            [assetId]: false,
          };
        });
    }
  });

  $effect(() => {
    const space = app.currentSpace?.slug ?? "";
    if (!space) return;
    const relationRefs = visibleFields
      .filter((field) => field.type === "relation" && field.target)
      .flatMap((field) => relationValues(field).map((entryId) => ({
        field,
        entryId,
        key: relationDisplayCacheKey(field.target ?? "", entryId),
      })))
      .filter((item) => item.entryId);
    const missing = relationRefs.filter((item) =>
      !relationEntryDisplayCache[item.key]
        && !relationEntryDisplayLoading[item.key]
        && !relationEntryDisplayUnavailable[item.key],
    );
    if (missing.length === 0) return;

    relationEntryDisplayLoading = {
      ...relationEntryDisplayLoading,
      ...Object.fromEntries(missing.map((item) => [item.key, true])),
    };

    for (const item of missing) {
      const target = item.field.target ?? "";
      void contentApi.get(space, target, item.entryId)
        .then((response) => {
          relationEntryDisplayCache = {
            ...relationEntryDisplayCache,
            [item.key]: entryRelationDisplayFromEntry(response.entry),
          };
        })
        .catch(() => {
          relationEntryDisplayUnavailable = {
            ...relationEntryDisplayUnavailable,
            [item.key]: true,
          };
        })
        .finally(() => {
          relationEntryDisplayLoading = {
            ...relationEntryDisplayLoading,
            [item.key]: false,
          };
        });
    }
  });

  let editorOutline = $derived.by(() =>
    documentFields.flatMap((field) =>
      documentOutline(formData[field.name]).map((heading) => ({
        ...heading,
        fieldName: field.name,
        fieldLabel: fieldDisplayLabel(field),
      })),
    ),
  );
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
    sourceLocale,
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
    compactMode,
    editorPolicy,
  }));
  let defaultWorkspacePreset = $derived(workspaceView.defaultWorkspacePreset);
  let shellStorageKey = $derived(workspaceView.shellStorageKey);
  let shellContainerClass = $derived(workspaceView.shellContainerClass);
  let canUseSourceMode = $derived(workspaceView.canUseSourceMode);
  let canvasWidthClass = $derived(workspaceView.canvasWidthClass);
  let editorGridClass = $derived(workspaceView.editorGridClass);

  function syncWorkspacePresetFromRails(nextLeftOpen = leftRailOpen, nextRightOpen = rightRailOpen) {
    workspacePreset = nextLeftOpen || nextRightOpen ? "write" : "fullscreen";
  }

  function setLeftRailOpen(next: boolean, options?: { collapsed?: boolean }) {
    leftRailOpen = next;
    if (typeof options?.collapsed === "boolean") {
      leftRailCollapsed = options.collapsed;
    }
    if (next && compactMode) {
      rightRailOpen = false;
    }
    syncWorkspacePresetFromRails(leftRailOpen, rightRailOpen);
  }

  function setRightRailOpen(next: boolean) {
    rightRailOpen = next;
    if (next && compactMode) {
      leftRailOpen = false;
    }
    syncWorkspacePresetFromRails(leftRailOpen, rightRailOpen);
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
    workspaceSurface = !entry?.id && activeProposal
      ? "proposal_review"
      : panel === "proposals"
      ? "proposal_review"
      : panel === "localization"
        ? "localization"
        : "entry";
    setRightRailOpen(true);
  }

  function setWorkspaceSurface(surface: EntryEditorWorkspaceSurface) {
    workspaceSurface = surface;
    if (surface === "proposal_review") {
      activeRightPanel = "proposals";
      setRightRailOpen(true);
    } else if (surface === "localization") {
      activeRightPanel = "localization";
      setRightRailOpen(true);
    }
  }

  function showProposalWorkspaceChrome() {
    workspaceSurface = "proposal_review";
    activeRightPanel = "proposals";
    if (compactMode) {
      leftRailOpen = false;
      rightRailOpen = true;
    } else {
      leftRailOpen = true;
      leftRailCollapsed = false;
      rightRailOpen = true;
    }
    syncWorkspacePresetFromRails();
  }

  function showLocalizationWorkspaceChrome() {
    workspaceSurface = "localization";
    activeRightPanel = "localization";
    if (compactMode) {
      leftRailOpen = false;
      rightRailOpen = true;
    } else {
      leftRailOpen = true;
      leftRailCollapsed = false;
      rightRailOpen = true;
    }
    syncWorkspacePresetFromRails();
  }

  function localizationWorkspaceReturnKey() {
    return `dhi:entry-editor:localization-surface:${app.currentSpace?.slug ?? "space"}:${collectionName}`;
  }

  function rememberLocalizationWorkspaceForNavigation() {
    if (typeof sessionStorage === "undefined") return;
    sessionStorage.setItem(localizationWorkspaceReturnKey(), "1");
  }

  function consumeLocalizationWorkspaceForNavigation() {
    if (typeof sessionStorage === "undefined") return false;
    const key = localizationWorkspaceReturnKey();
    if (sessionStorage.getItem(key) !== "1") return false;
    sessionStorage.removeItem(key);
    return true;
  }

  function applyShellWorkspacePreset(preset: EntryEditorWorkspacePreset) {
    handleWorkspacePresetChange(preset);
    if (preset === "fullscreen") {
      leftRailOpen = false;
      rightRailOpen = false;
    }
    leftRailCollapsed = false;
    syncWorkspacePresetFromRails();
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
    syncWorkspacePresetFromRails();
  });
  let canOverrideLocks = $derived(Boolean(app.currentSpace?.capabilities?.override_locks));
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
    getExtensionNodeTypes: () => extensionNodeTypes,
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

  function assetIdForField(field: CollectionField): string {
    return String(formData[field.name] ?? "").trim();
  }

  function assetDisplayItem(field: CollectionField): Asset | null {
    const assetId = assetIdForField(field);
    return assetId ? assetDisplayCache[assetId] ?? null : null;
  }

  function assetDisplayLoadingForField(field: CollectionField): boolean {
    const assetId = assetIdForField(field);
    return assetId ? Boolean(assetDisplayLoading[assetId]) : false;
  }

  function relationDisplayCacheKey(target: string, entryId: string): string {
    return `${target}:${entryId}`;
  }

  function entryRelationDisplayFromEntry(targetEntry: Entry): EntryRelationDisplayItem {
    const rawLabel = targetEntry.data?.title ?? targetEntry.data?.name ?? targetEntry.data?.label ?? targetEntry.slug;
    return {
      entry_id: targetEntry.id,
      label: rawLabel ? String(rawLabel) : targetEntry.id,
      slug: targetEntry.slug,
      status: targetEntry.status,
    };
  }

  function relationDisplayItems(field: CollectionField): EntryRelationDisplayItem[] {
    const ids = relationValues(field);
    const savedItems = entry?.relation_display?.[field.name] ?? [];
    const cachedItems = relationDisplayCache[field.name] ?? [];
    const byId = new Map<string, EntryRelationDisplayItem>();
    for (const item of savedItems) byId.set(item.entry_id, item);
    for (const item of cachedItems) byId.set(item.entry_id, item);
    if (field.target) {
      for (const id of ids) {
        const hydrated = relationEntryDisplayCache[relationDisplayCacheKey(field.target, id)];
        if (hydrated) byId.set(id, hydrated);
      }
    }
    return ids.map((id) => byId.get(id) ?? { entry_id: id, label: "" });
  }

  function handleRelationPickerDisplay(items: EntryRelationDisplayItem[]) {
    if (!relationPickerField) return;
    relationDisplayCache = {
      ...relationDisplayCache,
      [relationPickerField]: items,
    };
  }

  function handleSelectedAsset(assetId: string, asset?: Asset) {
    if (asset) {
      assetDisplayCache = {
        ...assetDisplayCache,
        [asset.id]: asset,
      };
      assetDisplayUnavailable = {
        ...assetDisplayUnavailable,
        [asset.id]: false,
      };
    }
    workspaceEditedByUser = true;
    handleAssetPickerSelection(assetId);
  }

  function handleWorkspaceRelationPickerSelection(ids: string[]) {
    workspaceEditedByUser = true;
    handleRelationPickerSelection(ids);
  }

  function workspaceFieldReadOnly(field: CollectionField): boolean {
    if (newEntryProposalMode) {
      return fieldAccessLevel(field) === "hidden";
    }
    if (proposalWorkspaceActive) {
      return !canEditActiveProposal || fieldAccessLevel(field) !== "write";
    }
    return fieldReadOnly(field);
  }

  function workspaceSetField(fieldName: string, value: unknown) {
    const field = fields.find((item) => item.name === fieldName);
    if (!field) return;
    if (newEntryProposalMode) {
      if (fieldAccessLevel(field) === "hidden") return;
      workspaceEditedByUser = true;
      formData = {
        ...formData,
        [fieldName]: value,
      };
      return;
    }
    if (fieldAccessLevel(field) !== "write") return;
    if (proposalWorkspaceActive && !canEditActiveProposal) return;
    workspaceEditedByUser = true;
    setField(fieldName, value);
  }

  function workspaceFieldAccessLabel(field: CollectionField): string | null {
    if (newEntryProposalMode && fieldAccessLevel(field) !== "hidden") return null;
    return fieldAccessLabel(field);
  }

  function workspaceFieldAccessVariant(field: CollectionField): "outline" | "secondary" {
    if (newEntryProposalMode && fieldAccessLevel(field) !== "hidden") return "secondary";
    return fieldAccessVariant(field);
  }

  function proposedNewEntryData(): Record<string, unknown> {
    const next: Record<string, unknown> = {};
    for (const field of visibleFields) {
      if (!(field.name in formData)) continue;
      next[field.name] = field.type === "document"
        ? normalizeDocumentValue(formData[field.name])
        : formData[field.name];
    }
    return next;
  }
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
    getCompareFocusedField: () => compareFocusedField,
    getWorkspacePreset: () => workspacePreset,
    getDocumentEditingMode: () => documentEditingMode,
    sessionsForField: (nextCollectionName, nextEntryId, fieldName, locale) =>
      collaboration.sessionsForField(nextCollectionName, nextEntryId, fieldName, locale),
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
    editorAllowedNodes,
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
    currentDraftCompareSnapshot,
    translationStatusLabel,
    entryToCompareSnapshot,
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
  let currentDraftSnapshot = $derived(currentDraftCompareSnapshot());
  let permissionView = $derived.by(() => buildPermissionViewModel({
    capabilities: app.currentSpace?.capabilities,
    collectionName,
    currentRoleScopes: app.currentSpace?.current_role_scopes,
    currentRoleName,
    entry,
    isNew,
    currentUserId: auth.user?.id ?? "",
    editorPolicy,
    isSystemRole,
  }));
  let canCreateEntries = $derived(permissionView.canCreateEntries);
  let canUpdateEntries = $derived(permissionView.canUpdateEntries);
  let canDeleteEntries = $derived(permissionView.canDeleteEntries);
  let currentUserOwnsEntry = $derived(permissionView.currentUserOwnsEntry);
  let canEditCurrentEntry = $derived(permissionView.canEditCurrentEntry);
  let canDeleteCurrentEntry = $derived(permissionView.canDeleteCurrentEntry);
  let proposalModeEnabled = $derived((editorPolicy.proposal_mode ?? "disabled") !== "disabled");
  let canCreateProposals = $derived(Boolean(app.currentSpace?.capabilities?.create_proposals) && proposalModeEnabled);
  let canSubmitProposals = $derived(Boolean(app.currentSpace?.capabilities?.submit_proposals) && proposalModeEnabled);
  let canReviewProposals = $derived(Boolean(app.currentSpace?.capabilities?.review_proposals) && proposalModeEnabled);
  let canMergeProposals = $derived(Boolean(app.currentSpace?.capabilities?.merge_proposals) && Boolean(app.currentSpace?.capabilities?.manage_entries) && proposalModeEnabled);
  let canRejectProposals = $derived(Boolean(app.currentSpace?.capabilities?.reject_proposals) && proposalModeEnabled);
  let proposalCreatedByCurrentUser = $derived(Boolean(activeProposal?.created_by) && activeProposal?.created_by === (auth.user?.id ?? ""));
  let proposalWorkspaceActive = $derived(Boolean(activeProposal));
  let canEditActiveProposal = $derived(Boolean(activeProposal) && proposalCreatedByCurrentUser && activeProposal?.status === "not_submitted");
  let canSubmitActiveProposal = $derived(Boolean(activeProposal) && canEditActiveProposal && canSubmitProposals);
  let canReopenActiveProposal = $derived(Boolean(activeProposal) && proposalCreatedByCurrentUser && activeProposal?.status === "rejected" && canCreateProposals);
  let canMergeActiveProposal = $derived(Boolean(activeProposal) && activeProposal?.status === "submitted" && activeProposal?.review_state === "ready" && canMergeProposals);
  let canRebaseActiveProposal = $derived(Boolean(activeProposal) && activeProposal?.status === "submitted" && activeProposal?.review_state === "needs_rebase" && canMergeProposals);
  let canResolveActiveProposalConflicts = $derived(Boolean(activeProposal) && activeProposal?.status === "submitted" && activeProposal?.review_state === "has_conflicts" && canMergeProposals);
  let canRejectActiveProposal = $derived(Boolean(activeProposal) && activeProposal?.status === "submitted" && canRejectProposals);
  let newEntryProposalMode = $derived(isNew && !canCreateEntries && canCreateProposals);
  let canEditWorkspace = $derived(proposalWorkspaceActive ? canEditActiveProposal : (canEditCurrentEntry || newEntryProposalMode));
  let hasDocumentFields = $derived(documentFields.length > 0);
  let effectiveDocumentSessionMode = $derived(canEditWorkspace ? documentSessionMode : "view");
  let workspaceDirty = $derived(workspaceHasUnsavedChanges());
  let workspaceSaveLabel = $derived(!isNew && !workspaceDirty ? "Saved" : proposalWorkspaceActive ? "Save proposal" : (newEntryProposalMode ? "Create proposal" : isNew ? "Create" : "Save"));
  let showWorkspaceSaveAction = $derived(isNew || canEditWorkspace);
  let workspaceSaveDisabled = $derived.by(() => {
    if (proposalWorkspaceActive) {
      return !canEditActiveProposal || !workspaceDirty || saving || proposalBusyAction !== "" || proposalDetailsLoading || !!staleConflict || !!leaseBlockedBy;
    }
    if (newEntryProposalMode) {
      return saving || proposalBusyAction !== "" || !!staleConflict || !!leaseBlockedBy;
    }
    return !canEditCurrentEntry || (!isNew && !workspaceDirty) || saving || !!staleConflict || !!leaseBlockedBy;
  });
  let workspaceLabel = $derived(newEntryProposalMode ? "Proposal draft" : (proposalWorkspaceActive ? "Proposal" : "Main entry"));
  let workspaceStatus = $derived(proposalWorkspaceActive && activeProposal ? proposalStatusLabel(activeProposal.status) : "");
  let workspaceStatusTone = $derived(proposalWorkspaceActive && activeProposal ? proposalStatusTone(activeProposal.status) : "outline");

  function setDocumentSessionMode(mode: "edit" | "view") {
    documentSessionMode = mode;
    if (mode !== "edit" && documentEditingMode === "source") {
      documentEditingMode = "visual";
    }
  }

  function proposalStatusLabel(status: string): string {
    switch (status) {
      case "not_submitted":
        return "Not submitted";
      case "submitted":
        return "Submitted";
      case "merged":
        return "Merged";
      case "rejected":
        return "Rejected";
      default:
        return status.replace(/_/g, " ");
    }
  }

  function proposalStatusTone(status: string): "default" | "secondary" | "outline" {
    switch (status) {
      case "submitted":
        return "default";
      case "rejected":
        return "secondary";
      default:
        return "outline";
    }
  }

  function oldestSubmittedProposalId(): string {
    const submitted = [...entryProposals]
      .filter((proposal) => proposal.status === "submitted")
      .sort((left, right) => new Date(left.updated_at).getTime() - new Date(right.updated_at).getTime());
    return submitted[0]?.id ?? "";
  }

  function workspaceSnapshot(data = formData) {
    return editorSnapshot(
      data,
      status,
      commentMode,
      scheduledAt || null,
      currentLocale,
    );
  }

  function workspaceHasUnsavedFieldChanges() {
    if (!lastSavedData) return false;
    return lastSavedData !== workspaceSnapshot();
  }

  function workspaceHasUnsavedChanges() {
    if (!workspaceEditedByUser && !isNew) return false;
    if (proposalWorkspaceActive) {
      return workspaceHasUnsavedFieldChanges()
        || proposalDraftTitle.trim() !== (activeProposal?.title ?? "")
        || proposalDraftNote.trim() !== (activeProposal?.note ?? "");
    }
    return workspaceHasUnsavedFieldChanges();
  }

  function confirmWorkspaceSwitch() {
    if (!workspaceHasUnsavedChanges() || typeof window === "undefined") {
      return true;
    }
    return window.confirm("You have unsaved changes in the current workspace. Switch anyway?");
  }

  function applyEntryWorkspace(target: Entry | null) {
    if (!target) return;
    activeProposalId = "";
    activeProposal = null;
    proposalDraftTitle = "";
    proposalDraftNote = "";
    proposalDiff = null;
    proposalDiffError = "";
    proposalEvents = [];
    proposalEventsError = "";
    proposalConflictResolutions = {};
    formData = { ...(target.data ?? {}) };
    status = target.status;
    commentMode = target.comment_mode ?? "inherit";
    scheduledAt = formatDateTimeLocal(target.scheduled_at);
    lastSavedData = workspaceSnapshot(target.data ?? {});
    workspaceEditedByUser = false;
  }

  function proposalEntryId(proposal: EntryProposal | null = activeProposal): string {
    return proposal?.entry_id || entry?.id || "";
  }

  async function loadEntryProposals(options?: { preserveSelection?: boolean; silent?: boolean }) {
    if (!app.currentSpace?.slug || !proposalModeEnabled || (isProposalRoute && !proposalId)) {
      entryProposals = [];
      activeProposalId = "";
      activeProposal = null;
      proposalDiff = null;
      proposalDiffError = "";
      proposalEvents = [];
      proposalEventsError = "";
      proposalConflictResolutions = {};
      return;
    }
    if (!options?.silent) {
      proposalsLoading = true;
    }
    try {
      const response = entry?.id
        ? await contentApi.listEntryProposals(app.currentSpace.slug, collectionName, entry.id)
        : await contentApi.listCollectionProposals(app.currentSpace.slug, collectionName);
      entryProposals = response.proposals ?? [];
      if (!options?.preserveSelection || !activeProposalId) {
        return;
      }
      const stillExists = entryProposals.find((proposal) => proposal.id === activeProposalId);
      if (!stillExists) {
        applyEntryWorkspace(entry);
        return;
      }
      await activateProposalWorkspace(activeProposalId, { force: true, preserveDrafts: false });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load proposals");
    } finally {
      if (!options?.silent) {
        proposalsLoading = false;
      }
    }
  }

  async function activateProposalWorkspace(
    proposalId: string,
    options?: { force?: boolean; preserveDrafts?: boolean },
  ) {
    if (!proposalId || !app.currentSpace?.slug) return;
    if (!options?.force && activeProposalId === proposalId) return;
    if (!options?.force && !confirmWorkspaceSwitch()) return;
    proposalDetailsLoading = true;
    try {
      proposalDiff = null;
      proposalDiffError = "";
      proposalEvents = [];
      proposalEventsError = "";
      proposalConflictResolutions = {};
      const entryForRoute = entry?.id ?? "";
      const proposalResponse = await contentApi.getProposal(app.currentSpace.slug, collectionName, entryForRoute, proposalId);
      activeProposal = proposalResponse.proposal;
      activeProposalId = proposalResponse.proposal.id;
      proposalDraftTitle = proposalResponse.proposal.title;
      proposalDraftNote = proposalResponse.proposal.note ?? "";
      showProposalWorkspaceChrome();
      proposalConflictResolutions = {};
      if (!options?.preserveDrafts) {
        formData = { ...(proposalResponse.proposal.data ?? {}) };
      }
      lastSavedData = workspaceSnapshot(proposalResponse.proposal.data ?? {});
      status = proposalResponse.proposal.proposed_status ?? status;
      currentLocale = proposalResponse.proposal.proposed_locale ?? currentLocale;
      commentMode = proposalResponse.proposal.proposed_comment_mode ?? commentMode;
      scheduledAt = formatDateTimeLocal(proposalResponse.proposal.proposed_scheduled_at ?? null);
      const proposalRouteEntryId = proposalEntryId(proposalResponse.proposal);
      const [diffResult, eventsResult] = await Promise.allSettled([
        contentApi.diffProposal(app.currentSpace.slug, collectionName, proposalRouteEntryId, proposalId),
        contentApi.listProposalEvents(app.currentSpace.slug, collectionName, proposalRouteEntryId, proposalId),
      ]);
      if (diffResult.status === "fulfilled") {
        proposalDiff = diffResult.value;
      } else {
        proposalDiffError = diffResult.reason instanceof Error
          ? diffResult.reason.message
          : "Failed to load proposal diff";
      }
      if (eventsResult.status === "fulfilled") {
        proposalEvents = eventsResult.value.events ?? [];
      } else {
        proposalEventsError = eventsResult.reason instanceof Error
          ? eventsResult.reason.message
          : "Failed to load proposal events";
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to open proposal");
    } finally {
      proposalDetailsLoading = false;
    }
  }

  async function activateMainEntryWorkspace(options?: { force?: boolean }) {
    if (!entry) return;
    if (!options?.force && activeProposalId === "" && !proposalWorkspaceActive) return;
    if (!options?.force && !confirmWorkspaceSwitch()) return;
    applyEntryWorkspace(entry);
  }

  async function createProposalWorkspace(payload: { title: string; note: string }) {
    if (!app.currentSpace?.slug || !entry?.id || !canCreateProposals) return;
    proposalBusyAction = "create";
    try {
      const response = await contentApi.createProposal(app.currentSpace.slug, collectionName, entry.id, {
        title: payload.title,
        note: payload.note,
        data: writableEntryData(formData),
      });
      await loadEntryProposals({ preserveSelection: false, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Proposal created");
      setRightRailOpen(true);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function createNewEntryProposalWorkspace(payload?: { title: string; note: string }) {
    if (!app.currentSpace?.slug || !canCreateProposals) return;
    const titleField = fields.find((field) => field.name === "title" || field.name === "name");
    const fallbackTitle = titleField ? String(formData[titleField.name] ?? "").trim() : "";
    const title = payload?.title.trim() || fallbackTitle || `New ${collection?.label ?? collectionName} proposal`;
    proposalBusyAction = "create";
    saving = true;
    try {
      const response = await contentApi.createEntryProposal(app.currentSpace.slug, collectionName, {
        title,
        note: payload?.note.trim() ?? "",
        data: proposedNewEntryData(),
        status: "draft",
        locale: currentLocale || defaultLocale,
        scheduled_at: null,
        comment_mode: commentMode,
      });
      if (canSubmitProposals) {
        await contentApi.submitProposal(app.currentSpace.slug, collectionName, "", response.proposal.id);
        toast.success("Proposal submitted for review");
        navigate(collectionReturnPath());
      } else {
        toast.success("Proposal draft created");
        navigate(withCollectionReturn(`/content/${collectionName}/proposals/${response.proposal.id}`));
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create proposal");
    } finally {
      saving = false;
      proposalBusyAction = "";
    }
  }

  async function saveProposalWorkspace() {
    if (!app.currentSpace?.slug || !activeProposal || !canEditActiveProposal) return;
    const entryForRoute = proposalEntryId();
    proposalBusyAction = "save";
    try {
      const response = await contentApi.updateProposal(
        app.currentSpace.slug,
        collectionName,
        entryForRoute,
        activeProposal.id,
        {
          title: proposalDraftTitle.trim(),
          note: proposalDraftNote.trim(),
          data: writableEntryData(formData),
          status,
          locale: currentLocale || defaultLocale,
          scheduled_at: serializedScheduledAt(),
          comment_mode: commentMode,
        },
      );
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      lastSavedData = workspaceSnapshot(response.proposal.data ?? {});
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Proposal saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function submitProposalWorkspace() {
    if (!app.currentSpace?.slug || !activeProposal || !canSubmitActiveProposal) return;
    if (workspaceHasUnsavedChanges()) {
      await saveProposalWorkspace();
      if (workspaceHasUnsavedChanges()) {
        return;
      }
    }
    const entryForRoute = proposalEntryId();
    proposalBusyAction = "submit";
    try {
      const response = await contentApi.submitProposal(app.currentSpace.slug, collectionName, entryForRoute, activeProposal.id);
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      lastSavedData = workspaceSnapshot(response.proposal.data ?? {});
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Proposal submitted");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to submit proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function reopenProposalWorkspace() {
    if (!app.currentSpace?.slug || !activeProposal || !canReopenActiveProposal) return;
    const entryForRoute = proposalEntryId();
    proposalBusyAction = "reopen";
    try {
      const response = await contentApi.reopenProposal(app.currentSpace.slug, collectionName, entryForRoute, activeProposal.id);
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Proposal reopened");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to reopen proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function rejectProposalWorkspace(reason: string) {
    if (!app.currentSpace?.slug || !activeProposal || !canRejectActiveProposal) return;
    const entryForRoute = proposalEntryId();
    proposalBusyAction = "reject";
    try {
      const response = await contentApi.rejectProposal(app.currentSpace.slug, collectionName, entryForRoute, activeProposal.id, reason.trim() || undefined);
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Proposal rejected");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to reject proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function mergeProposalWorkspace() {
    if (!app.currentSpace?.slug || !activeProposal || !canMergeActiveProposal) return;
    const entryForRoute = proposalEntryId();
    proposalBusyAction = "merge";
    try {
      const response = await contentApi.mergeProposal(app.currentSpace.slug, collectionName, entryForRoute, activeProposal.id);
      if (!entryForRoute) {
        activeProposalId = "";
        activeProposal = null;
        proposalDiff = null;
        proposalDiffError = "";
        proposalEvents = [];
        proposalEventsError = "";
        proposalConflictResolutions = {};
        workspaceSurface = "entry";
        activeRightPanel = "workflow";
        setLeftRailOpen(false);
        setRightRailOpen(false);
        loading = true;
        toast.success("Entry created from proposal");
        navigate(withCollectionReturn(`/content/${collectionName}/${response.entry.id}`));
        return;
      }
      applySavedEntry(response.entry);
      await loadEntryProposals({ preserveSelection: false, silent: true });
      applyEntryWorkspace(response.entry);
      toast.success("Proposal merged into the main entry");
    } catch (err) {
      const proposalErrorCode =
        err instanceof ApiError && err.data && typeof err.data === "object" && "code" in err.data
          ? String((err.data as { code?: string }).code ?? "")
          : "";
      if (proposalErrorCode === "proposal_needs_rebase") {
        toast.error("This proposal needs rebase or conflict resolution before merging.");
      } else {
        toast.error(err instanceof Error ? err.message : "Failed to merge proposal");
      }
    } finally {
      proposalBusyAction = "";
    }
  }

  async function rebaseProposalWorkspace() {
    if (!app.currentSpace?.slug || !entry?.id || !activeProposal || !canRebaseActiveProposal) return;
    proposalBusyAction = "rebase";
    try {
      const response = await contentApi.rebaseProposal(app.currentSpace.slug, collectionName, entry.id, activeProposal.id);
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      lastSavedData = workspaceSnapshot(response.proposal.data ?? {});
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      if (response.proposal.review_state === "has_conflicts") {
        toast.error("Proposal has conflicts to resolve before merge");
      } else {
        toast.success("Proposal rebased");
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to rebase proposal");
    } finally {
      proposalBusyAction = "";
    }
  }

  function setProposalConflictResolution(field: string, choice: "current" | "proposal" | "custom") {
    proposalConflictResolutions = { ...proposalConflictResolutions, [field]: choice };
  }

  async function resolveProposalConflictsWorkspace() {
    if (!app.currentSpace?.slug || !entry?.id || !activeProposal || !canResolveActiveProposalConflicts) return;
    const fields = activeProposal.conflicts?.map((conflict) => conflict.field).filter((field): field is string => Boolean(field)) ?? [];
    const finalData = writableEntryData(formData);
    const resolutions: EntryProposalConflictResolution[] = [];
    for (const field of fields) {
      const choice = proposalConflictResolutions[field];
      if (!choice) continue;
      resolutions.push(choice === "custom" ? { field, choice, value: finalData[field] } : { field, choice });
    }
    if (resolutions.length !== fields.length) {
      toast.error("Choose a resolution for every conflict");
      return;
    }
    proposalBusyAction = "resolve";
    try {
      const response = await contentApi.resolveProposalConflicts(app.currentSpace.slug, collectionName, entry.id, activeProposal.id, resolutions);
      activeProposal = response.proposal;
      proposalDraftTitle = response.proposal.title;
      proposalDraftNote = response.proposal.note ?? "";
      proposalConflictResolutions = {};
      lastSavedData = workspaceSnapshot(response.proposal.data ?? {});
      await loadEntryProposals({ preserveSelection: true, silent: true });
      await activateProposalWorkspace(response.proposal.id, { force: true, preserveDrafts: false });
      toast.success("Conflicts resolved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to resolve conflicts");
    } finally {
      proposalBusyAction = "";
    }
  }

  async function reloadWorkspace() {
    await reloadFromServer();
    await loadEntryProposals({ preserveSelection: true, silent: true });
    if (activeProposalId) {
      await activateProposalWorkspace(activeProposalId, { force: true, preserveDrafts: false });
    }
  }

  async function handleWorkspaceSave() {
    if (proposalWorkspaceActive) {
      await saveProposalWorkspace();
      return;
    }
    if (newEntryProposalMode) {
      await createNewEntryProposalWorkspace();
      return;
    }
    await handleSave();
  }

  let workflowView = $derived.by(() => buildWorkflowViewModel({
    entry,
    status,
    editorPolicy,
    translationReadyForLive,
    translationCompletionPolicy,
    missingLocales,
    nonLiveTranslationCount,
  }));
  let publishReadyForLive = $derived(workflowView.publishReadyForLive);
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
    setExtensionNodeTypes: (types) => {
      extensionNodeTypes = types;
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
    setCurrentLease: (lease) => {
      currentLease = lease;
    },
    setLeaseBlockedBy: (lease) => {
      leaseBlockedBy = lease;
    },
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
      workspaceEditedByUser = false;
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
    getActiveRightPanel: () => activeRightPanel,
    setActiveRightPanel: (panel) => {
      activeRightPanel = panel;
      workspaceSurface = panel === "proposals"
        ? "proposal_review"
        : panel === "localization"
          ? "localization"
          : "entry";
    },
    getWorkspacePreset: () => workspacePreset,
    getDocumentEditingMode: () => documentEditingMode,
    setDocumentEditingMode: (mode) => {
      documentEditingMode = mode;
    },
    getCanUseSourceMode: () => canUseSourceMode,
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
    },
    currentDraftCompareSnapshot,
    preferredCompareField: (focusFieldName = "") =>
      entryEditorInteractionController.preferredCompareField(focusFieldName),
    entryToCompareSnapshot,
    translationStatusLabel,
    getLocaleLabel,
    setCompareFocusedField: (fieldName) => {
      compareFocusedField = fieldName;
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
    getPublishReadyForLive: () => publishReadyForLive,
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
      workspaceEditedByUser = false;
    },
    editorSnapshot,
    getScheduledAtRaw: () => scheduledAt,
    getCurrentLocaleForSnapshot: () => currentLocale,
  });
  const {
    openVersionCompare,
    openDraftToLiveCompare,
    openTranslationCompare,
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
    setField: workspaceSetField,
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
    currentDraftCompareSnapshot,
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
    touchDocumentPresenceField: (fieldName) => {
      activeDocumentPresenceField = fieldName;
    },
    applyWorkspacePreset,
    getWorkspacePreset: () => workspacePreset,
    setRightRailOpen,
    getEmphasizedCompareFields: () => [] as string[],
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
    openVersionCompare,
    openDraftToLiveCompare,
    openTranslationCompare,
    getCanEditCurrentEntry: () => canEditCurrentEntry,
    getCanUseSourceMode: () => canUseSourceMode,
    setShowSharedDraftResetDialog: (open) => {
      showSharedDraftResetDialog = open;
    },
    setSharedDraftResetTargetField: (field) => {
      sharedDraftResetTargetField = field;
    },
    fieldDefinition,
    getHasLiveBaseline: () => hasLiveBaseline,
    buildSavedEntryState: (saved) => buildSavedEntryEditorState({
      entry: saved,
      currentLocale,
      formatDateTimeLocal,
      editorSnapshot,
    }),
    syncLeaseStateFromEntry,
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
      workspaceEditedByUser = false;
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
    setLeaseBlockedBy: (lease) => {
      leaseBlockedBy = lease;
    },
    setCurrentLease: (lease) => {
      currentLease = lease;
    },
    loadEntryForReload: load,
    inspectLeaseForReload: inspectLease,
    setLoadRequestedKey: (key) => {
      loadRequestedKey = key;
    },
  });
  const {
    syncSourceDraft,
    setDocumentField,
    highlightField,
    focusComparedField,
    setDocumentEditingMode,
    updateSourceDraft,
    resetSourceDraftToLive,
    commitSourceDraft: rawCommitSourceDraft,
    commitReadySourceDrafts,
    resetAllSourceDraftsToLive,
    maybeOpenRequestedTranslationCompare,
    closeSharedDraftResetDialog,
    handleAssetPickerSelection,
    handleRelationPickerSelection,
    openTranslationComparePicker,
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
    openLocaleCompareFromSwitcher,
    preferredCompareField,
  } = entryEditorInteractionController;

  function workspaceSetDocumentField(field: CollectionField, value: unknown, config?: { userInitiated?: boolean }) {
    if (newEntryProposalMode) {
      if (fieldAccessLevel(field) === "hidden") return;
      const stored = documentStoredValue(field, value);
      if (documentValueSnapshot(formData[field.name]) === documentValueSnapshot(stored)) return;
      if (config?.userInitiated) {
        workspaceEditedByUser = true;
      }
      formData = {
        ...formData,
        [field.name]: stored,
      };
      return;
    }
    if (fieldAccessLevel(field) !== "write") return;
    if (proposalWorkspaceActive && !canEditActiveProposal) return;
    const stored = documentStoredValue(field, value);
    if (documentValueSnapshot(formData[field.name]) === documentValueSnapshot(stored)) return;
    if (config?.userInitiated) {
      workspaceEditedByUser = true;
    }
    setDocumentField(field, value);
  }

  function workspaceCommitSourceDraft(field: CollectionField) {
    workspaceEditedByUser = true;
    rawCommitSourceDraft(field);
  }

  function workspaceCommitReadySourceDrafts() {
    if (readySourceFields().length > 0) {
      workspaceEditedByUser = true;
    }
    commitReadySourceDrafts();
  }

  function translationForLocale(locale: string) {
    return (entry?.translations ?? []).find((item) => item.locale === locale) ?? null;
  }

  function switchLocale(locale: string, options?: { preserveLocalizationWorkspace?: boolean }) {
    if (locale === currentLocale) return;
    if (isNew || newEntryProposalMode) {
      currentLocale = locale || defaultLocale;
      workspaceEditedByUser = true;
      return;
    }
    if (!confirmWorkspaceSwitch()) return;
    const translation = translationForLocale(locale);
    if (options?.preserveLocalizationWorkspace) {
      showLocalizationWorkspaceChrome();
    }
    if (translation) {
      if (options?.preserveLocalizationWorkspace) {
        rememberLocalizationWorkspaceForNavigation();
      }
      navigate(withCollectionReturn(`/content/${collectionName}/${translation.entry_id}`));
      return;
    }
    promptCreateTranslation(locale);
  }

  function handleHeaderLocaleSelection(locale: string) {
    switchLocale(locale);
  }

  function handleLocalizationLocaleSelection(locale: string) {
    switchLocale(locale, { preserveLocalizationWorkspace: true });
  }

  function handleLeftRailLocaleSelection(locale: string) {
    if (workspaceSurface === "localization") {
      handleLocalizationLocaleSelection(locale);
      return;
    }
    handleHeaderLocaleSelection(locale);
  }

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
    getEffectiveEntryLockingMode: () => effectiveEntryLockingMode,
    getWorkspacePreset: () => workspacePreset,
    getCurrentLease: () => currentLease,
    getLeaseBlockedBy: () => leaseBlockedBy,
    getCompareFocusedField: () => compareFocusedField,
    getHighlightedField: () => highlightedField,
    getActiveDocumentPresenceField: () => activeDocumentPresenceField,
    getDocumentFields: () => documentFields,
    getShellStorageKey: () => shellStorageKey,
    getCollectionLoaded: () => Boolean(collection),
    getCurrentLocaleDocumentCompatibilitySummary: () => currentLocaleDocumentCompatibilitySummary ?? "",
    getCollectionLocalized: () => collectionLocalized,
    getHasLiveBaseline: () => hasLiveBaseline,
    getLeaseBootstrapKey: () => leaseBootstrapKey,
    getLoadRequestedKey: () => loadRequestedKey,
    getRuntimeRequestedSpace: () => runtimeRequestedSpace,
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
    setCompareFocusedField: (value) => {
      compareFocusedField = value;
    },
    setHighlightedField: (value) => {
      highlightedField = value;
    },
    setActiveDocumentPresenceField: (value) => {
      activeDocumentPresenceField = value;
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
    setRightRailOpen,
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
    persistWorkspacePrefs,
    openTranslationCompare,
    openDraftToLiveCompare,
    focusComparedField,
    setDocumentEditingMode,
    applyWorkspacePreset,
    inspectPersistedSharedDraft,
    documentSessionUpdatedLabel: (state) => documentSessionUpdatedLabel(state ?? null),
    getCollaborationLeases: () => collaboration.leases,
  });
  const {
    syncRequestedCollaborationFocus,
    syncLoadRequest,
    syncRuntimeRequest,
    syncLeaseBootstrap,
    syncLeaseRenewal,
    syncPresenceAndSessions,
    syncLeaseFromCollaboration: syncPageLeaseFromCollaboration,
    syncWorkspaceChrome,
    syncCompareFieldVisibility,
    updateScheduledAtValue,
    handleWorkspacePresetChange,
    handleDocumentEditingModeChange,
    handleCompareFieldSelection,
    handleCompareFieldOpen,
    handleDocumentSessionUpdatedLabel,
    handleOpenRelationPicker,
    handleOpenAssetPicker,
    handleCommentModeChange,
    handleOpenDraftTranslation,
    loadSideBySideEntry,
  } = entryEditorPageController;

  $effect(() => {
    shellStorageKey;
    workspacePrefsLoaded = false;
  });

  $effect(() => {
    entryId;
    proposalId;
    proposalSelectionPrimed = false;
    entryProposals = [];
    activeProposalId = "";
    activeProposal = null;
    proposalDiff = null;
    proposalDiffError = "";
      proposalEvents = [];
      proposalEventsError = "";
      proposalConflictResolutions = {};
    proposalDraftTitle = "";
    proposalDraftNote = "";
  });

  $effect(() => {
    app.currentSpace?.slug;
    collectionName;
    entryId;
    proposalId;
    untrack(syncLoadRequest);
  });

  $effect(() => {
    app.currentSpace?.slug;
    entry?.id;
    proposalId;
    proposalModeEnabled;
    if (!app.currentSpace?.slug || (!entry?.id && !proposalId) || !proposalModeEnabled) return;
    void loadEntryProposals({ preserveSelection: true });
  });

  $effect(() => {
    app.currentSpace?.slug;
    proposalId;
    loading;
    proposalModeEnabled;
    if (!app.currentSpace?.slug || !proposalId || loading || !proposalModeEnabled) return;
    if (activeProposalId === proposalId) return;
    void activateProposalWorkspace(proposalId, { force: true, preserveDrafts: false });
  });

  $effect(() => {
    if (!proposalModeEnabled || proposalSelectionPrimed || loading) return;
    if (newEntryProposalMode) return;
    if (proposalId) return;
    if (entryProposals.length === 0) return;
    proposalSelectionPrimed = true;
    if (!canEditCurrentEntry) {
      const preferredProposal = entryProposals.find((proposal) =>
        proposal.created_by === (auth.user?.id ?? "")
          && (proposal.status === "not_submitted" || proposal.status === "rejected" || proposal.status === "submitted"),
      );
      if (preferredProposal) {
        void activateProposalWorkspace(preferredProposal.id, { force: true, preserveDrafts: false });
      }
      return;
    }
    if (canReviewProposals) {
      const oldestSubmittedId = oldestSubmittedProposalId();
      if (oldestSubmittedId) {
        void activateProposalWorkspace(oldestSubmittedId, { force: true, preserveDrafts: false });
      }
    }
  });

  $effect(() => {
    if (!newEntryProposalMode || loading || newEntryProposalChromePrimed) return;
    newEntryProposalChromePrimed = true;
    workspaceSurface = "entry";
    activeRightPanel = "details";
    if (leftRailOpen) setLeftRailOpen(false);
    if (rightRailOpen) setRightRailOpen(false);
  });

  $effect(() => {
    if (newEntryProposalMode) return;
    newEntryProposalChromePrimed = false;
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
    compareFocusedField;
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
    compactMode;
    untrack(syncWorkspaceChrome);
  });

  $effect(() => {
    app.currentSpace?.slug;
    collectionName;
    entry?.id;
    localizationActive;
    loading;
    workspacePrefsLoaded;
    if (loading || !entry?.id || !localizationActive || !workspacePrefsLoaded) return;
    untrack(() => {
      if (consumeLocalizationWorkspaceForNavigation()) {
        showLocalizationWorkspaceChrome();
      }
    });
  });

  onDestroy(() => {
    if (fieldHighlightTimer) {
      clearTimeout(fieldHighlightTimer);
    }
    cleanupOnDestroy();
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
    sourceLocale,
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
    canEditWorkspace,
    hasUnsavedChangesOverride: workspaceDirty,
    saveLabelOverride: workspaceSaveLabel,
    saveDisabledOverride: workspaceSaveDisabled,
    showSaveAction: showWorkspaceSaveAction && !newEntryProposalMode,
    workspaceLabel,
    workspaceStatus,
    workspaceStatusTone,
    canUseSourceMode,
    publishReadyForLive,
    publishGateMessage: workflowView.publishGateMessage,
    liveState,
    effectiveEntryLockingMode,
    visibleFields,
    fields,
    fieldsCount: fields.length,
    versioningMode,
    currentSnapshot: currentDraftSnapshot,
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
    workspaceSurface,
    newEntryProposalMode,
    hasDocumentFields,
    editorGridClass,
    documentEditingMode,
    documentSessionMode: effectiveDocumentSessionMode,
    onsetdocumenteditingmode: handleDocumentEditingModeChange,
    compareFocusedField,
    highlightedField,
    emphasizedCompareFields: [],
    extensionNodeTypes,
    selectedFieldCollaborators: compareFieldCollaborators(),
    fieldReadOnly: workspaceFieldReadOnly,
    fieldScopeVariant,
    fieldScopeLabel,
    fieldAccessLabel: workspaceFieldAccessLabel,
    fieldAccessVariant: workspaceFieldAccessVariant,
    fieldOpenThreadCount: () => 0,
    fieldResolvedThreadCount: () => 0,
    fieldInputDirection,
    setField: workspaceSetField,
    isDocumentField,
    sourceErrors,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    sourceDraftDirty,
    commitSourceDraft: workspaceCommitSourceDraft,
    resetSourceDraftToLive,
    openDraftToLiveCompare,
    documentRuntimeSession,
    documentRuntimeStatusTone,
    documentRuntimeStatusLabel,
    documentRuntimeRecoveredLocally,
    fieldAnchoredOpenThreads: () => [],
    documentRuntimeStateForField,
    documentRuntimeStatusMessage,
    fieldDocumentSourceCompatibilitySummary,
    fieldDocumentSourceCompatibilityIssues,
    sourceDraftValue,
    updateSourceDraft,
    touchDocumentPresenceField,
    setDocumentField: workspaceSetDocumentField,
    syncSourceDraft,
    editorAllowedNodes,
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
    fieldDocumentCompatibilityIssues,
    fieldDocumentCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilityIssues,
    fieldJsonValue,
    relationValues,
    relationDisplayItems,
    relationAllowsMultiple,
    assetDisplayItem,
    assetDisplayLoading: assetDisplayLoadingForField,
    openRelationPicker: handleOpenRelationPicker,
    openAssetPicker: handleOpenAssetPicker,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
    onOpenSchemaBuilder: () => navigate(`/settings/collections/${collectionName}`),
    availableStatuses,
    onchangestatus: changeStatus,
    onsetcommentmode: (mode: "inherit" | "disabled" | "open" | "closed") => {
      workspaceEditedByUser = true;
      handleCommentModeChange(mode);
    },
    schedulerStatusLoading,
    runtimeStatus,
    onupdatescheduledat: (value: string) => {
      workspaceEditedByUser = true;
      updateScheduledAtValue(value);
    },
    onhandleschedule: handleSchedule,
    proposalEnabled: proposalModeEnabled,
    proposalMode: editorPolicy.proposal_mode,
    proposalWorkspaceActive,
    canReviewProposals,
    proposalRailProps: {
      currentUserId: auth.user?.id ?? "",
      proposals: entryProposals,
      activeProposal,
      proposalDiff,
      proposalDiffError,
      proposalEvents,
      proposalEventsError,
      detailsLoading: proposalDetailsLoading || proposalsLoading,
      busyAction: proposalBusyAction,
      canCreateProposal: canCreateProposals,
      canEditMainEntry: canEditCurrentEntry,
      canReviewProposals,
      canEditActiveProposal,
      canSubmitActiveProposal,
      canMergeActiveProposal,
      canRebaseActiveProposal,
      canResolveActiveProposalConflicts,
      canRejectActiveProposal,
      canReopenActiveProposal,
      conflictResolutions: proposalConflictResolutions,
      proposalDraftTitle,
      proposalDraftNote,
      proposalDraftDirty: workspaceDirty,
      onactivateentry: () => void activateMainEntryWorkspace(),
      onselectproposal: (proposalId: string) => void activateProposalWorkspace(proposalId),
      onproposaltitlechange: (value: string) => {
        workspaceEditedByUser = true;
        proposalDraftTitle = value;
      },
      onproposalnotechange: (value: string) => {
        workspaceEditedByUser = true;
        proposalDraftNote = value;
      },
      oncreateproposal: (payload: { title: string; note: string }) => void (newEntryProposalMode ? createNewEntryProposalWorkspace(payload) : createProposalWorkspace(payload)),
      onsaveproposal: () => void saveProposalWorkspace(),
      onsubmitproposal: () => void submitProposalWorkspace(),
      onmergeproposal: () => void mergeProposalWorkspace(),
      onrebaseproposal: () => void rebaseProposalWorkspace(),
      onresolveproposalconflicts: () => void resolveProposalConflictsWorkspace(),
      onresolvefieldconflict: (field: string, choice: "current" | "proposal" | "custom") => setProposalConflictResolution(field, choice),
      onrejectproposal: (reason: string) => void rejectProposalWorkspace(reason),
      onreopenproposal: () => void reopenProposalWorkspace(),
    },
    localizationRailProps: {
      localizationActive,
      currentLocale,
      defaultLocale,
      sourceLocale,
      getLocaleLabel,
      translationProgressLabel,
      missingLocales,
      nonLiveTranslationCount,
      translationCompletionPolicy,
      translationReadyForLive,
      translationHealthMessage,
      localizedFieldsCount: localizedFields.length,
      sharedFieldsCount: sharedFields.length,
      baseLocaleTranslation,
      translationStatusLabel,
      loadingSideBySide,
      onopentranslationcompare: () => void openTranslationCompare(sourceLocale),
      onopenbaselocale: () => navigate(withCollectionReturn(`/content/${collectionName}/${baseLocaleTranslation!.entry_id}`)),
      availableLocales,
      compareableTranslations,
      translations,
      getTranslationStatus,
      firstMissingTranslationLocale,
      firstDraftTranslation,
      onpromptcreatetranslation: promptCreateTranslation,
      onopendrafttranslation: handleOpenDraftTranslation,
      onopencomparepicker: openTranslationComparePicker,
      collectionName,
      entryId,
      currentVersion: entry?.current_version ?? 0,
      currentSnapshot: currentDraftSnapshot,
      versioningMode,
      fields,
      customNodes: extensionNodeTypes,
      onrestored: () => void reloadFromServer(),
    },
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
    activeSourceCount: collaboratorCountByActivity(activeDocumentSessionCollaborators(), "source_field"),
    activeDocumentSessionUpdatedLabel: activeDocumentSessionState ? documentSessionUpdatedLabel(activeDocumentSessionState) : "",
    activeDocumentSessionLoading: Boolean(activePresenceDocumentField && documentSessionLoadingField(activePresenceDocumentField.name)),
    activeDocumentSessionSyncing: Boolean(activePresenceDocumentField && documentSessionSyncing(activePresenceDocumentField.name)),
    onrequestshareddraftreset: () => activePresenceDocumentField && requestSharedDraftReset(activePresenceDocumentField),
    oninspectpersisteddraft: () => activePresenceDocumentField && void inspectPersistedSharedDraft(activePresenceDocumentField),
    oncomparetolive: () => activePresenceDocumentField && void openDraftToLiveCompare(activePresenceDocumentField.name),
    onacceptremotedraft: () => activePresenceDocumentField && acceptRemoteDocumentSession(activePresenceDocumentField),
    ondismissremotedraft: () => activePresenceDocumentField && dismissRemoteDocumentSession(activePresenceDocumentField.name),
    onopendrafttolivecompare: () => void openDraftToLiveCompare(),
    onopentranslationcompare: () => void openTranslationCompare(sourceLocale),
    onopenbaselocale: () => navigate(withCollectionReturn(`/content/${collectionName}/${baseLocaleTranslation!.entry_id}`)),
    onpromptcreatetranslation: promptCreateTranslation,
    onopendrafttranslation: handleOpenDraftTranslation,
    onopencomparepicker: openTranslationComparePicker,
    onrestored: () => void reloadFromServer(),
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
    onselectasset: handleSelectedAsset,
    relationPickerOpen,
    onrelationpickeropenchange: (open: boolean) => {
      relationPickerOpen = open;
    },
    relationPickerTarget,
    relationPickerSelected,
    relationPickerMultiple: relationPickerIsMultiple,
    onchangerelation: handleWorkspaceRelationPickerSelection,
    onchangerelationdisplay: handleRelationPickerDisplay,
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
    onreload: reloadWorkspace,
    entryTitle: entry?.id ? entryTitle() : (activeProposal?.title ?? entryTitle()),
    onback: () => navigate(collectionReturnPath()),
    onsetleftrailopen: setLeftRailOpen,
    onsetrightrailopen: setRightRailOpen,
    ontoggleleftrail: () => setLeftRailOpen(!leftRailOpen),
    ontoggleleftrailcollapse: toggleLeftRailCollapsed,
    onshowleftrail: () => setLeftRailOpen(true, { collapsed: false }),
    ontogglerightrail: () => setRightRailOpen(!rightRailOpen),
    onselectrightpanel: setActiveRightPanel,
    onsetworkspacesurface: setWorkspaceSurface,
    ontogglefullscreen: () => applyShellWorkspacePreset("fullscreen"),
    onsetdocumentsessionmode: setDocumentSessionMode,
    readySourceCount: readySourceFields().length,
    invalidSourceCount: invalidSourceFields().length,
    driftedSourceCount: driftedSourceFields().length,
    oncommitreadysource: workspaceCommitReadySourceDrafts,
    onresetsource: resetAllSourceDraftsToLive,
    onopenhistorypanel: undefined,
    onselectlocale: handleHeaderLocaleSelection,
    onselectlocalizationlocale: handleLocalizationLocaleSelection,
    oncomparelocale: openLocaleCompareFromSwitcher,
    onselectfield: handleCompareFieldSelection,
    onopenfield: handleCompareFieldOpen,
    onselectleftlocale: handleLeftRailLocaleSelection,
    liveCompareLoading,
    onduplicate: handleDuplicate,
    onsave: handleWorkspaceSave,
  }));
  let shellLayoutProps = $derived(shellViewModel.shellLayoutProps);
  let dialogProps = $derived(shellViewModel.dialogProps);

  // Auto-fill slug fields when title changes
  $effect(() => {
    if (!isNew) return;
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
    syncCompareFieldVisibility();
  });

</script>

<EntryEditorShellLayout {...shellLayoutProps} />

<EntryEditorDialogs {...dialogProps} />
