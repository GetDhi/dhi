package forms

import (
	"reflect"
	"testing"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

func TestSubmissionDataRespectsFieldAccess(t *testing.T) {
	fields := []schema.FieldDefinition{
		{Name: "name", Type: "text"},
		{Name: "internal", Type: "text", ReadRoles: []string{"owner"}},
		{Name: "email", Type: "email"},
	}
	role := permissions.RoleDefinition{Name: "reviewer", CollectionScopes: []permissions.CollectionScope{
		{Collection: "contact", FieldAccess: map[string]permissions.FieldAccessLevel{"email": permissions.FieldAccessHidden}},
	}}
	data := map[string]any{"name": "Visitor", "internal": "Secret", "email": "private@example.com", "unlisted": "Legacy value"}
	got := filterSubmissionData(data, fields, "contact", role)
	if !reflect.DeepEqual(got, map[string]any{"name": "Visitor"}) {
		t.Fatalf("unexpected visible data: %#v", got)
	}
	if len(data) != 4 {
		t.Fatal("filter mutated stored submission")
	}
}

func TestSubmissionDataOptionalAndRequiredFields(t *testing.T) {
	fields := []PublicField{{Name: "day", Label: "Day", Type: "date"}, {Name: "meeting", Label: "Meeting", Type: "datetime"}, {Name: "quantity", Label: "Quantity", Type: "number"}, {Name: "consent", Label: "Consent", Type: "boolean"}}
	data, err := submissionData(fields, map[string][]string{"day": {""}, "meeting": {" "}, "quantity": {""}})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 1 || data["consent"] != false {
		t.Fatalf("blank optional values should be omitted: %#v", data)
	}
	data, err = submissionData(fields, map[string][]string{"day": {"2026-12-12"}, "meeting": {"2026-12-12T10:00"}, "quantity": {"0"}, "consent": {"false"}})
	if err != nil || data["day"] != "2026-12-12" || data["meeting"] != "2026-12-12T10:00" || data["quantity"] != "0" || data["consent"] != false {
		t.Fatalf("values changed: %#v, %v", data, err)
	}
	for _, kind := range []string{"text", "email", "date", "datetime", "number", "select", "multiselect", "boolean"} {
		_, err := submissionData([]PublicField{{Name: "required", Label: "Required", Type: kind, Required: true}}, map[string][]string{"required": {" "}})
		if err == nil {
			t.Errorf("blank required %s accepted", kind)
		}
	}
}
