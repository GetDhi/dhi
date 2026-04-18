import { navigate } from "$lib/router";
import { toast } from "$lib/stores/toast.svelte";
import { collaborationApi, type DocumentSessionState } from "$lib/api/collaboration";
import {
  contentApi,
  type Entry,
  type EntryContributionState,
  type EntryReviewState,
  type EntryVersion,
} from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import {
  changeStatusAction,
  createTranslationAction,
  deleteEntryAction,
  duplicateEntryAction,
  saveEntryAction,
  saveReviewAssigneesAction,
  scheduleEntryAction,
  updateEntryContributionStateAction,
  updateEntryReviewStateAction,
} from "$lib/components/entries/entry-editor-action-utils";
import type { DocumentSessionStateMaps } from "$lib/components/entries/entry-editor-document-session-utils";
import {
  withAppliedDocumentSessionState,
  withDocumentSessionError,
  withDocumentSessionLoadToken,
  withDocumentSessionLoading,
  withDocumentSessionSaving,
  withMissingDocumentSessionState,
  withPendingDocumentSessionState,
  withDismissedPendingDocumentSessionState,
  clearDocumentSessionError,
} from "$lib/components/entries/entry-editor-document-session-utils";
import {
  buildDraftLiveCompareState,
  buildTranslationCompareState,
  buildVersionCompareState,
  syncLiveCompareState,
} from "$lib/components/entries/entry-editor-interaction-utils";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
import {
  documentValueSnapshot,
  mergeDocumentCollaborationFieldState,
  resolveLoadedDocumentSession,
  sharedDraftResetValue,
} from "$lib/components/entries/entry-editor-persistence-utils";

type WorkspacePreset = EntryEditorWorkspacePreset;
type CommentMode = "inherit" | "disabled" | "open" | "closed";
type ReviewCompareMode = "versions" | "draft_live" | "translation" | "";

type CompareState = {
  compareFocusedField: string;
  reviewFields: CollectionField[];
  reviewCompareMode: ReviewCompareMode;
  reviewStaticCompareSnapshot: EntryVersion | null;
  reviewDraftCompareSide: "left" | "right" | "";
  reviewDraftCompareLabel: string;
  reviewLeftVersion: EntryVersion | null;
  reviewRightVersion: EntryVersion | null;
  reviewLeftLabel: string;
  reviewRightLabel: string;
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
  getCompareableTranslations: () => { locale: string; entry_id: string }[];
  getLocalizedFields: () => CollectionField[];
  getVisibleFields: () => CollectionField[];
  getWorkspacePreset: () => WorkspacePreset;
  applyWorkspacePreset: (preset: WorkspacePreset) => void;
  getReviewSurfaceOpen: () => boolean;
  setReviewSurfaceOpen: (open: boolean) => void;
  setReviewLoading: (loading: boolean) => void;
  setLiveCompareLoading: (loading: boolean) => void;
  setLoadingSideBySide: (loading: boolean) => void;
  setShowSideBySide: (open: boolean) => void;
  applyCompareState: (state: CompareState) => void;
  currentDraftReviewSnapshot: () => EntryVersion | null;
  preferredCompareField: (focusFieldName?: string) => string;
  entryToReviewSnapshot: (entry: Entry) => EntryVersion;
  translationStatusLabel: (status: string) => string;
  getLocaleLabel: (code: string) => string;
  setCompareFocusedField: (fieldName: string) => void;
  getReviewStaticCompareSnapshot: () => EntryVersion | null;
  getReviewDraftCompareSide: () => "left" | "right" | "";
  getReviewDraftCompareLabel: () => string;
  getReviewCompareMode: () => ReviewCompareMode;
  syncCompareState: (state: ReturnType<typeof syncLiveCompareState>) => void;
  getPendingReviewDecisionNote: () => string;
  getPendingContributionDecisionNote: () => string;
  setReviewState: (state: EntryReviewState | null) => void;
  getReviewState: () => EntryReviewState | null;
  setReviewStateMutating: (value: boolean) => void;
  setContributionStateMutating: (value: boolean) => void;
  getRequiredApprovalCount: () => number;
  setShowReviewDecisionDialog: (open: boolean) => void;
  setPendingReviewDecision: (value: EntryReviewState["status"] | null) => void;
  setReviewDecisionNote: (value: string) => void;
  setShowContributionDecisionDialog: (open: boolean) => void;
  setPendingContributionDecision: (value: EntryContributionState["status"] | null) => void;
  setContributionDecisionNote: (value: string) => void;
  getReviewParticipantsSelectedIds: () => string[];
  getCanReviewEntries: () => boolean;
  getCanApproveEntries: () => boolean;
  getCanManageContributions: () => boolean;
  getReviewStateAssigneesCount: () => number;
  getReviewAssigneesMutating: () => boolean;
  setReviewAssigneesMutating: (value: boolean) => void;
  setShowReviewerDialog: (open: boolean) => void;
  documentSessionMaps: () => DocumentSessionStateMaps;
  applyDocumentSessionMaps: (maps: DocumentSessionStateMaps) => void;
  documentFieldSnapshot: (fieldName: string) => string;
  entryDocumentFieldSnapshot: (fieldName: string) => string;
  documentFieldLocale: (field: CollectionField) => string;
  getDocumentCollaborationRealtimeEnabled: () => boolean;
  getDocumentSessionStates: () => Record<string, DocumentSessionState | null>;
  applyDocumentSessionState: (field: CollectionField, state: DocumentSessionState) => void;
  getFormData: () => Record<string, unknown>;
  setFormData: (data: Record<string, unknown>) => void;
  syncSourceDraft: (fieldName: string, value: unknown) => void;
  getDocumentFields: () => CollectionField[];
  getFieldAccessLevel: (field: CollectionField) => "none" | "hidden" | "read" | "write";
  getDocumentSessionSaveTimers: () => Map<string, ReturnType<typeof setTimeout>>;
  getDocumentSessionSavePromises: () => Map<string, Promise<DocumentSessionState | null>>;
  setSharedDraftResetSubmitting: (value: boolean) => void;
  getSharedDraftResetTargetField: () => CollectionField | null;
  setShowSharedDraftResetDialog: (open: boolean) => void;
  setSharedDraftResetTargetField: (field: CollectionField | null) => void;
  pendingDocumentSessionStateForField: (fieldName: string) => DocumentSessionState | null;
  documentSessionStateForField: (fieldName: string) => DocumentSessionState | null;
  onReloadFromServer: () => Promise<void>;
  setSaving: (value: boolean) => void;
  getSaving: () => boolean;
  setAutosaving: (value: boolean) => void;
  getAutosaving: () => boolean;
  getCurrentLease: () => { is_current?: boolean } | null;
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
  getReviewReadyForLive: () => boolean;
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
    options.setReviewLoading(true);
    options.setReviewSurfaceOpen(true);
    try {
      const [left, right] = await Promise.all([
        contentApi.getVersion(spaceSlug, options.getCollectionName(), options.getEntryId(), leftVersion),
        contentApi.getVersion(spaceSlug, options.getCollectionName(), options.getEntryId(), rightVersion),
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
      toast.error("Failed to load versions for review");
      options.setReviewSurfaceOpen(false);
    } finally {
      options.setReviewLoading(false);
    }
  }

  async function openDraftToLiveCompare(focusFieldName = "") {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    const draftSnapshot = options.currentDraftReviewSnapshot();
    if (!draftSnapshot) return;
    options.setLiveCompareLoading(true);
    options.setReviewLoading(true);
    options.setReviewSurfaceOpen(true);
    try {
      const res = await contentApi.getLiveVersion(spaceSlug, options.getCollectionName(), options.getEntryId());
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
      options.setReviewSurfaceOpen(false);
    } finally {
      options.setLiveCompareLoading(false);
      options.setReviewLoading(false);
    }
  }

  function syncLiveCompareSnapshot() {
    const nextCompareState = syncLiveCompareState({
      reviewCompareMode: options.getReviewCompareMode(),
      reviewDraftCompareSide: options.getReviewDraftCompareSide(),
      reviewDraftCompareLabel: options.getReviewDraftCompareLabel(),
      reviewStaticCompareSnapshot: options.getReviewStaticCompareSnapshot(),
      draftSnapshot: options.currentDraftReviewSnapshot(),
      getLocaleLabel: options.getLocaleLabel,
      translationStatusLabel: options.translationStatusLabel,
    });
    if (nextCompareState) {
      options.syncCompareState(nextCompareState);
    }
  }

  async function openTranslationCompare(locale: string) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || !entry || !options.getLocalizationActive()) return;
    if (!locale || locale === options.getCurrentLocale()) return;
    const currentSnapshot = options.currentDraftReviewSnapshot();
    if (!currentSnapshot) return;
    const targetTranslation = options.getCompareableTranslations().find((translation) => translation.locale === locale);
    if (!targetTranslation) {
      toast.error(`No ${options.getLocaleLabel(locale)} translation is available to compare yet.`);
      return;
    }
    options.setLoadingSideBySide(true);
    options.setReviewLoading(true);
    options.setReviewSurfaceOpen(true);
    options.setShowSideBySide(false);
    try {
      const res = await contentApi.get(spaceSlug, options.getCollectionName(), targetTranslation.entry_id);
      const targetSnapshot = options.entryToReviewSnapshot(res.entry);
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
      options.setReviewSurfaceOpen(false);
    } finally {
      options.setLoadingSideBySide(false);
      options.setReviewLoading(false);
    }
  }

  async function updateEntryReviewState(nextStatus: EntryReviewState["status"]) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    options.setReviewStateMutating(true);
    try {
      const result = await updateEntryReviewStateAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entryId: entry.id,
        nextStatus,
        note: options.getPendingReviewDecisionNote(),
      });
      options.setReviewState(result.reviewState);
      toast.success(result.message);
      if (result.shouldSwitchToReview && options.getWorkspacePreset() === "fullscreen") {
        options.applyWorkspacePreset("write");
      }
      options.setShowReviewDecisionDialog(false);
      options.setPendingReviewDecision(null);
      options.setReviewDecisionNote("");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update review state");
    } finally {
      options.setReviewStateMutating(false);
    }
  }

  async function updateEntryContributionState(nextStatus: EntryContributionState["status"], mergeFields?: string[]) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    options.setContributionStateMutating(true);
    try {
      const result = await updateEntryContributionStateAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entryId: entry.id,
        nextStatus,
        note: options.getPendingContributionDecisionNote(),
        mergeFields,
      });
      options.setEntry(result.entry ?? {
        ...entry,
        contribution_state: result.contributionState,
      });
      toast.success(result.message);
      options.setShowContributionDecisionDialog(false);
      options.setPendingContributionDecision(null);
      options.setContributionDecisionNote("");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update contribution state");
    } finally {
      options.setContributionStateMutating(false);
    }
  }

  async function saveReviewAssignees() {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry) return;
    options.setReviewAssigneesMutating(true);
    try {
      const result = await saveReviewAssigneesAction({
        spaceSlug,
        collectionName: options.getCollectionName(),
        entry,
        selectedReviewerIds: options.getReviewParticipantsSelectedIds(),
        reviewState: options.getReviewState(),
        requiredApprovalCount: options.getRequiredApprovalCount(),
      });
      options.setReviewState(result.reviewState);
      if (result.notice === "reopened") {
        toast.info("Reviewers updated. Approval was reopened because the assigned approvers changed.");
      } else {
        toast.success("Reviewers updated");
      }
      options.setShowReviewerDialog(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update reviewers");
    } finally {
      options.setReviewAssigneesMutating(false);
    }
  }

  async function loadDocumentSession(field: CollectionField) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry || !options.getDocumentCollaborationRealtimeEnabled()) return;
    const fieldName = field.name;
    options.applyDocumentSessionMaps(withDocumentSessionLoading(options.documentSessionMaps(), fieldName, true));
    try {
      const res = await collaborationApi.getDocumentSession(
        spaceSlug,
        options.getCollectionName(),
        entry.id,
        fieldName,
        options.documentFieldLocale(field) || undefined,
      );
      const state = res.state;
      if (!state) {
        options.applyDocumentSessionMaps(withMissingDocumentSessionState(options.documentSessionMaps(), fieldName));
        return;
      }
      const currentSnapshot = options.documentFieldSnapshot(fieldName);
      const entrySnapshot = options.entryDocumentFieldSnapshot(fieldName);
      const previousSyncedSnapshot = options.documentSessionMaps().syncedSnapshots[fieldName] ?? entrySnapshot;
      const resolution = resolveLoadedDocumentSession({
        state,
        currentState: options.getDocumentSessionStates()[fieldName] ?? null,
        currentSnapshot,
        entrySnapshot,
        previousSyncedSnapshot,
      });
      if (resolution === "apply") {
        options.applyDocumentSessionState(field, state);
      } else {
        options.applyDocumentSessionMaps(withPendingDocumentSessionState(options.documentSessionMaps(), fieldName, state));
      }
    } catch (err) {
      options.applyDocumentSessionMaps(
        withDocumentSessionError(
          options.documentSessionMaps(),
          fieldName,
          err instanceof Error ? err.message : "Failed to load shared draft state.",
        ),
      );
    } finally {
      options.applyDocumentSessionMaps(withDocumentSessionLoading(options.documentSessionMaps(), fieldName, false));
    }
  }

  async function saveDocumentSession(field: CollectionField, value: unknown): Promise<DocumentSessionState | null> {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry || !options.getDocumentCollaborationRealtimeEnabled()) return null;
    const fieldName = field.name;
    const nextSnapshot = documentValueSnapshot(value);
    const existingState = options.getDocumentSessionStates()[fieldName] ?? null;
    if (options.documentSessionMaps().syncedSnapshots[fieldName] === nextSnapshot && existingState) {
      return existingState;
    }
    options.applyDocumentSessionMaps(withDocumentSessionSaving(options.documentSessionMaps(), fieldName, true));
    try {
      const res = await collaborationApi.saveDocumentSession(
        spaceSlug,
        options.getCollectionName(),
        entry.id,
        fieldName,
        value,
        options.documentFieldLocale(field) || undefined,
      );
      const state = res.state;
      options.applyDocumentSessionMaps(
        withDocumentSessionLoadToken(
          clearDocumentSessionError(
            withAppliedDocumentSessionState(options.documentSessionMaps(), fieldName, state, nextSnapshot),
            fieldName,
          ),
          fieldName,
          `${state.key}:${state.version}`,
        ),
      );
      options.setEntry(
        mergeDocumentCollaborationFieldState({
          entry: options.getEntry(),
          field,
          locale: options.documentFieldLocale(field) || "",
          state,
          entryDocumentSnapshot: options.entryDocumentFieldSnapshot(field.name),
        }),
      );
      return state;
    } catch (err) {
      options.applyDocumentSessionMaps(
        withDocumentSessionError(
          options.documentSessionMaps(),
          fieldName,
          err instanceof Error ? err.message : "Failed to sync shared draft state.",
        ),
      );
      return null;
    } finally {
      options.applyDocumentSessionMaps(withDocumentSessionSaving(options.documentSessionMaps(), fieldName, false));
    }
  }

  function queueDocumentSessionSave(field: CollectionField, value: unknown) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || !entry || !options.getDocumentCollaborationRealtimeEnabled()) return;
    const fieldName = field.name;
    const nextSnapshot = documentValueSnapshot(value);
    const currentState = options.getDocumentSessionStates()[fieldName];
    if (options.documentSessionMaps().syncedSnapshots[fieldName] === nextSnapshot && currentState) {
      return;
    }
    const existingTimer = options.getDocumentSessionSaveTimers().get(field.name);
    if (existingTimer) {
      clearTimeout(existingTimer);
    }
    const timer = setTimeout(() => {
      options.getDocumentSessionSaveTimers().delete(field.name);
      const promise = saveDocumentSession(field, value).finally(() => {
        options.getDocumentSessionSavePromises().delete(field.name);
      });
      options.getDocumentSessionSavePromises().set(field.name, promise);
      void promise;
    }, 1200);
    options.getDocumentSessionSaveTimers().set(field.name, timer);
  }

  async function flushDocumentSessionMaterialization(
    fieldsToFlush: CollectionField[] = options.getDocumentFields().filter((field) => options.getFieldAccessLevel(field) === "write"),
  ): Promise<void> {
    if (!fieldsToFlush.length) return;
    const tasks: Promise<unknown>[] = [];
    for (const field of fieldsToFlush) {
      const pendingTimer = options.getDocumentSessionSaveTimers().get(field.name);
      if (pendingTimer) {
        clearTimeout(pendingTimer);
        options.getDocumentSessionSaveTimers().delete(field.name);
        const promise = saveDocumentSession(field, options.getFormData()[field.name]).finally(() => {
          options.getDocumentSessionSavePromises().delete(field.name);
        });
        options.getDocumentSessionSavePromises().set(field.name, promise);
      }
      const existing = options.getDocumentSessionSavePromises().get(field.name);
      if (existing) {
        tasks.push(existing);
        continue;
      }
      const nextSnapshot = options.documentFieldSnapshot(field.name);
      const existingState = options.getDocumentSessionStates()[field.name] ?? null;
      if (options.documentSessionMaps().syncedSnapshots[field.name] === nextSnapshot && existingState) {
        continue;
      }
      const promise = saveDocumentSession(field, options.getFormData()[field.name]).finally(() => {
        options.getDocumentSessionSavePromises().delete(field.name);
      });
      options.getDocumentSessionSavePromises().set(field.name, promise);
      tasks.push(promise);
    }
    if (tasks.length > 0) {
      await Promise.allSettled(tasks);
    }
  }

  async function confirmSharedDraftReset() {
    const field = options.getSharedDraftResetTargetField();
    const entry = options.getEntry();
    if (!field || !entry || !options.getDocumentCollaborationRealtimeEnabled()) return;
    const savedValue = sharedDraftResetValue(field, entry.data?.[field.name]);
    options.setSharedDraftResetSubmitting(true);
    try {
      options.setFormData({
        ...options.getFormData(),
        [field.name]: savedValue,
      });
      options.syncSourceDraft(field.name, savedValue);
      options.applyDocumentSessionMaps(withDismissedPendingDocumentSessionState(options.documentSessionMaps(), field.name));
      const savedState = await saveDocumentSession(field, savedValue);
      if (!savedState) {
        throw new Error("Failed to reset shared draft");
      }
      toast.success(`Reset shared draft for ${field.label} to the saved entry`);
      options.setShowSharedDraftResetDialog(false);
      options.setSharedDraftResetTargetField(null);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to reset shared draft");
    } finally {
      options.setSharedDraftResetSubmitting(false);
    }
  }

  async function inspectPersistedSharedDraft(field: CollectionField) {
    await loadDocumentSession(field);
    const pending = options.pendingDocumentSessionStateForField(field.name);
    const current = options.documentSessionStateForField(field.name);
    if (pending || current) {
      toast.success(`Loaded persisted shared draft state for ${field.label}.`);
      return;
    }
    toast.error(`No persisted shared draft state is available for ${field.label}.`);
  }

  async function reloadFromServer(load: (requestKey: string) => Promise<void>, inspectLease: () => Promise<void>) {
    const spaceSlug = options.getSpaceSlug();
    const collectionName = options.getCollectionName();
    const entryId = options.getEntryId();
    const requestKey = spaceSlug && collectionName ? `${spaceSlug}:${collectionName}:${entryId}` : "";
    if (!requestKey) return;
    await load(requestKey);
    await inspectLease();
  }

  async function autoSave(dataSnapshot: string) {
    const spaceSlug = options.getSpaceSlug();
    const entry = options.getEntry();
    if (!spaceSlug || options.getIsNew() || options.getSaving() || options.getAutosaving() || !entry || !options.getCurrentLease()) return;
    options.setAutosaving(true);
    try {
      await flushDocumentSessionMaterialization();
      const parsed = JSON.parse(dataSnapshot) as {
        data: Record<string, unknown>;
        status: string;
        comment_mode: CommentMode;
        scheduled_at: string | null;
      };
      const res = await contentApi.patch(
        spaceSlug,
        options.getCollectionName(),
        options.getEntryId(),
        {
          data: parsed.data,
          status: parsed.status,
          comment_mode: parsed.comment_mode,
          scheduled_at: parsed.scheduled_at,
          expected_version: entry.current_version,
        },
      );
      options.applySavedEntry(res.entry);
    } catch (err) {
      options.onSaveError(err, "Autosave failed");
    } finally {
      options.setAutosaving(false);
    }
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
      await flushDocumentSessionMaterialization();
      const payload = {
        data: options.writableEntryData(options.getFormData()),
        status: options.getStatus(),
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
          options.getScheduledAtRaw() || null,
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
    if ((newStatus === "published" || newStatus === "scheduled") && !options.getReviewReadyForLive()) {
      toast.error("This collection requires an approved review before content can go live.");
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
      toast.success(`Status changed to ${newStatus}`);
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
    if (!options.getReviewReadyForLive()) {
      toast.error("This collection requires an approved review before content can be scheduled.");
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
    syncLiveCompareSnapshot,
    openTranslationCompare,
    updateEntryReviewState,
    updateEntryContributionState,
    saveReviewAssignees,
    loadDocumentSession,
    saveDocumentSession,
    queueDocumentSessionSave,
    flushDocumentSessionMaterialization,
    confirmSharedDraftReset,
    inspectPersistedSharedDraft,
    reloadFromServer,
    autoSave,
    handleSave,
    handleDelete,
    changeStatus,
    handleDuplicate,
    createTranslation,
    handleSchedule,
  };
}
