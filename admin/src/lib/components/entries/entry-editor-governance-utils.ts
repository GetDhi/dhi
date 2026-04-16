import type { ContributionMergeSummary, EntryWorkflowGovernance, WorkflowAgingSummary } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";

export type ContributionMergeCandidate = {
  fieldName: string;
  label: string;
  changed: boolean;
};

function stableValueSignature(value: unknown): string {
  if (value === undefined) return "__undefined__";
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

export function buildContributionMergeCandidates(
  visibleFields: CollectionField[],
  currentData: Record<string, unknown>,
  baselineData: Record<string, unknown>,
): ContributionMergeCandidate[] {
  return visibleFields
    .map((field) => ({
      fieldName: field.name,
      label: field.label || field.name,
      changed: stableValueSignature(currentData[field.name]) !== stableValueSignature(baselineData[field.name]),
    }))
    .filter((candidate) => candidate.changed);
}

export function contributionMergeSummaryLabel(summary?: ContributionMergeSummary | null): string {
  if (!summary?.mode || summary.mode === "full") return "Full merge";
  const count = summary.field_names?.length ?? 0;
  if (count === 0) return "Partial merge";
  return count === 1 ? "Partial merge · 1 field" : `Partial merge · ${count} fields`;
}

export function contributionMergeBaselineLabel(summary?: ContributionMergeSummary | null): string {
  switch (summary?.baseline_kind) {
    case "live":
      return summary.baseline_version ? `Live v${summary.baseline_version}` : "Live baseline";
    case "previous_version":
      return summary.baseline_version ? `Previous v${summary.baseline_version}` : "Previous version";
    case "empty":
      return "Empty baseline";
    default:
      return "Current draft";
  }
}

export function workflowAgingTone(summary?: WorkflowAgingSummary | null): "default" | "secondary" | "outline" | "destructive" {
  switch (summary?.status) {
    case "escalated":
      return "destructive";
    case "overdue":
      return "secondary";
    case "due_soon":
      return "outline";
    case "on_track":
      return "default";
    default:
      return "outline";
  }
}

export function workflowAgingLabel(summary?: WorkflowAgingSummary | null): string {
  switch (summary?.status) {
    case "escalated":
      return "Escalated";
    case "overdue":
      return "Overdue";
    case "due_soon":
      return "Due soon";
    case "on_track":
      return "On track";
    default:
      return "Idle";
  }
}

export function workflowGovernanceHeadline(summary?: EntryWorkflowGovernance | null): string {
  switch (summary?.highest_status) {
    case "escalated":
      return "Escalation needed";
    case "overdue":
      return "Governance follow-up";
    case "due_soon":
      return "SLA approaching";
    case "on_track":
      return "On track";
    default:
      return "No governance timers";
  }
}
