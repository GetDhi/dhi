import { api } from "./client";
import type { ExtensionSettingField } from "./extensions";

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
  op: string;
  value: string;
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

export interface AutomationEventDefinition {
  name: string;
  category: string;
  label: string;
  description: string;
}

export interface AutomationCatalogOption {
  value: string;
  label: string;
  description: string;
  handler?: string;
  category?: string;
  config_fields?: ExtensionSettingField[];
  defaults?: Record<string, unknown>;
}

export interface AutomationCatalog {
  events: AutomationEventDefinition[];
  trigger_types: AutomationCatalogOption[];
  step_types: AutomationCatalogOption[];
}

// Fallback catalog for bootstrapping the admin before the runtime catalog loads
export const AUTOMATION_EVENT_OPTIONS: AutomationEventDefinition[] = [
  { name: "entry.created", category: "content", label: "Entry created", description: "A new entry is created in a collection." },
  { name: "entry.updated", category: "content", label: "Entry updated", description: "An existing entry is updated." },
  { name: "entry.deleted", category: "content", label: "Entry deleted", description: "An entry is deleted." },
  { name: "entry.published", category: "content", label: "Entry published", description: "An entry becomes publicly live." },
  { name: "entry.unpublished", category: "content", label: "Entry unpublished", description: "A previously published entry is taken off the live site." },
  { name: "entry.scheduled", category: "content", label: "Entry scheduled", description: "An entry is scheduled for future publishing." },
  { name: "entry.version_restored", category: "content", label: "Entry version restored", description: "An older entry version is restored." },
  { name: "entry.translation_created", category: "content", label: "Entry translation created", description: "A translated entry variant is created." },
  { name: "comment.created", category: "communications", label: "Comment created", description: "A visitor submits a new comment." },
  { name: "comment.approved", category: "communications", label: "Comment approved", description: "A comment is approved in moderation." },
  { name: "comment.rejected", category: "communications", label: "Comment rejected", description: "A comment is rejected in moderation." },
  { name: "subscriber.added", category: "communications", label: "Subscriber added", description: "A newsletter subscriber is added or signs up." },
  { name: "subscriber.unsubscribed", category: "communications", label: "Subscriber unsubscribed", description: "A newsletter subscriber unsubscribes." },
  { name: "newsletter.scheduled", category: "communications", label: "Newsletter scheduled", description: "A newsletter issue is scheduled for later delivery." },
  { name: "newsletter.sent", category: "communications", label: "Newsletter sent", description: "A newsletter issue has been dispatched." },
  { name: "asset.created", category: "media", label: "Asset uploaded", description: "A new asset is uploaded to the media library." },
  { name: "asset.updated", category: "media", label: "Asset updated", description: "An asset's metadata is updated." },
  { name: "asset.deleted", category: "media", label: "Asset deleted", description: "An asset is deleted from the media library." },
  { name: "site.updated", category: "site", label: "Site settings updated", description: "Site settings are updated." },
  { name: "collection.created", category: "structure", label: "Collection created", description: "A collection is created." },
  { name: "collection.updated", category: "structure", label: "Collection updated", description: "A collection schema or settings are updated." },
  { name: "collection.deleted", category: "structure", label: "Collection deleted", description: "A collection is deleted." },
  { name: "domain.created", category: "site", label: "Domain created", description: "A custom domain is added to a space." },
  { name: "role.created", category: "access", label: "Role created", description: "A custom role is created." },
  { name: "role.updated", category: "access", label: "Role updated", description: "A role's core capabilities or metadata are updated." },
  { name: "role.deleted", category: "access", label: "Role deleted", description: "A custom role is deleted." },
  { name: "role.scopes_updated", category: "access", label: "Role scopes updated", description: "Collection or field scopes are updated for a role." },
  { name: "member.added", category: "access", label: "Member added", description: "A member is added to a space." },
  { name: "member.role_updated", category: "access", label: "Member role updated", description: "A member's assigned role changes." },
  { name: "member.removed", category: "access", label: "Member removed", description: "A member is removed from a space." },
  { name: "api_key.created", category: "access", label: "API key created", description: "A new API key is created." },
  { name: "api_key.revoked", category: "access", label: "API key revoked", description: "An API key is revoked." },
  { name: "webhook.test", category: "automation", label: "Webhook tested", description: "A manual webhook test payload is sent." },
  { name: "flow.created", category: "automation", label: "Flow created", description: "A new automation flow is created." },
];

// Known trigger types for flows
export const FLOW_TRIGGER_TYPES = [
  { value: "event", label: "Event", description: "Triggered by a system event" },
  { value: "schedule", label: "Schedule", description: "Runs on a schedule (cron)" },
] as const;

// Known action types for flow steps
export const FLOW_ACTION_TYPES = [
  { value: "http_request", label: "HTTP Request", description: "Send an HTTP request to an external URL" },
  { value: "send_email", label: "Send Email", description: "Send an email notification" },
  { value: "log", label: "Log Message", description: "Write to the audit log" },
] as const;

export const automationApi = {
  getCatalog: (space: string) => api.get<AutomationCatalog>(`/spaces/${space}/automation/catalog`),

  // Webhooks
  listWebhooks: (space: string) => api.get<{ webhooks: Webhook[] }>(`/spaces/${space}/webhooks`),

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

  updateWebhook: (
    space: string,
    webhookId: string,
    data: {
      name: string;
      url: string;
      events: string[];
      secret: string;
      headers?: Record<string, unknown>;
      enabled: boolean;
      retry_count?: number;
    },
  ) => api.put<{ webhook: Webhook }>(`/spaces/${space}/webhooks/${webhookId}`, data),

  deleteWebhook: (space: string, webhookId: string) =>
    api.delete<{ status: string }>(`/spaces/${space}/webhooks/${webhookId}`),

  listWebhookLogs: (space: string, webhookId: string, page = 1, limit = 25) =>
    api.get<{ logs: WebhookLog[]; total: number; page: number; limit: number }>(`/spaces/${space}/webhooks/${webhookId}/logs?page=${page}&limit=${limit}`),

  testWebhook: (space: string, webhookId: string) =>
    api.post<{ status: string }>(`/spaces/${space}/webhooks/${webhookId}/test`),

  // Flows
  listFlows: (space: string) => api.get<{ flows: Flow[] }>(`/spaces/${space}/flows`),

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

  updateFlow: (
    space: string,
    flowId: string,
    data: Pick<Flow, "name" | "trigger_type" | "trigger_config" | "steps" | "enabled">,
  ) => api.put<{ flow: Flow }>(`/spaces/${space}/flows/${flowId}`, data),

  deleteFlow: (space: string, flowId: string) =>
    api.delete<{ status: string }>(`/spaces/${space}/flows/${flowId}`),

  listFlowRuns: (space: string, flowId: string, page = 1, limit = 25) =>
    api.get<{ runs: FlowRun[]; total: number; page: number; limit: number }>(`/spaces/${space}/flows/${flowId}/runs?page=${page}&limit=${limit}`),

  // Audit Logs
  listAuditLogs: (
    space: string,
    params: {
      page?: number;
      limit?: number;
      search?: string;
      action?: string;
      resource?: string;
    } = {},
  ) => {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(params))
      if (value !== undefined && value !== "") query.set(key, String(value));
    return api.get<{
      logs: AuditLog[];
      total: number;
      page: number;
      limit: number;
      actions: string[];
      resources: string[];
    }>(`/spaces/${space}/audit-logs?${query}`);
  },
};
