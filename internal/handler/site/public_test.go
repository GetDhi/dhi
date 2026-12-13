package site

import (
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"dhi/internal/content"
	"dhi/internal/schema"
	"dhi/internal/theme"
)

func TestLocalizedBasePathWithoutLocalePrefix(t *testing.T) {
	req := httptest.NewRequest("GET", "https://example.com/demo/blog", nil)
	if got := localizedBasePath(req, "demo", ""); got != "/demo" {
		t.Fatalf("got %q", got)
	}
}

func TestAlternateLocaleLinksHiddenWhenLocalizationDisabled(t *testing.T) {
	view := theme.ViewData{
		BasePath: "/demo",
		Site: schema.SiteSettings{
			Localization: schema.LocalizationConfig{
				Enabled:       false,
				DefaultLocale: "en",
				Locales: []schema.LocaleInfo{
					{Code: "en", Label: "English", Direction: "ltr"},
				},
			},
		},
	}
	if links := alternateLocaleLinks(view, content.Entry{}, "blog"); len(links) != 0 {
		t.Fatalf("expected no alternate links, got %#v", links)
	}
}

func TestTruncatePreservesMultilingualText(t *testing.T) {
	for _, text := range []string{strings.Repeat("العربية", 40), strings.Repeat("नमस्ते", 40), strings.Repeat("🍲", 200)} {
		got := truncate(text, 180)
		if !utf8.ValidString(got) || utf8.RuneCountInString(got) != 183 {
			t.Fatalf("invalid truncated text: %q", got)
		}
	}
}

func TestPostAlternateLocaleLinksDoNotRepeatBlogPath(t *testing.T) {
	view := theme.ViewData{Site: schema.SiteSettings{Localization: schema.LocalizationConfig{Enabled: true, DefaultLocale: "en", Locales: []schema.LocaleInfo{{Code: "en"}, {Code: "es"}}}}}
	entry := content.Entry{ID: "post", Translations: []content.TranslationInfo{{Locale: "en", Slug: "pasta"}, {Locale: "es", Slug: "pasta-es"}}}
	links := alternateLocaleLinks(view, entry, "blog")
	if len(links) != 2 || links[0].URL != "/en/blog/pasta" || links[1].URL != "/es/blog/pasta-es" {
		t.Fatalf("invalid alternate links: %+v", links)
	}
}
