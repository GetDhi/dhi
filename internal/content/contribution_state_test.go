package content

import (
	"errors"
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
