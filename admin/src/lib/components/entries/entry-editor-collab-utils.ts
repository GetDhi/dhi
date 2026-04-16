import type { DocumentSession, DocumentSessionState, PresenceUser } from "$lib/api/collaboration";
import type { Entry } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import type { DocumentCollabSessionSnapshot } from "$lib/collaboration/document-collab";

type EntryDocumentCollaboration = NonNullable<Entry["document_collaboration"]>;

export type DocumentCollabBootstrapField = NonNullable<EntryDocumentCollaboration["document_fields"]>[number];
export type DocumentCollabFieldState = NonNullable<EntryDocumentCollaboration["field_states"]>[number];
export type DocumentCollabFieldSession = NonNullable<EntryDocumentCollaboration["field_sessions"]>[number];

export function collaborationUserColor(seed: string): string {
  const palette = ["#2563eb", "#059669", "#dc2626", "#7c3aed", "#ea580c", "#0891b2", "#4f46e5", "#db2777"];
  let hash = 0;
  for (let index = 0; index < seed.length; index += 1) {
    hash = ((hash << 5) - hash + seed.charCodeAt(index)) | 0;
  }
  return palette[Math.abs(hash) % palette.length] ?? palette[0];
}

export function documentSessionUpdatedLabel(state: DocumentSessionState | null): string {
  if (!state) return "";
  const who = state.updated_by_name?.trim() || "another collaborator";
  return `Shared draft v${state.version} updated by ${who} on ${new Date(state.updated_at).toLocaleString()}`;
}

export function documentSessionHasUnsyncedLocalChanges(
  syncedSnapshot: string | undefined,
  currentSnapshot: string,
): boolean {
  if (!syncedSnapshot) return false;
  return currentSnapshot !== syncedSnapshot;
}

export function documentCollabFieldHealthTone(
  healthStatus: DocumentCollabBootstrapField["health_status"] | undefined,
): "outline" | "secondary" | "default" {
  switch (healthStatus) {
    case "healthy":
      return "default";
    case "stale":
    case "degraded":
      return "secondary";
    default:
      return "outline";
  }
}

export function documentCollabFieldHealthLabel(
  healthStatus: DocumentCollabBootstrapField["health_status"] | undefined,
): string {
  switch (healthStatus) {
    case "healthy":
      return "Healthy";
    case "pending":
      return "Pending checkpoint";
    case "stale":
      return "Stale checkpoint";
    case "degraded":
      return "Degraded";
    case "disabled":
      return "Disabled";
    default:
      return "Idle";
  }
}

export function documentFieldRecoveryAvailable(bootstrap: DocumentCollabBootstrapField | null): boolean {
  return Boolean(bootstrap?.recovery_available);
}

export function documentFieldRecoveryRecommended(bootstrap: DocumentCollabBootstrapField | null): boolean {
  return Boolean(bootstrap?.recovery_recommended);
}

export function documentFieldRecoveryMessage(bootstrap: DocumentCollabBootstrapField | null): string {
  return bootstrap?.recovery_message?.trim() ?? "";
}

export function documentCollabFieldBootstrap(
  documentCollaboration: Entry["document_collaboration"] | null | undefined,
  fieldName: string,
): DocumentCollabBootstrapField | null {
  return documentCollaboration?.document_fields?.find((item) => item.field_name === fieldName) ?? null;
}

export function documentCollabSessionsForField(
  sessions: DocumentCollabFieldSession[],
  fieldName: string,
  locale: string,
): DocumentCollabFieldSession[] {
  return sessions
    .filter((session) => session.field_name === fieldName && (session.locale ?? "") === (locale || ""))
    .sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
}

export function documentCollabSessionScopeLabel(
  session: DocumentCollabFieldSession,
  fieldLabel: string,
  getLocaleLabel: (code: string) => string,
): string {
  const labels: string[] = [fieldLabel];
  if (session.locale?.trim()) {
    labels.push(getLocaleLabel(session.locale));
  } else if (session.shared) {
    labels.push("Shared");
  }
  return labels.join(" · ");
}

export function documentCollabSessionActivityLabel(activityKind: string | undefined): string {
  switch ((activityKind ?? "").trim()) {
    case "review_thread":
      return "Reviewing thread";
    case "review_field":
      return "Reviewing field";
    case "compare_field":
      return "Comparing";
    case "source_field":
      return "Editing source";
    default:
      return "Writing";
  }
}

export function documentCollabFieldStateScopeLabel(
  state: DocumentCollabFieldState,
  fieldLabel: string,
  getLocaleLabel: (code: string) => string,
): string {
  const labels = [fieldLabel];
  if (state.locale?.trim()) {
    labels.push(getLocaleLabel(state.locale));
  } else if (state.shared) {
    labels.push("Shared");
  }
  return labels.join(" · ");
}

export function documentCollabFieldStateLabel(state: DocumentCollabFieldState): string {
  const actor = state.updated_by_name?.trim() || "another collaborator";
  return `Shared draft v${state.version} · ${actor}`;
}

export function documentSessionKeyForField(options: {
  entryId: string;
  fieldName: string;
  locale: string;
  bootstrap: DocumentCollabBootstrapField | null;
}): string {
  if (options.bootstrap?.session_key?.trim()) return options.bootstrap.session_key;
  return `${options.entryId}:${options.fieldName}:${options.locale || "shared"}`;
}

export function documentRuntimeStateForField(
  states: Record<string, DocumentCollabSessionSnapshot | null>,
  fieldName: string,
): DocumentCollabSessionSnapshot | null {
  return states[fieldName] ?? null;
}

export function documentRuntimeUsesFallback(
  snapshot: DocumentCollabSessionSnapshot | null,
  crdtEnabled: boolean,
): boolean {
  if (!crdtEnabled) return true;
  if (!snapshot) return true;
  return snapshot.status === "degraded";
}

export function documentRuntimeRecoveredLocally(snapshot: DocumentCollabSessionSnapshot | null): boolean {
  return Boolean(snapshot?.localRecoveryRestored);
}

export function documentRuntimeStatusLabel(snapshot: DocumentCollabSessionSnapshot | null): string {
  switch (snapshot?.status) {
    case "active":
      return snapshot.localRecoveryRestored ? "CRDT live + local recovery" : "CRDT live";
    case "connecting":
      return "Connecting live draft";
    case "reconnecting":
      return "Reconnecting live draft";
    case "degraded":
      return snapshot.online ? "Fallback draft mode" : "Offline recovery mode";
    case "disabled":
      return "Session expired";
    default:
      return "";
  }
}

export function documentRuntimeStatusTone(
  snapshot: DocumentCollabSessionSnapshot | null,
): "outline" | "secondary" | "default" {
  switch (snapshot?.status) {
    case "active":
      return "default";
    case "degraded":
    case "disabled":
      return "secondary";
    default:
      return "outline";
  }
}

export function documentRuntimeStatusMessage(snapshot: DocumentCollabSessionSnapshot | null): string {
  if (!snapshot) return "Live document runtime is preparing for this field.";
  if (snapshot.reason?.trim()) return snapshot.reason;
  switch (snapshot.status) {
    case "active":
      return snapshot.localRecoveryRestored
        ? "This field restored a local CRDT recovery snapshot and is now back on the live shared draft."
        : snapshot.writable
          ? "This field is connected to the live CRDT draft. Changes sync immediately with collaborators."
          : "This field is connected to the live CRDT draft in read-only mode.";
    case "connecting":
      return "Connecting this field to the live CRDT draft.";
    case "reconnecting":
      return snapshot.localRecoveryRestored
        ? "Reconnecting to the live CRDT draft with a locally recovered copy of the draft. Shared-draft fallback remains available while we recover."
        : "Reconnecting to the live CRDT draft. Shared-draft fallback remains available while we recover.";
    case "degraded":
      return snapshot.online
        ? "Realtime CRDT sync is unavailable right now. This field is using the persisted shared-draft fallback."
        : "Browser is offline. This field is relying on local CRDT recovery until connectivity returns.";
    case "disabled":
      return "Your admin session expired for live collaboration. Reauthenticate to resume CRDT editing; persisted fallback state remains available for recovery.";
    default:
      return "Live document collaboration is currently unavailable.";
  }
}

export function dedupeCollaborators(users: PresenceUser[], excludeUserId?: string): PresenceUser[] {
  const items = new Map<string, PresenceUser>();
  for (const user of users) {
    if (user.id === excludeUserId) continue;
    const existing = items.get(user.id);
    if (!existing || new Date(user.last_seen).getTime() > new Date(existing.last_seen).getTime()) {
      items.set(user.id, user);
    }
  }
  return [...items.values()].sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
}

export function documentFieldCollaborators(options: {
  fieldName: string;
  field: CollectionField | null;
  entryId: string;
  locale: string;
  currentUserId?: string;
  sessions: DocumentSession[];
  entryCollaborators: PresenceUser[];
}): PresenceUser[] {
  if (!options.field || !options.entryId) return [];
  if (options.sessions.length > 0) {
    return dedupeCollaborators(
      options.sessions.flatMap((session) => session.users),
      options.currentUserId,
    );
  }
  return dedupeCollaborators(
    options.entryCollaborators.filter((user) =>
      user.field_name === options.fieldName && (user.locale?.trim() ?? "") === options.locale,
    ),
    options.currentUserId,
  );
}

export function sessionCollaborators(
  sessions: DocumentSession[],
  excludeUserId?: string,
): PresenceUser[] {
  return dedupeCollaborators(
    sessions.flatMap((session) => session.users),
    excludeUserId,
  );
}

export function collaboratorInitials(user: PresenceUser): string {
  return user.name.split(" ").map((part) => part[0] ?? "").join("").slice(0, 2).toUpperCase();
}

export function collaboratorScopeLabel(options: {
  user: PresenceUser;
  fieldLabelForName: (fieldName: string) => string;
  getLocaleLabel: (code: string) => string;
}): string {
  const labels: string[] = [];
  if (options.user.field_name?.trim()) {
    labels.push(options.fieldLabelForName(options.user.field_name));
  }
  if (options.user.locale?.trim()) {
    labels.push(options.getLocaleLabel(options.user.locale));
  } else if (options.user.document_session?.trim()) {
    labels.push("Shared");
  }
  return labels.join(" · ");
}

export function collaboratorCountByActivity(users: PresenceUser[], activityKind: string): number {
  return users.filter((user) => (user.activity_kind ?? "").trim() === activityKind).length;
}

export function documentCoordinationHint(users: PresenceUser[], mode: "field" | "session"): string | null {
  const reviewing = collaboratorCountByActivity(users, "review_thread") + collaboratorCountByActivity(users, "review_field");
  const comparing = collaboratorCountByActivity(users, "compare_field");
  const sourceEditing = collaboratorCountByActivity(users, "source_field");
  if (reviewing > 0) {
    return mode === "session"
      ? reviewing === 1
        ? "A collaborator is reviewing feedback in this same document session."
        : `${reviewing} collaborators are reviewing feedback in this same document session.`
      : reviewing === 1
        ? "Someone is actively reviewing this document field right now."
        : `${reviewing} collaborators are actively reviewing this document field right now.`;
  }
  if (comparing > 0) {
    return mode === "session"
      ? comparing === 1
        ? "A collaborator is comparing changes on this document session."
        : `${comparing} collaborators are comparing changes on this document session.`
      : comparing === 1
        ? "Someone is comparing draft changes for this field right now."
        : `${comparing} collaborators are comparing draft changes for this field right now.`;
  }
  if (sourceEditing > 0) {
    return mode === "session"
      ? sourceEditing === 1
        ? "A collaborator is editing this document in source mode."
        : `${sourceEditing} collaborators are editing this document in source mode.`
      : sourceEditing === 1
        ? "Someone is editing this field in source mode right now."
        : `${sourceEditing} collaborators are editing this field in source mode right now.`;
  }
  return null;
}

export function entryEditorPresenceActivity(options: {
  reviewSurfaceOpen: boolean;
  focusedReviewThreadId: string;
  compareFocusedField: string;
  selectedReviewField: string;
  workspacePreset: string;
  documentEditingMode: "visual" | "source";
  activeDocumentField: CollectionField | null;
}) {
  const activeDocumentField = options.activeDocumentField;
  if (options.reviewSurfaceOpen && options.focusedReviewThreadId && activeDocumentField) {
    return {
      workspace: "review",
      activityKind: "review_thread",
      threadId: options.focusedReviewThreadId,
      fieldLabel: activeDocumentField.label,
    };
  }
  if (options.reviewSurfaceOpen && options.compareFocusedField && activeDocumentField?.name === options.compareFocusedField) {
    return {
      workspace: "review",
      activityKind: "compare_field",
      threadId: "",
      fieldLabel: activeDocumentField.label,
    };
  }
  if (options.selectedReviewField && activeDocumentField?.name === options.selectedReviewField) {
    return {
      workspace: options.workspacePreset,
      activityKind: "review_field",
      threadId: "",
      fieldLabel: activeDocumentField.label,
    };
  }
  if (activeDocumentField) {
    return {
      workspace: options.workspacePreset,
      activityKind: options.documentEditingMode === "source" ? "source_field" : "write_field",
      threadId: "",
      fieldLabel: activeDocumentField.label,
    };
  }
  return {
    workspace: options.workspacePreset,
    activityKind: "entry",
    threadId: "",
    fieldLabel: "",
  };
}
