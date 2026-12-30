package config

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"dhi/internal/regional"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Demo       DemoConfig       `yaml:"demo"`
	App        AppConfig        `yaml:"app"`
	Auth       AuthConfig       `yaml:"auth"`
	Assets     AssetsConfig     `yaml:"assets"`
	Email      EmailConfig      `yaml:"email"`
	Extensions ExtensionsConfig `yaml:"extensions"`
	HTTP       HTTPConfig       `yaml:"http"`
	Database   DatabaseConfig   `yaml:"database"`
	Log        LogConfig        `yaml:"log"`
}

// DemoConfig enables restrictions for an isolated public demonstration installation.
type DemoConfig struct {
	Enabled       bool   `yaml:"enabled"`
	ResetTime     string `yaml:"reset_time"`
	ResetTimezone string `yaml:"reset_timezone"`
}

type AppConfig struct {
	Name            string `yaml:"name"`
	Environment     string `yaml:"environment"`
	SecretKey       string `yaml:"secret_key"`
	HealthcheckOnly bool   `yaml:"-"`
	MigrateOnly     bool   `yaml:"-"`
	SeedDemo        bool   `yaml:"-"`
}

type AuthConfig struct {
	SharedAdminURL    string        `yaml:"shared_admin_url"`
	SessionCookieName string        `yaml:"session_cookie_name"`
	SessionTTL        time.Duration `yaml:"session_ttl"`
	PasswordMinLength int           `yaml:"password_min_length"`
	SecureCookies     bool          `yaml:"secure_cookies"`
	RateLimitRequests int           `yaml:"rate_limit_requests"`
	RateLimitWindow   time.Duration `yaml:"rate_limit_window"`
}

type AssetsConfig struct {
	LocalDir      string `yaml:"local_dir"`
	ImagesOnly    bool   `yaml:"-"`
	MaxUploadSize int64  `yaml:"max_upload_size"`
}

type EmailConfig struct {
	Enabled   bool   `yaml:"enabled"`
	FromName  string `yaml:"from_name"`
	FromEmail string `yaml:"from_email"`
	SMTPHost  string `yaml:"smtp_host"`
	SMTPPort  int    `yaml:"smtp_port"`
	SMTPUser  string `yaml:"smtp_user"`
	SMTPPass  string `yaml:"smtp_pass"`
}

type ExtensionsConfig struct {
	LocalDir string `yaml:"local_dir"`
}

type HTTPConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type DatabaseConfig struct {
	URL             string        `yaml:"url"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func Default() Config {
	return Config{
		Demo: DemoConfig{ResetTime: "00:00", ResetTimezone: "UTC"},
		App: AppConfig{
			Name:        "dhi",
			Environment: "development",
			SecretKey:   "change-me-in-production",
		},
		Auth: AuthConfig{
			SessionCookieName: "dhi_session",
			SessionTTL:        30 * 24 * time.Hour,
			PasswordMinLength: 10,
			SecureCookies:     false,
			RateLimitRequests: 10,
			RateLimitWindow:   time.Minute,
		},
		Assets: AssetsConfig{
			LocalDir:      "data/uploads",
			MaxUploadSize: 10 << 20,
		},
		Email: EmailConfig{
			Enabled:   false,
			FromName:  "Dhi",
			FromEmail: "noreply@example.com",
			SMTPHost:  "localhost",
			SMTPPort:  1025,
		},
		Extensions: ExtensionsConfig{
			LocalDir: "data/extensions",
		},
		HTTP: HTTPConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    15 * time.Second,
			IdleTimeout:     60 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		Database: DatabaseConfig{
			URL:             "postgres://postgres:postgres@localhost:5432/dhi?sslmode=disable",
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 30 * time.Minute,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
	}
}

func Load(args []string, environ []string) (Config, error) {
	cfg := Default()

	flags, err := parseFlags(args)
	if err != nil {
		return Config{}, err
	}

	if flags.configPath != "" {
		if err := loadYAML(flags.configPath, &cfg); err != nil {
			return Config{}, err
		}
	}

	applyEnv(&cfg, environ)
	applyFlags(&cfg, flags)
	cfg = ForRuntime(cfg)

	if strings.TrimSpace(cfg.App.SecretKey) == "" {
		return Config{}, errors.New("app secret key must not be empty")
	}

	if cfg.Demo.Enabled && (cfg.App.SecretKey == "change-me-in-production" || len(cfg.App.SecretKey) < 32) {
		return Config{}, errors.New("public demos require an app secret key of at least 32 characters")
	}
	if cfg.Demo.Enabled {
		if err := cfg.Demo.ValidateResetSchedule(); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

// ForRuntime applies demo restrictions even when callers construct Config directly.
func ForRuntime(cfg Config) Config {
	if cfg.Demo.ResetTime == "" {
		cfg.Demo.ResetTime = "00:00"
	}
	if cfg.Demo.ResetTimezone == "" {
		cfg.Demo.ResetTimezone = "UTC"
	}
	if cfg.Demo.Enabled {
		cfg.App.Environment = "production"
		cfg.Auth.SecureCookies = true
		cfg.Email.Enabled = false
		cfg.Assets.ImagesOnly = true
		if cfg.Assets.MaxUploadSize <= 0 || cfg.Assets.MaxUploadSize > 2<<20 {
			cfg.Assets.MaxUploadSize = 2 << 20
		}
	}
	return cfg
}

type parsedFlags struct {
	configPath  string
	host        string
	port        int
	databaseURL string
	logLevel    string
	migrateOnly bool
	healthcheck bool
	seedDemo    bool
}

func parseFlags(args []string) (parsedFlags, error) {
	var flags parsedFlags

	fs := flag.NewFlagSet("dhi", flag.ContinueOnError)
	fs.StringVar(&flags.configPath, "config", "", "path to YAML config file")
	fs.StringVar(&flags.host, "host", "", "HTTP host")
	fs.IntVar(&flags.port, "port", 0, "HTTP port")
	fs.StringVar(&flags.databaseURL, "database-url", "", "PostgreSQL connection string")
	fs.StringVar(&flags.logLevel, "log-level", "", "log level")
	fs.BoolVar(&flags.migrateOnly, "migrate-only", false, "run migrations and exit")
	fs.BoolVar(&flags.healthcheck, "healthcheck", false, "check local HTTP health and exit")
	fs.BoolVar(&flags.seedDemo, "seed-demo", false, "seed demo content and exit")
	fs.SetOutput(os.Stderr)

	if err := fs.Parse(args); err != nil {
		return parsedFlags{}, err
	}

	return flags, nil
}

func loadYAML(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parse config file: %w", err)
	}

	return nil
}

func applyEnv(cfg *Config, environ []string) {
	env := map[string]string{}
	for _, entry := range environ {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 {
			continue
		}
		env[parts[0]] = parts[1]
	}

	setBool(&cfg.Demo.Enabled, env["DHI_DEMO_ENABLED"])
	setString(&cfg.Demo.ResetTime, env["DHI_DEMO_RESET_TIME"])
	setString(&cfg.Demo.ResetTimezone, env["DHI_DEMO_RESET_TIMEZONE"])
	setString(&cfg.App.Name, env["DHI_APP_NAME"])
	setString(&cfg.App.Environment, env["DHI_APP_ENV"])
	setString(&cfg.App.SecretKey, env["DHI_APP_SECRET_KEY"])

	setString(&cfg.Auth.SharedAdminURL, env["DHI_AUTH_SHARED_ADMIN_URL"])
	setString(&cfg.Auth.SessionCookieName, env["DHI_AUTH_SESSION_COOKIE_NAME"])
	setDuration(&cfg.Auth.SessionTTL, env["DHI_AUTH_SESSION_TTL"])
	setInt(&cfg.Auth.PasswordMinLength, env["DHI_AUTH_PASSWORD_MIN_LENGTH"])
	setBool(&cfg.Auth.SecureCookies, env["DHI_AUTH_SECURE_COOKIES"])
	setInt(&cfg.Auth.RateLimitRequests, env["DHI_AUTH_RATE_LIMIT_REQUESTS"])
	setDuration(&cfg.Auth.RateLimitWindow, env["DHI_AUTH_RATE_LIMIT_WINDOW"])

	setString(&cfg.Assets.LocalDir, env["DHI_ASSETS_LOCAL_DIR"])
	setInt64(&cfg.Assets.MaxUploadSize, env["DHI_ASSETS_MAX_UPLOAD_SIZE"])

	setBool(&cfg.Email.Enabled, env["DHI_EMAIL_ENABLED"])
	setString(&cfg.Email.FromName, env["DHI_EMAIL_FROM_NAME"])
	setString(&cfg.Email.FromEmail, env["DHI_EMAIL_FROM_EMAIL"])
	setString(&cfg.Email.SMTPHost, env["DHI_EMAIL_SMTP_HOST"])
	setInt(&cfg.Email.SMTPPort, env["DHI_EMAIL_SMTP_PORT"])
	setString(&cfg.Email.SMTPUser, env["DHI_EMAIL_SMTP_USER"])
	setString(&cfg.Email.SMTPPass, env["DHI_EMAIL_SMTP_PASS"])

	setString(&cfg.Extensions.LocalDir, env["DHI_EXTENSIONS_LOCAL_DIR"])

	setString(&cfg.HTTP.Host, env["DHI_HTTP_HOST"])
	setInt(&cfg.HTTP.Port, env["DHI_HTTP_PORT"])
	setDuration(&cfg.HTTP.ReadTimeout, env["DHI_HTTP_READ_TIMEOUT"])
	setDuration(&cfg.HTTP.WriteTimeout, env["DHI_HTTP_WRITE_TIMEOUT"])
	setDuration(&cfg.HTTP.IdleTimeout, env["DHI_HTTP_IDLE_TIMEOUT"])
	setDuration(&cfg.HTTP.ShutdownTimeout, env["DHI_HTTP_SHUTDOWN_TIMEOUT"])

	setString(&cfg.Database.URL, env["DHI_DATABASE_URL"])
	setInt(&cfg.Database.MaxOpenConns, env["DHI_DATABASE_MAX_OPEN_CONNS"])
	setInt(&cfg.Database.MaxIdleConns, env["DHI_DATABASE_MAX_IDLE_CONNS"])
	setDuration(&cfg.Database.ConnMaxLifetime, env["DHI_DATABASE_CONN_MAX_LIFETIME"])

	setString(&cfg.Log.Level, env["DHI_LOG_LEVEL"])
	setString(&cfg.Log.Format, env["DHI_LOG_FORMAT"])
}

func applyFlags(cfg *Config, flags parsedFlags) {
	setString(&cfg.HTTP.Host, flags.host)
	if flags.port > 0 {
		cfg.HTTP.Port = flags.port
	}
	setString(&cfg.Database.URL, flags.databaseURL)
	setString(&cfg.Log.Level, flags.logLevel)
	cfg.App.HealthcheckOnly = flags.healthcheck
	cfg.App.MigrateOnly = flags.migrateOnly
	cfg.App.SeedDemo = flags.seedDemo
}

func setString(target *string, value string) {
	if strings.TrimSpace(value) != "" {
		*target = value
	}
}

func setInt(target *int, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return
	}

	*target = parsed
}

func setInt64(target *int64, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return
	}

	*target = parsed
}

func setDuration(target *time.Duration, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return
	}

	*target = parsed
}

func setBool(target *bool, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return
	}

	*target = parsed
}

func (h HTTPConfig) Address() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

func NewLogger(cfg Config) *slog.Logger {
	level := new(slog.LevelVar)
	level.Set(parseLevel(cfg.Log.Level))

	var handler slog.Handler
	options := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(cfg.Log.Format, "json") {
		handler = slog.NewJSONHandler(os.Stdout, options)
	} else {
		handler = slog.NewTextHandler(os.Stdout, options)
	}

	return slog.New(handler).With(
		"app", cfg.App.Name,
		"env", cfg.App.Environment,
	)
}

func parseLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// ValidateResetSchedule rejects ambiguous server-local timezone configuration.
func (c DemoConfig) ValidateResetSchedule() error {
	clock, err := time.Parse("15:04", c.ResetTime)
	if err != nil || clock.Format("15:04") != c.ResetTime {
		return errors.New("demo reset_time must use HH:MM")
	}
	if _, err := regional.Validate(regional.Settings{Timezone: c.ResetTimezone}, regional.Default()); err != nil {
		return fmt.Errorf("demo reset_timezone: %w", err)
	}
	return nil
}
