package content

import (
	"testing"

	"dhi/internal/schema"
)

func TestRequiredApprovalsDefaultsToOne(t *testing.T) {
	if got := requiredApprovals(schema.Collection{}); got != 1 {
		t.Fatalf("got %d want 1", got)
	}
}

func TestRequiredApprovalsUsesCollectionSetting(t *testing.T) {
	collection := schema.Collection{
		Settings: schema.CollectionSettings{
			Editor: schema.CollectionEditorSettings{
				RequiredApprovals: 3,
			},
		},
	}

	if got := requiredApprovals(collection); got != 3 {
		t.Fatalf("got %d want 3", got)
	}
}
