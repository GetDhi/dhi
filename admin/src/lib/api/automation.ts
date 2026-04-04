import { api } from "./client";

export interface Webhook {
  id: string;
  space_id: string;
  name: string;
  url: string;
  events: string[];
  secret?: string;
  headers: Record<string, unknown>;
  enabled: boolean;
  retry_count: number;
  last_triggered?: string;
  last_status: string;
  created_at: string;
  updated_at: string;
}

export interface WebhookLog {
  id: string;
  webhook_id: string;
  event: string;
  status: string;
  response_code: number;
  response_body: string;
  duration_ms: number;
  created_at: string;
}

export interface FlowStep {
  type: string;
  label: string;
  config: Record<string, unknown>;
  conditions?: FlowCondition[];
}

export interface FlowCondition {
  field: string;
  operator: string;
  value: unknown;
}

export interface Flow {
  id: string;
  space_id: string;
  name: string;
  trigger_type: string;
  trigger_config: Record<string, unknown>;
  steps: FlowStep[];
  enabled: boolean;
  last_run?: string;
  run_count: number;
  next_run_at?: string;
  created_at: string;
  updated_at: string;
}

export interface FlowRun {
  id: string;
  flow_id: string;
  space_id: string;
  status: string;
  trigger_data: Record<string, unknown>;
  steps_log: Record<string, unknown>[];
  error: string;
  started_at: string;
  completed_at?: string;
}

export interface AuditLog {
  id: string;
  space_id: string;
  actor_id: string;
  action: string;
  resource_type: string;
  resource_id: string;
  details: Record<string, unknown>;
  created_at: string;
}

// Known event types used across the backend
export const WEBHOOK_EVENTS = [
  "entry.created",
  "entry.updated",
  "entry.deleted",
  "entry.published",
  "comment.created",
  "comment.approved",
  "subscriber.added",
  "webhook.tested",
] as const;

// Known trigger types for flows
export const FLOW_TRIGGER_TYPES = [
  { value: "event", label: "Event", description: "Triggered by a system event" },
  { value: "schedule", label: "Schedule", description: "Runs on a schedule (cron)" },
  { value: "manual", label: "Manual", description: "Triggered manually" },
] as const;

// Known action types for flow steps
export const FLOW_ACTION_TYPES = [
  { value: "webhook", label: "Send Webhook", description: "POST to a URL" },
  { value: "email", label: "Send Email", description: "Send an email notification" },
  { value: "update_entry", label: "Update Entry", description: "Modify an entry field" },
  { value: "create_entry", label: "Create Entry", description: "Create a new entry" },
  { value: "log", label: "Log Message", description: "Write to the audit log" },
] as const;

export const automationApi = {
  // Webhooks
  listWebhooks: (space: string) =>
    api.get<{ webhooks: Webhook[] }>(`/spaces/${space}/webhooks`),

  createWebhook: (
    space: string,
    data: {
      name: string;
      url: string;
      events: string[];
      secret: string;
      headers?: Record<string, unknown>;
      enabled: boolean;
      retry_count?: number;
    },
  ) => api.post<{ webhook: Webhook }>(`/spaces/${space}/webhooks`, data),

  listWebhookLogs: (space: string, webhookId: string) =>
    api.get<{ logs: WebhookLog[] }>(
      `/spaces/${space}/webhooks/${webhookId}/logs`,
    ),

  testWebhook: (space: string, webhookId: string) =>
    api.post<{ status: string }>(
      `/spaces/${space}/webhooks/${webhookId}/test`,
    ),

  // Flows
  listFlows: (space: string) =>
    api.get<{ flows: Flow[] }>(`/spaces/${space}/flows`),

  createFlow: (
    space: string,
    data: {
      name: string;
      trigger_type: string;
      trigger_config: Record<string, unknown>;
      steps: FlowStep[];
      enabled: boolean;
    },
  ) => api.post<{ flow: Flow }>(`/spaces/${space}/flows`, data),

  listFlowRuns: (space: string, flowId: string) =>
    api.get<{ runs: FlowRun[] }>(`/spaces/${space}/flows/${flowId}/runs`),

  // Audit Logs
  listAuditLogs: (space: string) =>
    api.get<{ logs: AuditLog[] }>(`/spaces/${space}/audit-logs`),
};
