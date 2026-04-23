import { navigate } from "$lib/router";
import { clearEntryEditorCollaborationRequest, readEntryEditorLocationRequests } from "$lib/components/entries/entry-editor-navigation-utils";
import type { DocumentSessionState, EntryLease } from "$lib/api/collaboration";
import type { CollectionField } from "$lib/api/spaces";
import type { Entry } from "$lib/api/content";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";

type WorkspacePreset = EntryEditorWorkspacePreset;

type PageControllerOptions = {
  getSpaceSlug: () => string;
  getCollectionName: () => string;
  getEntryId: () => string;
  getIsNew: () => boolean;
  getLoading: () => boolean;
  getEntry: () => Entry | null;
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getVisibleFields: () => CollectionField[];
  getCompareableTranslations: () => { locale: string }[];
  getEffectiveEntryLockingMode: () => string;
  getWorkspacePreset: () => WorkspacePreset;
  getCurrentLease: () => EntryLease | null;
  getLeaseBlockedBy: () => EntryLease | null;
  getReviewSurfaceOpen: () => boolean;
  getReviewCompareMode: () => "" | "versions" | "draft_live" | "translation";
  getCompareFocusedField: () => string;
  getHighlightedField: () => string;
  getActiveDocumentPresenceField: () => string;
  getDocumentFields: () => CollectionField[];
  getShellStorageKey: () => string;
  getCollectionLoaded: () => boolean;
  getCurrentLocaleDocumentCompatibilitySummary: () => string;
  getCollectionLocalized: () => boolean;
  getHasLiveBaseline: () => boolean;
  getLeaseBootstrapKey: () => string;
  getLoadRequestedKey: () => string;
  getRuntimeRequestedSpace: () => string;
  setLoadRequestedKey: (value: string) => void;
  setRuntimeRequestedSpace: (value: string) => void;
  setLeaseBootstrapKey: (value: string) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setCompareFocusedField: (value: string) => void;
  setHighlightedField: (value: string) => void;
  setActiveDocumentPresenceField: (value: string) => void;
  setShowSideBySide: (value: boolean) => void;
  setSideBySideLocale: (value: string) => void;
  setScheduledAt: (value: string) => void;
  setReviewLayout: (value: "side-by-side" | "stacked") => void;
  setCommentMode: (value: "inherit" | "disabled" | "open" | "closed") => void;
  setRelationPickerField: (value: string) => void;
  setRelationPickerTarget: (value: string) => void;
  setRelationPickerOpen: (value: boolean) => void;
  setAssetPickerField: (value: string) => void;
  setAssetPickerOpen: (value: boolean) => void;
  setRightRailOpen: (value: boolean) => void;
  syncLiveCompareSnapshot: () => void;
  load: (requestKey: string) => Promise<void>;
  loadRuntimeStatus: (spaceSlug: string) => Promise<void>;
  inspectLease: () => Promise<void>;
  startLeaseRenewal: () => void;
  stopLeaseRenewal: () => void;
  syncActivePresenceField: (fieldName: string) => string;
  maybeQueueFallbackDocumentSessionLoad: () => void;
  syncDocumentRuntimeSessions: () => void;
  syncCollaborationLocation: () => void;
  syncLeaseFromCollaboration: (lease: EntryLease | null) => {
    currentLease: EntryLease | null;
    leaseBlockedBy: EntryLease | null;
    leaseBootstrapKey: string;
  };
  syncSoftWarning: () => void;
  loadWorkspacePrefs: () => void;
  enforceWorkspaceAvailability: () => void;
  enforceVisualModeWhenSourceDisabled: () => void;
  maybeOpenPreviewByPolicy: () => void;
  persistWorkspacePrefs: () => void;
  openTranslationCompare: (locale: string) => Promise<void>;
  openDraftToLiveCompare: (fieldName?: string) => Promise<void>;
  focusComparedField: (fieldName: string, mode?: "focus" | "review") => void;
  setDocumentEditingMode: (mode: "visual" | "source") => void;
  applyWorkspacePreset: (preset: WorkspacePreset) => void;
  inspectPersistedSharedDraft: (field: CollectionField) => Promise<void>;
  documentSessionUpdatedLabel: (state: DocumentSessionState | null | undefined) => string;
  getCollaborationLeases: () => EntryLease[];
};

export function createEntryEditorPageController(options: PageControllerOptions) {
  async function syncRequestedCollaborationFocus(request = readEntryEditorLocationRequests().collaboration) {
    if (request) {
      clearEntryEditorCollaborationRequest();
    }
  }

  function syncReviewSurfaceCompare() {
    if (!options.getReviewSurfaceOpen()) return;
    if (options.getReviewCompareMode() !== "draft_live" && options.getReviewCompareMode() !== "translation") return;
    options.syncLiveCompareSnapshot();
  }

  function syncLoadRequest() {
    const spaceSlug = options.getSpaceSlug();
    const collectionName = options.getCollectionName();
    if (!spaceSlug || !collectionName) {
      options.setLoadRequestedKey("");
      return;
    }
    const nextKey = `${spaceSlug}:${collectionName}:${options.getEntryId()}`;
    if (options.getLoadRequestedKey() === nextKey) return;
    options.setLoadRequestedKey(nextKey);
    void options.load(nextKey);
  }

  function syncRuntimeRequest() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug) {
      options.setRuntimeRequestedSpace("");
      return;
    }
    if (options.getRuntimeRequestedSpace() === spaceSlug) return;
    options.setRuntimeRequestedSpace(spaceSlug);
    void options.loadRuntimeStatus(spaceSlug);
  }

  function syncLeaseBootstrap() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || options.getIsNew() || !options.getEntryId() || options.getLoading() || !options.getEntry()) {
      options.setLeaseBootstrapKey("");
      return;
    }
    if (options.getEffectiveEntryLockingMode() === "soft_warning") {
      options.setLeaseBootstrapKey(`${spaceSlug}:${options.getCollectionName()}:${options.getEntryId()}:soft_warning`);
      options.setCurrentLease(null);
      options.setLeaseBlockedBy(null);
      return;
    }
    const nextKey = `${spaceSlug}:${options.getCollectionName()}:${options.getEntryId()}`;
    if (options.getLeaseBootstrapKey() === nextKey) return;
    options.setLeaseBootstrapKey(nextKey);
    void options.inspectLease();
  }

  function syncLeaseRenewal() {
    if (!options.getCurrentLease() || !options.getCurrentLease()?.is_current || options.getEffectiveEntryLockingMode() === "soft_warning") {
      options.stopLeaseRenewal();
      return;
    }
    options.startLeaseRenewal();
  }

  function syncPresenceAndSessions() {
    options.setActiveDocumentPresenceField(options.syncActivePresenceField(options.getActiveDocumentPresenceField()));
    options.maybeQueueFallbackDocumentSessionLoad();
    options.syncDocumentRuntimeSessions();
    options.syncCollaborationLocation();
  }

  function syncLeaseFromCollaboration() {
    const lease = options.getCollaborationLeases().find((item) => item.entry_id === options.getEntryId()) ?? null;
    if (!lease) {
      if (options.getLeaseBlockedBy()?.entry_id === options.getEntryId()) {
        options.setLeaseBlockedBy(null);
      }
      return;
    }
    const nextLeaseState = options.syncLeaseFromCollaboration(lease);
    options.setCurrentLease(nextLeaseState.currentLease);
    options.setLeaseBlockedBy(nextLeaseState.leaseBlockedBy);
    options.setLeaseBootstrapKey(nextLeaseState.leaseBootstrapKey);
  }

  function syncWorkspaceChrome() {
    if (options.getCollectionLoaded()) {
      options.loadWorkspacePrefs();
    }
    options.enforceWorkspaceAvailability();
    options.enforceVisualModeWhenSourceDisabled();
    options.maybeOpenPreviewByPolicy();
    options.persistWorkspacePrefs();
  }

  function syncCompareFieldVisibility() {
    const visible = options.getVisibleFields();
    const compareField = options.getCompareFocusedField();
    const highlightedField = options.getHighlightedField();
    if (compareField && !visible.some((field) => field.name === compareField)) {
      options.setCompareFocusedField("");
    }
    if (highlightedField && !visible.some((field) => field.name === highlightedField)) {
      options.setHighlightedField("");
    }
  }

  function updateScheduledAtValue(value: string) {
    options.setScheduledAt(value);
  }

  function handleWorkspacePresetChange(preset: WorkspacePreset) {
    options.applyWorkspacePreset(preset);
  }

  function handleDocumentEditingModeChange(mode: "visual" | "source") {
    options.setDocumentEditingMode(mode);
  }

  function handleReviewLayoutChange(layout: "side-by-side" | "stacked") {
    options.setReviewLayout(layout);
  }

  function handleCompareFieldSelection(fieldName: string) {
    options.setCompareFocusedField(fieldName);
  }

  function handleCompareFieldOpen(fieldName: string) {
    options.focusComparedField(fieldName, "focus");
  }

  function handleCompareFieldReview(fieldName: string) {
    options.focusComparedField(fieldName, "review");
  }

  function handleDocumentSessionUpdatedLabel(state: DocumentSessionState | null | undefined) {
    return options.documentSessionUpdatedLabel(state ?? null);
  }

  function handleOpenRelationPicker(field: CollectionField) {
    options.setRelationPickerField(field.name);
    options.setRelationPickerTarget(field.target ?? "");
    options.setRelationPickerOpen(true);
  }

  function handleOpenAssetPicker(field: CollectionField) {
    options.setAssetPickerField(field.name);
    options.setAssetPickerOpen(true);
  }

  function handleCommentModeChange(nextMode: "inherit" | "disabled" | "open" | "closed") {
    options.setCommentMode(nextMode);
  }

  function handleOpenDraftTranslation(translationEntryId: string) {
    navigate(`/content/${options.getCollectionName()}/${translationEntryId}`);
  }

  function loadSideBySideEntry(locale: string) {
    options.setSideBySideLocale(locale);
  }

  return {
    syncRequestedCollaborationFocus,
    syncReviewSurfaceCompare,
    syncLoadRequest,
    syncRuntimeRequest,
    syncLeaseBootstrap,
    syncLeaseRenewal,
    syncPresenceAndSessions,
    syncLeaseFromCollaboration,
    syncWorkspaceChrome,
    syncCompareFieldVisibility,
    updateScheduledAtValue,
    handleWorkspacePresetChange,
    handleDocumentEditingModeChange,
    handleReviewLayoutChange,
    handleCompareFieldSelection,
    handleCompareFieldOpen,
    handleCompareFieldReview,
    handleDocumentSessionUpdatedLabel,
    handleOpenRelationPicker,
    handleOpenAssetPicker,
    handleCommentModeChange,
    handleOpenDraftTranslation,
    loadSideBySideEntry,
  };
}
