package content

import (
	"errors"
	"strings"
	"testing"
)

func TestReviewStateDefaultForEntry(t *testing.T) {
	if got := reviewStateDefaultForEntry(Entry{Status: "draft"}); got != "drafting" {
		t.Fatalf("draft entry => %q, want drafting", got)
	}
	if got := reviewStateDefaultForEntry(Entry{Status: "published"}); got != "approved" {
		t.Fatalf("published entry => %q, want approved", got)
	}
	if got := reviewStateDefaultForEntry(Entry{Status: "scheduled"}); got != "approved" {
		t.Fatalf("scheduled entry => %q, want approved", got)
	}
}

func TestDefaultEntryReviewStateInitializesTargetSlices(t *testing.T) {
	state := defaultEntryReviewState(Entry{ID: "entry-1", Status: "draft"}, 2)

	if state.OpenThreadTargets == nil {
		t.Fatal("expected open thread targets to initialize as an empty slice")
	}
	if state.Approvals == nil {
		t.Fatal("expected approvals to initialize as an empty slice")
	}
	if state.Decisions == nil {
		t.Fatal("expected decisions to initialize as an empty slice")
	}
	if state.Assignees == nil {
		t.Fatal("expected assignees to initialize as an empty slice")
	}
	if state.RequiredApprovals != 2 {
		t.Fatalf("got required approvals %d want 2", state.RequiredApprovals)
	}
}

func TestReviewThreadTargetSummarySupportsAnchorContext(t *testing.T) {
	target := ReviewThreadTargetSummary{
		ThreadID:               "rth_123",
		FieldName:              "body",
		Locale:                 "en",
		Count:                  2,
		AnchoredCount:          1,
		SuggestedCount:         1,
		AppliedSuggestionCount: 2,
		AnchorQuote:            "Quoted blocker",
		AnchorFrom:             12,
		AnchorTo:               28,
	}

	if target.AnchoredCount != 1 {
		t.Fatalf("got anchored count %d want 1", target.AnchoredCount)
	}
	if target.ThreadID != "rth_123" {
		t.Fatalf("got thread id %q want rth_123", target.ThreadID)
	}
	if target.SuggestedCount != 1 {
		t.Fatalf("got suggested count %d want 1", target.SuggestedCount)
	}
	if target.AppliedSuggestionCount != 2 {
		t.Fatalf("got applied suggestion count %d want 2", target.AppliedSuggestionCount)
	}
	if target.AnchorQuote != "Quoted blocker" || target.AnchorFrom != 12 || target.AnchorTo != 28 {
		t.Fatalf("unexpected anchor context: %#v", target)
	}
}

func TestReviewStateResetsForEntryChange(t *testing.T) {
	base := Entry{
		Status: "draft",
		Locale: "en",
		Slug:   "hello-world",
		Data: map[string]any{
			"title": "Hello",
			"body":  "World",
		},
	}

	if reviewStateResetsForEntryChange(base, base) {
		t.Fatal("expected identical entries not to reset review state")
	}

	changedData := base
	changedData.Data = map[string]any{
		"title": "Hello again",
		"body":  "World",
	}
	if !reviewStateResetsForEntryChange(base, changedData) {
		t.Fatal("expected content changes to reset review state")
	}

	changedSlug := base
	changedSlug.Slug = "hello-dhi"
	if !reviewStateResetsForEntryChange(base, changedSlug) {
		t.Fatal("expected slug changes to reset review state")
	}

	statusOnly := base
	statusOnly.Status = "published"
	if reviewStateResetsForEntryChange(base, statusOnly) {
		t.Fatal("expected workflow-only status changes not to reset review state")
	}
}

func TestOpenReviewThreadsConflictErrorIsConflict(t *testing.T) {
	err := &OpenReviewThreadsConflictError{OpenThreadCount: 2}

	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected open review threads conflict to satisfy ErrConflict")
	}
}

func TestSelfApprovalConflictErrorIsConflict(t *testing.T) {
	err := &SelfApprovalConflictError{}

	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected self approval conflict to satisfy ErrConflict")
	}
}

func TestReviewAssigneesRequiredErrorIsConflict(t *testing.T) {
	err := &ReviewAssigneesRequiredError{}

	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected review assignees required conflict to satisfy ErrConflict")
	}
}

func TestReviewApproversRequiredErrorIsConflict(t *testing.T) {
	err := &ReviewApproversRequiredError{RequiredApprovals: 2, AssignedApprovers: 1}

	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected review approvers required conflict to satisfy ErrConflict")
	}
}

func TestReviewAssignmentConflictErrorIsConflict(t *testing.T) {
	err := &ReviewAssignmentConflictError{}

	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected review assignment conflict to satisfy ErrConflict")
	}
}

func TestMissingReviewDecisionNoteErrorIsInvalid(t *testing.T) {
	err := &MissingReviewDecisionNoteError{}

	if !errors.Is(err, ErrInvalid) {
		t.Fatal("expected missing review decision note to satisfy ErrInvalid")
	}
}

func TestNormalizeReviewDecisionNote(t *testing.T) {
	note, err := normalizeReviewDecisionNote("  Looks good to ship.  ")
	if err != nil {
		t.Fatalf("normalize note: %v", err)
	}
	if note != "Looks good to ship." {
		t.Fatalf("got %q want trimmed note", note)
	}
}

func TestNormalizeReviewDecisionNoteTooLong(t *testing.T) {
	if _, err := normalizeReviewDecisionNote(strings.Repeat("a", 2001)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for oversized note, got %v", err)
	}
}
