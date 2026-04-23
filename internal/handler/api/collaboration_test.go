package api

import (
	"encoding/json"
	"testing"
	"time"

	"dhi/internal/collaboration"
	"dhi/internal/permissions"
)

func TestCanForceLeaseOverrideRequiresCapability(t *testing.T) {
	access := permissions.SpaceAccess{
		Capabilities: permissions.Capabilities{
			OverrideLocks: false,
		},
	}
	if canForceLeaseOverride(access) {
		t.Fatal("expected lock override to require override_locks capability")
	}

	access.Capabilities.OverrideLocks = true
	if !canForceLeaseOverride(access) {
		t.Fatal("expected lock override when capability is granted")
	}
}

func TestCanForceLeaseOverrideBlocksReadOnlyAccess(t *testing.T) {
	access := permissions.SpaceAccess{
		ReadOnly: true,
		Capabilities: permissions.Capabilities{
			OverrideLocks: true,
		},
	}
	if canForceLeaseOverride(access) {
		t.Fatal("read-only access should not allow force takeover")
	}
}

func TestLeaseResponseValueReturnsNilForZeroLease(t *testing.T) {
	if got := leaseResponseValue(collaboration.EntryLease{}); got != nil {
		t.Fatalf("expected nil response payload for zero lease, got %#v", got)
	}
}

func TestLeaseResponseValueKeepsConcreteLeasePayload(t *testing.T) {
	value := leaseResponseValue(collaboration.EntryLease{
		EntryID:   "ent_123",
		SessionID: "sess_123",
		UserName:  "Alice",
	})
	if value == nil {
		t.Fatal("expected non-nil lease payload")
	}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal lease payload: %v", err)
	}
	if string(data) == "null" {
		t.Fatal("expected concrete lease payload, got null")
	}
}

func TestDocumentRealtimeResumeStatus(t *testing.T) {
	now := time.Now().UTC()

	status, degraded, reason, serverSeq := documentRealtimeResumeStatus(0, nil, nil)
	if status != "active" || degraded || reason != "" || serverSeq != 0 {
		t.Fatalf("expected fresh join to be active, got status=%q degraded=%v reason=%q seq=%d", status, degraded, reason, serverSeq)
	}

	status, degraded, reason, serverSeq = documentRealtimeResumeStatus(5, nil, nil)
	if status != "degraded" || !degraded || reason == "" || serverSeq != 0 {
		t.Fatalf("expected missing checkpoint resume to degrade, got status=%q degraded=%v reason=%q seq=%d", status, degraded, reason, serverSeq)
	}

	status, degraded, reason, serverSeq = documentRealtimeResumeStatus(7, &collaboration.DocumentRealtimeCheckpoint{
		SessionKey: "entry:body:shared",
		LastSeq:    4,
		UpdatedAt:  now,
	}, nil)
	if status != "degraded" || !degraded || reason == "" || serverSeq != 4 {
		t.Fatalf("expected behind checkpoint resume to degrade, got status=%q degraded=%v reason=%q seq=%d", status, degraded, reason, serverSeq)
	}

	status, degraded, reason, serverSeq = documentRealtimeResumeStatus(4, &collaboration.DocumentRealtimeCheckpoint{
		SessionKey: "entry:body:shared",
		LastSeq:    6,
		UpdatedAt:  now,
	}, []collaboration.DocumentRealtimeUpdate{{Seq: 8}})
	if status != "active" || degraded || reason != "" || serverSeq != 8 {
		t.Fatalf("expected current runtime to stay active, got status=%q degraded=%v reason=%q seq=%d", status, degraded, reason, serverSeq)
	}
}
