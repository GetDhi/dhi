package extensionspec

import (
	"math"
	"testing"
)

func TestValidateFieldsRejectsNonFiniteNumbers(t *testing.T) {
	for _, value := range []any{"NaN", "Inf", "-Inf", math.NaN(), math.Inf(1)} {
		if _, err := ValidateFields(map[string]any{"count": value}, []SettingField{{Key: "count", Label: "Count", Type: "number"}}, nil); err == nil {
			t.Fatalf("accepted non-finite number %v", value)
		}
	}
}

func TestOptionalNumberCanBeCleared(t *testing.T) {
	field := SettingField{Key: "count", Label: "Count", Type: "number", Default: 3}
	values, err := ValidateFields(map[string]any{"count": nil}, []SettingField{field}, nil)
	if err != nil || values["count"] != nil {
		t.Fatalf("optional number was not cleared: %#v, %v", values, err)
	}
	field.Required = true
	if _, err = ValidateFields(map[string]any{"count": nil}, []SettingField{field}, nil); err == nil {
		t.Fatal("required number accepted a cleared value")
	}
}
