import { navigate } from "$lib/router";
import { toast } from "$lib/stores/toast.svelte";
import { ApiError } from "$lib/api/client";
import { contentApi, type Entry, type TranslationInfo } from "$lib/api/content";
import type { DocumentSessionState, EntryLease, SaveConflictError } from "$lib/api/collaboration";
import type { CollectionField } from "$lib/api/spaces";
import type { FieldAccessLevel } from "$lib/api/permissions";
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
  handleEntrySaveConflict,
  mergeDocumentCollaborationFieldState,
} from "$lib/components/entries/entry-editor-persistence-utils";
import { buildSavedEntryEditorState } from "$lib/components/entries/entry-editor-entry-state-utils";
import { openTranslationComparePickerLocale } from "$lib/components/entries/entry-editor-action-utils";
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
  currentDraftCompareSnapshot: () => { locale: string } | null;
  getCompareFocusedField: () => string;
  setCompareFocusedField: (fieldName: string) => void;
  getHighlightedField: () => string;
  setHighlightedField: (fieldName: string) => void;
  getFieldHighlightTimer: () => ReturnType<typeof setTimeout> | undefined;
  setFieldHighlightTimer: (timer: ReturnType<typeof setTimeout> | undefined) => void;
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
  openVersionCompare: (leftVersion: number, rightVersion: number) => Promise<void>;
  openDraftToLiveCompare: (fieldName?: string) => Promise<void>;
  openTranslationCompare: (locale: string) => Promise<void>;
  getCanEditCurrentEntry: () => boolean;
  getCanUseSourceMode: () => boolean;
  setShowSharedDraftResetDialog?: (open: boolean) => void;
  setSharedDraftResetTargetField?: (field: CollectionField | null) => void;
  getHasLiveBaseline: () => boolean;
  fieldDefinition: (fieldName: string) => CollectionField | null;
  buildSavedEntryState: (saved: Entry) => {
    formData: Record<string, unknown>;
    status: string;
    commentMode: CommentMode;
    currentLocale: string;
    scheduledAt: string;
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
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  loadEntryForReload?: (requestKey: string) => Promise<void>;
  inspectLeaseForReload?: () => Promise<void>;
  setLoadRequestedKey?: (key: string) => void;
};

export function createEntryEditorInteractionController(options: InteractionControllerOptions) {
  function humanizeSaveError(err: unknown, fallback: string) {
    if (!(err instanceof Error)) return fallback;

    const nestedDepthMatch = err.message.match(
      /field\s+([^\s]+)\s+invalid document value:.*nested node depth exceeds maximum of\s+(\d+)/i,
    );
    if (nestedDepthMatch) {
      const [, fieldName, depth] = nestedDepthMatch;
      const fieldLabel = options.fieldDefinition(fieldName)?.label ?? fieldName;
      return `Nested content in ${fieldLabel} can only go ${depth} levels deep.`;
    }

    return err.message;
  }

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

  function focusComparedField(fieldName: string) {
    options.touchDocumentPresenceField(fieldName);
    options.setCompareFocusedField(fieldName);
    highlightField(fieldName);
    requestAnimationFrame(() => {
      document.getElementById(`field-section-${fieldName}`)?.scrollIntoView({
        behavior: "smooth",
        block: "center",
      });
    });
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

  function applySavedEntry(saved: Entry) {
    options.setEntry(saved);
    const savedState = options.buildSavedEntryState(saved);
    options.setFormData(savedState.formData);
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
    if (err instanceof ApiError && err.status === 409 && (err.data as { code?: string }).code === "stale_version") {
      const staleConflict = ((err.data as { conflict?: SaveConflictError }).conflict ?? null);
      options.setStaleConflict(staleConflict);
    }
    toast.error(humanizeSaveError(err, fallback));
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
    focusComparedField(fieldName);
    options.setRightRailOpen(true);
  }

  function touchDocumentPresenceField(fieldName: string) {
    if (!options.getDocumentFields().some((field) => field.name === fieldName)) return;
    options.touchDocumentPresenceField(fieldName);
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

  function openLocaleCompareFromSwitcher() {
    if (options.getCompareableTranslations().length === 0) return;
    options.setShowSideBySide(true);
    const base = options.getBaseLocaleTranslation();
    const currentLocale = options.getCurrentLocaleValue();
    options.setSideBySideLocale(
      base?.locale && base.locale !== currentLocale ? base.locale : options.getCompareableTranslations()[0]?.locale ?? "",
    );
  }

  function handleVersionCompareSelection(payload: { leftVersion: number; rightVersion: number }) {
    void options.openVersionCompare(payload.leftVersion, payload.rightVersion);
  }

  function preferredCompareField(focusFieldName = ""): string {
    const compareFocusedField = options.getCompareFocusedField();
    const emphasizedCompareFields = options.getEmphasizedCompareFields();
    const visibleFields = options.getVisibleFields();
    if (focusFieldName) return focusFieldName;
    if (compareFocusedField) return compareFocusedField;
    if (emphasizedCompareFields.length > 0) return emphasizedCompareFields[0];
    return visibleFields[0]?.name ?? "";
  }

  return {
    syncSourceDraft,
    setDocumentField,
    highlightField,
    focusComparedField,
    setDocumentEditingMode,
    updateSourceDraft,
    resetSourceDraftToLive,
    commitSourceDraft,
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
    handleLocaleSwitcherSelection,
    handleLeftRailLocaleSelection,
    openLocaleCompareFromSwitcher,
    handleVersionCompareSelection,
    preferredCompareField,
  };
}
