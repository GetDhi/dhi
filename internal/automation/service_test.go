package automation

import (
	"context"
	"testing"
	"time"
)

func TestCronMatches(t *testing.T) {
	if !cronMatches("*", 12) {
		t.Fatal("expected wildcard to match")
	}
	if !cronMatches("*/15", 30) {
		t.Fatal("expected step cron to match")
	}
	if cronMatches("*/15", 31) {
		t.Fatal("expected step cron to reject non-matching value")
	}
	if !cronMatches("5", 5) {
		t.Fatal("expected explicit cron value to match")
	}
}

func TestNextScheduledTime(t *testing.T) {
	now := time.Date(2026, 3, 31, 10, 7, 0, 0, time.UTC)
	next, err := nextScheduledTime(now, map[string]any{"cron": "*/15 * * * *"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := time.Date(2026, 3, 31, 10, 15, 0, 0, time.UTC)
	if !next.Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, next)
	}
}

func TestMatchesConditions(t *testing.T) {
	data := map[string]any{"entry": map[string]any{"status": "published"}}
	if !matchesConditions(data, []Condition{{Field: "entry.status", Op: "==", Value: "published"}}) {
		t.Fatal("expected condition to match")
	}
	if matchesConditions(data, []Condition{{Field: "entry.status", Op: "!=", Value: "published"}}) {
		t.Fatal("expected inequality condition to fail")
	}
}

func TestScheduledFlowUsesSiteWallTime(t *testing.T) {
	for _, tc := range []struct{ zone, now, cron, want string }{
		{"Asia/Kathmandu", "2030-01-02T00:00:00Z", "30 9 * * *", "2030-01-02T03:45:00Z"},
		{"America/New_York", "2026-07-12T00:00:00Z", "30 9 * * *", "2026-07-12T13:30:00Z"},
		{"America/New_York", "2026-01-12T00:00:00Z", "30 9 * * *", "2026-01-12T14:30:00Z"},
		{"America/New_York", "2026-03-08T05:00:00Z", "30 2 * * *", "2026-03-09T06:30:00Z"},
		{"America/New_York", "2026-11-01T05:30:01Z", "30 1 * * *", "2026-11-02T06:30:00Z"},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		now, _ := time.Parse(time.RFC3339, tc.now)
		next, err := nextScheduledTime(now, map[string]any{"cron": tc.cron}, loc)
		if err != nil {
			t.Fatal(err)
		}
		if next.Format(time.RFC3339) != tc.want || next.Location() != time.UTC {
			t.Fatalf("%s %s: got %s want %s", tc.zone, tc.cron, next, tc.want)
		}
	}
}

// No database is needed: disabled execution must stop before looking up flows,
// making HTTP requests, or spawning delivery goroutines.
func TestDemoDisablesExecution(t *testing.T) {
	service := NewService(nil, nil)
	service.DisableExecution()
	service.EmitEvent(context.Background(), Event{Name: "entry.published"})
	if count, err := service.RunDueScheduledFlows(context.Background()); count != 0 || err != nil {
		t.Fatalf("scheduled flows: %d %v", count, err)
	}
	if err := service.TestWebhook(context.Background(), "demo", "hook"); err == nil {
		t.Fatal("webhook testing allowed")
	}
	service.deliverWebhook(context.Background(), Webhook{URL: "http://127.0.0.1"}, Event{})
	service.runFlow(context.Background(), Flow{}, nil)
}
