import { api } from "./client";
import type { CollaborationSettings } from "./spaces";

export interface PresenceUser {
  id: string;
  name: string;
  email: string;
  status: "online" | "idle" | "editing";
  workspace?: string;
  activity_kind?: string;
  location: string;
  location_label: string;
  collection?: string;
  entry_id?: string;
  field_name?: string;
  locale?: string;
  document_session?: string;
  thread_id?: string;
  last_seen: string;
}

export interface DocumentSession {
  key: string;
  collection?: string;
  entry_id?: string;
  entry_label?: string;
  field_name?: string;
  locale?: string;
  workspace?: string;
  activity_kind?: string;
  shared: boolean;
  participant_count: number;
  last_seen: string;
  users: PresenceUser[];
}

export interface DocumentSessionStateNotice {
  key: string;
  collection_name: string;
  entry_id: string;
  field_name: string;
  locale?: string;
  shared: boolean;
  version: number;
  updated_by?: string;
  updated_by_name?: string;
  updated_at: string;
}

export interface DocumentStateCollectionSummary {
  collection_name: string;
  count: number;
}

export interface DocumentStateSummary {
  persisted_count: number;
  collections: DocumentStateCollectionSummary[];
  recent: DocumentSessionStateNotice[];
}

export interface DocumentRealtimeSessionHealth {
  session_key: string;
  collection_name?: string;
  entry_id?: string;
  field_name?: string;
  locale?: string;
  shared: boolean;
  participant_count: number;
  last_seen: string;
  checkpoint_last_seq?: number;
  checkpoint_updated_at?: string;
  health_status: "pending" | "healthy" | "stale" | "degraded";
  health_message?: string;
}

export interface DocumentRealtimeSummary {
  active_count: number;
  healthy_count: number;
  pending_count: number;
  stale_count: number;
  degraded_count: number;
  sessions: DocumentRealtimeSessionHealth[];
}

export interface DocumentSessionState extends DocumentSessionStateNotice {
  document: unknown;
  created_at: string;
}

export interface EntryLease {
  space_id: string;
  collection_name: string;
  entry_id: string;
  entry_title: string;
  slug?: string;
  user_id: string;
  user_name: string;
  user_email: string;
  session_id: string;
  acquired_at: string;
  renewed_at: string;
  expires_at: string;
  is_current?: boolean;
  locked_by?: string;
  locked_at?: string;
}

export interface ActivityItem {
  id: string;
  user: string;
  action: string;
  target: string;
  target_path?: string;
  timestamp: string;
  type: "create" | "update" | "delete" | "publish";
}

export interface CollaborationSnapshot {
  users: PresenceUser[];
  document_sessions: DocumentSession[];
  document_states: DocumentStateSummary;
  document_realtime: DocumentRealtimeSummary;
  leases: EntryLease[];
  activity: ActivityItem[];
  settings: CollaborationSettings;
  connection: string;
}

export interface RealtimeEvent {
  type: string;
  space_id: string;
  entry_id?: string;
  occurred_at: string;
  actor?: {
    user_id: string;
    name: string;
    email: string;
  };
  payload?: Record<string, unknown>;
}

export interface SaveConflictError {
  expected_version: number;
  current_version: number;
  updated_by: string;
  updated_at: string;
  lease?: EntryLease;
}

export const collaborationApi = {
  snapshot: (space: string) =>
    api.get<{ snapshot: CollaborationSnapshot }>(`/spaces/${space}/collaboration`),

  getSettings: (space: string) =>
    api.get<{ settings: CollaborationSettings }>(`/spaces/${space}/collaboration/settings`),

  updateSettings: (space: string, settings: CollaborationSettings) =>
    api.put<{ settings: CollaborationSettings }>(`/spaces/${space}/collaboration/settings`, { settings }),

  getLease: (space: string, collection: string, entryId: string) =>
    api.get<{ lease: EntryLease | null }>(`/spaces/${space}/collaboration/entries/${collection}/${entryId}/lease`),

  acquireLease: (space: string, collection: string, entryId: string, force = false) =>
    api.post<{ lease: EntryLease }>(`/spaces/${space}/collaboration/entries/${collection}/${entryId}/lease`, { force }),

  renewLease: (space: string, collection: string, entryId: string) =>
    api.post<{ lease: EntryLease }>(`/spaces/${space}/collaboration/entries/${collection}/${entryId}/lease/renew`),

  releaseLease: (space: string, collection: string, entryId: string) =>
    api.delete<{ status: string }>(`/spaces/${space}/collaboration/entries/${collection}/${entryId}/lease`),

  getDocumentSession: (space: string, collection: string, entryId: string, fieldName: string, locale?: string) =>
    api.get<{ state: DocumentSessionState | null }>(
      `/spaces/${space}/collaboration/document-sessions/${collection}/${entryId}/${encodeURIComponent(fieldName)}${locale ? `?locale=${encodeURIComponent(locale)}` : ""}`,
    ),

  saveDocumentSession: (
    space: string,
    collection: string,
    entryId: string,
    fieldName: string,
    document: unknown,
    locale?: string,
  ) =>
    api.put<{ state: DocumentSessionState }>(
      `/spaces/${space}/collaboration/document-sessions/${collection}/${entryId}/${encodeURIComponent(fieldName)}${locale ? `?locale=${encodeURIComponent(locale)}` : ""}`,
      { document },
    ),
};
