package content

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dhi/internal/schema"
)

type workflowGovernanceThresholds struct {
	reviewDue           time.Duration
	reviewEscalation    time.Duration
	contributionDue     time.Duration
	contributionEscalation time.Duration
}

func workflowProfile(collection schema.Collection) string {
	switch strings.TrimSpace(strings.ToLower(collection.Settings.Editor.WorkflowProfile)) {
	case "solo", "editorial", "community", "structured", "strict":
		return strings.TrimSpace(strings.ToLower(collection.Settings.Editor.WorkflowProfile))
	default:
		return "editorial"
	}
}

func workflowGovernanceThresholdsForCollection(collection schema.Collection) workflowGovernanceThresholds {
	switch workflowProfile(collection) {
	case "strict":
		return workflowGovernanceThresholds{
			reviewDue:              24 * time.Hour,
			reviewEscalation:       72 * time.Hour,
			contributionDue:        24 * time.Hour,
			contributionEscalation: 72 * time.Hour,
		}
	case "structured":
		return workflowGovernanceThresholds{
			reviewDue:              48 * time.Hour,
			reviewEscalation:       5 * 24 * time.Hour,
			contributionDue:        48 * time.Hour,
			contributionEscalation: 5 * 24 * time.Hour,
		}
	case "community":
		return workflowGovernanceThresholds{
			reviewDue:              72 * time.Hour,
			reviewEscalation:       7 * 24 * time.Hour,
			contributionDue:        72 * time.Hour,
			contributionEscalation: 7 * 24 * time.Hour,
		}
	case "solo":
		return workflowGovernanceThresholds{
			reviewDue:              5 * 24 * time.Hour,
			reviewEscalation:       14 * 24 * time.Hour,
			contributionDue:        5 * 24 * time.Hour,
			contributionEscalation: 14 * 24 * time.Hour,
		}
	default:
		return workflowGovernanceThresholds{
			reviewDue:              48 * time.Hour,
			reviewEscalation:       5 * 24 * time.Hour,
			contributionDue:        48 * time.Hour,
			contributionEscalation: 5 * 24 * time.Hour,
		}
	}
}

func classifyWorkflowAging(kind string, startedAt *time.Time, due, escalation time.Duration, now time.Time) *WorkflowAgingSummary {
	if startedAt == nil || startedAt.IsZero() {
		return nil
	}
	age := now.Sub(*startedAt)
	dueAt := startedAt.Add(due)
	escalatesAt := startedAt.Add(escalation)
	status := "on_track"
	switch {
	case age >= escalation:
		status = "escalated"
	case age >= due:
		status = "overdue"
	case age >= (due * 3 / 4):
		status = "due_soon"
	}

	message := ""
	switch kind {
	case "review":
		switch status {
		case "escalated":
			message = "This review has been open past the escalation window."
		case "overdue":
			message = "This review is past its governance target and should be nudged."
		case "due_soon":
			message = "This review is nearing its governance target."
		default:
			message = "This review is still within its governance target."
		}
	case "contribution":
		switch status {
		case "escalated":
			message = "This contribution has been waiting for triage past the escalation window."
		case "overdue":
			message = "This contribution is past its triage target and needs attention."
		case "due_soon":
			message = "This contribution is nearing its triage target."
		default:
			message = "This contribution is still within its triage target."
		}
	}

	return &WorkflowAgingSummary{
		Kind:        kind,
		Status:      status,
		AgeHours:    max(0, int(age.Round(time.Hour)/time.Hour)),
		StartedAt:   startedAt,
		DueAt:       &dueAt,
		EscalatesAt: &escalatesAt,
		Message:     message,
	}
}

func governanceRank(status string) int {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "escalated":
		return 4
	case "overdue":
		return 3
	case "due_soon":
		return 2
	case "on_track":
		return 1
	default:
		return 0
	}
}

func buildEntryWorkflowGovernance(collection schema.Collection, entry Entry, now time.Time) *EntryWorkflowGovernance {
	thresholds := workflowGovernanceThresholdsForCollection(collection)
	var reviewAging *WorkflowAgingSummary
	if entry.ReviewState != nil {
		switch entry.ReviewState.Status {
		case "in_review":
			started := entry.ReviewState.RequestedAt
			if started == nil || started.IsZero() {
				started = &entry.ReviewState.UpdatedAt
			}
			reviewAging = classifyWorkflowAging("review", started, thresholds.reviewDue, thresholds.reviewEscalation, now)
		case "changes_requested":
			started := &entry.ReviewState.UpdatedAt
			reviewAging = classifyWorkflowAging("review", started, thresholds.reviewDue, thresholds.reviewEscalation, now)
		}
	}

	var contributionAging *WorkflowAgingSummary
	if entry.ContributionState != nil && entry.ContributionState.Status == "proposed" {
		started := entry.ContributionState.SubmittedAt
		if started == nil || started.IsZero() {
			started = &entry.ContributionState.UpdatedAt
		}
		contributionAging = classifyWorkflowAging("contribution", started, thresholds.contributionDue, thresholds.contributionEscalation, now)
	}

	highestStatus := ""
	if governanceRank(reviewAging.GetStatus()) >= governanceRank(contributionAging.GetStatus()) {
		highestStatus = reviewAging.GetStatus()
	} else {
		highestStatus = contributionAging.GetStatus()
	}
	if highestStatus == "" {
		return &EntryWorkflowGovernance{
			HighestStatus:  "idle",
			NeedsAttention: false,
		}
	}

	return &EntryWorkflowGovernance{
		HighestStatus:     highestStatus,
		NeedsAttention:    governanceRank(highestStatus) >= governanceRank("overdue"),
		ReviewAging:       reviewAging,
		ContributionAging: contributionAging,
	}
}

func (summary *WorkflowAgingSummary) GetStatus() string {
	if summary == nil {
		return ""
	}
	return summary.Status
}

func (s *Service) attachWorkflowGovernanceStates(_ context.Context, collection schema.Collection, entries []Entry) error {
	now := time.Now().UTC()
	for i := range entries {
		entries[i].WorkflowGovernance = buildEntryWorkflowGovernance(collection, entries[i], now)
	}
	return nil
}

func reviewGovernanceTimestampExpression(collection schema.Collection, entryTable string) (string, []any) {
	table := strings.TrimSpace(entryTable)
	if table == "" {
		table = "entries"
	}
	thresholds := workflowGovernanceThresholdsForCollection(collection)
	return fmt.Sprintf(`CASE
WHEN %s = 'in_review' THEN COALESCE((SELECT rs.requested_at FROM entry_review_states rs WHERE rs.entry_id = %s.id), (SELECT rs.updated_at FROM entry_review_states rs WHERE rs.entry_id = %s.id))
WHEN %s = 'changes_requested' THEN (SELECT rs.updated_at FROM entry_review_states rs WHERE rs.entry_id = %s.id)
ELSE NULL
END`, reviewStateStatusExpression(table), table, table, reviewStateStatusExpression(table), table), []any{thresholds.reviewDue, thresholds.reviewEscalation}
}

func contributionGovernanceTimestampExpression(collection schema.Collection, entryTable string) string {
	table := strings.TrimSpace(entryTable)
	if table == "" {
		table = "entries"
	}
	return fmt.Sprintf(`CASE
WHEN %s = 'proposed' THEN COALESCE((SELECT cs.submitted_at FROM entry_contribution_states cs WHERE cs.entry_id = %s.id), (SELECT cs.updated_at FROM entry_contribution_states cs WHERE cs.entry_id = %s.id))
ELSE NULL
END`, contributionStateExpression(table, collection), table, table)
}

func applyWorkflowGovernanceReviewQueueFilter(collection schema.Collection, queue string, conditions *[]string, args *[]any) {
	thresholds := workflowGovernanceThresholdsForCollection(collection)
	timestampExpr, _ := reviewGovernanceTimestampExpression(collection, "entries")
	switch queue {
	case "overdue_review":
		*args = append(*args, time.Now().UTC().Add(-thresholds.reviewDue), time.Now().UTC().Add(-thresholds.reviewEscalation))
		*conditions = append(*conditions, fmt.Sprintf("%s IS NOT NULL AND %s <= $%d AND %s > $%d", timestampExpr, timestampExpr, len(*args)-1, timestampExpr, len(*args)))
	case "escalated_review":
		*args = append(*args, time.Now().UTC().Add(-thresholds.reviewEscalation))
		*conditions = append(*conditions, fmt.Sprintf("%s IS NOT NULL AND %s <= $%d", timestampExpr, timestampExpr, len(*args)))
	}
}

func applyWorkflowGovernanceContributionQueueFilter(collection schema.Collection, queue string, conditions *[]string, args *[]any) {
	thresholds := workflowGovernanceThresholdsForCollection(collection)
	timestampExpr := contributionGovernanceTimestampExpression(collection, "entries")
	switch queue {
	case "stale_triage":
		*args = append(*args, time.Now().UTC().Add(-thresholds.contributionDue), time.Now().UTC().Add(-thresholds.contributionEscalation))
		*conditions = append(*conditions, fmt.Sprintf("%s IS NOT NULL AND %s <= $%d AND %s > $%d", timestampExpr, timestampExpr, len(*args)-1, timestampExpr, len(*args)))
	case "escalated_triage":
		*args = append(*args, time.Now().UTC().Add(-thresholds.contributionEscalation))
		*conditions = append(*conditions, fmt.Sprintf("%s IS NOT NULL AND %s <= $%d", timestampExpr, timestampExpr, len(*args)))
	}
}
