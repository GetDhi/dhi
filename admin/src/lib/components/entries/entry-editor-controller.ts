import { navigate } from "$lib/router";
import { toast } from "$lib/stores/toast.svelte";
import { contentApi, type Entry, type EntryVersion } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import {
  changeStatusAction,
  createTranslationAction,
  deleteEntryAction,
  duplicateEntryAction,
  saveEntryAction,
  scheduleEntryAction,
} from "$lib/components/entries/entry-editor-action-utils";
import {
  buildDraftLiveCompareState,
  buildTranslationCompareState,
  buildVersionCompareState,
} from "$lib/components/entries/entry-editor-interaction-utils";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
type WorkspacePreset = EntryEditorWorkspacePreset;
type CommentMode = "inherit" | "disabled" | "open" | "closed";
type CompareState = {
  compareFocusedField: string;
};
type EntryEditorControllerOptions = {
  getSpaceSlug: () => string;
  getCollectionName: () => string;
  getEntryId: () => string;
  getIsNew: () => boolean;
  getEntry: () => Entry | null;
  setEntry: (entry: Entry | null) => void;
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getLocalizationActive: () => boolean;
  getCompareableTranslations: () => {
    locale: string;
    entry_id: string;
  }[];
  getLocalizedFields: () => CollectionField[];
  getVisibleFields: () => CollectionField[];
  getWorkspacePreset: () => WorkspacePreset;
  applyWorkspacePreset: (preset: WorkspacePreset) => void;
  setLiveCompareLoading: (loading: boolean) => void;
  setLoadingSideBySide: (loading: boolean) => void;
  setShowSideBySide: (open: boolean) => void;
  applyCompareState: (state: CompareState) => void;
  currentDraftCompareSnapshot: () => EntryVersion | null;
  preferredCompareField: (focusFieldName?: string) => string;
  entryToCompareSnapshot: (entry: Entry) => EntryVersion;
  translationStatusLabel: (status: string) => string;
  getLocaleLabel: (code: string) => string;
  setCompareFocusedField: (fieldName: string) => void;
  documentFieldSnapshot: (fieldName: string) => string;
  entryDocumentFieldSnapshot: (fieldName: string) => string;
  documentFieldLocale: (field: CollectionField) => string;
  getFormData: () => Record<string, unknown>;
  setFormData: (data: Record<string, unknown>) => void;
  syncSourceDraft: (fieldName: string, value: unknown) => void;
  getDocumentFields: () => CollectionField[];
  getFieldAccessLevel: (field: CollectionField) => "none" | "hidden" | "read" | "write";
  onReloadFromServer: () => Promise<void>;
  setSaving: (value: boolean) => void;
  getSaving: () => boolean;
  applySavedEntry: (entry: Entry) => void;
  onSaveError: (err: unknown, fallback?: string) => void;
  writableEntryData: (data: Record<string, unknown>) => Record<string, unknown>;
  getStatus: () => string;
  getCommentMode: () => CommentMode;
  serializedScheduledAt: () => string | null;
  getCanEditCurrentEntry: () => boolean;
  getCanDeleteCurrentEntry: () => boolean;
  getCanCreateEntries: () => boolean;
  setDeleting: (value: boolean) => void;
  setDuplicating: (value: boolean) => void;
  getPublishReadyForLive: () => boolean;
  getTranslateTargetLocale: () => string;
  setCreatingTranslation: (value: boolean) => void;
  setShowTranslateDialog: (open: boolean) => void;
  setTranslateTargetLocale: (locale: string) => void;
  setLastSavedData: (snapshot: string) => void;
  editorSnapshot: (
    data: Record<string, unknown>,
    status: string,
    commentMode: CommentMode,
    scheduledAt: string | null | undefined,
    locale: string,
  ) => string;
  getScheduledAtRaw: () => string;
  getCurrentLocaleForSnapshot: () => string;
};
export function createEntryEditorController(options: EntryEditorControllerOptions) {
  async function openVersionCompare(leftVersion: number, rightVersion: number) {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug) return;
    try {
      const [left, right] = await Promise.all([
        contentApi.getVersion(
          spaceSlug,
          options.getCollectionName(),
          options.getEntryId(),
          leftVersion,
        ),
        contentApi.getVersion(
          spaceSlug,
          options.getCollectionName(),
          options.getEntryId(),
          rightVersion,
        ),
      ]);
      const nextCompareState = buildVersionCompareState({
        leftVersion: left.version,
        rightVersion: right.version,
        visibleFields: options.getVisibleFields(),
        focusedFieldName: options.preferredCompareField(),
      });
      options.applyCompareState(nextCompareState as CompareState);
      if (options.getWorkspacePreset() === "fullscreen") {
        options.applyWorkspacePreset("write");
      }
    } catch {
      toast.error("Failed to load versions for comparison");
    } finally {
    }
  }
  async function openDraftToLiveCompare(focusFieldName = "") {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    const draftSnapshot = options.currentDraftCompareSnapshot();
    if (!draftSnapshot) return;
    options.setLiveCompareLoading(true);
    try {
      const res = await contentApi.getLiveVersion(
        spaceSlug,
        options.getCollectionName(),
        options.getEntryId(),
      );
      const nextCompareState = buildDraftLiveCompareState({
        liveVersion: res.version,
        draftSnapshot,
        visibleFields: options.getVisibleFields(),
        focusedFieldName: options.preferredCompareField(focusFieldName),
      });
      options.applyCompareState(nextCompareState as CompareState);
      if (options.getWorkspacePreset() === "fullscreen") {
        options.applyWorkspacePreset("write");
      }
    } catch {
      toast.error("Failed to load the live baseline for comparison");
    } finally {
      options.setLiveCompareLoading(false);
    }
  }
  async function openTranslationCompare(locale: string) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || !entry || !options.getLocalizationActive()) return;
    if (!locale || locale === options.getCurrentLocale()) return;
    const currentSnapshot = options.currentDraftCompareSnapshot();
    if (!currentSnapshot) return;
    const targetTranslation = options
      .getCompareableTranslations()
      .find((translation) => translation.locale === locale);
    if (!targetTranslation) {
      toast.error(`No ${options.getLocaleLabel(locale)} translation is available to compare yet.`);
      return;
    }
    options.setLoadingSideBySide(true);
    options.setShowSideBySide(false);
    try {
      const res = await contentApi.get(
        spaceSlug,
        options.getCollectionName(),
        targetTranslation.entry_id,
      );
      const targetSnapshot = options.entryToCompareSnapshot(res.entry);
      const nextCompareState = buildTranslationCompareState({
        currentSnapshot,
        targetSnapshot,
        currentLocaleLabel: options.getLocaleLabel(currentSnapshot.locale),
        targetLocaleLabel: options.getLocaleLabel(targetSnapshot.locale),
        targetStatusLabel: options.translationStatusLabel(targetSnapshot.status),
        visibleFields: options.getLocalizedFields(),
        focusedFieldName: options.preferredCompareField(),
        defaultLocale: options.getDefaultLocale(),
      });
      options.applyCompareState(nextCompareState as CompareState);
      if (options.getWorkspacePreset() === "fullscreen") {
        options.applyWorkspacePreset("write");
      }
    } catch {
      toast.error("Failed to load the selected translation for comparison");
    } finally {
      options.setLoadingSideBySide(false);
    }
  }
  async function reloadFromServer(load: (requestKey: string) => Promise<void>) {
    const spaceSlug = options.getSpaceSlug();
    const collectionName = options.getCollectionName();
    const entryId = options.getEntryId();
    const requestKey =
      spaceSlug && collectionName ? `${spaceSlug}:${collectionName}:${entryId}` : "";
    if (!requestKey) return;
    await load(requestKey);
  }
  async function handleSave() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug) return;
    if (!options.getCanEditCurrentEntry()) {
      toast.error("Your role cannot save changes for this entry.");
      return;
    }
    options.setSaving(true);
    try {
      const payload = {
        data: options.writableEntryData(options.getFormData()),
        status: options.getStatus(),
        locale: options.getCurrentLocale() || options.getDefaultLocale(),
        comment_mode: options.getCommentMode(),
        scheduled_at: options.serializedScheduledAt(),
      };
      const result = await saveEntryAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        isNew: options.getIsNew(),
        entryId: options.getEntryId(),
        payload,
        expectedVersion: options.getEntry()?.current_version,
      });
      if (result.created) {
        toast.success("Entry created");
        navigate(`/content/${options.getCollectionName()}/${result.entry.id}`);
      } else {
        options.applySavedEntry(result.entry);
        toast.success("Entry saved");
      }
      options.setLastSavedData(
        options.editorSnapshot(
          options.getFormData(),
          options.getStatus(),
          options.getCommentMode(),
          options.getScheduledAtRaw(),
          options.getCurrentLocaleForSnapshot(),
        ),
      );
    } catch (err) {
      options.onSaveError(err);
    } finally {
      options.setSaving(false);
    }
  }
  async function handleDelete() {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || !entry) return;
    if (!options.getCanDeleteCurrentEntry()) {
      toast.error("Your role cannot delete this entry.");
      return;
    }
    options.setDeleting(true);
    try {
      await deleteEntryAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entryId: entry.id,
      });
      toast.success("Entry deleted");
      navigate(`/content/${options.getCollectionName()}`);
    } catch {
      toast.error("Failed to delete");
    } finally {
      options.setDeleting(false);
    }
  }
  async function changeStatus(newStatus: string) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    if (!options.getCanEditCurrentEntry()) {
      toast.error("Your role cannot update this entry.");
      return;
    }
    if (
      (newStatus === "published" || newStatus === "scheduled") &&
      !options.getPublishReadyForLive()
    ) {
      toast.error("This entry must satisfy publishing requirements before it can go live.");
      return;
    }
    try {
      const savedEntry = await changeStatusAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entryId: options.getEntryId(),
        newStatus,
        commentMode: options.getCommentMode(),
        scheduledAt: options.serializedScheduledAt(),
        expectedVersion: entry.current_version,
      });
      options.applySavedEntry(savedEntry);
      toast.success(
        entry.status === "scheduled" && newStatus === "draft"
          ? "Schedule canceled"
          : `Status changed to ${newStatus}`,
      );
    } catch (err) {
      options.onSaveError(err, "Failed to change status");
    }
  }
  async function handleDuplicate() {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || !entry) return;
    if (!options.getCanCreateEntries()) {
      toast.error("Your role cannot create entries in this collection.");
      return;
    }
    options.setDuplicating(true);
    try {
      const duplicatedEntry = await duplicateEntryAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        data: options.writableEntryData(options.getFormData()),
        commentMode: options.getCommentMode(),
        locale: options.getCurrentLocale() || options.getDefaultLocale(),
      });
      toast.success("Entry duplicated");
      navigate(`/content/${options.getCollectionName()}/${duplicatedEntry.id}`);
    } catch {
      toast.error("Failed to duplicate entry");
    } finally {
      options.setDuplicating(false);
    }
  }
  async function createTranslation() {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    const targetLocale = options.getTranslateTargetLocale();
    if (!spaceSlug || !entry || !targetLocale) return;
    options.setCreatingTranslation(true);
    try {
      const translatedEntry = await createTranslationAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        sourceEntryId: entry.id,
        locale: targetLocale,
      });
      toast.success(`Translation created for ${targetLocale}`);
      options.setShowTranslateDialog(false);
      options.setTranslateTargetLocale("");
      navigate(`/content/${options.getCollectionName()}/${translatedEntry.id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create translation");
    } finally {
      options.setCreatingTranslation(false);
    }
  }
  async function handleSchedule() {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !options.getScheduledAtRaw() || !entry) return;
    if (!options.getCanEditCurrentEntry()) {
      toast.error("Your role cannot update this entry.");
      return;
    }
    if (!options.getPublishReadyForLive()) {
      toast.error("This entry must satisfy publishing requirements before it can be scheduled.");
      return;
    }
    const normalizedScheduledAt = options.serializedScheduledAt();
    if (!normalizedScheduledAt) {
      toast.error("Choose a valid schedule time first");
      return;
    }
    try {
      const savedEntry = await scheduleEntryAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entryId: options.getEntryId(),
        scheduledAt: normalizedScheduledAt,
        expectedVersion: entry.current_version,
      });
      options.applySavedEntry(savedEntry);
      toast.success("Entry scheduled for publishing");
    } catch (err) {
      options.onSaveError(err, "Failed to schedule entry");
    }
  }
  return {
    openVersionCompare,
    openDraftToLiveCompare,
    openTranslationCompare,
    reloadFromServer,
    handleSave,
    handleDelete,
    changeStatus,
    handleDuplicate,
    createTranslation,
    handleSchedule,
  };
}
