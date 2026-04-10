package content

import (
	"testing"
	"time"
)

func TestBuildEntryEditingStateForCurrentUser(t *testing.T) {
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	state := buildEntryEditingState("user_1", entryLeaseSummary{
		EntryID:    "entry_1",
		UserID:     "user_1",
		UserName:   "Alice",
		UserEmail:  "alice@example.com",
		AcquiredAt: now,
		RenewedAt:  now,
		ExpiresAt:  now.Add(45 * time.Second),
	})

	if state == nil {
		t.Fatal("expected state")
	}
	if !state.Active || !state.CurrentUser {
		t.Fatalf("expected active current-user state, got %#v", state)
	}
	if state.BlockedByOther {
		t.Fatalf("expected current user lease not to block mutations, got %#v", state)
	}
}

func TestBuildEntryEditingStateForOtherUser(t *testing.T) {
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	state := buildEntryEditingState("user_1", entryLeaseSummary{
		EntryID:    "entry_2",
		UserID:     "user_2",
		UserName:   "Bob",
		UserEmail:  "bob@example.com",
		AcquiredAt: now,
		RenewedAt:  now,
		ExpiresAt:  now.Add(45 * time.Second),
	})

	if state == nil {
		t.Fatal("expected state")
	}
	if !state.Active || state.CurrentUser {
		t.Fatalf("expected active non-current-user state, got %#v", state)
	}
	if !state.BlockedByOther {
		t.Fatalf("expected other user lease to block mutations, got %#v", state)
	}
}
