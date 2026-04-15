package extensionsupport

import (
	"testing"

	"dhi/internal/extensionspec"
)

func TestBlockSupportCompleteStyle(t *testing.T) {
	t.Parallel()

	definition := extensionspec.BlockType{
		Key:   "promo_callout",
		Style: "callout",
		Fields: []extensionspec.SettingField{
			{Key: "tone"},
			{Key: "title"},
			{Key: "body"},
		},
	}

	support := BlockSupport(definition)
	if support.Level != string(SupportLevelComplete) {
		t.Fatalf("expected complete support, got %s", support.Level)
	}
	if support.EditorNodeView != string(SupportModeNative) || support.PublicRender != string(SupportModeNative) {
		t.Fatalf("expected native support matrix, got %#v", support)
	}
}

func TestBlockSupportPartialStyle(t *testing.T) {
	t.Parallel()

	definition := extensionspec.BlockType{
		Key:   "promo_callout",
		Style: "callout",
		Fields: []extensionspec.SettingField{
			{Key: "tone"},
			{Key: "title"},
			{Key: "body"},
			{Key: "eyebrow"},
		},
	}

	support := BlockSupport(definition)
	if support.Level != string(SupportLevelPartial) {
		t.Fatalf("expected partial support, got %s", support.Level)
	}
	if support.EditorNodeView != string(SupportModeFallback) || support.SourceMode != string(SupportModeRawJSON) {
		t.Fatalf("expected fallback/raw json matrix, got %#v", support)
	}
}

func TestBlockSupportUnsupportedStyle(t *testing.T) {
	t.Parallel()

	definition := extensionspec.BlockType{
		Key:   "embed_snippet",
		Style: "embed",
	}

	support := BlockSupport(definition)
	if support.Level != string(SupportLevelUnsupported) {
		t.Fatalf("expected unsupported support, got %s", support.Level)
	}
	if support.PublicRender != string(SupportModeFallback) || support.PlainText != string(SupportModeSummary) {
		t.Fatalf("expected fallback summary matrix, got %#v", support)
	}
}
