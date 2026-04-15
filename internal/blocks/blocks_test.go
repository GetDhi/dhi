package blocks

import (
	"context"
	"strings"
	"testing"

	"dhi/internal/extensionspec"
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

	if !strings.Contains(rendered, `data-block-type="paragraph"`) || !strings.Contains(rendered, ">Intro</p>") {
		t.Fatalf("unexpected output: %s", rendered)
	}
	if !strings.Contains(rendered, `class="dhi-block dhi-block-image"`) || !strings.Contains(rendered, `<img class="dhi-block__image" src="/uploads/demo/ast_1/ast_1-image.png" alt="Alt text" loading="lazy" decoding="async">`) {
		t.Fatalf("unexpected output: %s", rendered)
	}
	if !strings.Contains(rendered, `<figcaption class="dhi-block__caption">Caption</figcaption>`) {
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

func TestValidateValueAcceptsListDividerAndTable(t *testing.T) {
	value := []any{
		map[string]any{
			"type": "list",
			"data": map[string]any{
				"style": "unordered",
				"items": []any{"One", "Two"},
			},
		},
		map[string]any{
			"type": "divider",
			"data": map[string]any{},
		},
		map[string]any{
			"type": "table",
			"data": map[string]any{
				"has_header": true,
				"rows": []any{
					[]any{"Name", "Role"},
					[]any{"Ada", "Founder"},
				},
			},
		},
	}

	validated, err := ValidateValue(value, []string{"list", "divider", "table"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(validated) != 3 {
		t.Fatalf("unexpected blocks: %#v", validated)
	}
}

func TestRenderHTMLListDividerAndTable(t *testing.T) {
	blocks := []Block{
		{ID: "blk_1", Type: "list", Data: map[string]any{"style": "ordered", "items": []string{"First", "Second"}}},
		{ID: "blk_2", Type: "divider", Data: map[string]any{}},
		{ID: "blk_3", Type: "table", Data: map[string]any{"has_header": true, "rows": [][]string{{"Name", "Role"}, {"Ada", "Founder"}}}},
	}

	rendered, err := RenderHTML(context.Background(), blocks, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, needle := range []string{
		`data-block-type="list"`,
		`data-block-type="divider"`,
		`data-block-type="table"`,
		`data-list-style="ol"`,
		`<hr class="dhi-block dhi-block-divider"`,
		`<figure class="dhi-block dhi-block-table"`,
		`<th scope="col">Name</th>`,
		`<td>Founder</td>`,
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("expected rendered html to contain %q, got %s", needle, rendered)
		}
	}
}

func TestValidateValueAcceptsGridWithNestedBlocks(t *testing.T) {
	value := []any{
		map[string]any{
			"type": "grid",
			"data": map[string]any{
				"columns": []any{
					[]any{
						map[string]any{
							"type": "heading",
							"data": map[string]any{"text": "Left", "level": 2},
						},
					},
					[]any{
						map[string]any{
							"type": "paragraph",
							"data": map[string]any{"text": "Right"},
						},
					},
				},
			},
		},
	}

	validated, err := ValidateValue(value, []string{"grid", "heading", "paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(validated) != 1 || validated[0].Type != "grid" {
		t.Fatalf("unexpected blocks: %#v", validated)
	}
}

func TestRenderHTMLAndPlainTextForGrid(t *testing.T) {
	blocks := []Block{
		{
			ID:   "blk_grid",
			Type: "grid",
			Data: map[string]any{
				"columns": [][]Block{
					{
						{ID: "blk_1", Type: "heading", Data: map[string]any{"text": "Overview", "level": 2}},
					},
					{
						{ID: "blk_2", Type: "paragraph", Data: map[string]any{"text": "Structured content"}},
					},
				},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), blocks, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, needle := range []string{
		`data-block-type="grid"`,
		`data-grid-columns="2"`,
		`class="dhi-block__grid-column" data-grid-column="0"`,
		`>Overview</h2>`,
		`>Structured content</p>`,
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("expected rendered html to contain %q, got %s", needle, rendered)
		}
	}

	plain := PlainText(blocks)
	if !strings.Contains(plain, "Overview") || !strings.Contains(plain, "Structured content") {
		t.Fatalf("unexpected plain text: %q", plain)
	}
}

func TestRenderHTMLExtensionBlocksExposeSemanticAttributes(t *testing.T) {
	RegisterExtensionDefinitions([]extensionspec.BlockType{
		{Key: "callout", Name: "Callout", Style: "callout"},
		{Key: "button", Name: "Button", Style: "button"},
	})
	defer RegisterExtensionDefinitions(nil)

	blocks := []Block{
		{
			ID:   "blk_callout",
			Type: "callout",
			Data: map[string]any{
				"tone":  "warning",
				"title": "Heads up",
				"body":  "Review this carefully.",
			},
		},
		{
			ID:   "blk_button",
			Type: "button",
			Data: map[string]any{
				"label":   "Open docs",
				"url":     "/docs",
				"variant": "secondary",
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), blocks, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, needle := range []string{
		`data-extension-block="callout"`,
		`data-extension-key="callout"`,
		`data-tone="warning"`,
		`data-extension-block-wrapper="button"`,
		`data-extension-block="button"`,
		`data-extension-key="button"`,
		`data-variant="secondary"`,
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("expected rendered html to contain %q, got %s", needle, rendered)
		}
	}
}

func TestRenderHTMLPreservesPartiallySupportedAndUnsupportedExtensionBlocks(t *testing.T) {
	RegisterExtensionDefinitions([]extensionspec.BlockType{
		{
			Key:   "promo-callout",
			Name:  "Promo callout",
			Style: "callout",
			Fields: []extensionspec.SettingField{
				{Key: "tone", Type: "text"},
				{Key: "title", Type: "text"},
				{Key: "body", Type: "textarea"},
				{Key: "cta_label", Type: "text"},
			},
		},
		{
			Key:   "hero-banner",
			Name:  "Hero banner",
			Style: "banner",
			Fields: []extensionspec.SettingField{
				{Key: "title", Type: "text"},
			},
		},
	})
	defer RegisterExtensionDefinitions(nil)

	rendered, err := RenderHTML(context.Background(), []Block{
		{
			ID:   "blk_partial",
			Type: "promo-callout",
			Data: map[string]any{
				"tone":      "info",
				"title":     "Big launch",
				"body":      "Something important is here.",
				"cta_label": "Open",
			},
		},
		{
			ID:   "blk_unsupported",
			Type: "hero-banner",
			Data: map[string]any{
				"title": "Launch week",
			},
		},
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, needle := range []string{
		`data-extension-block-placeholder="true"`,
		`data-extension-key="promo-callout"`,
		`data-extension-support-level="partial"`,
		`data-extension-key="hero-banner"`,
		`data-extension-support-level="unsupported"`,
		`Promo callout`,
		`Hero banner`,
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("expected rendered html to contain %q, got %s", needle, rendered)
		}
	}
}

func TestPlainTextPreservesExtensionContentForUnsupportedRendererPaths(t *testing.T) {
	RegisterExtensionDefinitions([]extensionspec.BlockType{
		{
			Key:   "promo-callout",
			Name:  "Promo callout",
			Style: "callout",
			Fields: []extensionspec.SettingField{
				{Key: "tone", Type: "text"},
				{Key: "title", Type: "text"},
				{Key: "body", Type: "textarea"},
				{Key: "cta_label", Type: "text"},
			},
		},
	})
	defer RegisterExtensionDefinitions(nil)

	plain := PlainText([]Block{
		{
			ID:   "blk_partial",
			Type: "promo-callout",
			Data: map[string]any{
				"title":     "Big launch",
				"body":      "Something important is here.",
				"cta_label": "Open",
			},
		},
	})

	for _, needle := range []string{"Promo callout", "Big launch", "Something important is here.", "Open"} {
		if !strings.Contains(plain, needle) {
			t.Fatalf("expected plain text to contain %q, got %q", needle, plain)
		}
	}
}

func TestDefinitionsExposeStableBlockContracts(t *testing.T) {
	definitions := Definitions()
	if len(definitions) == 0 {
		t.Fatal("expected block definitions")
	}

	image, ok := DefinitionFor("image")
	if !ok {
		t.Fatal("expected image block definition")
	}
	if image.Fields[0].Name != "asset_id" || !image.Fields[0].Required {
		t.Fatalf("unexpected image definition: %#v", image)
	}

	grid, ok := DefinitionFor("grid")
	if !ok {
		t.Fatal("expected grid block definition")
	}
	if len(grid.Fields) != 1 || grid.Fields[0].Name != "columns" || !grid.Fields[0].Required {
		t.Fatalf("unexpected grid definition: %#v", grid)
	}
}
