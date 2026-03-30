package content

import (
	"context"
	"net/url"
	"testing"

	"dhi/internal/assets"
	"dhi/internal/blocks"
	"dhi/internal/schema"
)

func TestBuildSortClauseUsesSchemaFields(t *testing.T) {
	fields := map[string]schema.FieldDefinition{
		"title": {Name: "title", Type: "text"},
		"price": {Name: "price", Type: "number"},
	}

	if got := buildSortClause("-title", fields); got != "data->>'title' DESC NULLS LAST" {
		t.Fatalf("got %q", got)
	}
	if got := buildSortClause("price", fields); got != "(data->>'price')::numeric ASC NULLS LAST" {
		t.Fatalf("got %q", got)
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
					{Name: "body", Type: "blocks", AllowedBlocks: blocks.SupportedTypes()},
				},
			},
		},
	}
	entry := Entry{
		ID: "ent_1",
		Data: map[string]any{
			"body": []any{
				map[string]any{
					"type": "paragraph",
					"data": map[string]any{"text": "Hello world"},
				},
			},
		},
	}

	rendered, err := service.decorateRenderedFields(context.Background(), cc, entry)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rendered.Rendered["body"] != "<p>Hello world</p>" {
		t.Fatalf("unexpected rendered html: %q", rendered.Rendered["body"])
	}
	if rendered.PlainText["body"] != "Hello world" {
		t.Fatalf("unexpected plain text: %q", rendered.PlainText["body"])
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

	filtered := service.filterEntryForRole(cc, entry, "viewer")
	if _, ok := filtered.Data["title"]; !ok {
		t.Fatal("expected title to remain visible")
	}
	if _, ok := filtered.Data["internal_notes"]; ok {
		t.Fatal("expected restricted field to be removed")
	}
}
