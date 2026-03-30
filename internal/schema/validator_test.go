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
