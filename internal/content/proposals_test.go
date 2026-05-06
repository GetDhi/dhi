package content

import (
	"errors"
	"testing"
	"time"
)

type stubProposalEventRow struct {
	values []any
	err    error
}

func (s stubProposalEventRow) Scan(dest ...any) error {
	if s.err != nil {
		return s.err
	}
	if len(dest) != len(s.values) {
		return errors.New("unexpected scan width")
	}
	for i, value := range s.values {
		switch target := dest[i].(type) {
		case *string:
			if value == nil {
				return errors.New("nil assigned to string destination")
			}
			typed, ok := value.(string)
			if !ok {
				return errors.New("unexpected string source type")
			}
			*target = typed
		case *time.Time:
			typed, ok := value.(time.Time)
			if !ok {
				return errors.New("unexpected time source type")
			}
			*target = typed
		default:
			return errors.New("unexpected scan destination")
		}
	}
	return nil
}

func TestScanEntryProposalEventAcceptsConcreteStrings(t *testing.T) {
	now := time.Now().UTC()
	event, err := scanEntryProposalEvent(stubProposalEventRow{
		values: []any{
			"evt_123",
			"prp_123",
			"ent_123",
			"spc_123",
			"col_123",
			"usr_123",
			"Alice",
			"not_submitted",
			"submitted",
			"Ready for review",
			now,
		},
	})
	if err != nil {
		t.Fatalf("scan proposal event: %v", err)
	}
	if event.Note != "Ready for review" {
		t.Fatalf("got note %q want Ready for review", event.Note)
	}
	if event.ActorName != "Alice" {
		t.Fatalf("got actor %q want Alice", event.ActorName)
	}
}

func TestProposalReviewStateNeedsRebaseForNonOverlappingChanges(t *testing.T) {
	base := map[string]any{"title": "Pasta", "body": "Add lemon."}
	current := map[string]any{"title": "Weeknight pasta", "body": "Add lemon."}
	proposal := map[string]any{"title": "Pasta", "body": "Add lemon and butter."}

	state, conflicts := computeProposalReviewState(base, current, proposal)
	if state != ProposalReviewNeedsRebase {
		t.Fatalf("got state %q want %q", state, ProposalReviewNeedsRebase)
	}
	if len(conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %#v", conflicts)
	}
	rebased := rebaseProposalData(base, current, proposal)
	if rebased["title"] != "Weeknight pasta" {
		t.Fatalf("expected current title to survive rebase, got %#v", rebased["title"])
	}
	if rebased["body"] != "Add lemon and butter." {
		t.Fatalf("expected proposal body to survive rebase, got %#v", rebased["body"])
	}
}

func TestProposalReviewStateHasConflictForOverlappingFieldChanges(t *testing.T) {
	base := map[string]any{"body": "Add lemon."}
	current := map[string]any{"body": "Add lemon and basil."}
	proposal := map[string]any{"body": "Add lemon and butter."}

	state, conflicts := computeProposalReviewState(base, current, proposal)
	if state != ProposalReviewHasConflicts {
		t.Fatalf("got state %q want %q", state, ProposalReviewHasConflicts)
	}
	if len(conflicts) != 1 || conflicts[0].Field != "body" {
		t.Fatalf("unexpected conflicts %#v", conflicts)
	}
}

func TestDocumentBlockConflictUsesStableNodeIDs(t *testing.T) {
	base := map[string]any{"body": map[string]any{"type": "doc", "children": []any{
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "intro"}, "children": []any{map[string]any{"type": "text", "text": "Intro"}}},
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "tips"}, "children": []any{map[string]any{"type": "text", "text": "Tips"}}},
	}}}
	current := map[string]any{"body": map[string]any{"type": "doc", "children": []any{
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "tips"}, "children": []any{map[string]any{"type": "text", "text": "Tips"}}},
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "intro"}, "children": []any{map[string]any{"type": "text", "text": "Intro updated by main"}}},
	}}}
	proposal := map[string]any{"body": map[string]any{"type": "doc", "children": []any{
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "intro"}, "children": []any{map[string]any{"type": "text", "text": "Intro updated by proposal"}}},
		map[string]any{"type": "heading", "attrs": map[string]any{"id": "tips"}, "children": []any{map[string]any{"type": "text", "text": "Tips"}}},
	}}}

	state, conflicts := computeProposalReviewState(base, current, proposal)
	if state != ProposalReviewHasConflicts {
		t.Fatalf("got state %q want %q", state, ProposalReviewHasConflicts)
	}
	if len(conflicts) != 1 || len(conflicts[0].Blocks) != 1 || conflicts[0].Blocks[0].ID != "intro" {
		t.Fatalf("unexpected document conflicts %#v", conflicts)
	}
}
