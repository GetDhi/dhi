package blocks

import (
	"context"
	"strings"
	"testing"
)

func TestValidateValueAcceptsAllowedBlocks(t *testing.T) {
	value := []any{
		map[string]any{
			"type": "heading",
			"data": map[string]any{
				"text":  "Hello",
				"level": 2,
			},
		},
	}

	validated, err := ValidateValue(value, []string{"heading"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(validated) != 1 || validated[0].Type != "heading" {
		t.Fatalf("unexpected blocks: %#v", validated)
	}
}

func TestValidateValueRejectsDisallowedBlock(t *testing.T) {
	value := []any{
		map[string]any{
			"type": "code",
			"data": map[string]any{"code": "fmt.Println(\"hi\")"},
		},
	}

	if _, err := ValidateValue(value, []string{"paragraph"}); err == nil {
		t.Fatal("expected disallowed block validation error")
	}
}

func TestRenderHTML(t *testing.T) {
	blocks := []Block{
		{ID: "blk_1", Type: "paragraph", Data: map[string]any{"text": "Intro"}},
		{ID: "blk_2", Type: "image", Data: map[string]any{"asset_id": "ast_1", "alt": "Alt text", "caption": "Caption"}},
	}

	rendered, err := RenderHTML(context.Background(), blocks, func(ctx context.Context, assetID string) (AssetRef, error) {
		return AssetRef{
			URL:          "/uploads/demo/ast_1/ast_1-image.png",
			OriginalName: "image.png",
		}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(rendered, "<p>Intro</p>") {
		t.Fatalf("unexpected output: %s", rendered)
	}
	if !strings.Contains(rendered, `<img src="/uploads/demo/ast_1/ast_1-image.png" alt="Alt text">`) {
		t.Fatalf("unexpected output: %s", rendered)
	}
	if !strings.Contains(rendered, "<figcaption>Caption</figcaption>") {
		t.Fatalf("unexpected output: %s", rendered)
	}
}

func TestPlainText(t *testing.T) {
	blocks := []Block{
		{ID: "blk_1", Type: "heading", Data: map[string]any{"text": "Hello", "level": 2}},
		{ID: "blk_2", Type: "paragraph", Data: map[string]any{"text": "World"}},
	}

	plain := PlainText(blocks)
	if !strings.Contains(plain, "Hello") || !strings.Contains(plain, "World") {
		t.Fatalf("unexpected plain text: %q", plain)
	}
}
