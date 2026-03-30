package assets

import "testing"

func TestSanitizeFilename(t *testing.T) {
	got := sanitizeFilename(" Summer Photo 2026!!.png ")
	if got != "summer-photo-2026.png" {
		t.Fatalf("got %q", got)
	}
}
