package analytics

import (
	"testing"
	"time"
)

func TestNormalizeReferrerHost(t *testing.T) {
	t.Parallel()

	if got := normalizeReferrerHost("https://www.google.com/search?q=dhi"); got != "google.com" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeReferrerHost("not a url"); got != "" {
		t.Fatalf("expected empty host, got %q", got)
	}
}

func TestNormalizeHost(t *testing.T) {
	t.Parallel()

	if got := normalizeHost("www.example.com"); got != "example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestClassifyDeviceType(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)":                                  "Desktop",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_3 like Mac OS X) Mobile":              "Mobile",
		"Mozilla/5.0 (iPad; CPU OS 17_3 like Mac OS X) AppleWebKit/605.1.15 Safari/": "Tablet",
	}
	for input, want := range cases {
		if got := classifyDeviceType(input); got != want {
			t.Fatalf("classifyDeviceType(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestClassifyBrowser(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"Mozilla/5.0 Chrome/123.0.0.0 Safari/537.36":             "Chrome",
		"Mozilla/5.0 Version/17.3 Safari/605.1.15":               "Safari",
		"Mozilla/5.0 Firefox/124.0":                              "Firefox",
		"Mozilla/5.0 Chrome/123.0.0.0 Safari/537.36 Edg/123.0.0": "Edge",
	}
	for input, want := range cases {
		if got := classifyBrowser(input); got != want {
			t.Fatalf("classifyBrowser(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildMetric(t *testing.T) {
	t.Parallel()

	metric := buildMetric("Page views", 42, 30)
	if metric.Change != 12 || !metric.TrendUp {
		t.Fatalf("unexpected metric: %#v", metric)
	}
}

func TestTrafficBucketsIncludeInactiveDates(t *testing.T) {
	now := time.Date(2026, 12, 11, 18, 37, 0, 0, time.UTC)
	for _, tc := range []struct {
		period string
		count  int
		first  string
	}{
		{"24h", 24, "2026-12-10T19:00:00Z"},
		{"7d", 7, "2026-12-05T00:00:00Z"},
		{"30d", 30, "2026-11-12T00:00:00Z"},
	} {
		t.Run(tc.period, func(t *testing.T) {
			window, bucket := periodWindow(tc.period)
			start := periodStart(now, window, bucket)
			active := now.Truncate(bucketStep(bucket))
			points := completeTimeseries(start, now, bucket, map[time.Time]TimeseriesPoint{active: {PageViews: 9, UniqueVisitors: 3}})
			if len(points) != tc.count {
				t.Fatalf("got %d buckets, want %d", len(points), tc.count)
			}
			if points[0].BucketStart.Format(time.RFC3339) != tc.first {
				t.Fatalf("unexpected start: %s", points[0].BucketStart)
			}
			total := 0
			for _, point := range points {
				total += point.PageViews
				if point.BucketStart != active && (point.PageViews != 0 || point.UniqueVisitors != 0) {
					t.Fatalf("inactive bucket contains traffic: %#v", point)
				}
			}
			if total != 9 || points[len(points)-1].UniqueVisitors != 3 {
				t.Fatalf("traffic changed: %#v", points)
			}
			empty := completeTimeseries(start, now, bucket, nil)
			if len(empty) != tc.count {
				t.Fatalf("empty period lost dates: %d", len(empty))
			}
		})
	}
}

func TestTrafficBucketsUseUTCAndExcludeNextBoundary(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 30, 0, 0, time.FixedZone("test", 19800))
	window, bucket := periodWindow("7d")
	start := periodStart(now, window, bucket)
	points := completeTimeseries(start, now, bucket, nil)
	if len(points) != 7 || points[6].BucketStart.Format(time.RFC3339) != "2026-12-31T00:00:00Z" {
		t.Fatalf("unexpected UTC buckets: %#v", points)
	}
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	points = completeTimeseries(end.Add(-24*time.Hour), end, "hour", nil)
	if len(points) != 24 || !points[23].BucketStart.Before(end) {
		t.Fatalf("end boundary included: %#v", points)
	}
}

func TestTrafficWindowAtExactBoundary(t *testing.T) {
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, period := range []string{"24h", "7d", "30d"} {
		window, bucket := periodWindow(period)
		points := completeTimeseries(periodStart(end, window, bucket), end, bucket, nil)
		if len(points) != int(window/bucketStep(bucket)) {
			t.Fatalf("%s at midnight has %d buckets", period, len(points))
		}
	}
}

func TestLocalCalendarBucketsAcrossDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		now      string
		shortDay string
		hours    int
	}{
		{"2026-03-10T14:30:00Z", "2026-03-08", 23},
		{"2026-11-03T14:30:00Z", "2026-11-01", 25},
	} {
		now, _ := time.Parse(time.RFC3339, tc.now)
		start := periodStart(now, 7*24*time.Hour, "day", loc)
		points := completeTimeseries(start, now, "day", nil, loc)
		if len(points) != 7 {
			t.Fatalf("got %d days across DST", len(points))
		}
		for i, p := range points {
			if p.BucketStart.In(loc).Hour() != 0 {
				t.Fatalf("not local midnight: %s", p.BucketStart)
			}
			if i+1 < len(points) && p.BucketStart.In(loc).Format("2006-01-02") == tc.shortDay {
				if got := int(points[i+1].BucketStart.Sub(p.BucketStart).Hours()); got != tc.hours {
					t.Fatalf("DST day is %d hours, want %d", got, tc.hours)
				}
			}
		}
	}
	loc, err = time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 11, 18, 30, 0, 0, time.UTC)
	start := periodStart(now, 24*time.Hour, "hour", loc)
	points := completeTimeseries(start, now, "hour", nil, loc)
	if len(points) != 24 || points[0].BucketStart.In(loc).Minute() != 0 {
		t.Fatalf("bad fractional-offset hours: %#v", points)
	}
}

func TestCalendarBucketsAcrossMidnightClockChange(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	points := completeTimeseries(periodStart(now, 7*24*time.Hour, "day", loc), now, "day", nil, loc)
	if len(points) != 7 {
		t.Fatalf("got %d days", len(points))
	}
	found := false
	for i, point := range points {
		local := point.BucketStart.In(loc)
		if local.Format("2006-01-02") == "2026-09-06" {
			found = true
			if local.Hour() != 1 {
				t.Fatalf("nonexistent midnight not handled: %s", local)
			}
			next := points[i+1].BucketStart.In(loc)
			if next.Day() != 7 || next.Hour() != 0 {
				t.Fatalf("gap shifted following dates: %s", next)
			}
		}
	}
	if !found {
		t.Fatal("missing clock-change date")
	}
}
