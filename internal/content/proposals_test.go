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
