package seed

import (
	"context"
	"strings"
	"testing"

	"dhi/internal/document"
)

func TestKitchenNotebookFormatting(t *testing.T) {
	body, err := kitchenNotebookDocument("kitchen-image")
	if err != nil {
		t.Fatal(err)
	}
	html, err := document.RenderHTML(context.Background(), body, document.BuiltinNodeTypes(), func(_ context.Context, id string) (document.AssetRef, error) {
		if id != "kitchen-image" {
			t.Fatalf("unexpected asset: %s", id)
		}
		return document.AssetRef{URL: "/uploads/kitchen-image/pasta.svg", OriginalName: "pasta.svg"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, element := range []string{"<h2", "<h3", "<h4", "<h5", "<h6", "<strong>", "<em>", "<blockquote", "<pre", "<code", "<ul", "<ol", "type=\"checkbox\"", "<table", "<figcaption", "data-grid-columns=\"2\"", "#sample-checklist", "/uploads/kitchen-image/pasta.svg", "300 g", "Cook tonight"} {
		if !strings.Contains(html, element) {
			t.Errorf("kitchen notebook missing %s", element)
		}
	}
}
