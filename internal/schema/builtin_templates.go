package schema

import "dhi/internal/document"

type TemplateDefinition struct {
	Key           string
	Label         string
	Description   string
	SiteName      string
	Collections   []TemplateCollection
	Entries       []TemplateEntry
	Navigation    []NavigationItem
	ThemeSettings map[string]any
	SampleRoutes  []string
}

type TemplateCollection struct {
	Name   string
	Label  string
	Schema CollectionSchema
}

type TemplateEntry struct {
	Collection string
	Slug       string
	Data       map[string]any
}

func BuiltinTemplates() []TemplateDefinition {
	return []TemplateDefinition{
		{
			Key:         "blog",
			Label:       "Blog",
			Description: "A publishing template for posts, pages, and newsletter-ready writing.",
			SiteName:    "My Blog",
			Collections: []TemplateCollection{
				{Name: "authors", Label: "Authors", Schema: CollectionSchema{Fields: []FieldDefinition{
					{Name: "name", Label: "Name", Type: "text", Required: true},
					{Name: "slug", Label: "Slug", Type: "text"},
					{Name: "bio", Label: "Biography", Type: "textarea"},
					{Name: "avatar", Label: "Portrait", Type: "asset"},
					{Name: "website", Label: "Website", Type: "url"},
				}}},
				{Name: "topics", Label: "Topics", Schema: CollectionSchema{Fields: []FieldDefinition{
					{Name: "name", Label: "Name", Type: "text", Required: true},
					{Name: "slug", Label: "Slug", Type: "text"},
					{Name: "description", Label: "Description", Type: "textarea"},
				}}},
				{
					Name:  "posts",
					Label: "Posts",
					Schema: CollectionSchema{Fields: []FieldDefinition{
						{Name: "title", Label: "Title", Type: "text", Required: true},
						{Name: "slug", Label: "Slug", Type: "text"},
						{Name: "excerpt", Label: "Excerpt", Type: "text"},
						{Name: "featured_image", Label: "Featured image", Type: "asset"},
						{Name: "image_alt", Label: "Image description", Type: "text"},
						{Name: "image_caption", Label: "Image caption", Type: "text"},
						{Name: "featured", Label: "Featured post", Type: "boolean"},
						{Name: "authors", Label: "Authors", Type: "relation", Target: "authors", Cardinality: "many_to_many"},
						{Name: "topics", Label: "Topics", Type: "relation", Target: "topics", Cardinality: "many_to_many"},
						{Name: "seo_title", Label: "SEO title", Type: "text"},
						{Name: "seo_description", Label: "SEO description", Type: "textarea"},
						{Name: "body", Label: "Body", Type: "document", Required: true, AllowedNodes: document.BuiltinNodeTypes()},
					}},
				},
				{
					Name:  "pages",
					Label: "Pages",
					Schema: CollectionSchema{Fields: []FieldDefinition{
						{Name: "title", Label: "Title", Type: "text", Required: true},
						{Name: "slug", Label: "Slug", Type: "text"},
						{Name: "body", Label: "Body", Type: "document", Required: true, AllowedNodes: []string{"heading", "paragraph", "quote", "code"}},
					}},
				},
			},
			Entries: []TemplateEntry{
				{Collection: "pages", Slug: "about", Data: map[string]any{"title": "About", "slug": "about", "body": map[string]any{"type": "doc", "version": 1, "children": []any{map[string]any{"type": "paragraph", "children": []any{map[string]any{"type": "text", "text": "Tell your readers what this site is about."}}}}}}},
			},
			Navigation:    []NavigationItem{{Label: "Blog", URL: "/blog"}, {Label: "About", URL: "/about"}, {Label: "Search", URL: "/search"}},
			ThemeSettings: map[string]any{"accent_color": "#315b4c"},
			SampleRoutes:  []string{"/", "/blog", "/about"},
		},
		{
			Key:         "links",
			Label:       "Links",
			Description: "A simple link portfolio with profile pages and curated outgoing links.",
			SiteName:    "My Links",
			Collections: []TemplateCollection{
				{
					Name:  "links",
					Label: "Links",
					Schema: CollectionSchema{Fields: []FieldDefinition{
						{Name: "title", Label: "Title", Type: "text", Required: true},
						{Name: "url", Label: "URL", Type: "text", Required: true},
						{Name: "excerpt", Label: "Excerpt", Type: "text"},
					}},
				},
				{
					Name:  "pages",
					Label: "Pages",
					Schema: CollectionSchema{Fields: []FieldDefinition{
						{Name: "title", Label: "Title", Type: "text", Required: true},
						{Name: "slug", Label: "Slug", Type: "text"},
						{Name: "body", Label: "Body", Type: "document", Required: true, AllowedNodes: []string{"heading", "paragraph"}},
					}},
				},
			},
			Navigation:    []NavigationItem{{Label: "Links", URL: "/links"}},
			ThemeSettings: map[string]any{"accent_color": "#b45309"},
			SampleRoutes:  []string{"/", "/links"},
		},
		{
			Key:         "docs",
			Label:       "Docs",
			Description: "A documentation-oriented starter with pages as the main content type.",
			SiteName:    "My Docs",
			Collections: []TemplateCollection{
				{
					Name:  "pages",
					Label: "Pages",
					Schema: CollectionSchema{Fields: []FieldDefinition{
						{Name: "title", Label: "Title", Type: "text", Required: true},
						{Name: "slug", Label: "Slug", Type: "text"},
						{Name: "body", Label: "Body", Type: "document", Required: true, AllowedNodes: []string{"heading", "paragraph", "quote", "code"}},
					}},
				},
			},
			Entries: []TemplateEntry{
				{Collection: "pages", Slug: "getting-started", Data: map[string]any{"title": "Getting started", "slug": "getting-started", "body": map[string]any{"type": "doc", "version": 1, "children": []any{map[string]any{"type": "heading", "attrs": map[string]any{"level": 2}, "children": []any{map[string]any{"type": "text", "text": "Welcome"}}}, map[string]any{"type": "paragraph", "children": []any{map[string]any{"type": "text", "text": "Use this space to publish documentation and guides."}}}}}}},
			},
			Navigation:    []NavigationItem{{Label: "Docs", URL: "/getting-started"}},
			ThemeSettings: map[string]any{"accent_color": "#1d4ed8"},
			SampleRoutes:  []string{"/", "/getting-started"},
		},
	}
}

func FindBuiltinTemplate(key string) (TemplateDefinition, bool) {
	for _, def := range BuiltinTemplates() {
		if def.Key == key {
			return def, true
		}
	}
	return TemplateDefinition{}, false
}
