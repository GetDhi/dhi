package blocks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dhi/internal/extensionspec"
)

var (
	ErrInvalid = errors.New("invalid blocks value")
)

type Block struct {
	ID   string         `json:"id"`
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

type extensionRenderSupportLevel string

const (
	extensionRenderSupportComplete    extensionRenderSupportLevel = "complete"
	extensionRenderSupportPartial     extensionRenderSupportLevel = "partial"
	extensionRenderSupportUnsupported extensionRenderSupportLevel = "unsupported"
)

type FieldKind string

const (
	FieldKindText    FieldKind = "text"
	FieldKindNumber  FieldKind = "number"
	FieldKindBoolean FieldKind = "boolean"
	FieldKindList    FieldKind = "list"
	FieldKindMatrix  FieldKind = "matrix"
	FieldKindAsset   FieldKind = "asset"
	FieldKindBlocks  FieldKind = "blocks"
	FieldKindColumns FieldKind = "columns"
)

const (
	maxNestedBlockDepth = 4
	minGridColumns      = 2
	maxGridColumns      = 4
)

type BlockFieldDefinition struct {
	Name     string    `json:"name"`
	Kind     FieldKind `json:"kind"`
	Required bool      `json:"required"`
}

type BlockDefinition struct {
	Type        string                 `json:"type"`
	Label       string                 `json:"label"`
	Description string                 `json:"description"`
	Fields      []BlockFieldDefinition `json:"fields"`
}

type AssetRef struct {
	URL          string
	OriginalName string
}

type AssetResolver func(ctx context.Context, assetID string) (AssetRef, error)

var blockDefinitions = []BlockDefinition{
	{
		Type:        "paragraph",
		Label:       "Paragraph",
		Description: "Body copy block for standard text content.",
		Fields: []BlockFieldDefinition{
			{Name: "text", Kind: FieldKindText, Required: true},
		},
	},
	{
		Type:        "heading",
		Label:       "Heading",
		Description: "Section heading with an explicit level from 1 to 6.",
		Fields: []BlockFieldDefinition{
			{Name: "text", Kind: FieldKindText, Required: true},
			{Name: "level", Kind: FieldKindNumber, Required: true},
		},
	},
	{
		Type:        "image",
		Label:       "Image",
		Description: "Media block referencing an uploaded asset with optional alt text and caption.",
		Fields: []BlockFieldDefinition{
			{Name: "asset_id", Kind: FieldKindAsset, Required: true},
			{Name: "alt", Kind: FieldKindText, Required: false},
			{Name: "caption", Kind: FieldKindText, Required: false},
		},
	},
	{
		Type:        "quote",
		Label:       "Quote",
		Description: "Quoted text with an optional citation.",
		Fields: []BlockFieldDefinition{
			{Name: "text", Kind: FieldKindText, Required: true},
			{Name: "citation", Kind: FieldKindText, Required: false},
		},
	},
	{
		Type:        "code",
		Label:       "Code",
		Description: "Preformatted code sample with an optional language hint.",
		Fields: []BlockFieldDefinition{
			{Name: "code", Kind: FieldKindText, Required: true},
			{Name: "language", Kind: FieldKindText, Required: false},
		},
	},
	{
		Type:        "list",
		Label:       "List",
		Description: "Ordered, unordered, or checklist block with normalized items.",
		Fields: []BlockFieldDefinition{
			{Name: "style", Kind: FieldKindText, Required: true},
			{Name: "items", Kind: FieldKindList, Required: true},
			{Name: "checked", Kind: FieldKindList, Required: false},
		},
	},
	{
		Type:        "divider",
		Label:       "Divider",
		Description: "Visual section break.",
		Fields:      []BlockFieldDefinition{},
	},
	{
		Type:        "table",
		Label:       "Table",
		Description: "Structured rows and columns with an optional header row.",
		Fields: []BlockFieldDefinition{
			{Name: "rows", Kind: FieldKindMatrix, Required: true},
			{Name: "has_header", Kind: FieldKindBoolean, Required: false},
		},
	},
	{
		Type:        "grid",
		Label:       "Grid",
		Description: "Responsive layout container with two to four columns of nested blocks.",
		Fields: []BlockFieldDefinition{
			{Name: "columns", Kind: FieldKindColumns, Required: true},
		},
	},
}

var blockDefinitionByType = func() map[string]BlockDefinition {
	index := make(map[string]BlockDefinition, len(blockDefinitions))
	for _, definition := range blockDefinitions {
		index[definition.Type] = definition
	}
	return index
}()

var extensionBlockDefinitions = map[string]extensionspec.BlockType{}

var supportedExtensionStyleFields = map[string]map[string]struct{}{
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

func RegisterExtensionDefinitions(definitions []extensionspec.BlockType) {
	next := map[string]extensionspec.BlockType{}
	for _, definition := range definitions {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		next[key] = definition
	}
	extensionBlockDefinitions = next
}

func SupportedTypes() []string {
	out := make([]string, 0, len(blockDefinitions)+len(extensionBlockDefinitions))
	for _, definition := range blockDefinitions {
		out = append(out, definition.Type)
	}
	for key := range extensionBlockDefinitions {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func BuiltinSupportedTypes() []string {
	out := make([]string, 0, len(blockDefinitions))
	for _, definition := range blockDefinitions {
		out = append(out, definition.Type)
	}
	sort.Strings(out)
	return out
}

func Definitions() []BlockDefinition {
	out := make([]BlockDefinition, 0, len(blockDefinitions)+len(extensionBlockDefinitions))
	out = append(out, blockDefinitions...)
	for _, definition := range extensionBlockDefinitions {
		out = append(out, BlockDefinition{
			Type:        definition.Key,
			Label:       definition.Name,
			Description: definition.Description,
			Fields:      extensionFieldsToBlockFields(definition.Fields),
		})
	}
	return out
}

func DefinitionFor(blockType string) (BlockDefinition, bool) {
	definition, ok := blockDefinitionByType[strings.TrimSpace(strings.ToLower(blockType))]
	if ok {
		return definition, true
	}
	extDefinition, ok := extensionBlockDefinitions[strings.TrimSpace(strings.ToLower(blockType))]
	if ok {
		return BlockDefinition{
			Type:        extDefinition.Key,
			Label:       extDefinition.Name,
			Description: extDefinition.Description,
			Fields:      extensionFieldsToBlockFields(extDefinition.Fields),
		}, true
	}
	return BlockDefinition{}, false
}

func BuiltinDefinitionFor(blockType string) (BlockDefinition, bool) {
	definition, ok := blockDefinitionByType[strings.TrimSpace(strings.ToLower(blockType))]
	return definition, ok
}

func ValidateValue(value any, allowed []string) ([]Block, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: blocks fields must be arrays", ErrInvalid)
	}

	allowedSet := allowedSet(allowed)
	blocks := make([]Block, 0, len(list))
	for i, raw := range list {
		block, err := validateBlock(raw, allowedSet, 0)
		if err != nil {
			return nil, fmt.Errorf("%w: block %d: %v", ErrInvalid, i, err)
		}
		blocks = append(blocks, block)
	}
	return blocks, nil
}

func RenderHTML(ctx context.Context, blocks []Block, resolveAsset AssetResolver) (string, error) {
	var out strings.Builder
	for _, block := range blocks {
		rendered, err := renderBlock(ctx, block, resolveAsset, 0)
		if err != nil {
			return "", err
		}
		out.WriteString(rendered)
	}
	return out.String(), nil
}

func PlainText(blocks []Block) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		switch block.Type {
		case "paragraph", "quote":
			if text := stringValue(block.Data["text"]); text != "" {
				parts = append(parts, text)
			}
		case "heading":
			if text := stringValue(block.Data["text"]); text != "" {
				parts = append(parts, text)
			}
		case "code":
			if code := stringValue(block.Data["code"]); code != "" {
				parts = append(parts, code)
			}
		case "image":
			if caption := stringValue(block.Data["caption"]); caption != "" {
				parts = append(parts, caption)
			} else if alt := stringValue(block.Data["alt"]); alt != "" {
				parts = append(parts, alt)
			}
		case "list":
			for _, item := range stringSlice(block.Data["items"]) {
				if item != "" {
					parts = append(parts, item)
				}
			}
		case "table":
			rows := tableRows(block.Data["rows"])
			for _, row := range rows {
				cells := make([]string, 0, len(row))
				for _, cell := range row {
					cell = strings.TrimSpace(cell)
					if cell != "" {
						cells = append(cells, cell)
					}
				}
				if len(cells) > 0 {
					parts = append(parts, strings.Join(cells, " | "))
				}
			}
		case "grid":
			for _, column := range blockColumns(block.Data["columns"]) {
				columnText := PlainText(column)
				if strings.TrimSpace(columnText) != "" {
					parts = append(parts, columnText)
				}
			}
		default:
			if definition, ok := extensionBlockDefinitions[block.Type]; ok {
				if text := extensionBlockPlainText(definition, block); text != "" {
					parts = append(parts, text)
				}
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func validateBlock(value any, allowed map[string]struct{}, depth int) (Block, error) {
	if depth > maxNestedBlockDepth {
		return Block{}, fmt.Errorf("nested block depth exceeds maximum of %d", maxNestedBlockDepth)
	}

	raw, ok := value.(map[string]any)
	if !ok {
		return Block{}, errors.New("each block must be an object")
	}

	blockType := strings.TrimSpace(strings.ToLower(stringValue(raw["type"])))
	if blockType == "" {
		return Block{}, errors.New("block type is required")
	}
	if _, ok := DefinitionFor(blockType); !ok {
		return Block{}, fmt.Errorf("unsupported block type %s", blockType)
	}
	if _, ok := allowed[blockType]; !ok {
		return Block{}, fmt.Errorf("block type %s is not allowed here", blockType)
	}

	data, ok := raw["data"].(map[string]any)
	if !ok {
		data = map[string]any{}
	}

	blockID := strings.TrimSpace(stringValue(raw["id"]))
	if blockID == "" {
		var err error
		blockID, err = randomID("blk")
		if err != nil {
			return Block{}, err
		}
	}

	normalized, err := validateBlockData(blockType, data, allowed, depth)
	if err != nil {
		return Block{}, err
	}

	return Block{
		ID:   blockID,
		Type: blockType,
		Data: normalized,
	}, nil
}

func validateBlockData(blockType string, data map[string]any, allowed map[string]struct{}, depth int) (map[string]any, error) {
	switch blockType {
	case "paragraph":
		text := strings.TrimSpace(stringValue(data["text"]))
		if text == "" {
			return nil, errors.New("paragraph text is required")
		}
		return map[string]any{"text": text}, nil
	case "heading":
		text := strings.TrimSpace(stringValue(data["text"]))
		if text == "" {
			return nil, errors.New("heading text is required")
		}
		level := intValue(data["level"], 2)
		if level < 1 || level > 6 {
			return nil, errors.New("heading level must be between 1 and 6")
		}
		return map[string]any{"text": text, "level": level}, nil
	case "image":
		assetID := strings.TrimSpace(stringValue(data["asset_id"]))
		if assetID == "" {
			return nil, errors.New("image blocks require an asset_id")
		}
		return map[string]any{
			"asset_id": assetID,
			"alt":      strings.TrimSpace(stringValue(data["alt"])),
			"caption":  strings.TrimSpace(stringValue(data["caption"])),
		}, nil
	case "quote":
		text := strings.TrimSpace(stringValue(data["text"]))
		if text == "" {
			return nil, errors.New("quote text is required")
		}
		return map[string]any{
			"text":     text,
			"citation": strings.TrimSpace(stringValue(data["citation"])),
		}, nil
	case "code":
		code := stringValue(data["code"])
		if strings.TrimSpace(code) == "" {
			return nil, errors.New("code block content is required")
		}
		return map[string]any{
			"code":     code,
			"language": normalizeLanguage(stringValue(data["language"])),
		}, nil
	case "list":
		items := stringSlice(data["items"])
		if len(items) == 0 {
			return nil, errors.New("list blocks require at least one item")
		}
		style := strings.TrimSpace(strings.ToLower(stringValue(data["style"])))
		if style == "" {
			style = "unordered"
		}
		switch style {
		case "unordered", "ordered", "checklist":
		default:
			return nil, errors.New("list style must be unordered, ordered, or checklist")
		}
		normalized := map[string]any{
			"style": style,
			"items": items,
		}
		if style == "checklist" {
			checked := boolSlice(data["checked"], len(items))
			normalized["checked"] = checked
		}
		return normalized, nil
	case "divider":
		return map[string]any{}, nil
	case "table":
		rows := tableRows(data["rows"])
		if len(rows) == 0 {
			return nil, errors.New("table blocks require at least one row")
		}
		columnCount := 0
		normalizedRows := make([][]string, 0, len(rows))
		for _, row := range rows {
			if len(row) == 0 {
				return nil, errors.New("table rows cannot be empty")
			}
			if columnCount == 0 {
				columnCount = len(row)
			} else if len(row) != columnCount {
				return nil, errors.New("table rows must all have the same number of columns")
			}
			normalizedRows = append(normalizedRows, row)
		}
		return map[string]any{
			"rows":       normalizedRows,
			"has_header": boolValue(data["has_header"]),
		}, nil
	case "grid":
		columns, err := validateBlockColumns(data["columns"], allowed, depth+1)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"columns": columns,
		}, nil
	default:
		if definition, ok := extensionBlockDefinitions[blockType]; ok {
			return extensionspec.ValidateFields(data, definition.Fields, nil)
		}
		return nil, fmt.Errorf("unsupported block type %s", blockType)
	}
}

func renderBlock(ctx context.Context, block Block, resolveAsset AssetResolver, depth int) (string, error) {
	if depth > maxNestedBlockDepth {
		return "", fmt.Errorf("nested block depth exceeds maximum of %d", maxNestedBlockDepth)
	}

	attrs := renderBlockAttributes(block)
	switch block.Type {
	case "paragraph":
		return "<p" + attrs + ">" + html.EscapeString(stringValue(block.Data["text"])) + "</p>", nil
	case "heading":
		level := intValue(block.Data["level"], 2)
		if level < 1 || level > 6 {
			level = 2
		}
		text := html.EscapeString(stringValue(block.Data["text"]))
		return fmt.Sprintf("<h%d%s>%s</h%d>", level, attrs, text, level), nil
	case "quote":
		text := html.EscapeString(stringValue(block.Data["text"]))
		citation := strings.TrimSpace(stringValue(block.Data["citation"]))
		if citation == "" {
			return "<blockquote" + attrs + `><p class="dhi-block__quote-text">` + text + "</p></blockquote>", nil
		}
		return "<blockquote" + attrs + `><p class="dhi-block__quote-text">` + text + `</p><footer class="dhi-block__quote-citation">` + html.EscapeString(citation) + "</footer></blockquote>", nil
	case "code":
		language := normalizeLanguage(stringValue(block.Data["language"]))
		code := html.EscapeString(stringValue(block.Data["code"]))
		if language == "" {
			return `<pre` + attrs + `><code class="dhi-block__code-body">` + code + "</code></pre>", nil
		}
		return `<pre` + attrs + `><code class="dhi-block__code-body language-` + html.EscapeString(language) + `" data-language="` + html.EscapeString(language) + `">` + code + "</code></pre>", nil
	case "image":
		if resolveAsset == nil {
			return "", errors.New("image block rendering requires asset resolution")
		}
		assetID := stringValue(block.Data["asset_id"])
		asset, err := resolveAsset(ctx, assetID)
		if err != nil {
			return "", err
		}
		alt := strings.TrimSpace(stringValue(block.Data["alt"]))
		if alt == "" {
			alt = asset.OriginalName
		}
		caption := strings.TrimSpace(stringValue(block.Data["caption"]))
		figure := `<figure` + attrs + `><img class="dhi-block__image" src="` + html.EscapeString(asset.URL) + `" alt="` + html.EscapeString(alt) + `" loading="lazy" decoding="async">`
		if caption != "" {
			figure += `<figcaption class="dhi-block__caption">` + html.EscapeString(caption) + `</figcaption>`
		}
		figure += `</figure>`
		return figure, nil
	case "list":
		items := stringSlice(block.Data["items"])
		style := strings.TrimSpace(strings.ToLower(stringValue(block.Data["style"])))
		switch style {
		case "ordered":
			return renderList(block, "ol", items), nil
		case "checklist":
			return renderChecklist(block, items, boolSlice(block.Data["checked"], len(items))), nil
		default:
			return renderList(block, "ul", items), nil
		}
	case "divider":
		return "<hr" + attrs + ">", nil
	case "table":
		return renderTable(block, tableRows(block.Data["rows"]), boolValue(block.Data["has_header"])), nil
	case "grid":
		return renderGrid(ctx, block, resolveAsset, depth+1)
	default:
		if definition, ok := extensionBlockDefinitions[block.Type]; ok {
			return renderExtensionBlock(definition, block), nil
		}
		return "", fmt.Errorf("unsupported block type %s", block.Type)
	}
}

func extensionFieldsToBlockFields(fields []extensionspec.SettingField) []BlockFieldDefinition {
	out := make([]BlockFieldDefinition, 0, len(fields))
	for _, field := range fields {
		kind := FieldKindText
		switch strings.TrimSpace(strings.ToLower(field.Type)) {
		case "number":
			kind = FieldKindNumber
		case "boolean":
			kind = FieldKindBoolean
		}
		out = append(out, BlockFieldDefinition{
			Name:     field.Key,
			Kind:     kind,
			Required: field.Required,
		})
	}
	return out
}

func renderExtensionBlock(definition extensionspec.BlockType, block Block) string {
	switch extensionBlockRenderSupport(definition) {
	case extensionRenderSupportComplete:
		// handled below
	case extensionRenderSupportPartial:
		return renderExtensionPlaceholder(definition, block.Type, "This extension block uses fields the current renderer cannot safely interpret yet.")
	default:
		return renderExtensionPlaceholder(definition, block.Type, "This extension block is preserved, but the current renderer does not support its style yet.")
	}

	switch definition.Style {
	case "callout":
		tone := html.EscapeString(stringValue(block.Data["tone"]))
		if tone == "" {
			tone = "info"
		}
		title := html.EscapeString(stringValue(block.Data["title"]))
		body := html.EscapeString(stringValue(block.Data["body"]))
		var out strings.Builder
		out.WriteString(`<aside class="dhi-callout dhi-callout--`)
		out.WriteString(tone)
		out.WriteString(`" data-extension-block="callout" data-extension-key="`)
		out.WriteString(html.EscapeString(block.Type))
		out.WriteString(`" data-tone="`)
		out.WriteString(tone)
		out.WriteString(`">`)
		if title != "" {
			out.WriteString(`<strong class="dhi-callout__title">`)
			out.WriteString(title)
			out.WriteString(`</strong>`)
		}
		if body != "" {
			out.WriteString(`<p class="dhi-callout__body">`)
			out.WriteString(body)
			out.WriteString(`</p>`)
		}
		out.WriteString(`</aside>`)
		return out.String()
	case "button":
		label := html.EscapeString(stringValue(block.Data["label"]))
		target := html.EscapeString(stringValue(block.Data["url"]))
		variant := html.EscapeString(stringValue(block.Data["variant"]))
		if variant == "" {
			variant = "primary"
		}
		if label == "" {
			label = "Open"
		}
		return `<p data-extension-block-wrapper="button"><a class="dhi-button dhi-button--` + variant + `" data-extension-block="button" data-extension-key="` + html.EscapeString(block.Type) + `" data-variant="` + variant + `" href="` + target + `">` + label + `</a></p>`
	default:
		return renderExtensionPlaceholder(definition, block.Type, "This extension block is preserved, but the current renderer does not support its style yet.")
	}
}

func extensionBlockRenderSupport(definition extensionspec.BlockType) extensionRenderSupportLevel {
	style := strings.TrimSpace(strings.ToLower(definition.Style))
	allowedFields, ok := supportedExtensionStyleFields[style]
	if !ok {
		return extensionRenderSupportUnsupported
	}
	for _, field := range definition.Fields {
		key := strings.TrimSpace(strings.ToLower(field.Key))
		if key == "" {
			continue
		}
		if _, ok := allowedFields[key]; !ok {
			return extensionRenderSupportPartial
		}
	}
	return extensionRenderSupportComplete
}

func renderExtensionPlaceholder(definition extensionspec.BlockType, blockType, description string) string {
	label := strings.TrimSpace(definition.EditorLabel)
	if label == "" {
		label = strings.TrimSpace(definition.Name)
	}
	if label == "" {
		label = blockType
	}
	level := extensionBlockRenderSupport(definition)
	var out strings.Builder
	out.WriteString(`<div class="dhi-extension-block-placeholder dhi-extension-block-placeholder--`)
	out.WriteString(html.EscapeString(string(level)))
	out.WriteString(`" data-extension-block-placeholder="true" data-extension-key="`)
	out.WriteString(html.EscapeString(blockType))
	out.WriteString(`" data-extension-support-level="`)
	out.WriteString(html.EscapeString(string(level)))
	out.WriteString(`"><p class="dhi-extension-block-placeholder__eyebrow">Extension block</p><strong class="dhi-extension-block-placeholder__title">`)
	out.WriteString(html.EscapeString(label))
	out.WriteString(`</strong><p class="dhi-extension-block-placeholder__description">`)
	out.WriteString(html.EscapeString(description))
	out.WriteString(`</p></div>`)
	return out.String()
}

func extensionBlockPlainText(definition extensionspec.BlockType, block Block) string {
	switch extensionBlockRenderSupport(definition) {
	case extensionRenderSupportComplete:
		switch definition.Style {
		case "callout":
			parts := []string{}
			if title := stringValue(block.Data["title"]); title != "" {
				parts = append(parts, title)
			}
			if body := stringValue(block.Data["body"]); body != "" {
				parts = append(parts, body)
			}
			return strings.Join(parts, " ")
		case "button":
			return stringValue(block.Data["label"])
		}
	}

	keys := make([]string, 0, len(block.Data))
	for key := range block.Data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys)+1)
	if label := strings.TrimSpace(definition.EditorLabel); label != "" {
		parts = append(parts, label)
	} else if name := strings.TrimSpace(definition.Name); name != "" {
		parts = append(parts, name)
	}
	for _, key := range keys {
		text := strings.TrimSpace(stringValue(block.Data[key]))
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func allowedSet(allowed []string) map[string]struct{} {
	if len(allowed) == 0 {
		allowed = SupportedTypes()
	}
	set := make(map[string]struct{}, len(allowed))
	for _, blockType := range allowed {
		blockType = strings.TrimSpace(strings.ToLower(blockType))
		if blockType == "" {
			continue
		}
		set[blockType] = struct{}{}
	}
	return set
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	text, ok := value.(string)
	if !ok {
		return fmt.Sprint(value)
	}
	return text
}

func intValue(value any, fallback int) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return n
		}
	}
	return fallback
}

func boolValue(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func stringSlice(value any) []string {
	list, ok := value.([]any)
	if !ok {
		if typed, ok := value.([]string); ok {
			out := make([]string, 0, len(typed))
			for _, item := range typed {
				item = strings.TrimSpace(item)
				if item != "" {
					out = append(out, item)
				}
			}
			return out
		}
		return nil
	}
	out := make([]string, 0, len(list))
	for _, raw := range list {
		text := strings.TrimSpace(stringValue(raw))
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func boolSlice(value any, expected int) []bool {
	list, ok := value.([]any)
	if !ok {
		if typed, ok := value.([]bool); ok {
			if len(typed) >= expected {
				return typed[:expected]
			}
			out := append([]bool{}, typed...)
			for len(out) < expected {
				out = append(out, false)
			}
			return out
		}
		out := make([]bool, expected)
		return out
	}
	out := make([]bool, 0, expected)
	for _, raw := range list {
		out = append(out, boolValue(raw))
	}
	for len(out) < expected {
		out = append(out, false)
	}
	if len(out) > expected {
		out = out[:expected]
	}
	return out
}

func tableRows(value any) [][]string {
	rawRows, ok := value.([]any)
	if !ok {
		if typed, ok := value.([][]string); ok {
			out := make([][]string, 0, len(typed))
			for _, row := range typed {
				copyRow := make([]string, 0, len(row))
				for _, cell := range row {
					copyRow = append(copyRow, strings.TrimSpace(cell))
				}
				out = append(out, copyRow)
			}
			return out
		}
		return nil
	}
	out := make([][]string, 0, len(rawRows))
	for _, rawRow := range rawRows {
		rowList, ok := rawRow.([]any)
		if !ok {
			continue
		}
		row := make([]string, 0, len(rowList))
		for _, cell := range rowList {
			row = append(row, strings.TrimSpace(stringValue(cell)))
		}
		out = append(out, row)
	}
	return out
}

func blockColumns(value any) [][]Block {
	rawColumns, ok := value.([]any)
	if !ok {
		if typed, ok := value.([][]Block); ok {
			out := make([][]Block, len(typed))
			for i, column := range typed {
				copyColumn := make([]Block, len(column))
				copy(copyColumn, column)
				out[i] = copyColumn
			}
			return out
		}
		return nil
	}

	out := make([][]Block, 0, len(rawColumns))
	for _, rawColumn := range rawColumns {
		switch typed := rawColumn.(type) {
		case []Block:
			copyColumn := make([]Block, len(typed))
			copy(copyColumn, typed)
			out = append(out, copyColumn)
		case []any:
			column := make([]Block, 0, len(typed))
			for _, rawBlock := range typed {
				blockMap, ok := rawBlock.(map[string]any)
				if !ok {
					continue
				}
				block := Block{
					ID:   stringValue(blockMap["id"]),
					Type: stringValue(blockMap["type"]),
					Data: mapValue(blockMap["data"]),
				}
				column = append(column, block)
			}
			out = append(out, column)
		}
	}
	return out
}

func validateBlockColumns(value any, allowed map[string]struct{}, depth int) ([][]Block, error) {
	rawColumns, ok := value.([]any)
	if !ok {
		return nil, errors.New("grid blocks require a columns array")
	}
	if len(rawColumns) < minGridColumns || len(rawColumns) > maxGridColumns {
		return nil, fmt.Errorf("grid blocks must have between %d and %d columns", minGridColumns, maxGridColumns)
	}

	columns := make([][]Block, 0, len(rawColumns))
	for columnIndex, rawColumn := range rawColumns {
		items, ok := rawColumn.([]any)
		if !ok {
			return nil, fmt.Errorf("grid column %d must be an array of blocks", columnIndex+1)
		}
		column := make([]Block, 0, len(items))
		for blockIndex, rawBlock := range items {
			block, err := validateBlock(rawBlock, allowed, depth)
			if err != nil {
				return nil, fmt.Errorf("grid column %d block %d: %w", columnIndex+1, blockIndex+1, err)
			}
			column = append(column, block)
		}
		columns = append(columns, column)
	}

	return columns, nil
}

func renderGrid(ctx context.Context, block Block, resolveAsset AssetResolver, depth int) (string, error) {
	columns := blockColumns(block.Data["columns"])
	if len(columns) == 0 {
		return "", errors.New("grid blocks require columns")
	}

	var out strings.Builder
	out.WriteString(`<section` + renderBlockAttributes(block) + ` data-grid-columns="` + strconv.Itoa(len(columns)) + `">`)
	for index, column := range columns {
		out.WriteString(`<div class="dhi-block__grid-column" data-grid-column="` + strconv.Itoa(index) + `">`)
		for _, child := range column {
			rendered, err := renderBlock(ctx, child, resolveAsset, depth)
			if err != nil {
				return "", err
			}
			out.WriteString(rendered)
		}
		out.WriteString(`</div>`)
	}
	out.WriteString(`</section>`)
	return out.String(), nil
}

func renderList(block Block, tag string, items []string) string {
	var out strings.Builder
	out.WriteString("<" + tag + renderBlockAttributes(block) + ` data-list-style="` + html.EscapeString(tag) + `">`)
	for _, item := range items {
		out.WriteString(`<li class="dhi-block__list-item">` + html.EscapeString(item) + "</li>")
	}
	out.WriteString("</" + tag + ">")
	return out.String()
}

func renderChecklist(block Block, items []string, checked []bool) string {
	var out strings.Builder
	out.WriteString(`<ul` + renderBlockAttributes(block) + ` data-list-style="checklist">`)
	for index, item := range items {
		out.WriteString(`<li class="dhi-block__list-item" data-checked="`)
		if index < len(checked) && checked[index] {
			out.WriteString("true")
		} else {
			out.WriteString("false")
		}
		out.WriteString(`"><label class="dhi-block__checklist-label"><input type="checkbox" disabled`)
		if index < len(checked) && checked[index] {
			out.WriteString(` checked`)
		}
		out.WriteString(`><span></span></label><span class="dhi-block__checklist-text">`)
		out.WriteString(html.EscapeString(item))
		out.WriteString(`</span>`)
		out.WriteString("</li>")
	}
	out.WriteString("</ul>")
	return out.String()
}

func renderTable(block Block, rows [][]string, hasHeader bool) string {
	var out strings.Builder
	out.WriteString(`<figure` + renderBlockAttributes(block) + `><table class="dhi-block__table">`)
	startRow := 0
	if hasHeader && len(rows) > 0 {
		out.WriteString("<thead><tr>")
		for _, cell := range rows[0] {
			out.WriteString(`<th scope="col">` + html.EscapeString(cell) + "</th>")
		}
		out.WriteString("</tr></thead>")
		startRow = 1
	}
	out.WriteString("<tbody>")
	for _, row := range rows[startRow:] {
		out.WriteString("<tr>")
		for _, cell := range row {
			out.WriteString("<td>" + html.EscapeString(cell) + "</td>")
		}
		out.WriteString("</tr>")
	}
	out.WriteString("</tbody></table></figure>")
	return out.String()
}

func renderBlockAttributes(block Block) string {
	classes := []string{"dhi-block", "dhi-block-" + block.Type}
	return ` class="` + strings.Join(classes, " ") + `" data-block-id="` + html.EscapeString(block.ID) + `" data-block-type="` + html.EscapeString(block.Type) + `"`
}

func mapValue(value any) map[string]any {
	if typed, ok := value.(map[string]any); ok {
		return typed
	}
	return map[string]any{}
}

func normalizeLanguage(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	re := regexp.MustCompile(`[^a-z0-9_+-]`)
	return re.ReplaceAllString(value, "")
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}
