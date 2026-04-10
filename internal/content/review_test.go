package content

import (
	"errors"
	"testing"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

func TestCollectionFieldByNameFindsField(t *testing.T) {
	field, ok := collectionFieldByName(schema.Collection{
		Schema: schema.CollectionSchema{
			Fields: []schema.FieldDefinition{
				{Name: "title", Type: "text"},
				{Name: "body", Type: "document"},
			},
		},
	}, "body")
	if !ok {
		t.Fatal("expected field lookup to succeed")
	}
	if field.Name != "body" {
		t.Fatalf("got %q", field.Name)
	}
}

func TestReviewThreadVisibleToRoleHidesRestrictedField(t *testing.T) {
	collection := schema.Collection{
		Name: "posts",
		Schema: schema.CollectionSchema{
			Fields: []schema.FieldDefinition{
				{Name: "title", Type: "text"},
				{Name: "internal_notes", Type: "text", ReadRoles: []string{"owner", "editor"}},
			},
		},
	}

	if reviewThreadVisibleToRole(collection, permissions.RoleDefinition{Name: "viewer"}, "internal_notes") {
		t.Fatal("expected hidden field thread to be hidden from viewer")
	}
	if !reviewThreadVisibleToRole(collection, permissions.RoleDefinition{Name: "editor"}, "internal_notes") {
		t.Fatal("expected editor to see thread on internal_notes")
	}
}

func TestValidateReviewThreadInputRejectsUnknownField(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "title", Type: "text"},
				},
			},
		},
	}

	_, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "", "Check this")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}

func TestValidateReviewThreadInputRejectsHiddenField(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "internal_notes", Type: "text", ReadRoles: []string{"owner"}},
				},
			},
		},
	}

	_, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "viewer"}, "internal_notes", "", "Check this")
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden error, got %v", err)
	}
}

func TestValidateReviewThreadInputAcceptsGeneralThread(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "title", Type: "text"},
				},
			},
		},
	}

	fieldName, locale, body, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "", "en", "Looks good")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "" || locale != "" || body != "Looks good" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q", fieldName, locale, body)
	}
}

func TestValidateReviewThreadInputRequiresLocaleForLocalizedField(t *testing.T) {
	cc := CollectionContext{
		Space: schema.Space{
			Site: schema.SiteSettings{
				Localization: schema.LocalizationConfig{
					Enabled:       true,
					DefaultLocale: "en",
					Locales: []schema.LocaleInfo{
						{Code: "en", Label: "English"},
						{Code: "fr", Label: "French"},
					},
				},
			},
		},
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Localized: true,
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document", Localized: true},
				},
			},
		},
	}

	_, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "", "Translate this")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}

func TestValidateReviewThreadInputAcceptsLocalizedFieldLocale(t *testing.T) {
	cc := CollectionContext{
		Space: schema.Space{
			Site: schema.SiteSettings{
				Localization: schema.LocalizationConfig{
					Enabled:       true,
					DefaultLocale: "en",
					Locales: []schema.LocaleInfo{
						{Code: "en", Label: "English"},
						{Code: "fr", Label: "French"},
					},
				},
			},
		},
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Localized: true,
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document", Localized: true},
					{Name: "summary", Type: "text"},
				},
			},
		},
	}

	fieldName, locale, body, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "fr", "Translate this")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "body" || locale != "fr" || body != "Translate this" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q", fieldName, locale, body)
	}
}

func TestValidateReviewThreadInputClearsLocaleForSharedField(t *testing.T) {
	cc := CollectionContext{
		Space: schema.Space{
			Site: schema.SiteSettings{
				Localization: schema.LocalizationConfig{
					Enabled:       true,
					DefaultLocale: "en",
					Locales: []schema.LocaleInfo{
						{Code: "en", Label: "English"},
						{Code: "fr", Label: "French"},
					},
				},
			},
		},
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Localized: true,
				Fields: []schema.FieldDefinition{
					{Name: "summary", Type: "text"},
				},
			},
		},
	}

	fieldName, locale, body, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "summary", "fr", "Shared note")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "summary" || locale != "" || body != "Shared note" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q", fieldName, locale, body)
	}
}
