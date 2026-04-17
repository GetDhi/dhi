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
  slug: string;
  created_by: string;
  updated_by: string;
  current_version: number;
  comment_mode: "inherit" | "disabled" | "open" | "closed";
  scheduled_at: string | null;
  published_at: string | null;
  contribution_state?: EntryContributionState;
  review_state?: EntryReviewState;
  workflow_governance?: EntryWorkflowGovernance;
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
  contribution_state?: EntryContributionState["status"] | "all";
  review_state?: EntryReviewState["status"] | "all";
  review_assignee?: string;
  review_queue?: "all" | "needs_my_approval" | "requested_by_me" | "awaiting_other_approvals" | "blocked_by_open_threads" | "pending_suggestions" | "applied_suggestions" | "needs_my_changes" | "ready_to_publish" | "overdue_review" | "escalated_review";
  contribution_queue?: "all" | "needs_triage" | "submitted_by_me" | "rejected_for_me" | "stale_triage" | "escalated_triage";
  editing_queue?: "all" | "active" | "editing_by_me" | "locked_by_others" | "shared_drafts" | "recovery_recommended";
  translation_queue?: "all" | "missing_locales" | "unpublished_translations" | "fully_translated";
  sort?: string;
  order?: "asc" | "desc";
  search?: string;
  locale?: string;
  fieldFilters?: Record<string, string>;
}

function buildQuery(params: ListEntriesParams): string {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.limit) qs.set("limit", String(params.limit));
  if (params.status) qs.set("status", params.status);
  if (params.contribution_state && params.contribution_state !== "all") qs.set("contribution_state", params.contribution_state);
  if (params.review_state && params.review_state !== "all") qs.set("review_state", params.review_state);
  if (params.review_assignee && params.review_assignee !== "all") qs.set("review_assignee", params.review_assignee);
  if (params.review_queue && params.review_queue !== "all") qs.set("review_queue", params.review_queue);
  if (params.contribution_queue && params.contribution_queue !== "all") qs.set("contribution_queue", params.contribution_queue);
  if (params.editing_queue && params.editing_queue !== "all") qs.set("editing_queue", params.editing_queue);
  if (params.translation_queue && params.translation_queue !== "all") qs.set("translation_queue", params.translation_queue);
  if (params.sort) qs.set("sort", params.sort);
  if (params.order) qs.set("order", params.order);
  if (params.search) qs.set("search", params.search);
  if (params.locale) qs.set("locale", params.locale);
  for (const [field, value] of Object.entries(params.fieldFilters ?? {})) {
    if (value.trim() !== "") {
      qs.set(`filter[${field}]`, value);
    }
  }
  const str = qs.toString();
  return str ? `?${str}` : "";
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

export interface ReviewThreadMessage {
  id: string;
  thread_id: string;
  user_id: string;
  user_name: string;
  body: string;
  created_at: string;
  updated_at: string;
}

export interface ReviewThreadAnchor {
  kind: "text_selection";
  from: number;
  to: number;
  quote: string;
}

export interface ReviewThread {
  id: string;
  space_id: string;
  collection_id: string;
  entry_id: string;
  field_name?: string;
  locale?: string;
  anchor?: ReviewThreadAnchor;
  suggested_text?: string;
  suggestion_applied_by?: string;
  suggestion_applied_by_name?: string;
  suggestion_applied_at?: string;
  status: "open" | "resolved";
  created_by: string;
  created_by_name: string;
  resolved_by?: string;
  resolved_by_name?: string;
  resolved_at?: string;
  created_at: string;
  updated_at: string;
  messages: ReviewThreadMessage[];
}

export interface EntryContributionState {
  entry_id: string;
  space_id: string;
  collection_id: string;
  status: "proposed" | "accepted" | "rejected";
  merge?: ContributionMergeSummary;
  decisions?: ContributionDecision[];
  submitted_by?: string;
  submitted_by_name?: string;
  submitted_at?: string;
  decided_by?: string;
  decided_by_name?: string;
  decided_at?: string;
  decision_note?: string;
  updated_at: string;
}

export interface ContributionDecision {
  id: string;
  entry_id: string;
  space_id: string;
  collection_id: string;
  actor_user_id: string;
  actor_name?: string;
  from_status?: string;
  to_status: EntryContributionState["status"];
  merge?: ContributionMergeSummary;
  note?: string;
  created_at: string;
}

export interface ContributionMergeSummary {
  mode?: "full" | "partial";
  field_names?: string[];
  baseline_kind?: "live" | "previous_version" | "empty" | string;
  baseline_version?: number;
}

export interface WorkflowAgingSummary {
  kind: "review" | "contribution";
  status: "on_track" | "due_soon" | "overdue" | "escalated";
  age_hours: number;
  started_at?: string;
  due_at?: string;
  escalates_at?: string;
  message?: string;
}

export interface EntryWorkflowGovernance {
  highest_status: "idle" | "on_track" | "due_soon" | "overdue" | "escalated";
  needs_attention: boolean;
  review_aging?: WorkflowAgingSummary;
  contribution_aging?: WorkflowAgingSummary;
}

export interface ReviewParticipant {
  user_id: string;
  email: string;
  name: string;
  role: string;
  can_review: boolean;
  can_approve: boolean;
  is_current: boolean;
}

export interface ReviewAssignee extends ReviewParticipant {
  assigned_at: string;
  assigned_by?: string;
  assigned_by_name?: string;
}

export interface ReviewApproval {
  user_id: string;
  email: string;
  name: string;
  role: string;
  is_current: boolean;
  approved_at: string;
}

export interface ReviewThreadTargetSummary {
  thread_id?: string;
  field_name?: string;
  locale?: string;
  count: number;
  anchored_count?: number;
  suggested_count?: number;
  applied_suggestion_count?: number;
  anchor_quote?: string;
  anchor_from?: number;
  anchor_to?: number;
}

export interface ReviewDecision {
  id: string;
  entry_id: string;
  space_id: string;
  collection_id: string;
  actor_user_id: string;
  actor_name?: string;
  from_status?: string;
  to_status: EntryReviewState["status"];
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

export interface EntryReviewState {
  entry_id: string;
  space_id: string;
  collection_id: string;
  status: "drafting" | "in_review" | "approved" | "changes_requested";
  open_thread_count: number;
  open_thread_targets: ReviewThreadTargetSummary[];
  approval_count: number;
  required_approvals: number;
  current_user_approved: boolean;
  approvals: ReviewApproval[];
  decisions?: ReviewDecision[];
  assignees: ReviewAssignee[];
  requested_by?: string;
  requested_by_name?: string;
  requested_at?: string;
  approved_by?: string;
  approved_by_name?: string;
  approved_at?: string;
  updated_at: string;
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

  getContributionState: (space: string, collection: string, entryId: string) =>
    api.get<{ contribution_state: EntryContributionState }>(
      `/spaces/${space}/content/${collection}/${entryId}/contribution-state`,
    ),

  updateContributionState: (
    space: string,
    collection: string,
    entryId: string,
    data: { status: EntryContributionState["status"]; note?: string; merge_fields?: string[] },
  ) =>
    api.patch<{ entry?: Entry; contribution_state: EntryContributionState }>(
      `/spaces/${space}/content/${collection}/${entryId}/contribution-state`,
      data,
    ),

  getReviewState: (space: string, collection: string, entryId: string) =>
    api.get<{ review_state: EntryReviewState }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-state`,
    ),

  updateReviewState: (
    space: string,
    collection: string,
    entryId: string,
    data: { status: EntryReviewState["status"]; note?: string },
  ) =>
    api.patch<{ review_state: EntryReviewState }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-state`,
      data,
    ),

  listReviewParticipants: (space: string, collection: string) =>
    api.get<{ reviewers: ReviewParticipant[] }>(
      `/spaces/${space}/content/${collection}/reviewers`,
    ),

  updateReviewAssignees: (
    space: string,
    collection: string,
    entryId: string,
    data: { user_ids: string[] },
  ) =>
    api.put<{ assignees: ReviewAssignee[]; review_state: EntryReviewState }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-assignees`,
      data,
    ),

  listReviewThreads: (space: string, collection: string, entryId: string) =>
    api.get<{ threads: ReviewThread[] }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-threads`,
    ),

  createReviewThread: (
    space: string,
    collection: string,
    entryId: string,
    data: {
      field_name?: string;
      locale?: string;
      anchor?: ReviewThreadAnchor;
      suggested_text?: string;
      body: string;
    },
  ) =>
    api.post<{ thread: ReviewThread }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-threads`,
      data,
    ),

  addReviewThreadMessage: (
    space: string,
    collection: string,
    entryId: string,
    threadId: string,
    data: { body: string },
  ) =>
    api.post<{ thread: ReviewThread }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-threads/${threadId}/messages`,
      data,
    ),

  updateReviewThread: (
    space: string,
    collection: string,
    entryId: string,
    threadId: string,
    data: { status?: "open" | "resolved"; suggestion_applied?: boolean },
  ) =>
    api.patch<{ thread: ReviewThread }>(
      `/spaces/${space}/content/${collection}/${entryId}/review-threads/${threadId}`,
      data,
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
