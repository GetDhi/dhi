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

	_, _, _, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "", nil, "Check this", "")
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

	_, _, _, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "viewer"}, "internal_notes", "", nil, "Check this", "")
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

	fieldName, locale, anchor, body, suggestedText, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "", "en", nil, "Looks good", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "" || locale != "" || anchor != nil || suggestedText != "" || body != "Looks good" {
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

	_, _, _, _, _, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "", nil, "Translate this", "")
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

	fieldName, locale, anchor, body, suggestedText, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "body", "fr", nil, "Translate this", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "body" || locale != "fr" || anchor != nil || suggestedText != "" || body != "Translate this" {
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

	fieldName, locale, anchor, body, suggestedText, err := validateReviewThreadInput(cc, permissions.RoleDefinition{Name: "editor"}, "summary", "fr", nil, "Shared note", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "summary" || locale != "" || anchor != nil || suggestedText != "" || body != "Shared note" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q", fieldName, locale, body)
	}
}

func TestValidateReviewThreadInputAcceptsDocumentAnchor(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document"},
				},
			},
		},
	}

	fieldName, locale, anchor, body, suggestedText, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"body",
		"",
		&ReviewThreadAnchor{Kind: "text_selection", From: 5, To: 18, Quote: "anchored quote"},
		"Review this selection",
		"Replace this",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fieldName != "body" || locale != "" || suggestedText != "Replace this" || body != "Review this selection" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q", fieldName, locale, body)
	}
	if anchor == nil || anchor.Kind != "text_selection" || anchor.From != 5 || anchor.To != 18 || anchor.Quote != "anchored quote" {
		t.Fatalf("unexpected anchor: %#v", anchor)
	}
}

func TestValidateReviewThreadInputRejectsAnchorWithoutField(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document"},
				},
			},
		},
	}

	_, _, _, _, _, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"",
		"",
		&ReviewThreadAnchor{Kind: "text_selection", From: 1, To: 5, Quote: "text"},
		"Review this",
		"",
	)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}

func TestValidateReviewThreadInputRejectsAnchorForNonDocumentField(t *testing.T) {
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

	_, _, _, _, _, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"title",
		"",
		&ReviewThreadAnchor{Kind: "text_selection", From: 1, To: 5, Quote: "title"},
		"Review this",
		"",
	)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}

func TestValidateReviewThreadInputAllowsCollapsedAnchorForSuggestion(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document"},
				},
			},
		},
	}

	fieldName, locale, anchor, body, suggestedText, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"body",
		"",
		&ReviewThreadAnchor{Kind: "text_selection", From: 10, To: 10, Quote: ""},
		"",
		"added",
	)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if fieldName != "body" || locale != "" || body != "" || suggestedText != "added" {
		t.Fatalf("unexpected normalized values: field=%q locale=%q body=%q suggested=%q", fieldName, locale, body, suggestedText)
	}
	if anchor == nil || anchor.From != 10 || anchor.To != 10 || anchor.Quote != "" {
		t.Fatalf("unexpected anchor: %#v", anchor)
	}
}

func TestValidateReviewThreadInputRejectsMissingAnchorQuote(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document"},
				},
			},
		},
	}

	_, _, _, _, _, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"body",
		"",
		&ReviewThreadAnchor{Kind: "text_selection", From: 2, To: 8, Quote: "   "},
		"Review this",
		"",
	)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}

func TestValidateReviewThreadInputRejectsSuggestedTextWithoutAnchor(t *testing.T) {
	cc := CollectionContext{
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document"},
				},
			},
		},
	}

	_, _, _, _, _, err := validateReviewThreadInput(
		cc,
		permissions.RoleDefinition{Name: "editor"},
		"body",
		"",
		nil,
		"Review this",
		"Suggested replacement",
	)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}
