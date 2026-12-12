import { api } from "./client";

import type { CollectionField } from "./spaces";

export interface FormDefinition {
  collection_name: string;
  collection_label: string;
  enabled: boolean;
  managed: boolean;
  success_message: string;
  redirect_url: string;
  email_notifications: boolean;
  notify_emails: string[];
  captcha_enabled: boolean;
  captcha_provider: string;
  captcha_site_key: string;
  captcha_secret_set: boolean;
  fields: CollectionField[];
  submission_counts: {
    all: number;
    new: number;
    reviewed: number;
    spam: number;
  };
}

export interface FormSubmission {
  id: string;
  form_name: string;
  form_label: string;
  data: Record<string, unknown>;
  status: "new" | "reviewed" | "spam";
  submitted_at: string;
  ip: string;
}

export const formsApi = {
  list: (space: string) =>
    api.get<{ forms: FormDefinition[] }>(`/spaces/${space}/forms`),

  create: (
    space: string,
    data: { collection_name: string; collection_label: string },
  ) => api.post<{ form: FormDefinition }>(`/spaces/${space}/forms`, data),

  updateConfig: (
    space: string,
    collection: string,
    data: {
      enabled: boolean;
      success_message: string;
      redirect_url: string;
      email_notifications: boolean;
      notify_emails: string[];
      captcha_enabled: boolean;
      captcha_provider: string;
      captcha_site_key: string;
      captcha_secret_key: string;
    },
  ) => api.put<{ form: FormDefinition }>(`/spaces/${space}/forms/${collection}`, data),

  updateSchema: (
    space: string,
    collection: string,
    data: { label: string; fields: CollectionField[] },
  ) => api.put<{ form: FormDefinition }>(`/spaces/${space}/forms/${collection}/schema`, data),

  listSubmissions: (
    space: string,
    params: { status?: string; form?: string; page?: number; limit?: number } = {},
  ) => {
    const qs = new URLSearchParams();
    if (params.status && params.status !== "all") qs.set("status", params.status);
    if (params.form?.trim()) qs.set("form", params.form.trim());
    if (params.page) qs.set("page", String(params.page));
    if (params.limit) qs.set("limit", String(params.limit));
    const query = qs.toString();
    return api.get<{ submissions: FormSubmission[]; total: number; page: number; limit: number }>(
      `/spaces/${space}/form-submissions${query ? `?${query}` : ""}`,
    );
  },

  updateSubmissionStatus: (
    space: string,
    entryId: string,
    status: "reviewed" | "spam",
  ) =>
    api.patch<{ submission: FormSubmission }>(
      `/spaces/${space}/form-submissions/${entryId}`,
      { status },
    ),

  deleteSubmission: (space: string, entryId: string) =>
    api.delete<void>(`/spaces/${space}/form-submissions/${entryId}`),
};
