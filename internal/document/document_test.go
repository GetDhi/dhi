package document

import (
	"context"
	"strings"
	"testing"

	"dhi/internal/extensionspec"
)

func TestNormalizeValueRejectsLegacyBlocks(t *testing.T) {
	_, _, err := NormalizeValue([]any{
		map[string]any{
			"type": "heading",
			"data": map[string]any{
				"text":  "Welcome",
				"level": 2,
			},
		},
	}, []string{"heading"})
	if err == nil {
		t.Fatal("expected legacy block arrays to fail")
	}
	if !strings.Contains(err.Error(), "canonical document objects") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNormalizeValueAcceptsCanonicalDocument(t *testing.T) {
	normalized, doc, err := NormalizeValue(map[string]any{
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
	if len(doc.Children) != 1 || doc.Children[0].Type != "paragraph" {
		t.Fatalf("unexpected normalized document children: %#v", doc.Children)
	}
}

func TestNormalizeValueAcceptsEmptyParagraph(t *testing.T) {
	normalized, doc, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type": "paragraph",
			},
		},
	}, []string{"paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	children, ok := normalized["children"].([]any)
	if !ok || len(children) != 1 {
		if len(children) != 0 {
			t.Fatalf("unexpected normalized children: %#v", normalized["children"])
		}
	}

	if len(doc.Children) != 0 {
		t.Fatalf("expected lone trailing empty paragraph to be trimmed, got %#v", doc.Children)
	}
}

func TestNormalizeValueTrimsTrailingEmptyParagraphs(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{"type": "text", "text": "Hello world"},
				},
			},
			map[string]any{
				"type": "paragraph",
			},
		},
	}, []string{"paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(doc.Children) != 1 {
		t.Fatalf("expected trailing empty paragraph to be trimmed, got %#v", doc.Children)
	}
}

func TestNormalizeValuePreservesInteriorEmptyParagraphs(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{"type": "text", "text": "Hello world"},
				},
			},
			map[string]any{
				"type": "paragraph",
			},
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{"type": "text", "text": "Next paragraph"},
				},
			},
		},
	}, []string{"paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(doc.Children) != 3 {
		t.Fatalf("expected interior empty paragraph to be preserved, got %#v", doc.Children)
	}
}

func TestNormalizeValueTrimsTrailingEmptyGridColumnParagraphs(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type":    "doc",
		"version": 1,
		"children": []any{
			map[string]any{
				"type": "grid",
				"children": []any{
					map[string]any{
						"type": "gridColumn",
						"children": []any{
							map[string]any{
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "Left"},
								},
							},
							map[string]any{
								"type": "paragraph",
							},
						},
					},
					map[string]any{
						"type": "gridColumn",
						"children": []any{
							map[string]any{
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "Right"},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"grid", "paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(doc.Children) != 1 || len(doc.Children[0].Children) != 2 {
		t.Fatalf("unexpected grid document: %#v", doc.Children)
	}
	if len(doc.Children[0].Children[0].Children) != 1 {
		t.Fatalf("expected trailing empty paragraph in grid column to be trimmed, got %#v", doc.Children[0].Children[0].Children)
	}
}

func TestNormalizeValuePreservesListItemParagraphChildren(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type":  "list",
				"attrs": map[string]any{"style": "unordered"},
				"children": []any{
					map[string]any{
						"type": "listItem",
						"children": []any{
							map[string]any{
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "item 1"},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"list", "paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	itemChildren := doc.Children[0].Children[0].Children
	if len(itemChildren) != 1 || itemChildren[0].Type != "paragraph" {
		t.Fatalf("expected list item paragraph child to be preserved, got %#v", itemChildren)
	}
}

func TestNormalizeValuePreservesTableCellParagraphChildren(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "table",
				"children": []any{
					map[string]any{
						"type": "tableRow",
						"children": []any{
							map[string]any{
								"type": "tableCell",
								"children": []any{
									map[string]any{
										"type": "paragraph",
										"children": []any{
											map[string]any{"type": "text", "text": "col 1"},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"table", "paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cellChildren := doc.Children[0].Children[0].Children[0].Children
	if len(cellChildren) != 1 || cellChildren[0].Type != "paragraph" {
		t.Fatalf("expected table cell paragraph child to be preserved, got %#v", cellChildren)
	}
}

func TestNormalizeValueRejectsFlatTextListItemChildren(t *testing.T) {
	_, _, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type":  "list",
				"attrs": map[string]any{"style": "unordered"},
				"children": []any{
					map[string]any{
						"type": "listItem",
						"children": []any{
							map[string]any{"type": "text", "text": "item 1"},
						},
					},
				},
			},
		},
	}, []string{"list", "paragraph"})
	if err == nil {
		t.Fatal("expected flat list item text children to fail")
	}
	if !strings.Contains(err.Error(), "listItem nodes require block children") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNormalizeValueRejectsFlatTextTableCellChildren(t *testing.T) {
	_, _, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "table",
				"children": []any{
					map[string]any{
						"type": "tableRow",
						"children": []any{
							map[string]any{
								"type": "tableCell",
								"children": []any{
									map[string]any{"type": "text", "text": "col 1"},
								},
							},
						},
					},
				},
			},
		},
	}, []string{"table", "paragraph"})
	if err == nil {
		t.Fatal("expected flat table cell text children to fail")
	}
	if !strings.Contains(err.Error(), "tableCell nodes require block children") {
		t.Fatalf("unexpected error: %v", err)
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

func TestNormalizeValuePreservesInlineFormattingAttrs(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{
						"type": "text",
						"text": "Styled",
						"attrs": map[string]any{
							"bold":            true,
							"italic":          true,
							"highlight":       "#fef08a",
							"color":           "#1d4ed8",
							"backgroundColor": "#dcfce7",
							"fontFamily":      `Georgia, "Times New Roman", serif`,
							"fontSize":        "18px",
							"lineHeight":      "1.8",
						},
					},
				},
			},
		},
	}, []string{"paragraph"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	child := doc.Children[0].Children[0]
	if child.Type != "text" {
		t.Fatalf("expected text child, got %#v", child)
	}
	if got := child.Attrs["highlight"]; got != "#fef08a" {
		t.Fatalf("expected highlight attr to survive, got %#v", child.Attrs)
	}
	if got := child.Attrs["color"]; got != "#1d4ed8" {
		t.Fatalf("expected color attr to survive, got %#v", child.Attrs)
	}
	if got := child.Attrs["fontFamily"]; got != `Georgia, "Times New Roman", serif` {
		t.Fatalf("expected fontFamily attr to survive, got %#v", child.Attrs)
	}
	if got := child.Attrs["fontSize"]; got != "18px" {
		t.Fatalf("expected fontSize attr to survive, got %#v", child.Attrs)
	}
	if got := child.Attrs["lineHeight"]; got != "1.8" {
		t.Fatalf("expected lineHeight attr to survive, got %#v", child.Attrs)
	}
}

func TestRenderHTMLSupportsInlineFormattingAndRichNodes(t *testing.T) {
	value := map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{
						"type": "text",
						"text": "Formula",
						"attrs": map[string]any{
							"highlight": "#fef08a",
							"subscript": true,
						},
					},
					map[string]any{
						"type":  "inlineMath",
						"attrs": map[string]any{"latex": "x^2"},
					},
				},
			},
			map[string]any{
				"type":  "details",
				"attrs": map[string]any{"open": true},
				"children": []any{
					map[string]any{
						"type": "detailsSummary",
						"children": []any{
							map[string]any{"type": "text", "text": "More"},
						},
					},
					map[string]any{
						"type": "detailsContent",
						"children": []any{
							map[string]any{
								"type": "paragraph",
								"children": []any{
									map[string]any{"type": "text", "text": "Expanded body"},
								},
							},
						},
					},
				},
			},
			map[string]any{
				"type": "youtube",
				"attrs": map[string]any{
					"src":    "https://www.youtube-nocookie.com/embed/demo",
					"width":  640,
					"height": 360,
				},
			},
			map[string]any{
				"type":  "blockMath",
				"attrs": map[string]any{"latex": "\\int_0^1 x dx"},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), value, []string{"paragraph", "details", "youtube", "blockMath"}, nil)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	for _, expected := range []string{
		"<mark",
		"<sub>",
		`data-type="inline-math"`,
		"<details",
		`data-youtube-video`,
		`data-type="block-math"`,
	} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("expected rendered output to include %q, got %q", expected, rendered)
		}
	}
}

func TestNormalizeValueAcceptsAttachmentFileNode(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "file",
				"attrs": map[string]any{
					"assetId":     "asset-file-1",
					"label":       "Guide.pdf",
					"contentType": "application/pdf",
					"sizeBytes":   2048,
				},
			},
		},
	}, []string{"file"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(doc.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(doc.Children))
	}
	if got := doc.Children[0].Attrs["asset_id"]; got != "asset-file-1" {
		t.Fatalf("expected canonical asset_id, got %#v", doc.Children[0].Attrs)
	}
	if got := doc.Children[0].Attrs["content_type"]; got != "application/pdf" {
		t.Fatalf("expected canonical content_type, got %#v", doc.Children[0].Attrs)
	}
}

func TestRenderHTMLSupportsAttachmentFileNodes(t *testing.T) {
	value := map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "file",
				"attrs": map[string]any{
					"asset_id":     "asset-file-1",
					"label":        "Guide.pdf",
					"content_type": "application/pdf",
					"size_bytes":   2048,
				},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), value, []string{"file"}, func(_ context.Context, assetID string) (AssetRef, error) {
		return AssetRef{
			URL:          "https://cdn.example.test/" + assetID,
			OriginalName: "Guide.pdf",
		}, nil
	})
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	for _, expected := range []string{
		`data-block-type="file"`,
		`data-file-link="true"`,
		`Guide.pdf`,
		`application/pdf`,
	} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("expected rendered output to include %q, got %q", expected, rendered)
		}
	}
}

func TestNormalizeValueAcceptsEmbedAndMermaidNodes(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "embed",
				"attrs": map[string]any{
					"url": "https://codepen.io/team/codepen/pen/PNaGbb",
				},
			},
			map[string]any{
				"type": "mermaid",
				"attrs": map[string]any{
					"code": "graph TD;\nA-->B;",
				},
			},
		},
	}, []string{"embed", "mermaid"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(doc.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(doc.Children))
	}
	if got := doc.Children[0].Attrs["provider"]; got != "codepen" {
		t.Fatalf("expected codepen provider, got %#v", doc.Children[0].Attrs)
	}
	if got := strings.TrimSpace(stringValue(doc.Children[1].Attrs["code"])); got != "graph TD;\nA-->B;" {
		t.Fatalf("unexpected mermaid attrs: %#v", doc.Children[1].Attrs)
	}
}

func TestNormalizeValueRejectsUnsupportedEmbedProvider(t *testing.T) {
	_, _, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "embed",
				"attrs": map[string]any{
					"url": "https://example.com/not-supported",
				},
			},
		},
	}, []string{"embed"})
	if err == nil {
		t.Fatal("expected unsupported embed provider to fail")
	}
	if !strings.Contains(err.Error(), "unsupported embed provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRenderHTMLSupportsEmbedAndMermaid(t *testing.T) {
	value := map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "embed",
				"attrs": map[string]any{
					"url": "https://gist.github.com/octocat/1a2b3c4d?file=demo.js",
				},
			},
			map[string]any{
				"type": "mermaid",
				"attrs": map[string]any{
					"code": "graph TD;\nA-->B;",
				},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), value, []string{"embed", "mermaid"}, nil)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	for _, expected := range []string{
		`data-block-type="embed"`,
		`data-embed-provider="github_gist"`,
		`class="dhi-mermaid"`,
		`data-mermaid-code="graph TD;`,
	} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("expected rendered output to include %q, got %q", expected, rendered)
		}
	}
}

func TestNormalizeValueAcceptsCanonicalGridDocument(t *testing.T) {
	normalized, doc, err := NormalizeValue(map[string]any{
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

	if len(doc.Children) != 1 || doc.Children[0].Type != "grid" {
		t.Fatalf("unexpected normalized document: %#v", doc)
	}
	if len(doc.Children[0].Children) != 2 {
		t.Fatalf("unexpected grid columns in normalized document: %#v", doc.Children[0].Children)
	}
	if len(doc.Children[0].Children[0].Children) != 1 || doc.Children[0].Children[0].Children[0].Type != "heading" {
		t.Fatalf("unexpected left grid column: %#v", doc.Children[0].Children[0].Children)
	}
	if len(doc.Children[0].Children[1].Children) != 1 || doc.Children[0].Children[1].Children[0].Type != "paragraph" {
		t.Fatalf("unexpected right grid column: %#v", doc.Children[0].Children[1].Children)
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

func TestNormalizeValueAcceptsExtensionNodesWithoutBlockBridge(t *testing.T) {
	RegisterExtensionDefinitions([]extensionspec.BlockType{
		{
			Key:   "callout",
			Name:  "Callout",
			Style: "callout",
			Fields: []extensionspec.SettingField{
				{Key: "tone", Type: "select", Options: []string{"info", "warning"}},
				{Key: "title", Type: "text", Required: true},
				{Key: "body", Type: "textarea", Required: true},
			},
		},
	})
	defer RegisterExtensionDefinitions(nil)

	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "callout",
				"attrs": map[string]any{
					"tone":  "info",
					"title": "Heads up",
					"body":  "Native extension node validation",
				},
			},
		},
	}, []string{"callout"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(doc.Children) != 1 || doc.Children[0].Type != "callout" {
		t.Fatalf("unexpected normalized extension node: %#v", doc.Children)
	}
	if got := doc.Children[0].Attrs["title"]; got != "Heads up" {
		t.Fatalf("unexpected extension attrs: %#v", doc.Children[0].Attrs)
	}
}

func TestNormalizeValueAcceptsAudioNodes(t *testing.T) {
	_, doc, err := NormalizeValue(map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "audio",
				"attrs": map[string]any{
					"src":         "https://cdn.example.test/audio/lesson.mp3",
					"assetId":     "asset-audio-1",
					"label":       "Lesson audio",
					"contentType": "audio/mpeg",
					"sizeBytes":   4096,
				},
			},
		},
	}, []string{"audio"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(doc.Children) != 1 || doc.Children[0].Type != "audio" {
		t.Fatalf("unexpected audio document: %#v", doc.Children)
	}
	if got := doc.Children[0].Attrs["asset_id"]; got != "asset-audio-1" {
		t.Fatalf("expected canonical asset_id, got %#v", doc.Children[0].Attrs)
	}
	if ids := ReferencedAssetIDs(doc); len(ids) != 1 || ids[0] != "asset-audio-1" {
		t.Fatalf("unexpected referenced asset ids: %#v", ids)
	}
}

func TestRenderHTMLSupportsMentionEmojiAudioAndTwitch(t *testing.T) {
	value := map[string]any{
		"type": "doc",
		"children": []any{
			map[string]any{
				"type": "paragraph",
				"children": []any{
					map[string]any{
						"type": "mention",
						"attrs": map[string]any{
							"id":                    "john-cook",
							"label":                 "John Cook",
							"mentionSuggestionChar": "@",
						},
					},
					map[string]any{
						"type": "text",
						"text": " says hi ",
					},
					map[string]any{
						"type": "emoji",
						"attrs": map[string]any{
							"name":  "wave",
							"emoji": "👋",
						},
					},
				},
			},
			map[string]any{
				"type": "audio",
				"attrs": map[string]any{
					"asset_id":     "asset-audio-1",
					"label":        "Lesson audio",
					"content_type": "audio/mpeg",
				},
			},
			map[string]any{
				"type": "twitch",
				"attrs": map[string]any{
					"src":    "https://player.twitch.tv/?video=v123&parent=localhost",
					"width":  640,
					"height": 360,
				},
			},
		},
	}

	rendered, err := RenderHTML(context.Background(), value, []string{"paragraph", "audio", "twitch"}, func(_ context.Context, assetID string) (AssetRef, error) {
		return AssetRef{
			URL:          "https://cdn.example.test/" + assetID + ".mp3",
			OriginalName: "Lesson audio.mp3",
		}, nil
	})
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	for _, expected := range []string{
		`data-type="mention"`,
		`data-type="emoji"`,
		`data-audio-player=""`,
		`data-twitch-video`,
	} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("expected rendered output to include %q, got %q", expected, rendered)
		}
	}
}
