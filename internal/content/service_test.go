package content

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"dhi/internal/assets"
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

func TestBuildSortClauseUsesSchemaFields(t *testing.T) {
	fields := map[string]schema.FieldDefinition{
		"title": {Name: "title", Type: "text"},
		"price": {Name: "price", Type: "number"},
	}
	readable := map[string]bool{
		"title": true,
		"price": true,
	}

	if got := buildSortClause("-title", "", fields, readable); got != "data->>'title' DESC NULLS LAST" {
		t.Fatalf("got %q", got)
	}
	if got := buildSortClause("price", "", fields, readable); got != "(data->>'price')::numeric ASC NULLS LAST" {
		t.Fatalf("got %q", got)
	}
	if got := buildSortClause("title", "desc", fields, readable); got != "data->>'title' DESC NULLS LAST" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildSortClauseRejectsUnreadableFields(t *testing.T) {
	fields := map[string]schema.FieldDefinition{
		"title":          {Name: "title", Type: "text"},
		"internal_notes": {Name: "internal_notes", Type: "text"},
	}
	readable := map[string]bool{
		"title": true,
	}

	if got := buildSortClause("internal_notes", "", fields, readable); got != "created_at DESC" {
		t.Fatalf("expected fallback sort for unreadable field, got %q", got)
	}
}

func TestParseFilters(t *testing.T) {
	values := url.Values{}
	values.Set("filter[status]", "draft")
	values.Set("filter[title]", "Hello")

	filters := parseFilters(values)
	if filters["status"] != "draft" || filters["title"] != "Hello" {
		t.Fatalf("unexpected filters: %#v", filters)
	}
}

func TestSlugify(t *testing.T) {
	if got := slugify(" Hello, World Again "); got != "hello-world-again" {
		t.Fatalf("got %q", got)
	}
}

func TestDecorateRenderedFields(t *testing.T) {
	service := &Service{
		assets: &assets.Service{},
	}
	cc := CollectionContext{
		Space: schema.Space{ID: "sp_1"},
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document", AllowedBlocks: []string{"paragraph"}},
				},
			},
		},
	}
	entry := Entry{
		ID: "ent_1",
		Data: map[string]any{
			"body": map[string]any{
				"type":    "doc",
				"version": 1,
				"children": []any{
				map[string]any{
						"type": "paragraph",
						"children": []any{
							map[string]any{"type": "text", "text": "Hello world"},
						},
					},
				},
			},
		},
	}

	rendered, err := service.decorateRenderedFields(context.Background(), cc, entry)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(rendered.Rendered["body"], `data-block-type="paragraph"`) || !strings.Contains(rendered.Rendered["body"], ">Hello world</p>") {
		t.Fatalf("unexpected rendered html: %q", rendered.Rendered["body"])
	}
	if rendered.PlainText["body"] != "Hello world" {
		t.Fatalf("unexpected plain text: %q", rendered.PlainText["body"])
	}
}

func TestDecorateRenderedDocumentFields(t *testing.T) {
	service := &Service{
		assets: &assets.Service{},
	}
	cc := CollectionContext{
		Space: schema.Space{ID: "sp_1"},
		Collection: schema.Collection{
			Name: "pages",
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "body", Type: "document", AllowedBlocks: []string{"heading", "paragraph"}},
				},
			},
		},
	}
	entry := Entry{
		ID: "ent_doc_1",
		Data: map[string]any{
			"body": map[string]any{
				"type":    "doc",
				"version": 1,
				"children": []any{
					map[string]any{
						"type": "heading",
						"attrs": map[string]any{
							"level": 2,
						},
						"children": []any{
							map[string]any{"type": "text", "text": "Welcome"},
						},
					},
				},
			},
		},
	}

	rendered, err := service.decorateRenderedFields(context.Background(), cc, entry)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(rendered.Rendered["body"], "<h2") {
		t.Fatalf("unexpected rendered html: %q", rendered.Rendered["body"])
	}
	if rendered.PlainText["body"] != "Welcome" {
		t.Fatalf("unexpected plain text: %q", rendered.PlainText["body"])
	}
}

func TestAllowedBlockTypesUsesCollectionEditorWhitelist(t *testing.T) {
	service := &Service{}
	collection := schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{
				NodeWhitelist: []string{"heading", "paragraph"},
			},
		},
	}

	allowed, err := service.allowedBlockTypes(context.Background(), "demo", collection, schema.FieldDefinition{Name: "body", Type: "document"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(allowed) != 2 || allowed[0] != "heading" || allowed[1] != "paragraph" {
		t.Fatalf("unexpected allowed block types: %#v", allowed)
	}
}

func TestVersioningModeNormalizesLegacyAndCurrentValues(t *testing.T) {
	cases := []struct {
		name string
		mode string
		want string
	}{
		{name: "default", mode: "", want: "timeline_plus_live"},
		{name: "legacy full", mode: "full", want: "timeline"},
		{name: "legacy latest", mode: "latest", want: "snapshot_latest"},
		{name: "timeline", mode: "timeline", want: "timeline"},
		{name: "timeline plus live", mode: "timeline_plus_live", want: "timeline_plus_live"},
		{name: "none", mode: "none", want: "none"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := versioningMode(schema.Collection{
				Settings: schema.CollectionSettings{
					Versioning: schema.CollectionVersioningRules{Mode: tc.mode},
				},
			})
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestFilterEntryForRoleRemovesRestrictedFields(t *testing.T) {
	service := &Service{}
	cc := CollectionContext{
		Collection: schema.Collection{
			Schema: schema.CollectionSchema{
				Fields: []schema.FieldDefinition{
					{Name: "title", Type: "text"},
					{Name: "internal_notes", Type: "text", ReadRoles: []string{"owner", "editor"}},
				},
			},
		},
	}
	entry := Entry{
		Data: map[string]any{
			"title":          "Hello",
			"internal_notes": "Hidden",
		},
	}

	filtered := service.filterEntryForRole(cc, entry, permissions.RoleDefinition{Name: "viewer"})
	if _, ok := filtered.Data["title"]; !ok {
		t.Fatal("expected title to remain visible")
	}
	if _, ok := filtered.Data["internal_notes"]; ok {
		t.Fatal("expected restricted field to be removed")
	}
}

func TestReadableFieldMapReflectsRoleVisibility(t *testing.T) {
	collection := schema.Collection{
		Name: "posts",
		Schema: schema.CollectionSchema{
			Fields: []schema.FieldDefinition{
				{Name: "title", Type: "text"},
				{Name: "internal_notes", Type: "text", ReadRoles: []string{"owner"}},
			},
		},
	}

	readable := readableFieldMap(collection, permissions.RoleDefinition{Name: "viewer"})
	if !readable["title"] {
		t.Fatal("expected title to be readable")
	}
	if readable["internal_notes"] {
		t.Fatal("expected internal_notes to be unreadable")
	}
}

func TestBuildEntryDiff(t *testing.T) {
	leftScheduled := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)
	rightScheduled := leftScheduled.Add(2 * time.Hour)
	diff := buildEntryDiff(
		EntryVersion{
			Version:     1,
			Data:        map[string]any{"title": "Before", "summary": "Old"},
			Status:      "draft",
			Locale:      "en",
			ScheduledAt: &leftScheduled,
		},
		EntryVersion{
			Version:     2,
			Data:        map[string]any{"title": "After", "body": "New"},
			Status:      "scheduled",
			Locale:      "en",
			ScheduledAt: &rightScheduled,
		},
	)

	if diff.Modified["title"][0] != "Before" || diff.Modified["title"][1] != "After" {
		t.Fatalf("unexpected title diff: %#v", diff.Modified["title"])
	}
	if diff.Removed["summary"] != "Old" {
		t.Fatalf("unexpected removed diff: %#v", diff.Removed)
	}
	if diff.Added["body"] != "New" {
		t.Fatalf("unexpected added diff: %#v", diff.Added)
	}
	if diff.Status != [2]string{"draft", "scheduled"} {
		t.Fatalf("unexpected status diff: %#v", diff.Status)
	}
	if diff.ScheduledAt[0] == nil || diff.ScheduledAt[1] == nil || !diff.ScheduledAt[1].Equal(rightScheduled) {
		t.Fatalf("unexpected scheduled diff: %#v", diff.ScheduledAt)
	}
}

func TestIsAllowedStatus(t *testing.T) {
	collection := schema.Collection{
		Settings: schema.CollectionSettings{
			AdditionalStatuses: []schema.CollectionStatus{
				{Value: "in_review", Label: "In Review"},
			},
			Versioning: schema.CollectionVersioningRules{Mode: "full"},
		},
	}
	for _, status := range []string{"draft", "in_review", "scheduled", "published", "archived"} {
		if !isAllowedStatus(collection, status) {
			t.Fatalf("expected %q to be allowed", status)
		}
	}
	if isAllowedStatus(collection, "unknown") {
		t.Fatal("expected unknown status to be rejected")
	}
}

func TestVersionConflictErrorMatchesErrConflict(t *testing.T) {
	err := &VersionConflictError{ExpectedVersion: 2, CurrentVersion: 3}
	if !errors.Is(err, ErrConflict) {
		t.Fatal("expected version conflict error to match ErrConflict")
	}
}

func TestApplyEditingQueueFilter(t *testing.T) {
	conditions := []string{"space_id = $1"}
	args := []any{"space_1"}

	applyEditingQueueFilter("locked_by_others", "user_1", &conditions, &args)
	if len(args) != 2 || args[1] != "user_1" {
		t.Fatalf("unexpected args: %#v", args)
	}
	if !strings.Contains(conditions[len(conditions)-1], "el.user_id <> $2") {
		t.Fatalf("unexpected condition: %q", conditions[len(conditions)-1])
	}

	applyEditingQueueFilter("editing_by_me", "user_1", &conditions, &args)
	if len(args) != 3 || args[2] != "user_1" {
		t.Fatalf("unexpected args after second filter: %#v", args)
	}
	if !strings.Contains(conditions[len(conditions)-1], "el.user_id = $3") {
		t.Fatalf("unexpected condition: %q", conditions[len(conditions)-1])
	}

	applyEditingQueueFilter("recovery_recommended", "user_1", &conditions, &args)
	if !strings.Contains(conditions[len(conditions)-1], "document_collab_checkpoints") {
		t.Fatalf("expected recovery filter to reference document collaboration checkpoints, got %q", conditions[len(conditions)-1])
	}
	if !strings.Contains(conditions[len(conditions)-1], "dcs.updated_at > dcc.updated_at") {
		t.Fatalf("expected recovery filter to compare persisted state freshness, got %q", conditions[len(conditions)-1])
	}

	beforeConditions := len(conditions)
	beforeArgs := len(args)
	applyEditingQueueFilter("unknown", "user_1", &conditions, &args)
	if len(conditions) != beforeConditions || len(args) != beforeArgs {
		t.Fatal("unknown editing queue should not change conditions or args")
	}
}

func TestApplyWorkflowGovernanceReviewQueueFilter(t *testing.T) {
	conditions := []string{"space_id = $1"}
	args := []any{"space_1"}
	collection := schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{WorkflowProfile: "strict"},
		},
	}
	applyWorkflowGovernanceReviewQueueFilter(collection, "overdue_review", &conditions, &args)
	if len(args) != 3 {
		t.Fatalf("expected 3 args after overdue review filter, got %#v", args)
	}
	if !strings.Contains(conditions[len(conditions)-1], "requested_at") {
		t.Fatalf("expected governance condition to reference review timestamps, got %q", conditions[len(conditions)-1])
	}
}

func TestApplyWorkflowGovernanceContributionQueueFilter(t *testing.T) {
	conditions := []string{"space_id = $1"}
	args := []any{"space_1"}
	collection := schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{WorkflowProfile: "strict"},
		},
	}
	applyWorkflowGovernanceContributionQueueFilter(collection, "escalated_triage", &conditions, &args)
	if len(args) != 2 {
		t.Fatalf("expected 2 args after escalated triage filter, got %#v", args)
	}
	if !strings.Contains(conditions[len(conditions)-1], "entry_contribution_states") {
		t.Fatalf("expected governance condition to reference contribution states, got %q", conditions[len(conditions)-1])
	}
}

func TestApplyTranslationQueueFilter(t *testing.T) {
	config := schema.LocalizationConfig{
		Enabled:       true,
		DefaultLocale: "en",
		Locales: []schema.LocaleInfo{
			{Code: "en", Label: "English"},
			{Code: "fr", Label: "French"},
			{Code: "de", Label: "German"},
		},
	}

	t.Run("missing locales", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}

		applyTranslationQueueFilter(config, "missing_locales", &conditions, &args)

		if len(args) != 4 {
			t.Fatalf("unexpected args: %#v", args)
		}
		if !strings.Contains(conditions[len(conditions)-1], "NOT EXISTS") || !strings.Contains(conditions[len(conditions)-1], " OR ") {
			t.Fatalf("unexpected condition: %q", conditions[len(conditions)-1])
		}
	})

	t.Run("unpublished translations", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}

		applyTranslationQueueFilter(config, "unpublished_translations", &conditions, &args)

		if len(args) != 4 {
			t.Fatalf("expected locale args to be reserved for stable placeholder behavior, got %#v", args)
		}
		if !strings.Contains(conditions[len(conditions)-1], "tr.status <> 'published'") {
			t.Fatalf("unexpected condition: %q", conditions[len(conditions)-1])
		}
	})

	t.Run("fully translated", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}

		applyTranslationQueueFilter(config, "fully_translated", &conditions, &args)

		if len(conditions) != 3 {
			t.Fatalf("expected two appended conditions, got %#v", conditions)
		}
		if !strings.Contains(conditions[1], "EXISTS") || !strings.Contains(conditions[1], " AND ") {
			t.Fatalf("unexpected completeness condition: %q", conditions[1])
		}
		if !strings.Contains(conditions[2], "tr.status <> 'published'") {
			t.Fatalf("unexpected status condition: %q", conditions[2])
		}
	})

	t.Run("disabled localization", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}

		applyTranslationQueueFilter(schema.LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales:       []schema.LocaleInfo{{Code: "en", Label: "English"}},
		}, "missing_locales", &conditions, &args)

		if len(conditions) != 1 || len(args) != 1 {
			t.Fatalf("disabled localization should not change query, got conditions=%#v args=%#v", conditions, args)
		}
	})
}

func TestApplyTranslationCompletionPolicyFilter(t *testing.T) {
	config := schema.LocalizationConfig{
		Enabled:       true,
		DefaultLocale: "en",
		Locales: []schema.LocaleInfo{
			{Code: "en", Label: "English"},
			{Code: "fr", Label: "French"},
			{Code: "de", Label: "German"},
		},
	}
	collection := schema.Collection{
		Schema: schema.CollectionSchema{Localized: true},
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{
				TranslationCompletionPolicy: "require_all_locales_live",
			},
		},
	}

	t.Run("optional policy does not change query", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}
		optionalCollection := collection
		optionalCollection.Settings.Editor.TranslationCompletionPolicy = "optional"

		applyTranslationCompletionPolicyFilter(optionalCollection, config, &conditions, &args)

		if len(conditions) != 1 || len(args) != 1 {
			t.Fatalf("optional policy should not change query, got conditions=%#v args=%#v", conditions, args)
		}
	})

	t.Run("require all locales present", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}
		presentCollection := collection
		presentCollection.Settings.Editor.TranslationCompletionPolicy = "require_all_locales_present"

		applyTranslationCompletionPolicyFilter(presentCollection, config, &conditions, &args)

		if len(conditions) != 2 {
			t.Fatalf("expected one appended condition, got %#v", conditions)
		}
		if !strings.Contains(conditions[1], "EXISTS") || !strings.Contains(conditions[1], " AND ") {
			t.Fatalf("unexpected presence condition: %q", conditions[1])
		}
	})

	t.Run("require all locales live", func(t *testing.T) {
		conditions := []string{"space_id = $1"}
		args := []any{"space_1"}

		applyTranslationCompletionPolicyFilter(collection, config, &conditions, &args)

		if len(conditions) != 3 {
			t.Fatalf("expected two appended conditions, got %#v", conditions)
		}
		if !strings.Contains(conditions[2], "tr.status IN ('published', 'scheduled')") {
			t.Fatalf("unexpected live condition: %q", conditions[2])
		}
	})
}

func TestResolveLocaleFallsBackToDefaultWhenSpaceLocalizationDisabled(t *testing.T) {
	cc := CollectionContext{
		Space: schema.Space{
			Site: schema.SiteSettings{
				Localization: schema.LocalizationConfig{
					Enabled:       false,
					DefaultLocale: "en",
					Locales: []schema.LocaleInfo{
						{Code: "en", Label: "English", Direction: "ltr"},
						{Code: "fr", Label: "French", Direction: "ltr"},
					},
				},
			},
		},
		Collection: schema.Collection{
			Name: "posts",
			Schema: schema.CollectionSchema{
				Localized: true,
			},
		},
	}

	locale, err := resolveLocale(cc, "fr")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if locale != "en" {
		t.Fatalf("expected default locale, got %q", locale)
	}
}

func TestLocalizationConfigCollapsesLocalesWhenDisabled(t *testing.T) {
	config := localizationConfig(schema.Space{
		Site: schema.SiteSettings{
			Localization: schema.LocalizationConfig{
				Enabled:       false,
				DefaultLocale: "en",
				Locales: []schema.LocaleInfo{
					{Code: "en", Label: "English", Direction: "ltr"},
					{Code: "ar", Label: "Arabic", Direction: "rtl"},
				},
			},
		},
	})

	if len(config.Locales) != 1 {
		t.Fatalf("expected one operational locale, got %#v", config.Locales)
	}
	if config.Locales[0].Code != "en" {
		t.Fatalf("expected default locale to remain, got %#v", config.Locales[0])
	}
}
