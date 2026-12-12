package schema

import (
	"encoding/json"
	"testing"
)

func TestRegionalPatchPreservesOtherSiteSettings(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Tagline = "Keep this"
	current.LogoURL = "/logo.svg"
	current.Navigation = []NavigationItem{{Label: "Home", URL: "/"}}
	var input UpdateSiteInput
	if err := json.Unmarshal([]byte(`{"site":{"regional":{"timezone":"Asia/Kathmandu"}}}`), &input); err != nil {
		t.Fatal(err)
	}
	merged, err := input.mergeSite(current)
	if err != nil {
		t.Fatal(err)
	}
	next, err := ValidateSiteSettings(merged, current)
	if err != nil {
		t.Fatal(err)
	}
	if next.Tagline != current.Tagline || next.LogoURL != current.LogoURL || len(next.Navigation) != 1 {
		t.Fatalf("patch cleared existing site settings: %#v", next)
	}
	if next.Regional.Timezone != "Asia/Kathmandu" || next.Regional.DateFormat != current.Regional.DateFormat {
		t.Fatalf("regional merge failed: %#v", next.Regional)
	}
	if err := json.Unmarshal([]byte(`{"site":{"tagline":"","navigation":[]}}`), &input); err != nil {
		t.Fatal(err)
	}
	merged, err = input.mergeSite(next)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Tagline != "" || len(merged.Navigation) != 0 || merged.LogoURL != current.LogoURL {
		t.Fatalf("explicit empty values not honored: %#v", merged)
	}
	if err := json.Unmarshal([]byte(`{"site":{"regional":{"unknown":true}}}`), &input); err == nil {
		t.Fatal("unknown field accepted")
	}
}
