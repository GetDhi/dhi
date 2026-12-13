package theme

import (
	"dhi/internal/schema"
	"strings"
	"testing"
)

func TestSharedBrandAndThemeOverrides(t *testing.T) {
	site := schema.DefaultSiteSettings("Example")
	site.Brand = map[string]any{"accent_color": "#123456"}
	site.Publication = map[string]any{"comments_title": "Readers", "footer_text": ""}
	site.Theme.Settings["accent_color"] = "#654321"
	site.Theme.Settings["override_accent_color"] = "#abcdef"
	if EffectiveOptions(site)["accent_color"] != "#123456" {
		t.Fatal("brand should supersede legacy settings")
	}
	site.Theme.Settings["use_brand_overrides"] = true
	if EffectiveOptions(site)["accent_color"] != "#abcdef" {
		t.Fatal("theme override missing")
	}
	if EffectiveOptions(site)["comments_title"] != "Readers" || EffectiveOptions(site)["footer_text"] != "" {
		t.Fatal("shared copy lost")
	}
}
func TestPublicationLayoutsAndNewsletterPolicy(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatal(err)
	}
	for _, layout := range []string{"editorial", "journal", "magazine"} {
		site := schema.DefaultSiteSettings("Example")
		site.Theme.Settings["layout"] = layout
		site.Publication = map[string]any{"newsletter_enabled": false}
		var out strings.Builder
		if err = service.Render(&out, "home.html", ViewData{Site: site, Newsletter: NewsletterSignup{Enabled: true}}); err != nil {
			t.Fatal(err)
		}
		html := out.String()
		if !strings.Contains(html, "layout-"+layout) || strings.Contains(html, "data-newsletter-form data-action") || strings.Contains(html, "Phase 6") {
			t.Fatalf("invalid %s rendering", layout)
		}
		if !strings.Contains(html, "<h1>Example</h1>") {
			t.Fatal("missing default introduction")
		}
	}
}

func TestNewsletterPositionAndStaticExport(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatal(err)
	}
	site := schema.DefaultSiteSettings("Example")
	site.Theme.Settings["newsletter_placement"] = "homepage"
	site.Publication = map[string]any{"newsletter_collect_name": true}
	var out strings.Builder
	if err := service.Render(&out, "home.html", ViewData{Site: site, Newsletter: NewsletterSignup{Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Count(html, "data-newsletter-form data-action") != 1 || strings.Index(html, "data-newsletter-form data-action") > strings.Index(html, "Latest writing") {
		t.Fatal("homepage signup misplaced or repeated")
	}
	if !strings.Contains(html, `name="name"`) {
		t.Fatal("optional subscriber name missing")
	}
	out.Reset()
	if err := service.Render(&out, "home.html", ViewData{Site: site, StaticExport: true, Newsletter: NewsletterSignup{Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "data-newsletter-form data-action") {
		t.Fatal("static export contains a signup form")
	}
}
