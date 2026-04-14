package content

import (
	"testing"
	"time"

	"dhi/internal/collaboration"
)

func TestDocumentCollabRecoveryStatus(t *testing.T) {
	now := time.Now().UTC()
	persistedState := collaboration.DocumentState{
		Key:       "entry_1:body:shared",
		FieldName: "body",
		UpdatedAt: now,
	}

	available, recommended, message := documentCollabRecoveryStatus("pending", persistedState, true, collaboration.DocumentRealtimeCheckpointState{}, false)
	if !available {
		t.Fatal("expected recovery to be available when persisted state exists without checkpoint")
	}
	if !recommended {
		t.Fatal("expected recovery to be recommended for pending checkpoint state")
	}
	if message == "" {
		t.Fatal("expected recovery message when recovery is available")
	}

	available, recommended, message = documentCollabRecoveryStatus("stale", persistedState, true, collaboration.DocumentRealtimeCheckpointState{
		SessionKey: "entry_1:body:shared",
		UpdatedAt:  now.Add(-time.Minute),
	}, true)
	if !available {
		t.Fatal("expected recovery to be available when persisted state is newer than checkpoint")
	}
	if !recommended {
		t.Fatal("expected recovery to be recommended for stale runtime state")
	}
	if message == "" {
		t.Fatal("expected message for newer persisted state recovery")
	}

	available, recommended, message = documentCollabRecoveryStatus("healthy", persistedState, true, collaboration.DocumentRealtimeCheckpointState{
		SessionKey: "entry_1:body:shared",
		UpdatedAt:  now.Add(time.Minute),
	}, true)
	if available || recommended || message != "" {
		t.Fatalf("expected no recovery when checkpoint is newer, got available=%v recommended=%v message=%q", available, recommended, message)
	}
}
