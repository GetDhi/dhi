package api

import (
	"fmt"
	"net/http"
	"testing"

	"dhi/internal/extensions"
	"dhi/internal/extensionspec"
)

func TestRedactExtensionSecrets(t *testing.T) {
	input := []extensions.Installed{{Settings: map[string]any{"token": "private", "label": "Public"}, SettingsFields: []extensionspec.SettingField{{Key: "token", Secret: true, Default: "default-secret"}, {Key: "label", Default: "Public"}}}}
	redacted := redactExtensionSecrets(input)
	if redacted[0].Settings["token"] != "" || redacted[0].SettingsFields[0].Default != nil {
		t.Fatalf("secret leaked: %#v", redacted[0])
	}
	if redacted[0].Settings["label"] != "Public" {
		t.Fatal("public setting removed")
	}
	if input[0].Settings["token"] != "private" || input[0].SettingsFields[0].Default != "default-secret" {
		t.Fatal("redaction mutated original settings")
	}
}

func TestInvalidExtensionSettingsReturnBadRequest(t *testing.T) {
	if got := statusForExtensionError(fmt.Errorf("%w: Mode is required", extensions.ErrInvalid)); got != http.StatusBadRequest {
		t.Fatalf("validation status=%d", got)
	}
}

func TestUnavailableExtensionSettingsAreRedacted(t *testing.T) {
	input := []extensions.Installed{{Unavailable: true, Settings: map[string]any{"unknown_secret": "private"}}}
	if redacted := redactExtensionSecrets(input); len(redacted[0].Settings) != 0 {
		t.Fatal("settings without secret definitions were exposed")
	}
}
