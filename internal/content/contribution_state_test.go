package content

import (
	"errors"
	"strings"
	"testing"
	"time"

	"dhi/internal/schema"
)

func TestContributionModeDefaultsToClosed(t *testing.T) {
	if got := contributionMode(schema.Collection{}); got != "closed" {
		t.Fatalf("got %q want closed", got)
	}
	if got := contributionMode(schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{ContributionMode: "inbox"},
		},
	}); got != "inbox" {
		t.Fatalf("got %q want inbox", got)
	}
}

func TestContributionStateResetsForEntryChange(t *testing.T) {
	now := time.Now().UTC()
	base := Entry{
		Status:      "draft",
		Locale:      "en",
		Slug:        "hello-world",
		CommentMode: "inherit",
		ScheduledAt: &now,
		Data: map[string]any{
			"title": "Hello",
		},
	}

	if contributionStateResetsForEntryChange(base, base) {
		t.Fatal("expected identical entries not to reset contribution state")
	}

	changedData := base
	changedData.Data = map[string]any{"title": "Hello again"}
	if !contributionStateResetsForEntryChange(base, changedData) {
		t.Fatal("expected data changes to reset contribution state")
	}

	changedStatus := base
	changedStatus.Status = "published"
	if !contributionStateResetsForEntryChange(base, changedStatus) {
		t.Fatal("expected status changes to reset contribution state")
	}
}

func TestContributionConflictErrorIsConflict(t *testing.T) {
	err := &ContributionStateConflictError{CurrentStatus: "proposed"}
	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected contribution conflict to satisfy ErrConflict")
	}
}

func TestMissingContributionDecisionNoteErrorIsInvalid(t *testing.T) {
	err := &MissingContributionDecisionNoteError{}
	if !errors.Is(err, ErrInvalid) {
		t.Fatal("expected missing contribution decision note to satisfy ErrInvalid")
	}
}

func TestNormalizeContributionDecisionNote(t *testing.T) {
	note, err := normalizeContributionDecisionNote("  Please tighten the sourcing and resubmit.  ")
	if err != nil {
		t.Fatalf("normalize note: %v", err)
	}
	if note != "Please tighten the sourcing and resubmit." {
		t.Fatalf("got %q want trimmed note", note)
	}
}

func TestNormalizeContributionDecisionNoteTooLong(t *testing.T) {
	if _, err := normalizeContributionDecisionNote(strings.Repeat("a", 2001)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for oversized note, got %v", err)
	}
}

func TestNormalizeContributionMergeFields(t *testing.T) {
	fields, err := normalizeContributionMergeFields([]string{"title", "body", "summary"}, []string{" body ", "title", "body"})
	if err != nil {
		t.Fatalf("normalize merge fields: %v", err)
	}
	if got, want := strings.Join(fields, ","), "body,title"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestNormalizeContributionMergeFieldsRejectsUnknown(t *testing.T) {
	if _, err := normalizeContributionMergeFields([]string{"title"}, []string{"body"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for unknown merge field, got %v", err)
	}
}
