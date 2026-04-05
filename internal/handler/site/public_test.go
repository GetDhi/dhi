package site

import (
	"net/http/httptest"
	"testing"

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
