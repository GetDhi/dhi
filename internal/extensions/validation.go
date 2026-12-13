package extensions

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"dhi/internal/document"
	"dhi/internal/extensionspec"
)

var packageKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
var contributionKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Validate only the declarative capabilities implemented by this deployment.
// Unknown block styles remain preservable through the existing read-only fallback.
func validateManifest(m extensionspec.Manifest) error {
	invalid := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
	}
	if !packageKeyPattern.MatchString(m.Key) || m.Name == "" || m.Version == "" {
		return invalid("extension key must be a lowercase identifier; name and version are required")
	}
	if len(m.FieldTypes)+len(m.NodeTypes)+len(m.ActionTypes) == 0 {
		return invalid("extension %s has no contributions", m.Key)
	}
	if err := validateSettingDefinitions(m.SettingsFields); err != nil {
		return invalid("extension %s settings: %v", m.Key, err)
	}
	if _, err := extensionspec.ValidateFields(nil, optionalSettings(m.SettingsFields), m.DefaultSettings); err != nil {
		return invalid("extension %s defaults: %v", m.Key, err)
	}
	for key := range m.DefaultSettings {
		if !hasSetting(m.SettingsFields, key) {
			return invalid("extension %s has an unknown default setting %s", m.Key, key)
		}
	}
	for _, f := range m.FieldTypes {
		if !contributionKeyPattern.MatchString(f.Key) || strings.TrimSpace(f.Name) == "" {
			return invalid("extension %s has an invalid field key or name", m.Key)
		}
		if !slices.Contains([]string{"text", "textarea", "number", "boolean", "url"}, f.BaseType) {
			return invalid("field %s has unsupported base type %s", f.Key, f.BaseType)
		}
		ui := f.AdminUI
		if ui == "" {
			ui = f.BaseType
		}
		supported := map[string][]string{
			"text": {"text", "color"}, "textarea": {"textarea", "code"}, "number": {"number", "rating"}, "boolean": {"boolean"}, "url": {"url", "text"},
		}
		if !slices.Contains(supported[f.BaseType], ui) {
			return invalid("field %s has unsupported input %s for %s", f.Key, ui, f.BaseType)
		}
		if err := validateSettingDefinitions(f.ConfigFields); err != nil {
			return invalid("field %s configuration: %v", f.Key, err)
		}
	}
	for _, n := range m.NodeTypes {
		if !contributionKeyPattern.MatchString(n.Key) || strings.TrimSpace(n.Name) == "" || strings.TrimSpace(n.Style) == "" {
			return invalid("extension %s has an invalid block key, name, or style", m.Key)
		}
		if err := validateSettingDefinitions(n.Fields); err != nil {
			return invalid("block %s fields: %v", n.Key, err)
		}
	}
	for _, a := range m.ActionTypes {
		if !contributionKeyPattern.MatchString(a.Key) || strings.TrimSpace(a.Name) == "" {
			return invalid("extension %s has an invalid action key or name", m.Key)
		}
		if !slices.Contains([]string{"http_request", "log"}, a.Handler) {
			return invalid("action %s has unsupported handler %s", a.Key, a.Handler)
		}
		if err := validateSettingDefinitions(a.ConfigFields); err != nil {
			return invalid("action %s configuration: %v", a.Key, err)
		}
	}
	for _, hook := range m.LifecycleHooks {
		if !slices.Contains([]string{"installed", "updated", "uninstalled"}, hook) {
			return invalid("extension %s has unsupported lifecycle event %s", m.Key, hook)
		}
	}
	return nil
}

func optionalSettings(fields []extensionspec.SettingField) []extensionspec.SettingField {
	result := append([]extensionspec.SettingField(nil), fields...)
	for i := range result {
		result[i].Required = false
	}
	return result
}

func manifestDefaults(m extensionspec.Manifest) map[string]any {
	settings, _ := extensionspec.ValidateFields(nil, optionalSettings(m.SettingsFields), m.DefaultSettings)
	return settings
}

func validateSettingDefinitions(fields []extensionspec.SettingField) error {
	seen := map[string]bool{}
	for _, field := range fields {
		if !contributionKeyPattern.MatchString(field.Key) || strings.TrimSpace(field.Label) == "" {
			return fmt.Errorf("setting keys must be lowercase identifiers and labels are required")
		}
		if seen[field.Key] {
			return fmt.Errorf("duplicate setting %s", field.Key)
		}
		seen[field.Key] = true
		if !slices.Contains([]string{"text", "textarea", "boolean", "select", "number", "url"}, field.Type) {
			return fmt.Errorf("setting %s has unsupported type %s", field.Key, field.Type)
		}
		if field.Secret && field.Type != "text" && field.Type != "url" {
			return fmt.Errorf("secret setting %s must use text or url", field.Key)
		}
		if field.Type == "select" {
			if len(field.Options) == 0 {
				return fmt.Errorf("setting %s requires options", field.Key)
			}
			options := map[string]bool{}
			for _, option := range field.Options {
				if strings.TrimSpace(option) == "" || option != strings.TrimSpace(option) || options[option] {
					return fmt.Errorf("setting %s has empty, untrimmed, or duplicate options", field.Key)
				}
				options[option] = true
			}
		}
		// Required values for blocks/actions are supplied when used, not when deployed.
		if field.Default != nil {
			optional := field
			optional.Required = false
			if _, err := extensionspec.ValidateFields(nil, []extensionspec.SettingField{optional}, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func hasSetting(fields []extensionspec.SettingField, key string) bool {
	for _, field := range fields {
		if field.Key == key {
			return true
		}
	}
	return false
}

func addManifest(manifests map[string]extensionspec.Manifest, manifest extensionspec.Manifest) error {
	if _, exists := manifests[manifest.Key]; exists {
		return fmt.Errorf("%w: duplicate extension key %s", ErrInvalid, manifest.Key)
	}
	manifests[manifest.Key] = manifest
	return nil
}

func validateCatalog(manifests map[string]extensionspec.Manifest) error {
	fields := map[string]string{}
	for _, key := range []string{"text", "textarea", "number", "date", "datetime", "boolean", "email", "url", "slug", "select", "multiselect", "json", "relation", "asset", "document"} {
		fields[key] = "CMS"
	}
	nodes := map[string]string{}
	for _, key := range document.BuiltinNodeTypes() {
		nodes[key] = "CMS"
	}
	actions := map[string]string{"log": "CMS", "send_email": "CMS", "http_request": "CMS"}
	claim := func(kind, key, owner string, seen map[string]string) error {
		if previous, exists := seen[key]; exists {
			return fmt.Errorf("%w: %s %s in %s conflicts with %s", ErrInvalid, kind, key, owner, previous)
		}
		seen[key] = owner
		return nil
	}
	// Sort so deployment errors identify the same conflicting package every time.
	keys := make([]string, 0, len(manifests))
	for key := range manifests {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		m := manifests[key]
		for _, f := range m.FieldTypes {
			if err := claim("field", f.Key, key, fields); err != nil {
				return err
			}
		}
		for _, n := range m.NodeTypes {
			if err := claim("block", n.Key, key, nodes); err != nil {
				return err
			}
		}
		for _, a := range m.ActionTypes {
			if err := claim("action", a.Key, key, actions); err != nil {
				return err
			}
		}
	}
	return nil
}
