import { api } from "./client";

export interface TranslationInfo {
  entry_id: string;
  locale: string;
  status: string;
  slug?: string;
}

export interface EntryRelationDisplayItem {
  entry_id: string;
  label: string;
  slug?: string;
  status?: string;
  missing?: boolean;
}

export interface Entry {
  id: string;
  space_id: string;
  collection_id: string;
  collection: string;
  translation_key: string;
  data: Record<string, unknown>;
  status: string;
  locale: string;
  default_locale: string;
  source_locale?: string;
  slug: string;
  created_by: string;
  updated_by: string;
  current_version: number;
  comment_mode: "inherit" | "disabled" | "open" | "closed";
  scheduled_at: string | null;
  published_at: string | null;
  editing_state?: EntryEditingState;
  document_collaboration?: EntryDocumentCollaboration;
  created_at: string;
  updated_at: string;
  translations?: TranslationInfo[];
  missing_locales?: string[];
  relation_display?: Record<string, EntryRelationDisplayItem[]>;
}

export interface EntryDocumentCollabField {
  field_name: string;
  session_key: string;
  localizable: boolean;
  locale?: string;
  has_active_session?: boolean;
  participant_count?: number;
  last_activity_at?: string;
  checkpoint_last_seq?: number;
  checkpoint_updated_at?: string;
  health_status?: "idle" | "pending" | "healthy" | "stale" | "degraded" | "disabled";
  health_message?: string;
  persisted_state_version?: number;
  persisted_state_updated_at?: string;
  recovery_available?: boolean;
  recovery_recommended?: boolean;
  recovery_message?: string;
}

export interface EntryDocumentCollabSession {
  key: string;
  field_name: string;
  locale?: string;
  workspace?: string;
  activity_kind?: string;
  shared: boolean;
  participant_count: number;
  last_seen: string;
}

export interface EntryDocumentCollabState {
  key: string;
  field_name: string;
  locale?: string;
  shared: boolean;
  version: number;
  updated_by?: string;
  updated_by_name?: string;
  updated_at: string;
  diverged_from_entry: boolean;
}

export interface EntryDocumentCollaboration {
  enabled: boolean;
  realtime_enabled: boolean;
  presence_enabled: boolean;
  crdt_enabled?: boolean;
  fallback_available?: boolean;
  transport?: string;
  runtime_status?: "active" | "disabled" | "degraded";
  supported_modes: string[];
  document_fields: EntryDocumentCollabField[];
  active_session_count: number;
  shared_session_count: number;
  persisted_state_count: number;
  diverged_field_count: number;
  healthy_field_count: number;
  pending_field_count: number;
  stale_field_count: number;
  degraded_field_count: number;
  field_sessions: EntryDocumentCollabSession[];
  field_states: EntryDocumentCollabState[];
}

export interface EntryListResponse {
  entries: Entry[];
  total: number;
  page: number;
  limit: number;
  active_locale: string;
  default_locale: string;
}

export interface ListEntriesParams {
  page?: number;
  limit?: number;
  status?: string;
  editing_queue?: "all" | "active" | "editing_by_me" | "locked_by_others";
  translation_queue?: "all" | "missing_locales" | "unpublished_translations" | "fully_translated";
  proposal_filter?: "all" | "needs_review" | "open" | "in_progress" | "sent_back" | "merged" | "no_open";
  sort?: string;
  order?: "asc" | "desc";
  search?: string;
  locale?: string;
  fieldFilters?: Record<string, string>;
  fieldFilterOperators?: Record<string, string>;
}

function buildQuery(params: ListEntriesParams): string {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.limit) qs.set("limit", String(params.limit));
  if (params.status) qs.set("status", params.status);
  if (params.editing_queue && params.editing_queue !== "all") qs.set("editing_queue", params.editing_queue);
  if (params.translation_queue && params.translation_queue !== "all") qs.set("translation_queue", params.translation_queue);
  if (params.proposal_filter && params.proposal_filter !== "all") qs.set("proposal_filter", params.proposal_filter);
  if (params.sort) qs.set("sort", params.sort);
  if (params.order) qs.set("order", params.order);
  if (params.search) qs.set("search", params.search);
  if (params.locale) qs.set("locale", params.locale);
  for (const [field, value] of Object.entries(params.fieldFilters ?? {})) {
    if (value.trim() !== "") {
      qs.set(`filter[${field}]`, value);
      const operator = params.fieldFilterOperators?.[field];
      if (operator) {
        qs.set(`filter_op[${field}]`, operator);
      }
    }
  }
  const str = qs.toString();
  return str ? `?${str}` : "";
}

function proposalPath(collection: string, entryId: string, proposalId = ""): string {
  const target = entryId
    ? `/content/${collection}/${entryId}/proposals`
    : `/content/${collection}/proposals/by-id`;
  return proposalId ? `${target}/${proposalId}` : target;
}

export interface EntryVersion {
  id: string;
  entry_id: string;
  version: number;
  translation_key: string;
  data: Record<string, unknown>;
  status: string;
  locale: string;
  slug: string;
  comment_mode: "inherit" | "disabled" | "open" | "closed";
  scheduled_at: string | null;
  published_at: string | null;
  created_by: string;
  created_at: string;
}

export interface EntryDiff {
  left_version: number;
  right_version: number;
  added: Record<string, unknown>;
  removed: Record<string, unknown>;
  modified: Record<string, [unknown, unknown]>;
  status?: [string, string];
  locale?: [string, string];
  slug?: [string, string];
  comment_mode?: [string, string];
  scheduled_at?: [string | null, string | null];
  published_at?: [string | null, string | null];
}

export type EntryProposalStatus = "not_submitted" | "submitted" | "merged" | "rejected";
export type EntryProposalReviewState = "ready" | "needs_rebase" | "has_conflicts";

export interface EntryProposalBlockConflict {
  id?: string;
  type: string;
  base_path?: string;
  main_path?: string;
  proposal_path?: string;
  message: string;
}

export interface EntryProposalConflict {
  field: string;
  type: "field" | "document" | string;
  message: string;
  blocks?: EntryProposalBlockConflict[];
}

export interface EntryProposalConflictResolution {
  field: string;
  choice: "current" | "proposal" | "custom";
  value?: unknown;
}

export interface EntryProposal {
  id: string;
  space_id: string;
  collection_id: string;
  collection: string;
  entry_id: string;
  target_type: "existing_entry" | "new_entry";
  title: string;
  note: string;
  status: EntryProposalStatus;
  proposed_status: string;
  proposed_locale: string;
  proposed_scheduled_at?: string | null;
  proposed_comment_mode: "inherit" | "disabled" | "open" | "closed";
  data: Record<string, unknown>;
  base_data?: Record<string, unknown>;
  base_entry_version: number;
  base_entry_updated_at: string;
  current_entry_version: number;
  review_state: EntryProposalReviewState;
  conflicts?: EntryProposalConflict[];
  outdated: boolean;
  created_by?: string;
  created_by_name?: string;
  submitted_by?: string;
  submitted_at?: string;
  decided_by?: string;
  decided_at?: string;
  rejection_reason?: string;
  merged_entry_version?: number;
  created_at: string;
  updated_at: string;
}

export interface EntryProposalEvent {
  id: string;
  proposal_id: string;
  entry_id: string;
  space_id: string;
  collection_id: string;
  actor_user_id?: string;
  actor_name?: string;
  from_status?: EntryProposalStatus;
  to_status: EntryProposalStatus;
  note?: string;
  created_at: string;
}


export interface EntryEditingState {
  entry_id: string;
  active: boolean;
  current_user: boolean;
  blocked_by_other: boolean;
  user_id?: string;
  user_name?: string;
  user_email?: string;
  acquired_at?: string;
  renewed_at?: string;
  expires_at?: string;
}


export interface SearchResult {
  id: string;
  collection: string;
  collection_label: string;
  status: string;
  locale: string;
  slug?: string;
  title: string;
  excerpt: string;
  updated_at: string;
}

export const contentApi = {
  search: (space: string, query: string, limit = 25) =>
    api.get<{ results: SearchResult[] }>(
      `/spaces/${space}/search?q=${encodeURIComponent(query)}&limit=${limit}`,
    ),

  list: (space: string, collection: string, params: ListEntriesParams = {}) =>
    api.get<EntryListResponse>(
      `/spaces/${space}/content/${collection}${buildQuery(params)}`,
    ),

  get: (space: string, collection: string, entryId: string) =>
    api.get<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/${entryId}`,
    ),

  create: (
    space: string,
    collection: string,
    data: {
      data: Record<string, unknown>;
      status?: string;
      locale?: string;
      comment_mode?: "inherit" | "disabled" | "open" | "closed";
      scheduled_at?: string | null;
    },
  ) =>
    api.post<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}`,
      data,
    ),

  update: (
    space: string,
    collection: string,
    entryId: string,
    data: {
      data: Record<string, unknown>;
      status?: string;
      locale?: string;
      comment_mode?: "inherit" | "disabled" | "open" | "closed";
      scheduled_at?: string | null;
      expected_version?: number;
    },
  ) =>
    api.put<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/${entryId}`,
      data,
    ),

  patch: (
    space: string,
    collection: string,
    entryId: string,
    data: Partial<{
      data: Record<string, unknown>;
      status: string;
      comment_mode: "inherit" | "disabled" | "open" | "closed";
      scheduled_at: string | null;
      expected_version: number;
    }>,
  ) =>
    api.patch<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/${entryId}`,
      data,
    ),

  delete: (space: string, collection: string, entryId: string) =>
    api.delete<void>(
      `/spaces/${space}/content/${collection}/${entryId}`,
    ),

  // Versioning
  listVersions: (space: string, collection: string, entryId: string) =>
    api.get<{ versions: EntryVersion[] }>(
      `/spaces/${space}/content/${collection}/${entryId}/versions`,
    ),

  getVersion: (
    space: string,
    collection: string,
    entryId: string,
    version: number,
  ) =>
    api.get<{ version: EntryVersion }>(
      `/spaces/${space}/content/${collection}/${entryId}/versions/${version}`,
    ),

  getLiveVersion: (
    space: string,
    collection: string,
    entryId: string,
  ) =>
    api.get<{ version: EntryVersion }>(
      `/spaces/${space}/content/${collection}/${entryId}/versions/live`,
    ),

  diffVersions: (
    space: string,
    collection: string,
    entryId: string,
    left: number,
    right: number,
  ) =>
    api
      .get<{ diff: EntryDiff }>(
        `/spaces/${space}/content/${collection}/${entryId}/versions/${left}/diff/${right}`,
      )
      .then((res) => res.diff),

  restoreVersion: (
    space: string,
    collection: string,
    entryId: string,
    version: number,
    expectedVersion?: number,
    ) =>
    api.post<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/${entryId}/versions/${version}/restore`,
      expectedVersion ? { expected_version: expectedVersion } : undefined,
    ),

  // Proposals
  listCollectionProposals: (
    space: string,
    collection: string,
    status?: EntryProposalStatus,
  ) =>
    api.get<{ proposals: EntryProposal[] }>(
      `/spaces/${space}/content/${collection}/proposals${status ? `?status=${status}` : ""}`,
    ),

  listEntryProposals: (
    space: string,
    collection: string,
    entryId: string,
    status?: EntryProposalStatus,
  ) =>
    api.get<{ proposals: EntryProposal[] }>(
      `/spaces/${space}/content/${collection}/${entryId}/proposals${status ? `?status=${status}` : ""}`,
    ),

  getProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.get<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}`,
    ),

  createProposal: (
    space: string,
    collection: string,
    entryId: string,
    data: {
      title: string;
      note?: string;
      data?: Record<string, unknown>;
    },
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}/content/${collection}/${entryId}/proposals`,
      data,
    ),

  createEntryProposal: (
    space: string,
    collection: string,
    data: {
      title: string;
      note?: string;
      data?: Record<string, unknown>;
      status?: string;
      locale?: string;
      scheduled_at?: string | null;
      comment_mode?: "inherit" | "disabled" | "open" | "closed";
    },
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}/content/${collection}/proposals`,
      data,
    ),

  updateProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
    data: Partial<{
      title: string;
      note: string;
      data: Record<string, unknown>;
      status: string;
      locale: string;
      scheduled_at: string | null;
      comment_mode: "inherit" | "disabled" | "open" | "closed";
    }>,
  ) =>
    api.patch<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}`,
      data,
    ),

  diffProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api
      .get<{ diff: EntryDiff }>(
        `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/diff`,
      )
      .then((res) => res.diff),

  listProposalEvents: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.get<{ events: EntryProposalEvent[] }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/events`,
    ),

  submitProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/submit`,
    ),

  mergeProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.post<{ proposal: EntryProposal; entry: Entry }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/merge`,
    ),

  rebaseProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/rebase`,
    ),

  resolveProposalConflicts: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
    resolutions: EntryProposalConflictResolution[],
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/conflicts/resolve`,
      { resolutions },
    ),

  rejectProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
    reason?: string,
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/reject`,
      reason ? { reason } : undefined,
    ),

  reopenProposal: (
    space: string,
    collection: string,
    entryId: string,
    proposalId: string,
  ) =>
    api.post<{ proposal: EntryProposal }>(
      `/spaces/${space}${proposalPath(collection, entryId, proposalId)}/reopen`,
    ),

  // Scheduling
  schedule: (
    space: string,
    collection: string,
    entryId: string,
    scheduledAt: string,
    expectedVersion?: number,
  ) =>
    api.post<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/${entryId}/schedule`,
      { scheduled_at: scheduledAt, expected_version: expectedVersion },
    ),

  // Translations
  listTranslations: (
    space: string,
    collection: string,
    entryId: string,
  ) =>
    api.get<{ translations: TranslationInfo[] }>(
      `/spaces/${space}/content/${collection}/${entryId}/translations`,
    ),

  createTranslation: (
    space: string,
    collection: string,
    data: {
      source_entry_id: string;
      locale: string;
      status?: string;
    },
  ) =>
    api.post<{ entry: Entry }>(
      `/spaces/${space}/content/${collection}/translations`,
      data,
    ),
};
