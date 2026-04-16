import { api } from "./client";
import type { CollaborationSnapshot } from "./collaboration";

export interface LaunchQueueCollectionSummary {
  name: string;
  label: string;
  total: number;
  href: string;
}

export interface LaunchQueueSummary {
  id: string;
  label: string;
  description: string;
  total: number;
  affected_collections: LaunchQueueCollectionSummary[];
  errored_collections: string[];
}

export interface LaunchExtensionSummary {
  total: number;
  complete: number;
  partial: number;
  unsupported: number;
  fallback_surface_count: number;
  missing_surface_count: number;
}

export interface LaunchReadinessMeta {
  generated_at: string;
  source: string;
  cache_state: "hit" | "miss";
  cache_ttl_seconds: number;
  collection_count: number;
  queue_query_count: number;
}

export interface LaunchReadinessCheck {
  id: string;
  label: string;
  category: string;
  status: "supported" | "attention" | "blocked";
  summary: string;
  evidence: string[];
  action_label?: string;
  action_href?: string;
}

export interface LaunchReadinessSummary {
  meta: LaunchReadinessMeta;
  queues: LaunchQueueSummary[];
  collaboration: CollaborationSnapshot;
  extensions: LaunchExtensionSummary;
  acceptance: LaunchReadinessCheck[];
  accessibility: LaunchReadinessCheck;
  performance: LaunchReadinessCheck;
}

export const launchReadinessApi = {
  summary: (space: string) =>
    api.get<{ summary: LaunchReadinessSummary }>(`/spaces/${space}/launch-readiness`),
};
