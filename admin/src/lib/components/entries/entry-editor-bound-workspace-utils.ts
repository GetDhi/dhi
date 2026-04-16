import type { DocumentSessionState } from "$lib/api/collaboration";
import type { Entry, EntryVersion, TranslationInfo } from "$lib/api/content";
import type { FieldAccessLevel } from "$lib/api/permissions";
import type { CollectionField } from "$lib/api/spaces";
import {
  documentSessionUpdatedLabel as labelDocumentSessionUpdated,
} from "$lib/components/entries/entry-editor-collab-utils";
import {
  documentSessionHasUnsyncedLocalChanges as hasUnsyncedDocumentSessionChanges,
  documentSessionLoadingField as readDocumentSessionLoadingField,
  documentSessionStateForField as readDocumentSessionStateForField,
  documentSessionSyncError as readDocumentSessionSyncError,
  documentSessionSyncing as readDocumentSessionSyncing,
  pendingDocumentSessionStateForField as readPendingDocumentSessionStateForField,
  type DocumentSessionStateMaps,
} from "$lib/components/entries/entry-editor-document-session-utils";
import { inferEntryTitle } from "$lib/components/entries/entry-editor-entry-state-utils";
import {
  buildEditorSnapshot,
  documentValueSnapshot,
  serializeScheduledAtValue,
} from "$lib/components/entries/entry-editor-persistence-utils";
import {
  currentDraftReviewSnapshot as buildCurrentDraftReviewSnapshot,
  entryToReviewSnapshot as buildEntryToReviewSnapshot,
  sourceDraftDirty as isSourceDraftDirty,
  sourceDraftNeedsRecovery as isSourceDraftInRecovery,
  sourceDraftReadyToCommit as canCommitSourceDraft,
  sourceDraftValue as readSourceDraftValue,
  sourceLiveDraftValue as readSourceLiveDraftValue,
  translationStatusLabel as labelTranslationStatus,
} from "$lib/components/entries/entry-editor-source-utils";

type CommentMode = "inherit" | "disabled" | "open" | "closed";

type BoundWorkspaceOptions = {
  getEntry: () => Entry | null;
  getDocumentFields: () => CollectionField[];
  getEditorPolicyNodeWhitelist: () => string[] | undefined;
  getFormData: () => Record<string, unknown>;
  getStatus: () => string;
  getCommentMode: () => CommentMode;
  getScheduledAt: () => string;
  getCurrentLocale: () => string;
  getTranslations: () => TranslationInfo[];
  writableEntryData: (data: Record<string, unknown>) => Record<string, unknown>;
  fieldAccessLevel: (field: CollectionField) => FieldAccessLevel;
  getSourceDrafts: () => Record<string, string>;
  getSourceLiveDrafts: () => Record<string, string>;
  getSourceErrors: () => Record<string, string>;
  getSourceLiveDrift: () => Record<string, boolean>;
  getDocumentSessionMaps: () => DocumentSessionStateMaps;
  fieldDefinition: (fieldName: string) => CollectionField | null;
};

export function createEntryEditorBoundWorkspaceUtils(options: BoundWorkspaceOptions) {
  function entryTitle(): string {
    const entry = options.getEntry();
    return entry ? inferEntryTitle(entry) : "";
  }

  function isDocumentField(field: CollectionField): boolean {
    return field.type === "document" || field.type === "blocks";
  }

  function editorAllowedBlocks(field: CollectionField): string[] | undefined {
    if (Array.isArray(field.allowed_blocks) && field.allowed_blocks.length > 0) {
      return field.allowed_blocks;
    }
    const whitelist = options.getEditorPolicyNodeWhitelist();
    return Array.isArray(whitelist) && whitelist.length > 0 ? whitelist : undefined;
  }

  function sourceLiveDraftValue(field: CollectionField): string {
    return readSourceLiveDraftValue(field.name, options.getSourceLiveDrafts(), options.getFormData());
  }

  function sourceDraftValue(field: CollectionField): string {
    return readSourceDraftValue(
      field.name,
      options.getSourceDrafts(),
      options.getSourceLiveDrafts(),
      options.getFormData(),
    );
  }

  function sourceDraftDirty(field: CollectionField): boolean {
    return isSourceDraftDirty(
      field.name,
      options.getSourceDrafts(),
      options.getSourceLiveDrafts(),
      options.getFormData(),
    );
  }

  function sourceDraftReadyToCommit(field: CollectionField): boolean {
    return canCommitSourceDraft(
      options.fieldAccessLevel(field) === "write",
      sourceDraftDirty(field),
      options.getSourceErrors()[field.name],
    );
  }

  function sourceDraftNeedsRecovery(field: CollectionField): boolean {
    return isSourceDraftInRecovery(field.name, options.getSourceLiveDrift());
  }

  function writableSourceFields(): CollectionField[] {
    return options.getDocumentFields().filter((field) => options.fieldAccessLevel(field) === "write");
  }

  function readySourceFields(): CollectionField[] {
    return writableSourceFields().filter((field) => sourceDraftReadyToCommit(field));
  }

  function invalidSourceFields(): CollectionField[] {
    const errors = options.getSourceErrors();
    return writableSourceFields().filter((field) => Boolean(errors[field.name]));
  }

  function driftedSourceFields(): CollectionField[] {
    return writableSourceFields().filter((field) => sourceDraftNeedsRecovery(field));
  }

  function serializedScheduledAt(): string | null {
    return serializeScheduledAtValue(options.getScheduledAt());
  }

  function currentDraftReviewSnapshot(): EntryVersion | null {
    return buildCurrentDraftReviewSnapshot({
      entry: options.getEntry(),
      formData: options.getFormData(),
      status: options.getStatus(),
      currentLocale: options.getCurrentLocale(),
      commentMode: options.getCommentMode(),
      scheduledAt: serializedScheduledAt(),
    });
  }

  function translationStatusLabel(statusValue: string): string {
    return labelTranslationStatus(statusValue);
  }

  function entryToReviewSnapshot(source: Entry): EntryVersion {
    return buildEntryToReviewSnapshot(source);
  }

  function editorSnapshot(
    data: Record<string, unknown>,
    entryStatus: string,
    entryCommentMode: CommentMode,
    entryScheduledAt: string | null | undefined,
    entryLocale: string,
  ) {
    return buildEditorSnapshot({
      data,
      status: entryStatus,
      commentMode: entryCommentMode,
      scheduledAt: entryScheduledAt,
      locale: entryLocale,
      writableEntryData: options.writableEntryData,
    });
  }

  function documentSessionStateForField(fieldName: string): DocumentSessionState | null {
    return readDocumentSessionStateForField(options.getDocumentSessionMaps(), fieldName);
  }

  function pendingDocumentSessionStateForField(fieldName: string): DocumentSessionState | null {
    return readPendingDocumentSessionStateForField(options.getDocumentSessionMaps(), fieldName);
  }

  function documentSessionSyncing(fieldName: string): boolean {
    return readDocumentSessionSyncing(options.getDocumentSessionMaps(), fieldName);
  }

  function documentSessionLoadingField(fieldName: string): boolean {
    return readDocumentSessionLoadingField(options.getDocumentSessionMaps(), fieldName);
  }

  function documentSessionSyncError(fieldName: string): string {
    return readDocumentSessionSyncError(options.getDocumentSessionMaps(), fieldName);
  }

  function documentFieldSnapshot(fieldName: string): string {
    return documentValueSnapshot(options.getFormData()[fieldName]);
  }

  function entryDocumentFieldSnapshot(fieldName: string): string {
    return documentValueSnapshot(options.getEntry()?.data?.[fieldName]);
  }

  function documentSessionUpdatedLabel(state: DocumentSessionState | null): string {
    return labelDocumentSessionUpdated(state);
  }

  function documentSessionHasUnsyncedLocalChanges(fieldName: string): boolean {
    return hasUnsyncedDocumentSessionChanges(
      options.getDocumentSessionMaps(),
      fieldName,
      documentFieldSnapshot(fieldName),
    );
  }

  function getTranslationStatus(locale: string): "translated" | "draft" | "missing" {
    const translation = options.getTranslations().find((item) => item.locale === locale);
    if (!translation) return "missing";
    return translation.status === "published" || translation.status === "scheduled" ? "translated" : "draft";
  }

  function collaborationFieldLabel(fieldName: string): string {
    return options.fieldDefinition(fieldName)?.label ?? fieldName;
  }

  return {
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
  };
}
