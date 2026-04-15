import type { DocumentSessionState } from "$lib/api/collaboration";
import type { Entry } from "$lib/api/content";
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
