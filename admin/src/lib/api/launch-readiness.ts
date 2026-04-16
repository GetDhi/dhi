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

export interface LaunchReadinessSummary {
  queues: LaunchQueueSummary[];
  collaboration: CollaborationSnapshot;
  extensions: LaunchExtensionSummary;
}

export const launchReadinessApi = {
  summary: (space: string) =>
    api.get<{ summary: LaunchReadinessSummary }>(`/spaces/${space}/launch-readiness`),
};
