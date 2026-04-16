package extensionsupport

import (
	"strings"

	"dhi/internal/extensionspec"
)

type SupportLevel string

const (
	SupportLevelComplete    SupportLevel = "complete"
	SupportLevelPartial     SupportLevel = "partial"
	SupportLevelUnsupported SupportLevel = "unsupported"
)

type SupportMode string

const (
	SupportModeNative   SupportMode = "native"
	SupportModeFallback SupportMode = "fallback"
	SupportModeSummary  SupportMode = "summary"
	SupportModeRawJSON  SupportMode = "raw_json"
	SupportModeNone     SupportMode = "none"
)

var supportedStyleFields = map[string]map[string]struct{}{
	"callout": {
		"tone":  {},
		"title": {},
		"body":  {},
	},
	"button": {
		"label":   {},
		"url":     {},
		"variant": {},
	},
}

func BlockLevel(definition extensionspec.BlockType) SupportLevel {
	style := strings.TrimSpace(strings.ToLower(definition.Style))
	allowedFields, ok := supportedStyleFields[style]
	if !ok {
		return SupportLevelUnsupported
	}
	for _, field := range definition.Fields {
		key := strings.TrimSpace(strings.ToLower(field.Key))
		if key == "" {
			continue
		}
		if _, ok := allowedFields[key]; !ok {
			return SupportLevelPartial
		}
	}
	return SupportLevelComplete
}

func BlockSupport(definition extensionspec.BlockType) extensionspec.BlockSupport {
	level := BlockLevel(definition)
	support := extensionspec.BlockSupport{
		Level:           string(level),
		CanonicalSchema: string(SupportModeNative),
		EditorNodeView:  string(SupportModeFallback),
		InspectorConfig: string(SupportModeNone),
		ReadOnly:        string(SupportModeFallback),
		PublicRender:    string(SupportModeFallback),
		Diff:            string(SupportModeFallback),
		Review:          string(SupportModeFallback),
		Restore:         string(SupportModeFallback),
		Export:          string(SupportModeFallback),
		Localization:    string(SupportModeFallback),
		PlainText:       string(SupportModeSummary),
		SourceMode:      string(SupportModeRawJSON),
	}
	if level == SupportLevelComplete {
		support.EditorNodeView = string(SupportModeNative)
		support.InspectorConfig = string(SupportModeNative)
		support.ReadOnly = string(SupportModeNative)
		support.PublicRender = string(SupportModeNative)
		support.Diff = string(SupportModeNative)
		support.Review = string(SupportModeNative)
		support.Restore = string(SupportModeNative)
		support.Export = string(SupportModeNative)
		support.Localization = string(SupportModeNative)
		support.PlainText = string(SupportModeNative)
		support.SourceMode = string(SupportModeNative)
	}
	return support
}
