package content

import (
	"strings"
	"testing"

	"dhi/internal/schema"
)

func TestSearchTerms(t *testing.T) {
	got := searchTerms(`  "hello" world world a `)
	want := []string{"hello", "world"}
	if len(got) != len(want) {
		t.Fatalf("searchTerms() len = %d, want %d (%#v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("searchTerms()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSearchTitleFallsBackPredictably(t *testing.T) {
	entry := Entry{
		Slug: "hello-world",
		Data: map[string]any{
			"name": "Fallback name",
		},
	}
	if got := searchTitle(entry); got != "Fallback name" {
		t.Fatalf("searchTitle() = %q", got)
	}
}

func TestSearchExcerptHighlightsMatches(t *testing.T) {
	entry := Entry{
		Data: map[string]any{
			"body": "A longer piece of text that mentions analytics tracking without third-party scripts.",
		},
	}
	excerpt := searchExcerpt(entry, []string{"analytics"})
	if excerpt == "" {
		t.Fatal("expected non-empty excerpt")
	}
	if excerpt == "A longer piece of text that mentions analytics tracking without third-party scripts." {
		t.Fatal("expected highlighted snippet, got plain text")
	}
	if want := "<mark>analytics</mark>"; !strings.Contains(excerpt, want) {
		t.Fatalf("expected %q in excerpt %q", want, excerpt)
	}
}

func TestFilterCollectionsByAllowedNames(t *testing.T) {
	collections := []schema.Collection{
		{Name: "posts"},
		{Name: "pages"},
	}

	filtered := filterCollectionsByAllowedNames(collections, []string{"pages"})
	if len(filtered) != 1 || filtered[0].Name != "pages" {
		t.Fatalf("unexpected filtered collections: %#v", filtered)
	}
}
