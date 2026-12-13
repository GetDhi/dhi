package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/extensionspec"
)

func TestBundledCatalogAndConflicts(t *testing.T) {
	svc, err := NewService(nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(svc.manifests) != 3 {
		t.Fatalf("bundled packages = %d", len(svc.manifests))
	}
	for _, kind := range []string{"package", "field", "block", "action", "builtin"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			manifest := extensionspec.Manifest{Key: "custom", Name: "Custom", Version: "1.0.0", FieldTypes: []extensionspec.FieldType{{Key: "custom_field", Name: "Custom field", BaseType: "text", AdminUI: "text"}}}
			switch kind {
			case "package":
				manifest.Key = "studio-field-kit"
			case "field":
				manifest.FieldTypes[0].Key = "rating"
			case "block":
				manifest.NodeTypes = []extensionspec.BlockType{{Key: "callout", Name: "Custom", Style: "callout"}}
			case "action":
				manifest.ActionTypes = []extensionspec.ActionType{{Key: "slack_webhook", Name: "Custom", Handler: "http_request"}}
			case "builtin":
				manifest.FieldTypes[0].Key = "text"
			}
			data, _ := json.Marshal(manifest)
			if err := os.WriteFile(filepath.Join(dir, "custom.json"), data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := NewService(nil, dir); !errors.Is(err, ErrInvalid) {
				t.Fatalf("conflict accepted: %v", err)
			}
		})
	}
}

func TestRejectInvalidManifest(t *testing.T) {
	for name, change := range map[string]func(*extensionspec.Manifest){
		"key":               func(m *extensionspec.Manifest) { m.Key = "../bad" },
		"base":              func(m *extensionspec.Manifest) { m.FieldTypes[0].BaseType = "file" },
		"input":             func(m *extensionspec.Manifest) { m.FieldTypes[0].AdminUI = "calendar" },
		"setting duplicate": func(m *extensionspec.Manifest) { m.SettingsFields = append(m.SettingsFields, m.SettingsFields[0]) },
		"setting type":      func(m *extensionspec.Manifest) { m.SettingsFields[0].Type = "script" },
		"default":           func(m *extensionspec.Manifest) { m.DefaultSettings = map[string]any{"unknown": true} },
		"handler": func(m *extensionspec.Manifest) {
			m.ActionTypes = []extensionspec.ActionType{{Key: "custom", Name: "Custom", Handler: "shell"}}
		},
		"block fields": func(m *extensionspec.Manifest) {
			m.NodeTypes = []extensionspec.BlockType{{Key: "custom", Name: "Custom", Style: "callout", Fields: []extensionspec.SettingField{{Key: "body", Label: "Body", Type: "script"}}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := extensionspec.Manifest{Key: "custom", Name: "Custom", Version: "1.0.0", SettingsFields: []extensionspec.SettingField{{Key: "label", Label: "Label", Type: "text"}}, FieldTypes: []extensionspec.FieldType{{Key: "custom_field", Name: "Custom field", BaseType: "text", AdminUI: "text"}}}
			change(&m)
			data, _ := json.Marshal(m)
			if _, err := parseManifest(data); !errors.Is(err, ErrInvalid) {
				t.Fatalf("invalid manifest accepted: %v", err)
			}
		})
	}
}

func TestRequiredSettingsAreSuppliedAtInstall(t *testing.T) {
	manifest, err := parseManifest([]byte(`{"key":"configured","name":"Configured","version":"1","settings_fields":[{"key":"token","label":"Token","type":"text","required":true,"secret":true},{"key":"mode","label":"Mode","type":"select","options":["a","b"],"default":"b"}],"field_types":[{"key":"configured_text","name":"Configured text","base_type":"text","admin_ui":"text"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if manifestDefaults(manifest)["mode"] != "b" {
		t.Fatal("field defaults missing from available settings")
	}
	if _, err = extensionspec.ValidateFields(nil, manifest.SettingsFields, manifest.DefaultSettings); err == nil {
		t.Fatal("required settings accepted without a value")
	}
	if _, err = extensionspec.ValidateFields(map[string]any{"token": "configured"}, manifest.SettingsFields, manifest.DefaultSettings); err != nil {
		t.Fatal(err)
	}
}

func TestExtensionWorkflowsIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated PostgreSQL coverage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("extension_workflows_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", namespace)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE spaces(id text PRIMARY KEY,slug text);
 INSERT INTO spaces VALUES('one','one'),('two','two');
 CREATE TABLE collections(id text PRIMARY KEY,space_id text,schema jsonb,label text DEFAULT 'Review fields');
 CREATE TABLE entries(id text PRIMARY KEY,collection_id text,data jsonb);
 CREATE TABLE published_entries(collection_id text,data jsonb);
 CREATE TABLE flows(id text PRIMARY KEY,space_id text,steps jsonb,name text DEFAULT 'Review flow');`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../database/migrations/030_extensions.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// A settings-bearing package exercises paths absent from the bundled manifests.
	svc.manifests["configured"] = extensionspec.Manifest{Key: "configured", Name: "Configured", Version: "1.0.0", SettingsFields: []extensionspec.SettingField{{Key: "token", Label: "Token", Type: "text", Secret: true, Default: "initial"}, {Key: "mode", Label: "Mode", Type: "select", Options: []string{"a", "b"}, Default: "a"}}}
	installed, err := svc.Install(ctx, "one", "configured")
	if err != nil {
		t.Fatal(err)
	}
	if !installed.Enabled || installed.Settings["token"] != "initial" {
		t.Fatalf("bad installation: %#v", installed)
	}
	if _, err = svc.Install(ctx, "one", "configured"); !errors.Is(err, ErrInstalled) {
		t.Fatalf("duplicate install: %v", err)
	}
	if _, err = svc.Update(ctx, "two", "configured", UpdateInput{Enabled: true}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("space isolation: %v", err)
	}
	if _, err = svc.Update(ctx, "one", "configured", UpdateInput{Enabled: true, Settings: map[string]any{"mode": "invalid"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("validation: %v", err)
	}
	m := svc.manifests["configured"]
	m.Version = "2.0.0"
	svc.manifests[m.Key] = m
	updated, err := svc.Update(ctx, "one", "configured", UpdateInput{Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Enabled || updated.Settings["token"] != "initial" || updated.InstalledVersion != "1.0.0" {
		t.Fatalf("toggle reset state: %#v", updated)
	}
	updated, err = svc.Update(ctx, "one", "configured", UpdateInput{Enabled: true, Settings: map[string]any{"token": "changed", "mode": "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Settings["token"] != "changed" || updated.InstalledVersion != "1.0.0" {
		t.Fatalf("settings save: %#v", updated)
	}
	for _, includeSecrets := range []bool{false, true} {
		exported, exportErr := svc.ListInstalledExtensions(ctx, "one", includeSecrets)
		if exportErr != nil {
			t.Fatal(exportErr)
		}
		if len(exported) != 1 || exported[0].Settings["mode"] != "b" {
			t.Fatalf("export lost public settings: %#v", exported)
		}
		_, hasSecret := exported[0].Settings["token"]
		if hasSecret != includeSecrets {
			t.Fatalf("export secret access = %v, want %v", hasSecret, includeSecrets)
		}
	}
	if err = svc.Uninstall(ctx, "one", "configured"); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"studio-field-kit", "editor-blocks-pack", "notification-integrations"} {
		if _, err = svc.Install(ctx, "one", key); err != nil {
			t.Fatal(err)
		}
	}
	if fields, err := svc.EnabledFieldTypes(ctx, "two"); err != nil || len(fields) != 0 {
		t.Fatalf("foreign contributions: %v, %v", fields, err)
	}
	if fields, err := svc.EnabledFieldTypes(ctx, "one"); err != nil || len(fields) != 3 {
		t.Fatalf("missing contributions: %v, %v", fields, err)
	}
	for _, test := range []struct{ name, key, sql string }{
		{"schema field", "studio-field-kit", `INSERT INTO collections (id,space_id,schema) VALUES('c','one','{"fields":[{"name":"color","type":"color_picker"}]}')`},
		{"allowed block", "editor-blocks-pack", `INSERT INTO collections (id,space_id,schema) VALUES('c','one','{"fields":[{"name":"body","type":"document","allowed_nodes":["callout"]}]}')`},
		{"stored block", "editor-blocks-pack", `INSERT INTO collections (id,space_id,schema) VALUES('c','one','{"fields":[{"name":"body","type":"document"}]}'); INSERT INTO entries VALUES('e','c','{"body":{"children":[{"type":"callout","attrs":{"body":"Keep"}}]}}')`},
		{"published block", "editor-blocks-pack", `INSERT INTO collections (id,space_id,schema) VALUES('c','one','{"fields":[{"name":"body","type":"document"}]}'); INSERT INTO published_entries VALUES('c','{"body":{"children":[{"type":"callout","attrs":{"body":"Live"}}]}}')`},
		{"flow action", "notification-integrations", `INSERT INTO flows (id,space_id,steps) VALUES('f','one','[{"type":"slack_webhook"}]')`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err = db.ExecContext(ctx, test.sql); err != nil {
				t.Fatal(err)
			}
			if _, err = svc.Update(ctx, "one", test.key, UpdateInput{Enabled: false}); !errors.Is(err, ErrInUse) {
				t.Fatalf("disable bypassed usage: %v", err)
			}
			if err = svc.Uninstall(ctx, "one", test.key); !errors.Is(err, ErrInUse) {
				t.Fatalf("uninstall bypassed usage: %v", err)
			}
			if _, err = db.ExecContext(ctx, "DELETE FROM entries; DELETE FROM published_entries; DELETE FROM collections; DELETE FROM flows"); err != nil {
				t.Fatal(err)
			}
		})
	}
	// A removed manifest must stay visible and retain settings for authorized backups.
	if _, err = db.ExecContext(ctx, `UPDATE space_extensions SET settings='{"unknown_secret":"preserve"}' WHERE extension_key='notification-integrations'`); err != nil {
		t.Fatal(err)
	}
	delete(svc.manifests, "notification-integrations")
	missing, err := svc.Get(ctx, "one", "notification-integrations")
	if err != nil {
		t.Fatal(err)
	}
	if !missing.Installed || !missing.Unavailable || missing.Settings["unknown_secret"] != "preserve" {
		t.Fatalf("lost missing installation: %#v", missing)
	}
	for _, includeSecrets := range []bool{false, true} {
		exported, exportErr := svc.ListInstalledExtensions(ctx, "one", includeSecrets)
		if exportErr != nil {
			t.Fatal(exportErr)
		}
		for _, item := range exported {
			if item.Key == "notification-integrations" {
				_, present := item.Settings["unknown_secret"]
				if present != includeSecrets {
					t.Fatalf("missing package secret access = %v", present)
				}
			}
		}
	}
	if err = svc.Uninstall(ctx, "one", "studio-field-kit"); err != nil {
		t.Fatal(err)
	}
}
