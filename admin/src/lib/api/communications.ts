import { api } from "./client";

export interface Comment {
  id: string;
  space_id: string;
  entry_id: string;
  parent_id?: string;
  author_name: string;
  author_email: string;
  body: string;
  status: "pending" | "approved" | "rejected";
  approved_at?: string;
  created_at: string;
  updated_at: string;
  replies?: Comment[];
}

export interface ModerationComment extends Comment {
  parent_author_name?: string;
  parent_body?: string;
  collection: string;
  collection_label: string;
  entry_slug: string;
  entry_title: string;
  replies?: ModerationComment[];
}

export interface Subscriber {
  id: string;
  space_id: string;
  email: string;
  name: string;
  status: "active" | "unsubscribed";
  metadata?: Record<string, unknown>;
  subscribed_at: string;
  unsubscribed_at?: string;
}

export interface ImportSubscribersResult {
  total_rows: number;
  imported: number;
  updated: number;
  reactivated: number;
  skipped: number;
  welcome_failed: number;
  errors?: Array<{
    row: number;
    email?: string;
    error: string;
  }>;
}

export interface NewsletterIssue {
  id: string;
  space_id: string;
  subject: string;
  body_html: string;
  body_text: string;
  source_entry_id?: string;
  created_by: string;
  recipient_count: number;
  scheduled_at?: string;
  sent_at?: string;
  created_at: string;
  updated_at: string;
  delivery: {
    total: number;
    sent: number;
    failed: number;
    pending: number;
  };
}

export interface NewsletterDelivery {
  id: string;
  email: string;
  status: "sent" | "failed";
  error?: string;
  sent_at?: string;
}

export const communicationsApi = {
  listModerationComments: (
    space: string,
    params: { status?: string; search?: string; page?: number; limit?: number } = {},
  ) => {
    const qs = new URLSearchParams();
    if (params.status && params.status !== "all") qs.set("status", params.status);
    if (params.search?.trim()) qs.set("search", params.search.trim());
    if (params.page) qs.set("page", String(params.page));
    if (params.limit) qs.set("limit", String(params.limit));
    const query = qs.toString();
    return api.get<{ comments: ModerationComment[]; total: number; page: number; limit: number; counts: { all: number; pending: number; approved: number; rejected: number } }>(
      `/spaces/${space}/comments${query ? `?${query}` : ""}`,
    );
  },

  bulkModerateComments: (space: string, ids: string[], status: "approved" | "rejected") =>
    api.post<{ comments: Comment[]; updated: number }>(`/spaces/${space}/comments/moderate`, { ids, status }),

  // Comments — scoped to collection + entry
  listComments: (space: string, collection: string, entry: string) =>
    api.get<{ comments: Comment[] }>(
      `/spaces/${space}/comments/${collection}/${entry}`,
    ),

  moderateComment: (space: string, commentId: string, status: string) =>
    api.patch<{ comment: Comment }>(`/spaces/${space}/comments/${commentId}`, {
      status,
    }),

  // Subscribers
  listSubscribers: (space: string) =>
    api.get<{ subscribers: Subscriber[] }>(`/spaces/${space}/subscribers`),

  importSubscribers: (
    space: string,
    data: { csv: string; send_welcome?: boolean },
  ) =>
    api.post<{ result: ImportSubscribersResult }>(
      `/spaces/${space}/subscribers/import`,
      data,
    ),

  // Newsletter
  listIssues: (space: string) =>
    api.get<{ issues: NewsletterIssue[] }>(
      `/spaces/${space}/newsletter/issues`,
    ),

  sendNewsletter: (
    space: string,
    data: {
      subject: string;
      body_html: string;
      body_text: string;
      source_entry_id?: string;
      scheduled_at?: string;
    },
  ) =>
    api.post<{ issue: NewsletterIssue }>(
      `/spaces/${space}/newsletter/issues`,
      data,
    ),

  listIssueDeliveries: (space: string, issue: string) =>
    api.get<{ issue: NewsletterIssue; deliveries: NewsletterDelivery[] }>(
      `/spaces/${space}/newsletter/issues/${issue}/deliveries`,
    ),
};
