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
