package content

import (
	"strings"
	"testing"
	"time"

	"dhi/internal/schema"
)

func TestBuildEntryWorkflowGovernanceClassifiesEscalation(t *testing.T) {
	now := time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC)
	updated := now.Add(-8 * 24 * time.Hour)
	requested := now.Add(-8 * 24 * time.Hour)
	entry := Entry{
		ReviewState: &EntryReviewState{
			Status:      "in_review",
			RequestedAt: &requested,
			UpdatedAt:   updated,
		},
	}
	summary := buildEntryWorkflowGovernance(schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{WorkflowProfile: "strict"},
		},
	}, entry, now)
	if summary == nil || summary.HighestStatus != "escalated" {
		t.Fatalf("expected escalated summary, got %#v", summary)
	}
	if summary.ReviewAging == nil || !strings.Contains(summary.ReviewAging.Message, "escalation") {
		t.Fatalf("expected escalation message, got %#v", summary.ReviewAging)
	}
}

func TestBuildEntryWorkflowGovernanceContributionAging(t *testing.T) {
	now := time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC)
	submitted := now.Add(-4 * 24 * time.Hour)
	entry := Entry{
		ContributionState: &EntryContributionState{
			Status:      "proposed",
			SubmittedAt: &submitted,
			UpdatedAt:   submitted,
		},
	}
	summary := buildEntryWorkflowGovernance(schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{WorkflowProfile: "editorial"},
		},
	}, entry, now)
	if summary == nil || summary.ContributionAging == nil {
		t.Fatalf("expected contribution aging summary, got %#v", summary)
	}
	if summary.ContributionAging.Status != "overdue" {
		t.Fatalf("got status %q want overdue", summary.ContributionAging.Status)
	}
}
