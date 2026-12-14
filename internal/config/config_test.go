package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	content := []byte(`
app:
  name: from-file
  secret_key: file-secret
http:
  host: 127.0.0.1
  port: 9000
database:
  url: postgres://file
log:
  level: warn
`)

	if err := os.WriteFile(configPath, content, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(
		[]string{"-config", configPath, "-port", "7777"},
		[]string{
			"DHI_HTTP_HOST=0.0.0.0",
			"DHI_DATABASE_URL=postgres://env",
			"DHI_APP_SECRET_KEY=env-secret",
		},
	)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.App.Name != "from-file" {
		t.Fatalf("expected file value for app name, got %q", cfg.App.Name)
	}

	if cfg.App.SecretKey != "env-secret" {
		t.Fatalf("expected env value for secret key, got %q", cfg.App.SecretKey)
	}

	if cfg.HTTP.Host != "0.0.0.0" {
		t.Fatalf("expected env value for host, got %q", cfg.HTTP.Host)
	}

	if cfg.HTTP.Port != 7777 {
		t.Fatalf("expected flag value for port, got %d", cfg.HTTP.Port)
	}

	if cfg.Database.URL != "postgres://env" {
		t.Fatalf("expected env value for database URL, got %q", cfg.Database.URL)
	}
}

func TestDemoConfiguration(t *testing.T) {
	cfg, err := Load(nil, []string{"DHI_APP_SECRET_KEY=demo-test-secret-at-least-32-characters", "DHI_DEMO_ENABLED=true", "DHI_EMAIL_ENABLED=true", "DHI_ASSETS_MAX_UPLOAD_SIZE=99999999"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Demo.Enabled || cfg.Email.Enabled || !cfg.Assets.ImagesOnly || cfg.Assets.MaxUploadSize != 2<<20 {
		t.Fatalf("demo restrictions not applied: %+v", cfg)
	}
	normal, err := Load(nil, []string{"DHI_EMAIL_ENABLED=true"})
	if err != nil {
		t.Fatal(err)
	}
	if normal.Demo.Enabled || !normal.Email.Enabled || normal.Assets.ImagesOnly {
		t.Fatal("normal installation affected")
	}
}

func TestDemoResetScheduleConfiguration(t *testing.T) {
	env := []string{"DHI_DEMO_ENABLED=true", "DHI_APP_SECRET_KEY=demo-schedule-test-secret-at-least-32-characters", "DHI_DEMO_RESET_TIME=03:00", "DHI_DEMO_RESET_TIMEZONE=America/Los_Angeles"}
	cfg, err := Load(nil, env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Demo.ResetTime != "03:00" || cfg.Demo.ResetTimezone != "America/Los_Angeles" {
		t.Fatalf("incorrect schedule: %+v", cfg.Demo)
	}
	for _, invalid := range []string{"DHI_DEMO_RESET_TIME=24:00", "DHI_DEMO_RESET_TIME=03:75", "DHI_DEMO_RESET_TIME=03:00:00", "DHI_DEMO_RESET_TIME=3:00", "DHI_DEMO_RESET_TIMEZONE=Local", "DHI_DEMO_RESET_TIMEZONE=Invalid/Zone"} {
		if _, err := Load(nil, append(append([]string{}, env...), invalid)); err == nil {
			t.Errorf("accepted invalid schedule: %s", invalid)
		}
	}
	if got := Default().Demo; got.ResetTime != "00:00" || got.ResetTimezone != "UTC" {
		t.Fatalf("standalone schedule changed: %+v", got)
	}
}
