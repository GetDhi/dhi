package document

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeValueAcceptsLegacyBlocks(t *testing.T) {
	normalized, blockList, err := NormalizeValue([]any{
		map[string]any{
			"type": "heading",
			"data": map[string]any{
				"text":  "Welcome",
				"level": 2,
			},
		},
	}, []string{"heading"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if normalized["type"] != "doc" {
		t.Fatalf("got %#v want doc root", normalized)
	}
	if len(blockList) != 1 || blockList[0].Type != "heading" {
		t.Fatalf("unexpected block list: %#v", blockList)
	}
}

func TestNormalizeValueAcceptsCanonicalDocument(t *testing.T) {
	normalized, blockList, err := NormalizeValue(map[string]any{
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
	}, []string{"paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if normalized["type"] != "doc" {
		t.Fatalf("unexpected normalized document: %#v", normalized)
	}
	if len(blockList) != 1 || blockList[0].Type != "paragraph" {
		t.Fatalf("unexpected block list: %#v", blockList)
	}
}

func TestRenderHTMLAndPlainText(t *testing.T) {
	value := map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type":  "heading",
				"attrs": map[string]any{"level": 2},
				"children": []any{
					map[string]any{"type": "text", "text": "Docs"},
				},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), value, []string{"heading"}, nil)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	if !strings.Contains(rendered, "<h2") {
		t.Fatalf("unexpected rendered output: %q", rendered)
	}

	plain, err := PlainText(value, []string{"heading"})
	if err != nil {
		t.Fatalf("unexpected plain text error: %v", err)
	}
	if plain != "Docs" {
		t.Fatalf("got %q want Docs", plain)
	}
}
