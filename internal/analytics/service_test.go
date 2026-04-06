package analytics

import "testing"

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
