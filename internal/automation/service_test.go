package automation

import (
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
