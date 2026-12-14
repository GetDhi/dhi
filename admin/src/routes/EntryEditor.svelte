<script lang="ts">
  import type { SaveConflictError } from "$lib/api/content";

  import { onDestroy, tick, untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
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
    contentApi,
    type EntryDiff,
    type Entry,
    type EntryRelationDisplayItem,
    type TranslationInfo,
  } from "$lib/api/content";
  import { assetsApi, type Asset } from "$lib/api/assets";
  import { type RuntimeStatus } from "$lib/api/system";
  import {
    type Collection,
    type CollectionField,
    type CollectionSchema,
    type SiteSettings,
  } from "$lib/api/spaces";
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
  import { buildSourceDraftMaps } from "$lib/components/entries/entry-editor-source-utils";
  import {
    documentStoredValue,
    documentValueSnapshot,
    formatDateTimeLocalValue as formatDateTimeLocal,
  } from "$lib/components/entries/entry-editor-persistence-utils";
  import { buildSavedEntryEditorState } from "$lib/components/entries/entry-editor-entry-state-utils";
  import { createEntryEditorBoundWorkspaceUtils } from "$lib/components/entries/entry-editor-bound-workspace-utils";
  import { openTranslationComparePickerLocale } from "$lib/components/entries/entry-editor-action-utils";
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
  let {
    collectionName = "",
    entryId = "",
  }: {
    collectionName: string;
    entryId: string;
  } = $props();
  let isNew = $derived(entryId === "new");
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
  let availableLocales = $state<
    {
      code: string;
      label: string;
      direction?: "ltr" | "rtl";
    }[]
  >([]);
  let defaultLocale = $state("en");
  let translations = $state<TranslationInfo[]>([]);
  let currentLocale = $state("");
  let sourceLocale = $derived.by(() => {
    if (isNew) return currentLocale || defaultLocale;
    const rawSourceLocale = entry?.source_locale || entry?.locale || defaultLocale;
    const currentEntryLocale = entry?.locale || currentLocale || defaultLocale;
    if (rawSourceLocale === currentEntryLocale) return rawSourceLocale;
    if (translations.some((translation) => translation.locale === rawSourceLocale))
      return rawSourceLocale;
    return currentEntryLocale;
  });
  let showTranslateDialog = $state(false);
  let translateTargetLocale = $state("");
  let translateCopySource = $state(true);
  let creatingTranslation = $state(false);
  let staleConflict = $state<SaveConflictError | null>(null);
  let showSideBySide = $state(false);
  let comparisonLocale = $state("");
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
  let loadRequestedKey = $state("");
  let runtimeRequestedSpace = $state("");
  let locationSignature = $state("");
  let fieldHighlightTimer: ReturnType<typeof setTimeout> | undefined;
  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);
  type EntryEditorRightPanel =
    "workflow" | "details" | "comments" | "versions" | "localization" | "activity";
  type EntryEditorWorkspaceSurface = "entry" | "localization";
  let workspacePreset = $state<EntryEditorWorkspacePreset>("fullscreen");
  let leftRailOpen = $state(false);
  let leftRailCollapsed = $state(false);
  let rightRailOpen = $state(false);
  let activeRightPanel = $state<EntryEditorRightPanel>("workflow");
  let workspaceSurface = $state<EntryEditorWorkspaceSurface>("entry");
  const compactShellViewport = new IsMobile(1100);
  let editorShellWidth = $state(0);
  let compactMode = $derived(
    compactShellViewport.current || (editorShellWidth > 0 && editorShellWidth < 1100),
  );
  let compactModePrimed = $state(false);
  let workspacePrefsLoaded = $state(false);
  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);
  let currentRoleName = $derived((app.currentSpace?.role ?? "").trim().toLowerCase());
  let currentCollectionScope = $derived<CollectionScope | null>(
    app.currentSpace?.current_role_scopes?.find((scope) => scope.collection === collectionName) ??
      null,
  );
  let editorPolicy = $derived(
    collection?.settings?.editor ?? {
      source_modes: ["visual"],
      translation_completion_policy: "optional",
      node_whitelist: [],
    },
  );
  let versioningMode = $derived(collection?.settings?.versioning?.mode ?? "timeline_plus_live");
  let visibleFields = $derived(fields.filter((field) => fieldAccessLevel(field) !== "hidden"));
  let writableFields = $derived(
    visibleFields.filter((field) => fieldAccessLevel(field) === "write"),
  );
  let documentFields = $derived(visibleFields.filter((field) => field.type === "document"));
  let primaryDocumentField = $derived(documentFields[0] ?? null);
  $effect(() => {
    const space = app.currentSpace?.slug ?? "";
    if (!space) return;
    const assetIds = visibleFields
      .filter((field) => field.type === "asset")
      .map((field) => String(formData[field.name] ?? "").trim())
      .filter(Boolean);
    const missing = Array.from(new Set(assetIds)).filter(
      (assetId) =>
        !assetDisplayCache[assetId] &&
        !assetDisplayLoading[assetId] &&
        !assetDisplayUnavailable[assetId],
    );
    if (missing.length === 0) return;
    assetDisplayLoading = {
      ...assetDisplayLoading,
      ...Object.fromEntries(missing.map((assetId) => [assetId, true])),
    };
    for (const assetId of missing) {
      void assetsApi
        .get(space, assetId)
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
      .flatMap((field) =>
        relationValues(field).map((entryId) => ({
          field,
          entryId,
          key: relationDisplayCacheKey(field.target ?? "", entryId),
        })),
      )
      .filter((item) => item.entryId);
    const missing = relationRefs.filter(
      (item) =>
        !relationEntryDisplayCache[item.key] &&
        !relationEntryDisplayLoading[item.key] &&
        !relationEntryDisplayUnavailable[item.key],
    );
    if (missing.length === 0) return;
    relationEntryDisplayLoading = {
      ...relationEntryDisplayLoading,
      ...Object.fromEntries(missing.map((item) => [item.key, true])),
    };
    for (const item of missing) {
      const target = item.field.target ?? "";
      void contentApi
        .get(space, target, item.entryId)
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
  let editorSummary = $derived(
    primaryDocumentField
      ? documentSummary(formData[primaryDocumentField.name])
      : "No document content yet",
  );
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);
  let translationView = $derived.by(() =>
    buildTranslationViewModel({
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
    }),
  );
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
  let translationReadyForLive = $derived(translationView.translationReadyForLive);
  let translationHealthMessage = $derived(translationView.translationHealthMessage);
  let localizedRichFields = $derived(translationView.localizedRichFields);
  let workspaceView = $derived.by(() =>
    buildWorkspaceViewModel({
      spaceSlug: app.currentSpace?.slug ?? "",
      collectionName,
      workspacePreset,
      leftRailOpen,
      rightRailOpen,
      compactMode,
      editorPolicy,
    }),
  );
  let defaultWorkspacePreset = $derived(workspaceView.defaultWorkspacePreset);
  let shellStorageKey = $derived(workspaceView.shellStorageKey);
  let shellContainerClass = $derived(workspaceView.shellContainerClass);
  let canUseSourceMode = $derived(workspaceView.canUseSourceMode);
  let canvasWidthClass = $derived(workspaceView.canvasWidthClass);
  let editorGridClass = $derived(workspaceView.editorGridClass);
  function syncWorkspacePresetFromRails(
    nextLeftOpen = leftRailOpen,
    nextRightOpen = rightRailOpen,
  ) {
    workspacePreset = nextLeftOpen || nextRightOpen ? "write" : "fullscreen";
  }
  function setLeftRailOpen(
    next: boolean,
    options?: {
      collapsed?: boolean;
    },
  ) {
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
    workspaceSurface = panel === "localization" ? "localization" : "entry";
    setRightRailOpen(true);
  }
  function setWorkspaceSurface(surface: EntryEditorWorkspaceSurface) {
    workspaceSurface = surface;
    if (surface === "localization") {
      activeRightPanel = "localization";
      setRightRailOpen(true);
    }
  }
  function showLocaleComparison(locale: string) {
    if (!locale || locale === currentLocale) {
      openTranslationComparePicker();
      return;
    }
    if (!translations.some((item) => item.locale === locale && item.entry_id)) {
      toast.error("That translation is not available to compare.");
      return;
    }
    comparisonLocale = locale;
    showSideBySide = false;
    workspaceSurface = "localization";
    activeRightPanel = "localization";
    if (compactMode) {
      leftRailOpen = false;
      rightRailOpen = false;
    }
    syncWorkspacePresetFromRails();
    void tick().then(() => {
      window.scrollTo(0, 0);
      document.getElementById("entry-editor-back-to-entry")?.focus({ preventScroll: true });
    });
  }
  $effect(() => {
    entryId;
    currentLocale;
    comparisonLocale = "";
  });
  function showLocalizationWorkspaceChrome() {
    workspaceSurface = "localization";
    activeRightPanel = "localization";
    if (compactMode) {
      leftRailOpen = false;
      rightRailOpen = false;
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
    return assetId ? (assetDisplayCache[assetId] ?? null) : null;
  }
  function assetDisplayLoadingForField(field: CollectionField): boolean {
    const assetId = assetIdForField(field);
    return assetId ? Boolean(assetDisplayLoading[assetId]) : false;
  }
  function relationDisplayCacheKey(target: string, entryId: string): string {
    return `${target}:${entryId}`;
  }
  function entryRelationDisplayFromEntry(targetEntry: Entry): EntryRelationDisplayItem {
    const rawLabel =
      targetEntry.data?.title ??
      targetEntry.data?.name ??
      targetEntry.data?.label ??
      targetEntry.slug;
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
    return fieldReadOnly(field);
  }
  function workspaceSetField(fieldName: string, value: unknown) {
    const field = fields.find((item) => item.name === fieldName);
    if (!field) return;

    if (fieldAccessLevel(field) !== "write") return;

    workspaceEditedByUser = true;
    setField(fieldName, value);
  }
  function workspaceFieldAccessLabel(field: CollectionField): string | null {
    return fieldAccessLabel(field);
  }
  function workspaceFieldAccessVariant(field: CollectionField): "outline" | "secondary" {
    return fieldAccessVariant(field);
  }
  function proposedNewEntryData(): Record<string, unknown> {
    const next: Record<string, unknown> = {};
    for (const field of visibleFields) {
      if (!(field.name in formData)) continue;
      next[field.name] =
        field.type === "document"
          ? normalizeDocumentValue(formData[field.name])
          : formData[field.name];
    }
    return next;
  }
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
    documentFieldSnapshot,
    entryDocumentFieldSnapshot,
    getTranslationStatus,
  } = boundWorkspaceUtils;
  let currentDraftSnapshot = $derived(currentDraftCompareSnapshot());
  let permissionView = $derived.by(() =>
    buildPermissionViewModel({
      capabilities: app.currentSpace?.capabilities,
      collectionName,
      currentRoleScopes: app.currentSpace?.current_role_scopes,
      currentRoleName,
      entry,
      isNew,
      currentUserId: auth.user?.id ?? "",
      editorPolicy,
      isSystemRole,
    }),
  );
  let canCreateEntries = $derived(permissionView.canCreateEntries);
  let canUpdateEntries = $derived(permissionView.canUpdateEntries);
  let canDeleteEntries = $derived(permissionView.canDeleteEntries);
  let currentUserOwnsEntry = $derived(permissionView.currentUserOwnsEntry);
  let canEditCurrentEntry = $derived(permissionView.canEditCurrentEntry);
  let canDeleteCurrentEntry = $derived(permissionView.canDeleteCurrentEntry);
  let canEditWorkspace = $derived(canEditCurrentEntry);
  let hasDocumentFields = $derived(documentFields.length > 0);
  let workspaceDirty = $derived(workspaceHasUnsavedChanges());
  let workspaceSaveLabel = $derived(
    !isNew && !workspaceDirty ? "Saved" : isNew ? "Create" : "Save",
  );
  let showWorkspaceSaveAction = $derived(isNew || canEditWorkspace);
  let workspaceSaveDisabled = $derived.by(() => {
    return !canEditCurrentEntry || (!isNew && !workspaceDirty) || saving || !!staleConflict;
  });
  function workspaceSnapshot(data = formData) {
    return editorSnapshot(data, status, commentMode, scheduledAt, currentLocale);
  }
  function workspaceHasUnsavedFieldChanges() {
    if (!lastSavedData) return false;
    return lastSavedData !== workspaceSnapshot();
  }
  function workspaceHasUnsavedChanges() {
    if (!workspaceEditedByUser && !isNew) return false;

    return workspaceHasUnsavedFieldChanges();
  }
  function confirmWorkspaceSwitch() {
    if (!workspaceHasUnsavedChanges() || typeof window === "undefined") {
      return true;
    }
    return window.confirm("You have unsaved changes in the current workspace. Switch anyway?");
  }
  async function reloadWorkspace() {
    await reloadFromServer();
  }
  async function handleWorkspaceSave() {
    await handleSave();
  }
  let workflowView = $derived.by(() =>
    buildWorkflowViewModel({
      entry,
      status,
      editorPolicy,
      translationReadyForLive,
      translationCompletionPolicy,
      missingLocales,
      nonLiveTranslationCount,
    }),
  );
  let publishReadyForLive = $derived(workflowView.publishReadyForLive);
  let liveState = $derived(workflowView.liveState);
  let hasLiveBaseline = $derived(workflowView.hasLiveBaseline);
  let entryEditorPageController!: ReturnType<typeof createEntryEditorPageController>;
  const entryEditorShellController = createEntryEditorShellController({
    getSpaceSlug: () => app.currentSpace?.slug ?? "",
    getCollectionName: () => collectionName,
    getEntryId: () => entryId,
    getIsNew: () => isNew,
    getCollectionLocalized: () => collectionLocalized,
    getLocalizationActive: () => localizationActive,
    getDocumentFields: () => documentFields,
    getDocumentFieldLocale: (field) => documentFieldLocale(field as CollectionField),
    getCurrentLocale: () => currentLocale,
    getDefaultLocale: () => defaultLocale,
    getEntry: () => entry,
    setEntry: (nextEntry) => {
      entry = nextEntry;
      staleConflict = null;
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
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
      workspaceEditedByUser = false;
    },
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
    getEntryTitle: () => entryTitle(),
    formatDateTimeLocal,
    editorSnapshot,
    maybeOpenRequestedTranslationCompare: (locale) =>
      entryEditorInteractionController.maybeOpenRequestedTranslationCompare(
        locale,
        openTranslationCompare,
      ),
    setWorkspacePreset: (preset) => {
      workspacePreset = preset;
    },
    getEditorDefaultWorkspace: () => defaultWorkspacePreset,
    availableWorkspacePresetValues: () => ["write", "fullscreen"],
    getLocationSignature: () => locationSignature,
    setLocationSignature: (signature) => {
      locationSignature = signature;
    },
    getGetLocaleLabel: () => getLocaleLabel,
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
      workspaceSurface = panel === "localization" ? "localization" : "entry";
    },
    getWorkspacePreset: () => workspacePreset,
    getDocumentEditingMode: () => documentEditingMode,
    setDocumentEditingMode: (mode) => {
      documentEditingMode = mode;
    },
    getCanUseSourceMode: () => canUseSourceMode,
    getLocalStorage: () => (typeof localStorage === "undefined" ? null : localStorage),
  });
  const {
    applyWorkspacePreset,
    loadRuntimeStatus,
    load,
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
      staleConflict = null;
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
    documentFieldSnapshot,
    entryDocumentFieldSnapshot,
    documentFieldLocale,
    getFormData: () => formData,
    setFormData: (data) => {
      formData = data;
    },
    syncSourceDraft: (fieldName, value) =>
      entryEditorInteractionController.syncSourceDraft(fieldName, value),
    getDocumentFields: () => documentFields,
    getFieldAccessLevel: fieldAccessLevel,
    onReloadFromServer: () => entryEditorInteractionController.reloadFromServer(),
    setSaving: (value) => {
      saving = value;
    },
    getSaving: () => saving,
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
      staleConflict = null;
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
    setStatus: (value) => {
      status = value;
    },
    setCurrentLocale: (value) => {
      currentLocale = value;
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
    fieldDefinition,
    getHasLiveBaseline: () => hasLiveBaseline,
    buildSavedEntryState: (saved) =>
      buildSavedEntryEditorState({
        entry: saved,
        currentLocale,
        formatDateTimeLocal,
        editorSnapshot,
      }),
    setLastSavedData: (snapshot) => {
      lastSavedData = snapshot;
      workspaceEditedByUser = false;
    },
    setStaleConflict: (conflict) => {
      staleConflict = conflict;
    },
    documentFieldLocale,
    entryDocumentFieldSnapshot,
    loadEntryForReload: load,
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
    handleAssetPickerSelection,
    handleRelationPickerSelection,
    openTranslationComparePicker,
    applySavedEntry,
    handleSaveError,
    reloadFromServer,
    promptCreateTranslation,
    openLocaleCompareFromSwitcher,
    preferredCompareField,
  } = entryEditorInteractionController;
  function workspaceSetDocumentField(
    field: CollectionField,
    value: unknown,
    config?: {
      userInitiated?: boolean;
    },
  ) {
    if (fieldAccessLevel(field) !== "write") return;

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
  function switchLocale(
    locale: string,
    options?: {
      preserveLocalizationWorkspace?: boolean;
    },
  ) {
    if (locale === currentLocale) return;
    if (isNew) {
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
    if (compactMode) setLeftRailOpen(false);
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
    getWorkspacePreset: () => workspacePreset,
    getCompareFocusedField: () => compareFocusedField,
    getHighlightedField: () => highlightedField,
    getDocumentFields: () => documentFields,
    getShellStorageKey: () => shellStorageKey,
    getCollectionLoaded: () => Boolean(collection),
    getCurrentLocaleDocumentCompatibilitySummary: () =>
      currentLocaleDocumentCompatibilitySummary ?? "",
    getCollectionLocalized: () => collectionLocalized,
    getHasLiveBaseline: () => hasLiveBaseline,
    getLoadRequestedKey: () => loadRequestedKey,
    getRuntimeRequestedSpace: () => runtimeRequestedSpace,
    setLoadRequestedKey: (value) => {
      loadRequestedKey = value;
    },
    setRuntimeRequestedSpace: (value) => {
      runtimeRequestedSpace = value;
    },
    setCompareFocusedField: (value) => {
      compareFocusedField = value;
    },
    setHighlightedField: (value) => {
      highlightedField = value;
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
    loadWorkspacePrefs,
    enforceWorkspaceAvailability,
    enforceVisualModeWhenSourceDisabled,
    persistWorkspacePrefs,
    openTranslationCompare,
    openDraftToLiveCompare,
    focusComparedField,
    setDocumentEditingMode,
    applyWorkspacePreset,
  });
  const {
    syncLoadRequest,
    syncRuntimeRequest,
    syncWorkspaceChrome,
    syncCompareFieldVisibility,
    updateScheduledAtValue,
    handleWorkspacePresetChange,
    handleDocumentEditingModeChange,
    handleCompareFieldSelection,
    handleCompareFieldOpen,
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
    app.currentSpace?.slug;
    collectionName;
    entryId;
    untrack(syncLoadRequest);
  });
  $effect(() => {
    if (true || loading) return;
    workspaceSurface = "entry";
    activeRightPanel = "details";
    if (leftRailOpen) setLeftRailOpen(false);
    if (rightRailOpen) setRightRailOpen(false);
  });
  $effect(() => {});
  $effect(() => {
    app.currentSpace?.slug;
    untrack(syncRuntimeRequest);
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
  let relationPickerFieldDefinition = $derived(
    fields.find((item) => item.name === relationPickerField) ?? null,
  );
  let relationPickerSelected = $derived(
    relationPickerFieldDefinition ? relationValues(relationPickerFieldDefinition) : [],
  );
  let relationPickerIsMultiple = $derived(
    relationPickerFieldDefinition ? relationAllowsMultiple(relationPickerFieldDefinition) : false,
  );
  let shellViewModel = $derived.by(() =>
    buildEntryEditorShellViewModel({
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
      comparisonLocale,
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
      canCreateEntries,
      canDeleteCurrentEntry,
      canEditCurrentEntry,
      canEditWorkspace,
      hasUnsavedChangesOverride: workspaceDirty,
      saveLabelOverride: workspaceSaveLabel,
      saveDisabledOverride: workspaceSaveDisabled,
      showSaveAction: showWorkspaceSaveAction,
      canUseSourceMode,
      publishReadyForLive,
      publishGateMessage: workflowView.publishGateMessage,
      liveState,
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
      onwidthchange: (width: number) => { editorShellWidth = width; },
      editorOutline,
      workspacePreset,
      leftRailOpen,
      leftRailCollapsed,
      rightRailOpen,
      activeRightPanel,
      workspaceSurface,
      hasDocumentFields,
      editorGridClass,
      documentEditingMode,
      onsetdocumenteditingmode: handleDocumentEditingModeChange,
      compareFocusedField,
      highlightedField,
      emphasizedCompareFields: [],
      extensionNodeTypes,
      fieldReadOnly: workspaceFieldReadOnly,
      fieldScopeVariant,
      fieldScopeLabel,
      fieldAccessLabel: workspaceFieldAccessLabel,
      fieldAccessVariant: workspaceFieldAccessVariant,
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
      fieldDocumentSourceCompatibilitySummary,
      fieldDocumentSourceCompatibilityIssues,
      sourceDraftValue,
      updateSourceDraft,
      setDocumentField: workspaceSetDocumentField,
      syncSourceDraft,
      editorAllowedNodes,
      documentFieldHtml,
      documentFieldLocale,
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
        onopentranslationcompare: () => showLocaleComparison(sourceLocale),
        onopenbaselocale: () =>
          navigate(
            withCollectionReturn(`/content/${collectionName}/${baseLocaleTranslation!.entry_id}`),
          ),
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
      onopendrafttolivecompare: () => void openDraftToLiveCompare(),
      onopentranslationcompare: () => showLocaleComparison(sideBySideLocale),
      onopenbaselocale: () =>
        navigate(
          withCollectionReturn(`/content/${collectionName}/${baseLocaleTranslation!.entry_id}`),
        ),
      onpromptcreatetranslation: promptCreateTranslation,
      onopendrafttranslation: handleOpenDraftTranslation,
      onopencomparepicker: openTranslationComparePicker,
      onrestored: () => void reloadFromServer(),
      showDeleteDialog,
      onshowdeletedialogchange: (open: boolean) => {
        showDeleteDialog = open;
      },
      ondelete: handleDelete,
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
      shellContainerClass,
      lastSavedData,
      editorSnapshot,
      onreload: reloadWorkspace,
      entryTitle: entry?.id ? entryTitle() : entryTitle(),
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
    }),
  );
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
