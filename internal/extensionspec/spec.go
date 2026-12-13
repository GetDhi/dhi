package extensionspec

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
)

type SettingField struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Options     []string `json:"options,omitempty"`
	Default     any      `json:"default,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
}

type FieldType struct {
	Key          string         `json:"key"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	BaseType     string         `json:"base_type"`
	AdminUI      string         `json:"admin_ui"`
	Category     string         `json:"category,omitempty"`
	Placeholder  string         `json:"placeholder,omitempty"`
	ConfigFields []SettingField `json:"config_fields,omitempty"`
}

type BlockType struct {
	Key          string         `json:"key"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Style        string         `json:"style"`
	Icon         string         `json:"icon,omitempty"`
	Fields       []SettingField `json:"fields,omitempty"`
	EditorLabel  string         `json:"editor_label,omitempty"`
	EditorPrompt string         `json:"editor_prompt,omitempty"`
	Support      *BlockSupport  `json:"support,omitempty"`
}

type BlockSupport struct {
	Level           string `json:"level"`
	CanonicalSchema string `json:"canonical_schema"`
	EditorNodeView  string `json:"editor_node_view"`
	InspectorConfig string `json:"inspector_config"`
	ReadOnly        string `json:"read_only"`
	PublicRender    string `json:"public_render"`
	Diff            string `json:"diff"`
	Restore         string `json:"restore"`
	Export          string `json:"export"`
	Localization    string `json:"localization"`
	PlainText       string `json:"plain_text"`
	SourceMode      string `json:"source_mode"`
}

type ActionType struct {
	Key          string         `json:"key"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Handler      string         `json:"handler"`
	Category     string         `json:"category,omitempty"`
	ConfigFields []SettingField `json:"config_fields,omitempty"`
	Defaults     map[string]any `json:"defaults,omitempty"`
}

type Manifest struct {
	Key             string         `json:"key"`
	Name            string         `json:"name"`
	Description     string         `json:"description"`
	Author          string         `json:"author"`
	Version         string         `json:"version"`
	Website         string         `json:"website,omitempty"`
	Category        string         `json:"category,omitempty"`
	Icon            string         `json:"icon,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	LifecycleHooks  []string       `json:"lifecycle_hooks,omitempty"`
	SettingsFields  []SettingField `json:"settings_fields,omitempty"`
	DefaultSettings map[string]any `json:"default_settings,omitempty"`
	FieldTypes      []FieldType    `json:"field_types,omitempty"`
	NodeTypes       []BlockType    `json:"node_types,omitempty"`
	ActionTypes     []ActionType   `json:"action_types,omitempty"`
}

func ValidateFields(values map[string]any, fields []SettingField, defaults map[string]any) (map[string]any, error) {
	out := map[string]any{}
	for key, value := range defaults {
		out[key] = value
	}
	for _, field := range fields {
		if field.Key == "" {
			return nil, fmt.Errorf("setting key is required")
		}
		if field.Default != nil {
			out[field.Key] = field.Default
		}
	}
	for key, value := range values {
		out[key] = value
	}
	for _, field := range fields {
		value, ok := out[field.Key]
		if !ok || value == nil {
			if field.Required {
				return nil, fmt.Errorf("%s is required", field.LabelOrKey())
			}
			continue
		}
		normalized, err := normalizeFieldValue(field, value)
		if err != nil {
			return nil, err
		}
		out[field.Key] = normalized
	}
	for key := range out {
		if !hasField(fields, key) {
			delete(out, key)
		}
	}
	return out, nil
}

func (f SettingField) LabelOrKey() string {
	if strings.TrimSpace(f.Label) != "" {
		return f.Label
	}
	return f.Key
}

func hasField(fields []SettingField, key string) bool {
	for _, field := range fields {
		if field.Key == key {
			return true
		}
	}
	return false
}

func normalizeFieldValue(field SettingField, value any) (any, error) {
	label := field.LabelOrKey()
	switch strings.TrimSpace(strings.ToLower(field.Type)) {
	case "text", "textarea":
		text := strings.TrimSpace(fmt.Sprint(value))
		if field.Required && text == "" {
			return nil, fmt.Errorf("%s is required", label)
		}
		return text, nil
	case "url":
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			if field.Required {
				return nil, fmt.Errorf("%s is required", label)
			}
			return "", nil
		}
		parsed, err := url.Parse(text)
		if err != nil || (!parsed.IsAbs() && !strings.HasPrefix(text, "/")) {
			return nil, fmt.Errorf("%s must be a valid URL", label)
		}
		return text, nil
	case "number":
		number, ok := normalizeNumber(value)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, fmt.Errorf("%s must be a number", label)
		}
		return number, nil
	case "boolean":
		boolean, ok := normalizeBool(value)
		if !ok {
			return nil, fmt.Errorf("%s must be true or false", label)
		}
		return boolean, nil
	case "select":
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			if field.Required {
				return nil, fmt.Errorf("%s is required", label)
			}
			return "", nil
		}
		for _, option := range field.Options {
			if option == text {
				return text, nil
			}
		}
		return nil, fmt.Errorf("%s must be one of the configured options", label)
	default:
		return nil, fmt.Errorf("unsupported setting field type %q", field.Type)
	}
}

func normalizeBool(value any) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		switch strings.TrimSpace(strings.ToLower(typed)) {
		case "true", "1", "yes", "on":
			return true, true
		case "false", "0", "no", "off":
			return false, true
		}
	}
	return false, false
}

func normalizeNumber(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case jsonNumber:
		number, err := strconv.ParseFloat(string(typed), 64)
		return number, err == nil
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return number, err == nil
	default:
		return 0, false
	}
}

type jsonNumber string
