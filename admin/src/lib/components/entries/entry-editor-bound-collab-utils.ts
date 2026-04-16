import type { DocumentSession, PresenceUser } from "$lib/api/collaboration";
import type { Entry, ReviewThread } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import type { DocumentCollabSessionSnapshot, DocumentCollabSession } from "$lib/collaboration/document-collab";
import {
  collaborationUserColor as readCollaborationUserColor,
  collaboratorCountByActivity as countCollaboratorsByActivity,
  collaboratorInitials as readCollaboratorInitials,
  collaboratorScopeLabel as readCollaboratorScopeLabel,
  documentCollabFieldBootstrap as readDocumentCollabFieldBootstrap,
  documentCollabFieldHealthLabel as labelDocumentCollabHealth,
  documentCollabFieldHealthTone as toneDocumentCollabHealth,
  documentCollabFieldStateLabel as labelDocumentCollabFieldState,
  documentCollabFieldStateScopeLabel as labelDocumentCollabFieldStateScope,
  documentCollabSessionActivityLabel as labelDocumentCollabSessionActivity,
  documentCollabSessionScopeLabel as labelDocumentCollabSessionScope,
  documentCollabSessionsForField as selectDocumentCollabSessionsForField,
  documentCoordinationHint as describeDocumentCoordinationHint,
  documentFieldCollaborators as selectDocumentFieldCollaborators,
  documentFieldRecoveryAvailable as hasDocumentFieldRecoveryAvailable,
  documentFieldRecoveryMessage as readDocumentFieldRecoveryMessage,
  documentFieldRecoveryRecommended as hasDocumentFieldRecoveryRecommended,
  documentRuntimeRecoveredLocally as hasDocumentRuntimeRecoveredLocally,
  documentRuntimeStateForField as readDocumentRuntimeStateForField,
  documentRuntimeStatusLabel as labelDocumentRuntimeStatus,
  documentRuntimeStatusMessage as describeDocumentRuntimeStatus,
  documentRuntimeStatusTone as toneDocumentRuntimeStatus,
  documentRuntimeUsesFallback as doesDocumentRuntimeUseFallback,
  documentSessionKeyForField,
  entryEditorPresenceActivity,
  sessionCollaborators,
} from "$lib/components/entries/entry-editor-collab-utils";

type BoundCollabOptions = {
  getCollectionName: () => string;
  getEntry: () => Entry | null;
  getCurrentUserId: () => string | undefined;
  fieldDefinition: (fieldName: string) => CollectionField | null;
  documentFieldLocale: (field: CollectionField) => string;
  getGetLocaleLabel: () => (code: string) => string;
  getDocumentCollaboration: () => Entry["document_collaboration"] | null;
  getDocumentCollaborationSessions: () => NonNullable<NonNullable<Entry["document_collaboration"]>["field_sessions"]>;
  getDocumentCollaborationFieldStates: () => NonNullable<NonNullable<Entry["document_collaboration"]>["field_states"]>;
  getDocumentRuntimeStateMap: () => Record<string, DocumentCollabSessionSnapshot | null>;
  getRuntimeSessionMap: () => Map<string, DocumentCollabSession>;
  getEntryCollaborators: () => PresenceUser[];
  getActivePresenceDocumentField: () => CollectionField | null;
  getSelectedReviewField: () => string;
  getFocusedReviewThreadId: () => string;
  getCompareFocusedField: () => string;
  getReviewSurfaceOpen: () => boolean;
  getWorkspacePreset: () => string;
  getDocumentEditingMode: () => "visual" | "source";
  getReviewThreadById: (threadId: string) => ReviewThread | null;
  sessionsForField: (collectionName: string, entryId: string, fieldName: string, locale?: string) => DocumentSession[];
  sessionsForThread: (collectionName: string, entryId: string, threadId: string) => DocumentSession[];
};

export function createEntryEditorBoundCollabUtils(options: BoundCollabOptions) {
  function collaborationUserColor(seed: string): string {
    return readCollaborationUserColor(seed);
  }

  function documentFieldBootstrap(fieldName: string) {
    return readDocumentCollabFieldBootstrap(options.getDocumentCollaboration(), fieldName);
  }

  function documentCollabFieldHealthTone(fieldName: string): "outline" | "secondary" | "default" {
    return toneDocumentCollabHealth(documentFieldBootstrap(fieldName)?.health_status);
  }

  function documentCollabFieldHealthLabel(fieldName: string): string {
    return labelDocumentCollabHealth(documentFieldBootstrap(fieldName)?.health_status);
  }

  function documentFieldRecoveryAvailable(fieldName: string): boolean {
    return hasDocumentFieldRecoveryAvailable(documentFieldBootstrap(fieldName));
  }

  function documentFieldRecoveryRecommended(fieldName: string): boolean {
    return hasDocumentFieldRecoveryRecommended(documentFieldBootstrap(fieldName));
  }

  function documentFieldRecoveryMessage(fieldName: string): string {
    return readDocumentFieldRecoveryMessage(documentFieldBootstrap(fieldName));
  }

  function documentCollaborationStateForField(fieldName: string) {
    return options.getDocumentCollaborationFieldStates().find((state) => state.field_name === fieldName) ?? null;
  }

  function documentCollabSessionsForField(fieldName: string) {
    const field = options.fieldDefinition(fieldName);
    const locale = field ? options.documentFieldLocale(field) : "";
    return selectDocumentCollabSessionsForField(options.getDocumentCollaborationSessions(), fieldName, locale);
  }

  function documentCollabSessionScopeLabel(session: NonNullable<NonNullable<Entry["document_collaboration"]>["field_sessions"]>[number]): string {
    const field = options.fieldDefinition(session.field_name);
    return labelDocumentCollabSessionScope(session, field?.label ?? session.field_name, options.getGetLocaleLabel());
  }

  function documentCollabSessionActivityLabel(session: NonNullable<NonNullable<Entry["document_collaboration"]>["field_sessions"]>[number]): string {
    return labelDocumentCollabSessionActivity(session.activity_kind);
  }

  function documentCollabFieldStateScopeLabel(state: NonNullable<NonNullable<Entry["document_collaboration"]>["field_states"]>[number]): string {
    const field = options.fieldDefinition(state.field_name);
    return labelDocumentCollabFieldStateScope(state, field?.label ?? state.field_name, options.getGetLocaleLabel());
  }

  function documentCollabFieldStateLabel(state: NonNullable<NonNullable<Entry["document_collaboration"]>["field_states"]>[number]): string {
    return labelDocumentCollabFieldState(state);
  }

  function documentSessionForField(field: CollectionField | null): string {
    const entry = options.getEntry();
    if (!field || !entry?.id) return "";
    return documentSessionKeyForField({
      entryId: entry.id,
      fieldName: field.name,
      locale: options.documentFieldLocale(field),
      bootstrap: documentFieldBootstrap(field.name),
    });
  }

  function documentRuntimeSession(field: CollectionField): DocumentCollabSession | null {
    return options.getRuntimeSessionMap().get(field.name) ?? null;
  }

  function documentRuntimeStateForField(fieldName: string): DocumentCollabSessionSnapshot | null {
    return readDocumentRuntimeStateForField(options.getDocumentRuntimeStateMap(), fieldName);
  }

  function documentRuntimeUsesFallback(fieldName: string): boolean {
    return doesDocumentRuntimeUseFallback(documentRuntimeStateForField(fieldName), Boolean(options.getDocumentCollaboration()?.crdt_enabled));
  }

  function documentRuntimeRecoveredLocally(fieldName: string): boolean {
    return hasDocumentRuntimeRecoveredLocally(documentRuntimeStateForField(fieldName));
  }

  function documentRuntimeStatusLabel(fieldName: string): string {
    return labelDocumentRuntimeStatus(documentRuntimeStateForField(fieldName));
  }

  function documentRuntimeStatusTone(fieldName: string): "outline" | "secondary" | "default" {
    return toneDocumentRuntimeStatus(documentRuntimeStateForField(fieldName));
  }

  function documentRuntimeStatusMessage(fieldName: string): string {
    return describeDocumentRuntimeStatus(documentRuntimeStateForField(fieldName));
  }

  function documentFieldCollaborators(fieldName: string): PresenceUser[] {
    const field = options.fieldDefinition(fieldName);
    const entry = options.getEntry();
    if (!field || !entry?.id) return [];
    const locale = options.documentFieldLocale(field);
    return selectDocumentFieldCollaborators({
      fieldName,
      field,
      entryId: entry.id,
      locale,
      currentUserId: options.getCurrentUserId(),
      sessions: options.sessionsForField(options.getCollectionName(), entry.id, fieldName, locale || undefined),
      entryCollaborators: options.getEntryCollaborators(),
    });
  }

  function documentFieldIsActiveSession(fieldName: string): boolean {
    return options.getActivePresenceDocumentField()?.name === fieldName;
  }

  function activeDocumentSessionCollaborators(): PresenceUser[] {
    const field = options.getActivePresenceDocumentField();
    if (!field) return [];
    return documentFieldCollaborators(field.name);
  }

  function selectedReviewFieldCollaborators(): PresenceUser[] {
    const fieldName = options.getSelectedReviewField();
    if (!fieldName) return [];
    return documentFieldCollaborators(fieldName);
  }

  function focusedReviewThreadCollaborators(): PresenceUser[] {
    const focusedThreadId = options.getFocusedReviewThreadId();
    const entry = options.getEntry();
    if (!focusedThreadId || !entry?.id) return [];
    const threadSessions = options.sessionsForThread(options.getCollectionName(), entry.id, focusedThreadId);
    if (threadSessions.length > 0) {
      return sessionCollaborators(threadSessions, options.getCurrentUserId());
    }
    const thread = options.getReviewThreadById(focusedThreadId);
    if (!thread?.field_name) return [];
    return documentFieldCollaborators(thread.field_name);
  }

  function compareFieldCollaborators(): PresenceUser[] {
    const fieldName = options.getCompareFocusedField();
    if (!fieldName) return [];
    return documentFieldCollaborators(fieldName);
  }

  function collaboratorInitials(user: PresenceUser): string {
    return readCollaboratorInitials(user);
  }

  function collaboratorScopeLabel(user: PresenceUser): string {
    return readCollaboratorScopeLabel({
      user,
      fieldLabelForName: (fieldName) => options.fieldDefinition(fieldName)?.label ?? fieldName,
      getLocaleLabel: options.getGetLocaleLabel(),
    });
  }

  function collaboratorCountByActivity(users: PresenceUser[], activityKind: string): number {
    return countCollaboratorsByActivity(users, activityKind);
  }

  function documentFieldCoordinationHint(fieldName: string): string | null {
    return describeDocumentCoordinationHint(documentFieldCollaborators(fieldName), "field");
  }

  function activeDocumentSessionCoordinationHint(): string | null {
    return describeDocumentCoordinationHint(activeDocumentSessionCollaborators(), "session");
  }

  function currentPresenceActivity() {
    return entryEditorPresenceActivity({
      reviewSurfaceOpen: options.getReviewSurfaceOpen(),
      focusedReviewThreadId: options.getFocusedReviewThreadId(),
      compareFocusedField: options.getCompareFocusedField(),
      selectedReviewField: options.getSelectedReviewField(),
      workspacePreset: options.getWorkspacePreset(),
      documentEditingMode: options.getDocumentEditingMode(),
      activeDocumentField: options.getActivePresenceDocumentField(),
    });
  }

  return {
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
  };
}
