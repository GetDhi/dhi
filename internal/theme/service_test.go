package theme

import (
	"strings"
	"testing"

	"dhi/internal/schema"
)

func TestRenderHomeTemplate(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out strings.Builder
	err = service.Render(&out, "home.html", ViewData{
		Space: schema.Space{
			Slug: "demo",
			Site: schema.SiteSettings{
				SiteName: "Demo Site",
				LogoURL:  "/uploads/demo/logo/logo.png",
				SEO: schema.SiteSEO{
					TitleSuffix: "Demo Site",
				},
				Theme: schema.SiteTheme{
					Key:      "default",
					Settings: map[string]any{"accent_color": "#0f766e"},
				},
			},
		},
		Site: schema.SiteSettings{
			SiteName: "Demo Site",
			LogoURL:  "/uploads/demo/logo/logo.png",
			SEO: schema.SiteSEO{
				TitleSuffix: "Demo Site",
			},
			Theme: schema.SiteTheme{
				Key:      "default",
				Settings: map[string]any{"accent_color": "#0f766e"},
			},
		},
		BasePath:        "/demo",
		PageTitle:       "Demo Site",
		MetaDescription: "Demo description",
		CanonicalURL:    "http://example.test/demo/",
		FeedURL:         "http://example.test/demo/rss.xml",
	})
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}

	rendered := out.String()
	if !strings.Contains(rendered, "Demo Site") {
		t.Fatalf("expected site name in output: %s", rendered)
	}
	if !strings.Contains(rendered, "/demo/_themes/default/style.css") {
		t.Fatalf("expected theme stylesheet in output: %s", rendered)
	}
	if !strings.Contains(rendered, `<img class="brand-mark" src="/uploads/demo/logo/logo.png" alt="Demo Site">`) {
		t.Fatalf("expected branded header in output: %s", rendered)
	}
}

func TestLanguageSwitcherAcrossLayouts(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatal(err)
	}
	for _, layout := range []string{"editorial", "journal", "magazine"} {
		site := schema.DefaultSiteSettings("Kitchen")
		site.Theme.Settings["layout"] = layout
		view := ViewData{Site: site, CurrentLocale: schema.LocaleInfo{Code: "es", Label: "Español"}, AlternateLocales: []AlternateLocale{{Code: "en", Label: "English", URL: "/kitchen/en/", Direction: "ltr"}, {Code: "es", Label: "Español", URL: "/kitchen/es/", Direction: "ltr"}, {Code: "ar", Label: "العربية", URL: "/kitchen/ar/", Direction: "rtl"}}}
		var out strings.Builder
		if err := service.Render(&out, "home.html", view); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`aria-label="Language: Español"`, `aria-label="Language"`, `href="/kitchen/ar/" hreflang="ar" lang="ar" dir="rtl"`, `aria-current="page">Español`} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s is missing %s", layout, want)
			}
		}
		view.AlternateLocales = nil
		out.Reset()
		if err := service.Render(&out, "home.html", view); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), `<details class="language-switcher"`) {
			t.Fatal("single-language publication has a language switcher")
		}
	}
}
