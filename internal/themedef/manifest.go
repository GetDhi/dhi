// Package themedef defines the declarative contract shared by themes and the CMS.
package themedef

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type Setting struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Default any      `json:"default"`
	Group   string   `json:"group"`
	Scope   string   `json:"scope"`
	Options []string `json:"options,omitempty"`
	Min     float64  `json:"min,omitempty"`
	Max     float64  `json:"max,omitempty"`
	When    string   `json:"when,omitempty"`
}
type Migration struct {
	FromVersion int               `json:"from_version"`
	Rename      map[string]string `json:"rename"`
}
type Definition struct {
	Migrations      []Migration `json:"migrations,omitempty"`
	Key             string      `json:"key"`
	Name            string      `json:"name"`
	Description     string      `json:"description"`
	SettingsVersion int         `json:"settings_version"`
	Capabilities    []string    `json:"capabilities"`
	Settings        []Setting   `json:"settings"`
}

//go:embed manifests/default.json
var manifests embed.FS

func Default() Definition {
	data, _ := manifests.ReadFile("manifests/default.json")
	var d Definition
	_ = json.Unmarshal(data, &d)
	return d
}

var registryLock sync.Mutex
var registryRoot string
var registryLoaded bool
var registry []Definition
var registryError error

func Definitions() ([]Definition, error) {
	registryLock.Lock()
	defer registryLock.Unlock()
	root := os.Getenv("DHI_THEMES_DIR")
	if registryLoaded && registryRoot == root {
		return registry, registryError
	}
	registryRoot = root
	registryLoaded = true
	registryError = nil
	func() {
		registry = []Definition{Default()}
		root := os.Getenv("DHI_THEMES_DIR")
		if root == "" {
			return
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			registryError = fmt.Errorf("read themes: %w", err)
			return
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(root, entry.Name(), "theme.json"))
			if err != nil {
				registryError = fmt.Errorf("read theme %s manifest: %w", entry.Name(), err)
				return
			}
			var d Definition
			decoder := json.NewDecoder(strings.NewReader(string(raw)))
			decoder.DisallowUnknownFields()
			if err = decoder.Decode(&d); err != nil {
				registryError = fmt.Errorf("invalid theme %s: %w", entry.Name(), err)
				return
			}
			if d.Key != entry.Name() || d.Key == "default" || !regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`).MatchString(d.Key) || d.Name == "" || d.SettingsVersion < 1 {
				registryError = fmt.Errorf("invalid theme identity: %s", entry.Name())
				return
			}
			shared := map[string]Setting{}
			for _, field := range Default().Settings {
				if field.Scope != "theme" {
					shared[field.Name] = field
				}
			}
			seen := map[string]bool{}
			for _, field := range d.Settings {
				if seen[field.Name] || !regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`).MatchString(field.Name) || field.Name == "constructor" || field.Name == "prototype" || field.Label == "" || field.Group == "" {
					registryError = fmt.Errorf("invalid or duplicate setting in theme %s", d.Key)
					return
				}
				seen[field.Name] = true
				if base, ok := shared[field.Name]; ok {
					if field.Scope != base.Scope || field.Type != base.Type {
						registryError = fmt.Errorf("theme %s changes a shared setting contract", d.Key)
						return
					}
				} else if field.Scope != "theme" {
					registryError = fmt.Errorf("theme-specific settings must use theme scope")
					return
				}
				switch field.Type {
				case "text", "textarea", "boolean", "select", "font", "color", "number", "image":
				default:
					registryError = fmt.Errorf("unsupported setting type %s", field.Type)
					return
				}
				if err := ValidateFor(d, map[string]any{field.Name: field.Default}, field.Scope); err != nil {
					registryError = err
					return
				}
			}
			for _, field := range Default().Settings {
				if field.Scope != "theme" && !seen[field.Name] {
					d.Settings = append(d.Settings, field)
				}
			}
			for _, field := range d.Settings {
				if field.When != "" {
					valid := false
					for _, other := range d.Settings {
						if other.Name == field.When && other.Type == "boolean" {
							valid = true
						}
					}
					if !valid {
						registryError = fmt.Errorf("invalid condition for %s", field.Label)
						return
					}
				}
			}

			registry = append(registry, d)
		}
	}()
	return registry, registryError
}
func Lookup(key string) (Definition, bool) {
	defs, err := Definitions()
	if err != nil {
		return Definition{}, false
	}
	for _, d := range defs {
		if d.Key == key {
			return d, true
		}
	}
	return Definition{}, false
}
func List() []Definition { defs, _ := Definitions(); return defs }
func Directory(key string) string {
	if key == "default" {
		return ""
	}
	if _, ok := Lookup(key); !ok {
		return ""
	}
	return filepath.Join(os.Getenv("DHI_THEMES_DIR"), key)
}

var color = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func Validate(values map[string]any, scope string) error {
	return ValidateFor(Default(), values, scope)
}
func ValidateFor(def Definition, values map[string]any, scope string) error {
	for _, s := range def.Settings {
		if s.Scope != scope {
			continue
		}
		v, ok := values[s.Name]
		if !ok {
			continue
		}
		invalid := false
		switch s.Type {
		case "boolean":
			_, ok = v.(bool)
			invalid = !ok
		case "select", "font":
			text, ok := v.(string)
			invalid = !ok
			found := false
			for _, o := range s.Options {
				if text == o {
					found = true
				}
			}
			invalid = invalid || !found
		case "color":
			text, ok := v.(string)
			invalid = !ok || !color.MatchString(text)
		case "number":
			n, ok := v.(float64)
			invalid = !ok || n < s.Min || n > s.Max
		default:
			text, ok := v.(string)
			invalid = !ok || len(text) > 10000
			if s.Type == "image" && text != "" {
				invalid = invalid || !SafeURL(text)
			}
		}
		if invalid {
			return fmt.Errorf("invalid value for %s", s.Label)
		}
	}
	data, err := json.Marshal(values)
	if err != nil || len(data) > 65536 {
		return fmt.Errorf("settings exceed the allowed size")
	}
	return nil
}
func SafeURL(value string) bool {
	value = strings.TrimSpace(value)
	return (strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") && !strings.Contains(value, `\`)) || strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "mailto:") || strings.HasPrefix(value, "tel:") || strings.HasPrefix(value, "#")
}

// Migrate supports declarative renames without executing theme-supplied code.
func Migrate(def Definition, version int, values map[string]any) (map[string]any, error) {
	if version > def.SettingsVersion {
		return nil, fmt.Errorf("theme settings require a newer theme version")
	}
	out := map[string]any{}
	for k, v := range values {
		out[k] = v
	}
	if version < 1 {
		version = 1
	}
	for ; version < def.SettingsVersion; version++ {
		for _, migration := range def.Migrations {
			if migration.FromVersion != version {
				continue
			}
			for old, next := range migration.Rename {
				if value, ok := out[old]; ok {
					if _, exists := out[next]; !exists {
						out[next] = value
					}
					delete(out, old)
				}
			}
		}
	}
	return out, nil
}
