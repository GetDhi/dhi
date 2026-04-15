package document

import (
	"context"
	"strings"
	"testing"

	"dhi/internal/blocks"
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

func TestNormalizeValueAcceptsCanonicalGridDocument(t *testing.T) {
	normalized, blockList, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"id":   "grid-1",
				"type": "grid",
				"children": []any{
					map[string]any{
						"id":   "grid-1-col-1",
						"type": "gridColumn",
						"children": []any{
							map[string]any{
								"id":   "grid-1-col-1-heading",
								"type": "heading",
								"attrs": map[string]any{
									"level": 2,
								},
								"children": []any{
									map[string]any{"type": "text", "text": "Overview"},
								},
							},
						},
					},
					map[string]any{
						"id":   "grid-1-col-2",
						"type": "gridColumn",
						"children": []any{
							map[string]any{
								"id":   "grid-1-col-2-paragraph",
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "Structured content"},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"grid", "heading", "paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	children, ok := normalized["children"].([]any)
	if !ok || len(children) != 1 {
		t.Fatalf("unexpected normalized children: %#v", normalized["children"])
	}
	gridNode, ok := children[0].(map[string]any)
	if !ok || gridNode["type"] != "grid" {
		t.Fatalf("unexpected normalized grid node: %#v", children[0])
	}
	gridChildren, ok := gridNode["children"].([]any)
	if !ok || len(gridChildren) != 2 {
		t.Fatalf("unexpected grid columns: %#v", gridNode["children"])
	}

	if len(blockList) != 1 || blockList[0].Type != "grid" {
		t.Fatalf("unexpected block list: %#v", blockList)
	}
	columns, ok := blockList[0].Data["columns"].([][]blocks.Block)
	if !ok || len(columns) != 2 {
		t.Fatalf("unexpected grid columns in block list: %#v", blockList[0].Data["columns"])
	}
	if len(columns[0]) != 1 || columns[0][0].Type != "heading" {
		t.Fatalf("unexpected left grid column: %#v", columns[0])
	}
	if len(columns[1]) != 1 || columns[1][0].Type != "paragraph" {
		t.Fatalf("unexpected right grid column: %#v", columns[1])
	}
}

func TestNormalizeValueRejectsInvalidCanonicalGridShape(t *testing.T) {
	_, _, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type": "grid",
				"children": []any{
					map[string]any{
						"type": "paragraph",
						"children": []any{
							map[string]any{"type": "text", "text": "This should be inside a grid column"},
						},
					},
					map[string]any{
						"type": "gridColumn",
						"children": []any{
							map[string]any{
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "Valid"},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"grid", "paragraph"})
	if err == nil {
		t.Fatal("expected invalid canonical grid shape to fail")
	}
	if !strings.Contains(err.Error(), "grid nodes may only contain gridColumn nodes") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFromBlocksProducesCanonicalGridColumns(t *testing.T) {
	doc := FromBlocks([]blocks.Block{
		{
			ID:   "blk_grid",
			Type: "grid",
			Data: map[string]any{
				"columns": [][]blocks.Block{
					{
						{ID: "blk_1", Type: "heading", Data: map[string]any{"text": "Left", "level": 2}},
					},
					{
						{ID: "blk_2", Type: "paragraph", Data: map[string]any{"text": "Right"}},
					},
				},
			},
		},
	})

	if len(doc.Children) != 1 || doc.Children[0].Type != "grid" {
		t.Fatalf("unexpected canonical document: %#v", doc)
	}
	if len(doc.Children[0].Children) != 2 {
		t.Fatalf("unexpected canonical grid columns: %#v", doc.Children[0].Children)
	}
	if doc.Children[0].Children[0].Type != "gridColumn" || doc.Children[0].Children[1].Type != "gridColumn" {
		t.Fatalf("expected gridColumn children, got %#v", doc.Children[0].Children)
	}
	if len(doc.Children[0].Children[0].Children) != 1 || doc.Children[0].Children[0].Children[0].Type != "heading" {
		t.Fatalf("unexpected nested left column: %#v", doc.Children[0].Children[0].Children)
	}
	if len(doc.Children[0].Children[1].Children) != 1 || doc.Children[0].Children[1].Children[0].Type != "paragraph" {
		t.Fatalf("unexpected nested right column: %#v", doc.Children[0].Children[1].Children)
	}
}
