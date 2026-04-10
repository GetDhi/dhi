package schema

import "testing"

func TestValidateCollectionSchemaRejectsDuplicateFields(t *testing.T) {
	_, err := ValidateCollectionSchema(CollectionSchema{
		Fields: []FieldDefinition{
			{Name: "title", Type: "text"},
			{Name: "title", Type: "text"},
		},
	})
	if err == nil {
		t.Fatal("expected duplicate field validation error")
	}
}

func TestValidateCollectionSchemaNormalizesFieldLabels(t *testing.T) {
	schema, err := ValidateCollectionSchema(CollectionSchema{
		Fields: []FieldDefinition{
			{Name: "publish_date", Type: "date"},
			{Name: "is_featured", Type: "boolean", Label: "Featured"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if schema.Fields[0].Label != "Publish Date" {
		t.Fatalf("got %q want %q", schema.Fields[0].Label, "Publish Date")
	}
	if schema.Fields[1].Label != "Featured" {
		t.Fatalf("got %q want %q", schema.Fields[1].Label, "Featured")
	}
}

func TestValidateRelationFieldRequiresTarget(t *testing.T) {
	_, err := ValidateFieldDefinition(FieldDefinition{Name: "author", Type: "relation"})
	if err == nil {
		t.Fatal("expected relation validation error")
	}
}

func TestValidateSpaceInputGeneratesSlugFromName(t *testing.T) {
	space, err := ValidateSpaceInput(CreateSpaceInput{Name: "My Blog Space"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if space.Slug != "my-blog-space" {
		t.Fatalf("got %q want %q", space.Slug, "my-blog-space")
	}
}

func TestValidateBlocksFieldAllowedBlocks(t *testing.T) {
	field, err := ValidateFieldDefinition(FieldDefinition{
		Name:          "body",
		Type:          "blocks",
		AllowedBlocks: []string{"paragraph", "heading", "paragraph"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(field.AllowedBlocks) != 2 {
		t.Fatalf("unexpected allowed blocks: %#v", field.AllowedBlocks)
	}
}

func TestValidateBlocksFieldRejectsUnsupportedBlockType(t *testing.T) {
	_, err := ValidateFieldDefinition(FieldDefinition{
		Name:          "body",
		Type:          "blocks",
		AllowedBlocks: []string{"video"},
	})
	if err == nil {
		t.Fatal("expected block type validation error")
	}
}

func TestValidateDocumentFieldAllowedBlocks(t *testing.T) {
	field, err := ValidateFieldDefinition(FieldDefinition{
		Name:          "body",
		Type:          "document",
		AllowedBlocks: []string{"paragraph", "heading", "paragraph"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(field.AllowedBlocks) != 2 {
		t.Fatalf("unexpected allowed blocks: %#v", field.AllowedBlocks)
	}
}

func TestValidateCollectionSettingsNormalizesEditorSettings(t *testing.T) {
	settings, err := ValidateCollectionSettings(CollectionSettings{
		Editor: CollectionEditorSettings{
			WorkflowProfile:  "STRICT",
			DefaultWorkspace: "review",
			AllowedWorkspaces: []string{
				"review",
				"fullscreen",
				"review",
			},
			SourceModes:                 []string{"visual", "source", "visual"},
			PreviewMode:                 "inline",
			LockingPolicy:               "HARD_LOCK",
			ReviewPolicy:                "required",
			SelfApprovalPolicy:          "DISALLOW",
			ReviewAssignmentPolicy:      "REQUIRED",
			RequiredApprovals:           2,
			ContributionMode:            "inbox",
			TranslationCompletionPolicy: "REQUIRE_ALL_LOCALES_LIVE",
			NodeWhitelist:               []string{"heading", "paragraph", "heading"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if settings.Editor.WorkflowProfile != "strict" {
		t.Fatalf("unexpected workflow profile: %#v", settings.Editor)
	}
	if settings.Editor.DefaultWorkspace != "review" {
		t.Fatalf("unexpected default workspace: %#v", settings.Editor)
	}
	if len(settings.Editor.AllowedWorkspaces) != 2 {
		t.Fatalf("unexpected allowed workspaces: %#v", settings.Editor.AllowedWorkspaces)
	}
	if len(settings.Editor.SourceModes) != 2 {
		t.Fatalf("unexpected source modes: %#v", settings.Editor.SourceModes)
	}
	if settings.Editor.LockingPolicy != "hard_lock" {
		t.Fatalf("unexpected locking policy: %#v", settings.Editor)
	}
	if settings.Editor.SelfApprovalPolicy != "disallow" {
		t.Fatalf("unexpected self approval policy: %#v", settings.Editor)
	}
	if settings.Editor.ReviewAssignmentPolicy != "required" {
		t.Fatalf("unexpected review assignment policy: %#v", settings.Editor)
	}
	if settings.Editor.RequiredApprovals != 2 {
		t.Fatalf("unexpected required approvals: %#v", settings.Editor)
	}
	if settings.Editor.TranslationCompletionPolicy != "require_all_locales_live" {
		t.Fatalf("unexpected translation completion policy: %#v", settings.Editor)
	}
	if len(settings.Editor.NodeWhitelist) != 2 {
		t.Fatalf("unexpected node whitelist: %#v", settings.Editor.NodeWhitelist)
	}
}

func TestValidateCollectionSettingsAppliesWorkflowProfileDefaults(t *testing.T) {
	settings, err := ValidateCollectionSettings(CollectionSettings{
		Editor: CollectionEditorSettings{
			WorkflowProfile: "community",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if settings.Editor.WorkflowProfile != "community" {
		t.Fatalf("unexpected workflow profile: %#v", settings.Editor)
	}
	if settings.Editor.DefaultWorkspace != "collaborate" {
		t.Fatalf("unexpected default workspace: %#v", settings.Editor)
	}
	if settings.Editor.PreviewMode != "inline" {
		t.Fatalf("unexpected preview mode: %#v", settings.Editor)
	}
	if settings.Editor.LockingPolicy != "soft_warning" {
		t.Fatalf("unexpected locking policy: %#v", settings.Editor)
	}
	if settings.Editor.ContributionMode != "open" {
		t.Fatalf("unexpected contribution mode: %#v", settings.Editor)
	}
	if settings.Editor.TranslationCompletionPolicy != "optional" {
		t.Fatalf("unexpected translation completion policy: %#v", settings.Editor)
	}
	if len(settings.Editor.SourceModes) != 2 {
		t.Fatalf("unexpected source modes: %#v", settings.Editor.SourceModes)
	}
}

func TestValidateCollectionSettingsAllowsProfileOverrides(t *testing.T) {
	settings, err := ValidateCollectionSettings(CollectionSettings{
		Editor: CollectionEditorSettings{
			WorkflowProfile:             "strict",
			ContributionMode:            "inbox",
			RequiredApprovals:           3,
			TranslationCompletionPolicy: "require_all_locales_present",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if settings.Editor.WorkflowProfile != "strict" {
		t.Fatalf("unexpected workflow profile: %#v", settings.Editor)
	}
	if settings.Editor.ReviewPolicy != "required" {
		t.Fatalf("strict profile should require review: %#v", settings.Editor)
	}
	if settings.Editor.LockingPolicy != "hard_lock" {
		t.Fatalf("strict profile should use hard lock: %#v", settings.Editor)
	}
	if settings.Editor.RequiredApprovals != 3 {
		t.Fatalf("expected explicit override to win, got %#v", settings.Editor)
	}
	if settings.Editor.ContributionMode != "inbox" {
		t.Fatalf("expected explicit contribution mode override to win, got %#v", settings.Editor)
	}
	if settings.Editor.TranslationCompletionPolicy != "require_all_locales_present" {
		t.Fatalf("expected explicit translation completion policy override to win, got %#v", settings.Editor)
	}
}

func TestValidateCollectionSettingsNormalizesVersioningModes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "default", input: "", want: "timeline_plus_live"},
		{name: "legacy full", input: "full", want: "timeline"},
		{name: "legacy latest", input: "latest", want: "snapshot_latest"},
		{name: "timeline", input: "timeline", want: "timeline"},
		{name: "timeline plus live", input: "timeline_plus_live", want: "timeline_plus_live"},
		{name: "none", input: "none", want: "none"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings, err := ValidateCollectionSettings(CollectionSettings{
				Versioning: CollectionVersioningRules{Mode: tc.input},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if settings.Versioning.Mode != tc.want {
				t.Fatalf("got %q want %q", settings.Versioning.Mode, tc.want)
			}
		})
	}
}

func TestValidateSiteSettingsNormalizesCollectionsAndTheme(t *testing.T) {
	defaults := DefaultSiteSettings("Kitchen Journal")

	settings, err := ValidateSiteSettings(SiteSettings{
		SiteName:     "Kitchen Journal",
		Tagline:      "Notes from the stove",
		LogoURL:      "/uploads/demo/logo/logo.png",
		PostsPerPage: 12,
		Collections: SiteCollections{
			Posts: "Blog Posts",
			Pages: "site-pages",
			Links: "favorite links",
		},
		Navigation: []NavigationItem{
			{Label: "About", URL: "/about"},
			{Label: "Blog", URL: "/blog"},
		},
		SEO: SiteSEO{
			TitleSuffix: "Kitchen Journal",
			Description: "Recipes and field notes.",
		},
		Theme: SiteTheme{
			Key: "default",
			Settings: map[string]any{
				"accent_color": "#124734",
				"show_sidebar": "true",
				"footer_text":  "Thanks for reading",
			},
		},
	}, defaults)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if settings.Collections.Posts != "blog_posts" {
		t.Fatalf("got %q want %q", settings.Collections.Posts, "blog_posts")
	}
	if settings.Collections.Pages != "site_pages" {
		t.Fatalf("got %q want %q", settings.Collections.Pages, "site_pages")
	}
	if settings.Collections.Links != "favorite_links" {
		t.Fatalf("got %q want %q", settings.Collections.Links, "favorite_links")
	}
	if !settings.Theme.Settings["show_sidebar"].(bool) {
		t.Fatal("expected show_sidebar to normalize to true")
	}
	if settings.LogoURL != "/uploads/demo/logo/logo.png" {
		t.Fatalf("got %q want %q", settings.LogoURL, "/uploads/demo/logo/logo.png")
	}
}

func TestValidateSiteSettingsRejectsIncompleteNavigation(t *testing.T) {
	_, err := ValidateSiteSettings(SiteSettings{
		Navigation: []NavigationItem{{Label: "Broken"}},
	}, DefaultSiteSettings("Docs"))
	if err == nil {
		t.Fatal("expected navigation validation error")
	}
}

func TestValidateSiteSettingsNormalizesLocalization(t *testing.T) {
	settings, err := ValidateSiteSettings(SiteSettings{
		Localization: LocalizationConfig{
			Enabled:       true,
			DefaultLocale: "FR",
			Locales: []LocaleInfo{
				{Code: "EN", Label: "English", Direction: "ltr"},
				{Code: "fr", Label: "Francais", Direction: "rtl"},
			},
		},
	}, DefaultSiteSettings("Docs"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if settings.Localization.DefaultLocale != "fr" {
		t.Fatalf("got %q want %q", settings.Localization.DefaultLocale, "fr")
	}
	if len(settings.Localization.Locales) != 2 {
		t.Fatalf("unexpected locales: %#v", settings.Localization.Locales)
	}
	if settings.Localization.Locales[0].Code != "en" || settings.Localization.Locales[1].Direction != "rtl" {
		t.Fatalf("unexpected localization normalization: %#v", settings.Localization.Locales)
	}
}

func TestValidateSiteSettingsNormalizesCollaboration(t *testing.T) {
	settings, err := ValidateSiteSettings(SiteSettings{
		Collaboration: CollaborationConfig{
			RealtimeEnabled:  false,
			PresenceEnabled:  true,
			ActivityEnabled:  false,
			EntryLockingMode: "hard_lock",
			LeaseTimeoutSecs: 600,
			IdleTimeoutSecs:  120,
		},
	}, DefaultSiteSettings("Docs"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if settings.Collaboration.EntryLockingMode != "hard_lock" {
		t.Fatalf("unexpected collaboration settings: %#v", settings.Collaboration)
	}
	if settings.Collaboration.LeaseTimeoutSecs != 600 || settings.Collaboration.IdleTimeoutSecs != 120 {
		t.Fatalf("unexpected collaboration timing: %#v", settings.Collaboration)
	}
	if settings.Collaboration.RealtimeEnabled {
		t.Fatalf("expected explicit realtime false to persist: %#v", settings.Collaboration)
	}
}

func TestValidateSiteSettingsRejectsMissingDefaultLocale(t *testing.T) {
	_, err := ValidateSiteSettings(SiteSettings{
		Localization: LocalizationConfig{
			Enabled:       true,
			DefaultLocale: "de",
			Locales: []LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		},
	}, DefaultSiteSettings("Docs"))
	if err == nil {
		t.Fatal("expected localization validation error")
	}
}

func TestValidateCollectionSchemaRejectsLocalizedFieldWithoutCollectionLocalization(t *testing.T) {
	_, err := ValidateCollectionSchema(CollectionSchema{
		Fields: []FieldDefinition{
			{Name: "title", Type: "text", Localized: true},
		},
	})
	if err == nil {
		t.Fatal("expected localized field validation error")
	}
}

func TestValidateCollectionSchemaAllowsLocalizedFieldsWhenEnabled(t *testing.T) {
	schema, err := ValidateCollectionSchema(CollectionSchema{
		Localized: true,
		Fields: []FieldDefinition{
			{Name: "title", Type: "text", Localized: true},
			{Name: "slug", Type: "text"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !schema.Localized || !schema.Fields[0].Localized {
		t.Fatalf("unexpected schema: %#v", schema)
	}
}
