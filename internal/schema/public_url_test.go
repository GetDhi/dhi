package schema

import "testing"

func TestPublicationHomeURL(t *testing.T) {
	space := Space{Slug: "kitchen", Site: DefaultSiteSettings("Kitchen")}
	if got := publicationHomeURL(space, ""); got != "/kitchen/" {
		t.Fatal(got)
	}
	space.Site.Localization = LocalizationConfig{
		Enabled: true, DefaultLocale: "es",
		Locales: []LocaleInfo{{Code: "en"}, {Code: "es"}},
	}
	if got := publicationHomeURL(space, ""); got != "/kitchen/es/" {
		t.Fatal(got)
	}
	if got := publicationHomeURL(space, "kitchen.example"); got != "https://kitchen.example/es/" {
		t.Fatal(got)
	}
	space.Site.Localization.Enabled = false
	if got := publicationHomeURL(space, "kitchen.example"); got != "https://kitchen.example/" {
		t.Fatal(got)
	}
	space.Site.Localization.Enabled = true
	space.Site.Localization.Locales = []LocaleInfo{{Code: "es"}}
	if got := publicationHomeURL(space, ""); got != "/kitchen/" {
		t.Fatal(got)
	}
}
