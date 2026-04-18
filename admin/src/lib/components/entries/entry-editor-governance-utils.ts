import type { EntryWorkflowGovernance, WorkflowAgingSummary } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";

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
