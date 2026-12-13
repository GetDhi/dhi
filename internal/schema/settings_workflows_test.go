package schema

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSiteSettingsPreserveThemePresentationAcrossPatches(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Theme.Settings["comments_layout"] = "stacked"
	current.Theme.Settings["comments_show_count"] = false
	current.Theme.Settings["comments_title"] = "Reader discussion"
	current.Theme.Settings["custom_option"] = "keep"
	for _, patch := range []string{
		`{"site":{"regional":{"timezone":"Asia/Kolkata"}}}`,
		`{"site":{"email":{"from_name":"Editor","from_email":"editor@example.com"}}}`,
		`{"site":{"theme":{"key":"default","settings":{"accent_color":"#123456","comments_title":"Talk"}}}}`,
	} {
		var input UpdateSiteInput
		if err := json.Unmarshal([]byte(patch), &input); err != nil {
			t.Fatal(err)
		}
		merged, err := input.mergeSite(current)
		if err != nil {
			t.Fatal(err)
		}
		next, err := ValidateSiteSettings(merged, current)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"comments_layout", "comments_show_count", "custom_option"} {
			if !reflect.DeepEqual(next.Theme.Settings[key], current.Theme.Settings[key]) {
				t.Fatalf("%s lost after %s", key, patch)
			}
		}
		if next.Theme.Settings["comments_title"] != merged.Theme.Settings["comments_title"] {
			t.Fatal("comment title not saved")
		}
		current = next
	}
}

func TestSiteSettingsCanClearEmailAndSEODefaults(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Email = SiteEmail{FromName: "Editor", FromEmail: "editor@example.com", ReplyToEmail: "reply@example.com", FooterText: "Footer", FooterHTML: "<p>Footer</p>"}
	var input UpdateSiteInput
	if err := json.Unmarshal([]byte(`{"site":{"email":{"from_name":"","from_email":"","reply_to_email":"","footer_text":"","footer_html":""},"seo":{"title_suffix":"","description":""}}}`), &input); err != nil {
		t.Fatal(err)
	}
	merged, err := input.mergeSite(current)
	if err != nil {
		t.Fatal(err)
	}
	next, err := ValidateSiteSettings(merged, current)
	if err != nil {
		t.Fatal(err)
	}
	if next.Email.FromEmail != "" || next.Email.ReplyToEmail != "" || next.Email.FooterText != "" || next.Email.FooterHTML != "" || next.SEO.TitleSuffix != "" {
		t.Fatalf("could not clear settings: %#v %#v", next.Email, next.SEO)
	}
	if next.Regional != current.Regional {
		t.Fatal("email update changed regional settings")
	}
}

func TestEmailAndSEOPatchPreservesOmittedNestedFields(t *testing.T) {
	current := DefaultSiteSettings("Example")
	current.Email = SiteEmail{FromName: "Editor", FromEmail: "editor@example.com", ReplyToEmail: "reply@example.com", FooterText: "Footer", FooterHTML: "<p>Footer</p>"}
	current.SEO.Description = "Keep the description"
	var input UpdateSiteInput
	if err := json.Unmarshal([]byte(`{"site":{"email":{"reply_to_email":""},"seo":{"title_suffix":""}}}`), &input); err != nil {
		t.Fatal(err)
	}
	merged, err := input.mergeSite(current)
	if err != nil {
		t.Fatal(err)
	}
	next, err := ValidateSiteSettings(merged, current)
	if err != nil {
		t.Fatal(err)
	}
	if next.Email.FromEmail != current.Email.FromEmail || next.Email.FooterHTML != current.Email.FooterHTML || next.SEO.Description != current.SEO.Description {
		t.Fatal("patch cleared omitted nested settings")
	}
	if next.Email.ReplyToEmail != "" || next.SEO.TitleSuffix != "" {
		t.Fatal("explicit clears did not persist")
	}
}
