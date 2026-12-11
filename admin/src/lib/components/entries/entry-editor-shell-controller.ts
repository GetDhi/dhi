import { ApiError } from "$lib/api/client";
import {
  extensionsApi,
  type ExtensionNodeType,
  type ExtensionFieldType,
} from "$lib/api/extensions";
import { contentApi, type Entry, type TranslationInfo } from "$lib/api/content";
import { spacesApi, type Collection, type SiteSettings } from "$lib/api/spaces";
import { systemApi, type RuntimeStatus } from "$lib/api/system";
import { toast } from "$lib/stores/toast.svelte";
import {
  buildLoadedEntryEditorState,
  buildNewEntryEditorState,
} from "$lib/components/entries/entry-editor-entry-state-utils";
import {
  clearEntryEditorTranslationCompareRequest,
  readEntryEditorLocationRequests,
} from "$lib/components/entries/entry-editor-navigation-utils";
import {
  buildEntryEditorWorkspaceChromeState,
  normalizeEntryEditorWorkspacePreset,
  type EntryEditorDocumentEditingMode,
  type EntryEditorWorkspacePreset,
} from "$lib/components/entries/entry-editor-workspace-presets";
type CommentMode = "inherit" | "disabled" | "open" | "closed";
type RightPanelId = "workflow" | "details" | "comments" | "versions" | "localization" | "activity";
type LoadedEditorState = {
  formData: Record<string, unknown>;
  status: string;
  commentMode: CommentMode;
  scheduledAt: string;
  currentLocale: string;
  lastSavedData: string;
};
type NewEditorState = {
  formData: Record<string, unknown>;
  status: string;
  commentMode: CommentMode;
  scheduledAt: string;
  currentLocale: string;
  lastSavedData: string;
};
type ShellControllerOptions = {
  getSpaceSlug: () => string;
  getCollectionName: () => string;
  getEntryId: () => string;
  getIsNew: () => boolean;
  getCollectionLocalized: () => boolean;
  getLocalizationActive: () => boolean;
  getDocumentFields: () => Array<{
    name: string;
  }>;
  getDocumentFieldLocale: (field: { name: string; localized?: boolean }) => string;
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getEntry: () => Entry | null;
  setEntry: (entry: Entry | null) => void;
  setCollection: (collection: Collection | null) => void;
  setExtensionFieldTypes: (types: ExtensionFieldType[]) => void;
  setExtensionNodeTypes: (types: ExtensionNodeType[]) => void;
  setLocalizationEnabled: (enabled: boolean) => void;
  setAvailableLocales: (
    locales: {
      code: string;
      label: string;
      direction?: "ltr" | "rtl";
    }[],
  ) => void;
  setDefaultLocale: (locale: string) => void;
  setFormData: (data: Record<string, unknown>) => void;
  setStatus: (status: string) => void;
  setCommentMode: (mode: CommentMode) => void;
  setScheduledAt: (value: string) => void;
  setCurrentLocale: (locale: string) => void;
  setLastSavedData: (snapshot: string) => void;
  setTranslations: (translations: TranslationInfo[]) => void;
  setSourceDrafts: (drafts: Record<string, string>) => void;
  setSourceLiveDrafts: (drafts: Record<string, string>) => void;
  setSourceErrors: (errors: Record<string, string>) => void;
  setSourceLiveDrift: (drift: Record<string, boolean>) => void;
  setLoading: (loading: boolean) => void;
  setRuntimeStatus: (status: RuntimeStatus | null) => void;
  setSchedulerStatusLoading: (loading: boolean) => void;
  getRuntimeRequestedSpace: () => string;
  setRuntimeRequestedSpace: (space: string) => void;
  getLoadRequestedKey: () => string;
  setLoadRequestedKey: (key: string) => void;
  getEntryTitle: () => string;
  formatDateTimeLocal: (value: string | null | undefined) => string;
  editorSnapshot: (
    data: Record<string, unknown>,
    status: string,
    commentMode: CommentMode,
    scheduledAt: string | null | undefined,
    locale: string,
  ) => string;
  maybeOpenRequestedTranslationCompare: (locale: string) => Promise<void>;
  setWorkspacePreset: (preset: EntryEditorWorkspacePreset) => void;
  getEditorDefaultWorkspace: () => EntryEditorWorkspacePreset;
  availableWorkspacePresetValues: () => EntryEditorWorkspacePreset[];
  getLocationSignature: () => string;
  setLocationSignature: (signature: string) => void;
  getGetLocaleLabel: () => (code: string) => string;
  getShellStorageKey: () => string;
  getWorkspacePrefsLoaded: () => boolean;
  setWorkspacePrefsLoaded: (loaded: boolean) => void;
  getLeftRailOpen: () => boolean;
  setLeftRailOpen: (open: boolean) => void;
  getRightRailOpen: () => boolean;
  setRightRailOpen: (open: boolean) => void;
  getActiveRightPanel: () => RightPanelId;
  setActiveRightPanel: (panel: RightPanelId) => void;
  getWorkspacePreset: () => EntryEditorWorkspacePreset;
  getDocumentEditingMode: () => EntryEditorDocumentEditingMode;
  setDocumentEditingMode: (mode: EntryEditorDocumentEditingMode) => void;
  getCanUseSourceMode: () => boolean;
  getLocalStorage: () => Storage | null;
};
export function createEntryEditorShellController(options: ShellControllerOptions) {
  function applyWorkspacePreset(nextPreset: EntryEditorWorkspacePreset) {
    const normalizedPreset = normalizeEntryEditorWorkspacePreset(
      nextPreset,
      options.getEditorDefaultWorkspace(),
    );
    const allowedPresets = options.availableWorkspacePresetValues();
    const resolvedPreset = allowedPresets.includes(normalizedPreset)
      ? normalizedPreset
      : options.getEditorDefaultWorkspace();
    const chromeState = buildEntryEditorWorkspaceChromeState({
      preset: resolvedPreset,
    });
    options.setWorkspacePreset(chromeState.preset);
    options.setLeftRailOpen(chromeState.leftRailOpen);
    options.setRightRailOpen(chromeState.rightRailOpen);
  }
  async function loadRuntimeStatus(requestedSpace: string) {
    options.setSchedulerStatusLoading(true);
    try {
      const res = await systemApi.runtime();
      options.setRuntimeStatus(res.runtime);
    } catch {
      options.setRuntimeStatus(null);
    } finally {
      options.setSchedulerStatusLoading(false);
      if (options.getSpaceSlug() !== requestedSpace) {
        options.setRuntimeRequestedSpace("");
      }
    }
  }
  async function load(requestKey: string) {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug) return;
    options.setLoading(true);
    try {
      const [colRes, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(spaceSlug, options.getCollectionName()),
        spacesApi.get(spaceSlug),
        extensionsApi.list(spaceSlug),
      ]);
      options.setCollection(colRes.collection);
      const enabledExtensions = (extRes.extensions ?? []).filter(
        (item) => item.installed && item.enabled,
      );
      options.setExtensionFieldTypes(enabledExtensions.flatMap((item) => item.field_types ?? []));
      options.setExtensionNodeTypes(enabledExtensions.flatMap((item) => item.node_types ?? []));
      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      options.setLocalizationEnabled(settings.localization?.enabled ?? false);
      options.setAvailableLocales(settings.localization?.locales ?? []);
      options.setDefaultLocale(settings.localization?.default_locale ?? "en");
      const locationRequests = readEntryEditorLocationRequests();
      const nextLocalizationActive = Boolean(
        colRes.collection.schema?.localized && (settings.localization?.enabled ?? false),
      );
      if (!nextLocalizationActive && locationRequests.translationCompareLocale) {
        clearEntryEditorTranslationCompareRequest();
      }
      if (!options.getIsNew() && options.getEntryId()) {
        const entryRes = await contentApi.get(
          spaceSlug,
          options.getCollectionName(),
          options.getEntryId(),
        );
        options.setEntry(entryRes.entry);
        const loadedState = buildLoadedEntryEditorState({
          entry: entryRes.entry,
          defaultLocale: settings.localization?.default_locale ?? "en",
          formatDateTimeLocal: options.formatDateTimeLocal,
          editorSnapshot: options.editorSnapshot,
        }) as LoadedEditorState;
        options.setFormData(loadedState.formData);
        options.setStatus(loadedState.status);
        options.setCommentMode(loadedState.commentMode);
        options.setScheduledAt(loadedState.scheduledAt);
        options.setCurrentLocale(loadedState.currentLocale);
        options.setLastSavedData(loadedState.lastSavedData);
        if (nextLocalizationActive) {
          try {
            const transRes = await contentApi.listTranslations(
              spaceSlug,
              options.getCollectionName(),
              options.getEntryId(),
            );
            options.setTranslations(transRes.translations ?? []);
          } catch {
            options.setTranslations(entryRes.entry.translations ?? []);
          }
          await options.maybeOpenRequestedTranslationCompare(
            locationRequests.translationCompareLocale,
          );
        }
      } else {
        const newState = buildNewEntryEditorState({
          collection: colRes.collection,
          defaultLocale: settings.localization?.default_locale ?? "en",
          editorSnapshot: options.editorSnapshot,
        }) as NewEditorState;
        options.setFormData(newState.formData);
        options.setStatus(newState.status);
        options.setCommentMode(newState.commentMode);
        options.setScheduledAt(newState.scheduledAt);
        options.setCurrentLocale(newState.currentLocale);
        options.setEntry(null);
        options.setLastSavedData(newState.lastSavedData);
      }
      options.setSourceDrafts({});
      options.setSourceLiveDrafts({});
      options.setSourceErrors({});
      options.setSourceLiveDrift({});
    } catch {
      toast.error("Failed to load");
    } finally {
      options.setLoading(false);
      const currentKey =
        options.getSpaceSlug() && options.getCollectionName()
          ? `${options.getSpaceSlug()}:${options.getCollectionName()}:${options.getEntryId()}`
          : "";
      if (options.getLoadRequestedKey() === requestKey && currentKey !== requestKey) {
        options.setLoadRequestedKey("");
      }
    }
  }
  function loadWorkspacePrefs() {
    const storage = options.getLocalStorage();
    const shellStorageKey = options.getShellStorageKey();
    if (!options.getShellStorageKey() || !storage || options.getWorkspacePrefsLoaded()) return;
    options.setWorkspacePrefsLoaded(true);
    const raw = storage.getItem(shellStorageKey);
    if (!raw) {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
      return;
    }
    try {
      const parsed = JSON.parse(raw) as Partial<{
        schemaVersion: number;
        documentEditingMode: EntryEditorDocumentEditingMode;
      }>;
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
      options.setLeftRailOpen(false);
      options.setRightRailOpen(false);
      if (
        (parsed.documentEditingMode === "visual" || parsed.documentEditingMode === "source") &&
        (parsed.documentEditingMode !== "source" || options.getCanUseSourceMode())
      ) {
        options.setDocumentEditingMode(parsed.documentEditingMode);
      }
    } catch {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
    }
  }
  function persistWorkspacePrefs() {
    const storage = options.getLocalStorage();
    const shellStorageKey = options.getShellStorageKey();
    if (!options.getWorkspacePrefsLoaded() || !shellStorageKey || !storage) return;
    storage.setItem(
      shellStorageKey,
      JSON.stringify({
        schemaVersion: 4,
        documentEditingMode: options.getDocumentEditingMode(),
      }),
    );
  }
  function enforceWorkspaceAvailability() {
    if (!options.availableWorkspacePresetValues().includes(options.getWorkspacePreset())) {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
    }
  }
  function enforceVisualModeWhenSourceDisabled() {
    if (!options.getCanUseSourceMode() && options.getDocumentEditingMode() !== "visual") {
      options.setDocumentEditingMode("visual");
    }
  }
  function cleanupOnDestroy() {
    if (!options.getIsNew() && options.getEntryId()) {
    }
  }
  return {
    applyWorkspacePreset,
    loadRuntimeStatus,
    load,
    loadWorkspacePrefs,
    persistWorkspacePrefs,
    enforceWorkspaceAvailability,
    enforceVisualModeWhenSourceDisabled,
    cleanupOnDestroy,
  };
}
