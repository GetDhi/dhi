package locales

import "testing"

func TestCatalogDirectionAndVariants(t *testing.T) {
	for code, want := range map[string]string{
		"en": "ltr", " EN_us ": "ltr", "pt-BR": "ltr", "zh-Hant-TW": "ltr",
		"ar": "rtl", "he": "rtl", "fa": "rtl", "ur": "rtl",
		"az-Latn": "ltr", "az-Arab": "rtl", "ff-Adlm": "rtl", "nqo": "rtl",
	} {
		t.Run(code, func(t *testing.T) {
			language, ok := Lookup(code)
			if !ok || language.Direction != want || language.Label == "" {
				t.Fatalf("Lookup(%q) = %#v, %t; want direction %s", code, language, ok, want)
			}
		})
	}
	for _, code := range []string{"", "../en", "x-private", "zz-unknown"} {
		if _, ok := Lookup(code); ok {
			t.Fatalf("unexpected supported language %q", code)
		}
	}
}
