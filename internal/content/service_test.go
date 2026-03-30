package content

import (
	"net/url"
	"testing"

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
