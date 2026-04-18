package api

import (
	"testing"
	"time"

	"dhi/internal/collaboration"
)

func TestBuildLaunchAcceptanceChecks_ClassifiesBlockedStates(t *testing.T) {
	checks := buildLaunchAcceptanceChecks(
		[]launchQueueSummary{
			{ID: "needs_my_approval", Total: 2},
			{ID: "needs_my_changes", Total: 1},
		},
		collaboration.Snapshot{
			Settings: collaboration.Settings{
				RealtimeEnabled: false,
			},
			DocumentRealtime: collaboration.DocumentRealtimeSummary{
				DegradedCount: 1,
			},
		},
		launchExtensionSummary{
			Total:       2,
			Complete:    1,
			Unsupported: 1,
		},
	)

	byID := map[string]launchReadinessCheck{}
	for _, check := range checks {
		byID[check.ID] = check
	}

	if byID["workflow_governance"].Status != launchCheckAttention {
		t.Fatalf("expected workflow governance to need attention, got %s", byID["workflow_governance"].Status)
	}
	if byID["review_workstation"].Status != launchCheckAttention {
		t.Fatalf("expected review workstation to need attention, got %s", byID["review_workstation"].Status)
	}
	if byID["collaboration_runtime"].Status != launchCheckBlocked {
		t.Fatalf("expected collaboration runtime to be blocked, got %s", byID["collaboration_runtime"].Status)
	}
	if byID["extension_blocks"].Status != launchCheckBlocked {
		t.Fatalf("expected extension blocks to be blocked, got %s", byID["extension_blocks"].Status)
	}
}

func TestCachedSummaryReturnsWarmCopy(t *testing.T) {
	handler := &LaunchReadinessHandler{
		cache: map[string]cachedLaunchReadiness{},
	}
	handler.storeCachedSummary("space:user:role", launchReadinessSummary{
		Meta: launchReadinessMeta{
			CacheState:      "miss",
			GeneratedAt:     time.Now().UTC(),
			CacheTTLSeconds: 30,
		},
	})

	cached, ok := handler.cachedSummary("space:user:role")
	if !ok {
		t.Fatal("expected cached summary hit")
	}
	if cached.Meta.CacheState != "hit" {
		t.Fatalf("expected cached summary to report hit, got %q", cached.Meta.CacheState)
	}
}
