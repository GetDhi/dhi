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

export interface NewsletterIssue {
  id: string;
  space_id: string;
  subject: string;
  body_html: string;
  body_text: string;
  source_entry_id?: string;
  created_by: string;
  recipient_count: number;
  sent_at?: string;
  created_at: string;
  updated_at: string;
}

export const communicationsApi = {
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
    },
  ) =>
    api.post<{ issue: NewsletterIssue }>(
      `/spaces/${space}/newsletter/issues`,
      data,
    ),
};
