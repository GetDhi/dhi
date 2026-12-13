package themedef

import "testing"

func TestManifestDefaultsAreValid(t *testing.T) {
	d := Default()
	seen := map[string]bool{}
	for _, s := range d.Settings {
		if seen[s.Name] {
			t.Fatalf("duplicate setting %s", s.Name)
		}
		seen[s.Name] = true
		if err := ValidateFor(d, map[string]any{s.Name: s.Default}, s.Scope); err != nil {
			t.Fatal(err)
		}
	}
}
