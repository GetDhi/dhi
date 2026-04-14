package api

import (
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
