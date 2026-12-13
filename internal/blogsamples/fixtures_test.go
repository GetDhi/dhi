package blogsamples

import (
	"context"
	"dhi/internal/schema"
	"strings"
	"testing"
)

func TestSamplesExercisePublicationFormatting(t *testing.T) {
	entries, err := Preview(context.Background(), schema.Space{Site: schema.DefaultSiteSettings("Example")}, "/example", "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 10 {
		t.Fatalf("got %d sample entries", len(entries))
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		if seen[entry.Slug] {
			t.Fatal("duplicate sample slug")
		}
		seen[entry.Slug] = true
		if entry.Slug == "sample-formatting-guide" {
			html := entry.Rendered["body"]
			for _, element := range []string{"<h2", "<h3", "<h4", "<h5", "<h6", "<strong>", "<em>", "<blockquote", "<pre", "<code", "<ul", "<ol", "type=\"checkbox\"", "<table", "<img", "<figcaption", "data-grid-columns=\"2\"", "#sample-checklist"} {
				if !strings.Contains(html, element) {
					t.Errorf("formatting guide missing %s", element)
				}
			}
		}
	}
	for _, name := range []string{"sample-horizon.svg", "sample-studio.svg", "sample-shapes.svg"} {
		if image, ok := Image(name); !ok || !strings.Contains(image, "<svg") {
			t.Fatalf("missing image %s", name)
		}
	}
}
