package regional

import (
	"testing"
	"time"
)

func TestParseDateTime(t *testing.T) {
	for _, tc := range []struct {
		zone, input, want string
		invalid           bool
	}{
		{"Asia/Kolkata", "2026-12-12T09:30", "2026-12-12T04:00:00Z", false},
		{"Asia/Kathmandu", "2026-12-12T09:30", "2026-12-12T03:45:00Z", false},
		{"America/New_York", "2026-07-12T09:30", "2026-07-12T13:30:00Z", false},
		{"America/New_York", "2026-01-12T09:30", "2026-01-12T14:30:00Z", false},
		{"America/New_York", "2026-03-08T02:30", "", true},
		{"America/New_York", "2026-11-01T01:30", "", true},
		{"America/New_York", "2026-11-01T01:30:00-04:00", "2026-11-01T05:30:00Z", false},
		{"America/New_York", "2026-11-01T01:30:00-05:00", "2026-11-01T06:30:00Z", false},
		{"Australia/Lord_Howe", "2026-10-04T02:15", "", true},
		{"UTC", "not a date", "", true},
	} {
		t.Run(tc.zone+tc.input, func(t *testing.T) {
			got, err := ParseDateTime(tc.input, Settings{Timezone: tc.zone})
			if tc.invalid {
				if err == nil {
					t.Fatal("invalid wall time accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Format(time.RFC3339) != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
			if got.Location() != time.UTC {
				t.Fatal("instant not normalized to UTC")
			}
		})
	}
}
func TestRegionalValidationAndFormatting(t *testing.T) {
	cfg, err := Validate(Settings{}, Settings{})
	if err != nil || cfg != Default() {
		t.Fatalf("bad defaults: %#v %v", cfg, err)
	}
	for _, input := range []Settings{{Timezone: "Local"}, {Timezone: "Mars/Olympus"}, {DateFormat: "invalid"}, {TimeFormat: "invalid"}} {
		if _, err := Validate(input, Default()); err == nil {
			t.Fatalf("accepted %#v", input)
		}
	}
	instant := time.Date(2026, 1, 1, 0, 15, 0, 0, time.UTC)
	for format, want := range map[string]string{"MMM D, YYYY": "Dec 31, 2025", "DD/MM/YYYY": "31/12/2025", "MM/DD/YYYY": "12/31/2025", "YYYY-MM-DD": "2025-12-31", "D MMMM YYYY": "31 December 2025"} {
		cfg := Settings{Timezone: "America/Los_Angeles", DateFormat: format}
		if got := cfg.Date(instant); got != want {
			t.Fatalf("%s: got %s want %s", format, got, want)
		}
	}
	old := Settings{Timezone: "Asia/Kathmandu", DateFormat: "YYYY-MM-DD", TimeFormat: "12h"}
	next, err := Validate(Settings{TimeFormat: "24h"}, old)
	if err != nil || next.Timezone != old.Timezone || next.DateFormat != old.DateFormat {
		t.Fatalf("partial update lost settings: %#v %v", next, err)
	}
}
