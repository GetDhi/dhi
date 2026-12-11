import { navigate } from "$lib/router";
import { readEntryEditorLocationRequests } from "$lib/components/entries/entry-editor-navigation-utils";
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
  getCompareableTranslations: () => {
    locale: string;
  }[];
  getWorkspacePreset: () => WorkspacePreset;
  getCompareFocusedField: () => string;
  getHighlightedField: () => string;
  getDocumentFields: () => CollectionField[];
  getShellStorageKey: () => string;
  getCollectionLoaded: () => boolean;
  getCurrentLocaleDocumentCompatibilitySummary: () => string;
  getCollectionLocalized: () => boolean;
  getHasLiveBaseline: () => boolean;
  getLoadRequestedKey: () => string;
  getRuntimeRequestedSpace: () => string;
  setLoadRequestedKey: (value: string) => void;
  setRuntimeRequestedSpace: (value: string) => void;
  setCompareFocusedField: (value: string) => void;
  setHighlightedField: (value: string) => void;
  setShowSideBySide: (value: boolean) => void;
  setSideBySideLocale: (value: string) => void;
  setScheduledAt: (value: string) => void;
  setCommentMode: (value: "inherit" | "disabled" | "open" | "closed") => void;
  setRelationPickerField: (value: string) => void;
  setRelationPickerTarget: (value: string) => void;
  setRelationPickerOpen: (value: boolean) => void;
  setAssetPickerField: (value: string) => void;
  setAssetPickerOpen: (value: boolean) => void;
  setRightRailOpen: (value: boolean) => void;
  load: (requestKey: string) => Promise<void>;
  loadRuntimeStatus: (spaceSlug: string) => Promise<void>;
  loadWorkspacePrefs: () => void;
  enforceWorkspaceAvailability: () => void;
  enforceVisualModeWhenSourceDisabled: () => void;
  persistWorkspacePrefs: () => void;
  openTranslationCompare: (locale: string) => Promise<void>;
  openDraftToLiveCompare: (fieldName?: string) => Promise<void>;
  focusComparedField: (fieldName: string) => void;
  setDocumentEditingMode: (mode: "visual" | "source") => void;
  applyWorkspacePreset: (preset: WorkspacePreset) => void;
};
export function createEntryEditorPageController(options: PageControllerOptions) {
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
  function syncWorkspaceChrome() {
    if (options.getCollectionLoaded()) {
      options.loadWorkspacePrefs();
    }
    options.enforceWorkspaceAvailability();
    options.enforceVisualModeWhenSourceDisabled();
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
  function handleCompareFieldSelection(fieldName: string) {
    options.setCompareFocusedField(fieldName);
  }
  function handleCompareFieldOpen(fieldName: string) {
    options.focusComparedField(fieldName);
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
  };
}
