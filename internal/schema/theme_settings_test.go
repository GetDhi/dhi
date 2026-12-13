package schema

import (
	"encoding/json"
	"testing"
)

func TestAppearanceMigrationAndExplicitClears(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Theme.Settings["comments_title"] = "Readers"
	current.Theme.Settings["footer_text"] = "Old footer"
	current.Theme.Settings["accent_color"] = "#123456"
	current.Theme.Settings["extension_value"] = "keep"
	var patch UpdateSiteInput
	if err := json.Unmarshal([]byte(`{"site":{"publication":{"comments_title":"","footer_text":""},"brand":{"accent_color":"#abcdef"}}}`), &patch); err != nil {
		t.Fatal(err)
	}
	merged, err := patch.mergeSite(current)
	if err != nil {
		t.Fatal(err)
	}
	next, err := ValidateSiteSettings(merged, current)
	if err != nil {
		t.Fatal(err)
	}
	if next.Publication["comments_title"] != "" || next.Publication["footer_text"] != "" {
		t.Fatalf("explicit clears lost: %#v", next.Publication)
	}
	if next.Brand["accent_color"] != "#abcdef" || next.Theme.Settings["extension_value"] != "keep" {
		t.Fatal("shared or extension settings lost")
	}
	var general UpdateSiteInput
	_ = json.Unmarshal([]byte(`{"site":{"tagline":"New tagline"}}`), &general)
	merged, err = general.mergeSite(next)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := ValidateSiteSettings(merged, next)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Brand["accent_color"] != "#abcdef" || saved.Publication["comments_title"] != "" {
		t.Fatal("unrelated save lost appearance")
	}
}
func TestAppearanceRejectsInvalidValues(t *testing.T) {
	current := DefaultSiteSettings("Example")
	tests := []struct {
		name   string
		change func(*SiteSettings)
	}{
		{"unknown theme", func(s *SiteSettings) { s.Theme.Key = "missing" }},
		{"future settings", func(s *SiteSettings) { s.Theme.SettingsVersion = 999 }},
		{"invalid layout", func(s *SiteSettings) { s.Theme.Settings["layout"] = "unknown" }},
		{"invalid color", func(s *SiteSettings) { s.Brand = map[string]any{"text_color": "red;display:none"} }},
		{"invalid toggle", func(s *SiteSettings) { s.Theme.Settings["show_images"] = "false" }},
		{"invalid override", func(s *SiteSettings) { s.Theme.Settings["override_text_color"] = "red" }},
		{"unsafe image", func(s *SiteSettings) { s.Publication = map[string]any{"intro_image": "javascript:alert(1)"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := DefaultSiteSettings("Example")
			tt.change(&next)
			if _, err := ValidateSiteSettings(next, current); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestBlogStarterSchemaIsValid(t *testing.T) {
	def, _ := FindBuiltinTemplate("blog")
	for _, collection := range def.Collections {
		if _, err := ValidateCollectionSchema(collection.Schema); err != nil {
			t.Fatalf("%s: %v", collection.Name, err)
		}
	}
}

func TestAppearanceMigratesStoredLegacyValues(t *testing.T) {
	legacy := DefaultSiteSettings("Example")
	legacy.Theme.Settings["accent_color"] = "#abcdef"
	legacy.Theme.Settings["comments_title"] = "Custom comments"
	next, err := ValidateSiteSettings(legacy, DefaultSiteSettings("Example"))
	if err != nil {
		t.Fatal(err)
	}
	if next.Brand["accent_color"] != "#abcdef" || next.Publication["comments_title"] != "Custom comments" {
		t.Fatalf("legacy choices changed: %#v %#v", next.Brand, next.Publication)
	}
}

func TestAppearanceResetRemovesOverrides(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Publication = map[string]any{"intro_title": "Custom"}
	current.Theme.Settings["override_accent_color"] = "#abcdef"
	var patch UpdateSiteInput
	_ = json.Unmarshal([]byte(`{"site":{"publication":{"intro_title":null},"theme":{"key":"default","settings":{"override_accent_color":null}}}}`), &patch)
	merged, err := patch.mergeSite(current)
	if err != nil {
		t.Fatal(err)
	}
	next, err := ValidateSiteSettings(merged, current)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := next.Publication["intro_title"]; ok {
		t.Fatal("intro override was not reset")
	}
	if _, ok := next.Theme.Settings["override_accent_color"]; ok {
		t.Fatal("color override was not reset")
	}
}
