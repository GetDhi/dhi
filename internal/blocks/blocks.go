package blocks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrInvalid          = errors.New("invalid blocks value")
	supportedBlockTypes = map[string]struct{}{
		"paragraph": {},
		"heading":   {},
		"image":     {},
		"quote":     {},
		"code":      {},
	}
)

type Block struct {
	ID   string         `json:"id"`
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

type AssetRef struct {
	URL          string
	OriginalName string
}

type AssetResolver func(ctx context.Context, assetID string) (AssetRef, error)

func SupportedTypes() []string {
	return []string{"paragraph", "heading", "image", "quote", "code"}
}

func ValidateValue(value any, allowed []string) ([]Block, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: blocks fields must be arrays", ErrInvalid)
	}

	allowedSet := allowedSet(allowed)
	blocks := make([]Block, 0, len(list))
	for i, raw := range list {
		block, err := validateBlock(raw, allowedSet)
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
		rendered, err := renderBlock(ctx, block, resolveAsset)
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
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func validateBlock(value any, allowed map[string]struct{}) (Block, error) {
	raw, ok := value.(map[string]any)
	if !ok {
		return Block{}, errors.New("each block must be an object")
	}

	blockType := strings.TrimSpace(strings.ToLower(stringValue(raw["type"])))
	if blockType == "" {
		return Block{}, errors.New("block type is required")
	}
	if _, ok := supportedBlockTypes[blockType]; !ok {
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

	normalized, err := validateBlockData(blockType, data)
	if err != nil {
		return Block{}, err
	}

	return Block{
		ID:   blockID,
		Type: blockType,
		Data: normalized,
	}, nil
}

func validateBlockData(blockType string, data map[string]any) (map[string]any, error) {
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
	default:
		return nil, fmt.Errorf("unsupported block type %s", blockType)
	}
}

func renderBlock(ctx context.Context, block Block, resolveAsset AssetResolver) (string, error) {
	switch block.Type {
	case "paragraph":
		return "<p>" + html.EscapeString(stringValue(block.Data["text"])) + "</p>", nil
	case "heading":
		level := intValue(block.Data["level"], 2)
		if level < 1 || level > 6 {
			level = 2
		}
		text := html.EscapeString(stringValue(block.Data["text"]))
		return fmt.Sprintf("<h%d>%s</h%d>", level, text, level), nil
	case "quote":
		text := html.EscapeString(stringValue(block.Data["text"]))
		citation := strings.TrimSpace(stringValue(block.Data["citation"]))
		if citation == "" {
			return "<blockquote><p>" + text + "</p></blockquote>", nil
		}
		return "<blockquote><p>" + text + "</p><footer>" + html.EscapeString(citation) + "</footer></blockquote>", nil
	case "code":
		language := normalizeLanguage(stringValue(block.Data["language"]))
		code := html.EscapeString(stringValue(block.Data["code"]))
		if language == "" {
			return "<pre><code>" + code + "</code></pre>", nil
		}
		return `<pre><code class="language-` + html.EscapeString(language) + `">` + code + "</code></pre>", nil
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
		figure := `<figure><img src="` + html.EscapeString(asset.URL) + `" alt="` + html.EscapeString(alt) + `">`
		if caption != "" {
			figure += `<figcaption>` + html.EscapeString(caption) + `</figcaption>`
		}
		figure += `</figure>`
		return figure, nil
	default:
		return "", fmt.Errorf("unsupported block type %s", block.Type)
	}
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
