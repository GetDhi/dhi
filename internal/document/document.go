package document

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dhi/internal/extensionspec"
	"dhi/internal/extensionsupport"
)

var (
	ErrInvalid      = errors.New("invalid document value")
	codePenURLRe    = regexp.MustCompile(`^https?:\/\/(?:www\.)?codepen\.io\/`)
	githubGistURLRe = regexp.MustCompile(`^https?:\/\/(?:www\.)?gist\.github\.com\/([^/]+)\/([a-z0-9]+)(?:\/?(?:\?file=([^#]+))?)?`)
)

const (
	CurrentVersion     = 1
	maxNestedNodeDepth = 4
	minGridColumns     = 2
	maxGridColumns     = 4
)

type AssetRef struct {
	URL          string
	OriginalName string
}

type AssetResolver func(ctx context.Context, assetID string) (AssetRef, error)

type Document struct {
	Version  int    `json:"version"`
	Type     string `json:"type"`
	Children []Node `json:"children"`
}

type Node struct {
	ID       string         `json:"id,omitempty"`
	Type     string         `json:"type"`
	Text     string         `json:"text,omitempty"`
	Attrs    map[string]any `json:"attrs,omitempty"`
	Children []Node         `json:"children,omitempty"`
}

var builtinNodeTypes = map[string]struct{}{
	"paragraph": {},
	"heading":   {},
	"image":     {},
	"quote":     {},
	"code":      {},
	"list":      {},
	"divider":   {},
	"table":     {},
	"grid":      {},
	"file":      {},
	"audio":     {},
	"embed":     {},
	"details":   {},
	"youtube":   {},
	"twitch":    {},
	"mermaid":   {},
	"blockmath": {},
}

var extensionNodeDefinitions = map[string]extensionspec.BlockType{}

func BuiltinNodeTypes() []string {
	types := make([]string, 0, len(builtinNodeTypes))
	for nodeType := range builtinNodeTypes {
		types = append(types, nodeType)
	}
	sort.Strings(types)
	return types
}

func SupportedNodeTypes() []string {
	types := make([]string, 0, len(builtinNodeTypes)+len(extensionNodeDefinitions))
	for nodeType := range builtinNodeTypes {
		types = append(types, nodeType)
	}
	for nodeType := range extensionNodeDefinitions {
		types = append(types, nodeType)
	}
	sort.Strings(types)
	return types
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
	extensionNodeDefinitions = next
}

func NormalizeValue(value any, allowed []string) (map[string]any, Document, error) {
	doc, err := normalizeDocument(value, allowed)
	if err != nil {
		return nil, Document{}, err
	}

	normalized, err := toMap(doc)
	if err != nil {
		return nil, Document{}, fmt.Errorf("%w: normalize document: %v", ErrInvalid, err)
	}
	return normalized, doc, nil
}

func RenderHTML(ctx context.Context, value any, allowed []string, resolveAsset AssetResolver) (string, error) {
	doc, err := normalizeDocument(value, allowed)
	if err != nil {
		return "", err
	}
	return renderNodes(ctx, doc.Children, resolveAsset, 0)
}

func PlainText(value any, allowed []string) (string, error) {
	doc, err := normalizeDocument(value, allowed)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(plainTextNodes(doc.Children)), nil
}

func ReferencedAssetIDs(doc Document) []string {
	seen := map[string]struct{}{}
	ids := make([]string, 0)
	var visit func(nodes []Node)
	visit = func(nodes []Node) {
		for _, node := range nodes {
			if node.Type == "image" || node.Type == "file" || node.Type == "audio" {
				assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
				if assetID != "" {
					if _, ok := seen[assetID]; !ok {
						seen[assetID] = struct{}{}
						ids = append(ids, assetID)
					}
				}
			}
			if len(node.Children) > 0 {
				visit(node.Children)
			}
		}
	}
	visit(doc.Children)
	sort.Strings(ids)
	return ids
}

func normalizeDocument(value any, allowed []string) (Document, error) {
	raw, ok := value.(map[string]any)
	if !ok {
		return Document{}, fmt.Errorf("%w: document fields must be canonical document objects", ErrInvalid)
	}

	docType := strings.TrimSpace(strings.ToLower(stringValue(raw["type"])))
	if docType != "doc" {
		return Document{}, fmt.Errorf("%w: document root type must be doc", ErrInvalid)
	}
	children, ok := rawNodeMaps(raw["children"])
	if !ok {
		return Document{}, fmt.Errorf("%w: document children must be arrays", ErrInvalid)
	}

	normalizedChildren := make([]Node, 0, len(children))
	allowedSet := allowedNodeSet(allowed)
	for index, child := range children {
		normalized, err := normalizeTopLevelNode(rawNodeToNode(child), allowedSet, 0)
		if err != nil {
			return Document{}, fmt.Errorf("%w: node %d: %v", ErrInvalid, index, err)
		}
		normalizedChildren = append(normalizedChildren, normalized)
	}
	normalizedChildren = trimTrailingEmptyParagraphs(normalizedChildren)

	return Document{
		Version:  normalizeVersion(raw["version"]),
		Type:     "doc",
		Children: normalizedChildren,
	}, nil
}

func normalizeTopLevelNode(node Node, allowed map[string]struct{}, depth int) (Node, error) {
	return normalizeNode(node, allowed, depth, "")
}

func normalizeNode(node Node, allowed map[string]struct{}, depth int, parentType string) (Node, error) {
	if depth > maxNestedNodeDepth {
		return Node{}, fmt.Errorf("nested node depth exceeds maximum of %d", maxNestedNodeDepth)
	}

	nodeType := strings.TrimSpace(strings.ToLower(node.Type))
	if nodeType == "" {
		return Node{}, errors.New("document nodes require a type")
	}

	if nodeType == "text" {
		return normalizeInlineNode(node)
	}

	if nodeType == "inlinemath" {
		return normalizeInlineNode(node)
	}

	if _, ok := allowed[nodeType]; !ok {
		return Node{}, fmt.Errorf("node type %s is not allowed here", nodeType)
	}

	if _, ok := builtinNodeTypes[nodeType]; !ok {
		if _, ok := extensionNodeDefinitions[nodeType]; !ok {
			return Node{}, fmt.Errorf("unsupported node type %s", nodeType)
		}
	}

	id := normalizeNodeID(node.ID)
	if id == "" {
		var err error
		id, err = randomID("node")
		if err != nil {
			return Node{}, err
		}
	}

	switch nodeType {
	case "paragraph":
		children, err := normalizeInlineChildren(node.Children, node.Text)
		if err != nil {
			return Node{}, err
		}
		attrs := map[string]any{}
		if textAlign := normalizeTextAlign(node.Attrs); textAlign != "" {
			attrs["textAlign"] = textAlign
		}
		normalized := Node{ID: id, Type: "paragraph"}
		if len(attrs) > 0 {
			normalized.Attrs = attrs
		}
		if len(children) > 0 {
			normalized.Children = children
		}
		return normalized, nil
	case "heading":
		children, err := normalizeInlineChildren(node.Children, node.Text)
		if err != nil {
			return Node{}, err
		}
		text := strings.TrimSpace(textFromNodes(children, node.Text))
		if text == "" {
			return Node{}, errors.New("heading text is required")
		}
		level := intValue(node.Attrs["level"], 2)
		if level < 1 || level > 6 {
			return Node{}, errors.New("heading level must be between 1 and 6")
		}
		attrs := map[string]any{
			"level": level,
		}
		if textAlign := normalizeTextAlign(node.Attrs); textAlign != "" {
			attrs["textAlign"] = textAlign
		}
		return Node{
			ID:       id,
			Type:     "heading",
			Attrs:    attrs,
			Children: children,
		}, nil
	case "quote":
		children, err := normalizeInlineChildren(node.Children, node.Text)
		if err != nil {
			return Node{}, err
		}
		text := strings.TrimSpace(textFromNodes(children, node.Text))
		if text == "" {
			return Node{}, errors.New("quote text is required")
		}
		attrs := map[string]any{
			"citation": strings.TrimSpace(stringValue(node.Attrs["citation"])),
		}
		if textAlign := normalizeTextAlign(node.Attrs); textAlign != "" {
			attrs["textAlign"] = textAlign
		}
		return Node{
			ID:       id,
			Type:     "quote",
			Attrs:    attrs,
			Children: children,
		}, nil
	case "code":
		code := textFromNodes(node.Children, node.Text)
		if strings.TrimSpace(code) == "" {
			return Node{}, errors.New("code block content is required")
		}
		return Node{
			ID:   id,
			Type: "code",
			Attrs: map[string]any{
				"language": normalizeLanguage(stringValue(node.Attrs["language"])),
			},
			Children: []Node{textNode(code)},
		}, nil
	case "list":
		style := strings.TrimSpace(strings.ToLower(stringValue(node.Attrs["style"])))
		if style == "" {
			style = "unordered"
		}
		switch style {
		case "unordered", "ordered", "checklist":
		default:
			return Node{}, errors.New("list style must be unordered, ordered, or checklist")
		}
		items := make([]Node, 0, len(node.Children))
		for index, child := range node.Children {
			if strings.TrimSpace(strings.ToLower(child.Type)) != "listitem" {
				return Node{}, errors.New("list nodes may only contain listItem nodes")
			}
			children, err := normalizeBlockContainerChildren(child.Children, child.Text, allowed, depth+1, "listItem")
			if err != nil {
				return Node{}, fmt.Errorf("list item %d: %w", index+1, err)
			}
			if len(children) == 0 {
				continue
			}
			itemID := normalizeNodeID(child.ID)
			if itemID == "" {
				itemID = fmt.Sprintf("%s-item-%d", id, index+1)
			}
			items = append(items, Node{
				ID:   itemID,
				Type: "listItem",
				Attrs: map[string]any{
					"checked": boolValue(child.Attrs["checked"]),
				},
				Children: children,
			})
		}
		if len(items) == 0 {
			return Node{}, errors.New("list nodes require at least one item")
		}
		return Node{
			ID:   id,
			Type: "list",
			Attrs: map[string]any{
				"style": style,
			},
			Children: items,
		}, nil
	case "divider":
		return Node{ID: id, Type: "divider"}, nil
	case "table":
		if len(node.Children) == 0 {
			return Node{}, errors.New("table nodes require at least one row")
		}
		columnCount := 0
		rows := make([]Node, 0, len(node.Children))
		for rowIndex, row := range node.Children {
			if strings.TrimSpace(strings.ToLower(row.Type)) != "tablerow" {
				return Node{}, errors.New("table nodes may only contain tableRow nodes")
			}
			if len(row.Children) == 0 {
				return Node{}, errors.New("table rows cannot be empty")
			}
			cells := make([]Node, 0, len(row.Children))
			for cellIndex, cell := range row.Children {
				if strings.TrimSpace(strings.ToLower(cell.Type)) != "tablecell" {
					return Node{}, errors.New("table rows may only contain tableCell nodes")
				}
				children, err := normalizeBlockContainerChildren(cell.Children, cell.Text, allowed, depth+1, "tableCell")
				if err != nil {
					return Node{}, fmt.Errorf("table row %d cell %d: %w", rowIndex+1, cellIndex+1, err)
				}
				cellID := normalizeNodeID(cell.ID)
				if cellID == "" {
					cellID = fmt.Sprintf("%s-cell-%d-%d", id, rowIndex+1, cellIndex+1)
				}
				cells = append(cells, Node{
					ID:       cellID,
					Type:     "tableCell",
					Children: children,
				})
			}
			if columnCount == 0 {
				columnCount = len(cells)
			} else if len(cells) != columnCount {
				return Node{}, errors.New("table rows must all have the same number of columns")
			}
			rowID := normalizeNodeID(row.ID)
			if rowID == "" {
				rowID = fmt.Sprintf("%s-row-%d", id, rowIndex+1)
			}
			rows = append(rows, Node{ID: rowID, Type: "tableRow", Children: cells})
		}
		return Node{
			ID:   id,
			Type: "table",
			Attrs: map[string]any{
				"has_header": boolValue(node.Attrs["has_header"]),
			},
			Children: rows,
		}, nil
	case "grid":
		if len(node.Children) < minGridColumns || len(node.Children) > maxGridColumns {
			return Node{}, fmt.Errorf("grid nodes must have between %d and %d columns", minGridColumns, maxGridColumns)
		}
		columns := make([]Node, 0, len(node.Children))
		for columnIndex, column := range node.Children {
			if strings.TrimSpace(strings.ToLower(column.Type)) != "gridcolumn" {
				return Node{}, errors.New("grid nodes may only contain gridColumn nodes")
			}
			columnID := normalizeNodeID(column.ID)
			if columnID == "" {
				columnID = fmt.Sprintf("%s-column-%d", id, columnIndex+1)
			}
			children := make([]Node, 0, len(column.Children))
			for childIndex, child := range column.Children {
				normalizedChild, err := normalizeNode(child, allowed, depth+1, "gridColumn")
				if err != nil {
					return Node{}, fmt.Errorf("grid column %d node %d: %w", columnIndex+1, childIndex+1, err)
				}
				children = append(children, normalizedChild)
			}
			children = trimTrailingEmptyParagraphs(children)
			columns = append(columns, Node{
				ID:       columnID,
				Type:     "gridColumn",
				Children: children,
			})
		}
		return Node{ID: id, Type: "grid", Children: columns}, nil
	case "image":
		assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
		if assetID == "" {
			return Node{}, errors.New("image nodes require an asset_id")
		}
		return Node{
			ID:   id,
			Type: "image",
			Attrs: map[string]any{
				"asset_id": assetID,
				"alt":      strings.TrimSpace(stringValue(node.Attrs["alt"])),
				"caption":  strings.TrimSpace(stringValue(node.Attrs["caption"])),
			},
		}, nil
	case "audio":
		src := strings.TrimSpace(stringValue(node.Attrs["src"]))
		assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
		if assetID == "" {
			assetID = strings.TrimSpace(stringValue(node.Attrs["assetId"]))
		}
		if src == "" && assetID == "" {
			return Node{}, errors.New("audio nodes require a src or asset_id")
		}
		label := strings.TrimSpace(stringValue(node.Attrs["label"]))
		contentType := strings.TrimSpace(stringValue(node.Attrs["content_type"]))
		if contentType == "" {
			contentType = strings.TrimSpace(stringValue(node.Attrs["contentType"]))
		}
		sizeBytes := intValue(node.Attrs["size_bytes"], 0)
		if sizeBytes <= 0 {
			sizeBytes = intValue(node.Attrs["sizeBytes"], 0)
		}
		preload := strings.TrimSpace(stringValue(node.Attrs["preload"]))
		if preload == "" {
			preload = "metadata"
		}
		return Node{
			ID:   id,
			Type: "audio",
			Attrs: map[string]any{
				"src":          src,
				"asset_id":     assetID,
				"label":        label,
				"content_type": contentType,
				"size_bytes":   sizeBytes,
				"controls":     !hasExplicitFalse(node.Attrs, "controls"),
				"autoplay":     boolValue(node.Attrs["autoplay"]),
				"loop":         boolValue(node.Attrs["loop"]),
				"muted":        boolValue(node.Attrs["muted"]),
				"preload":      preload,
			},
		}, nil
	case "file":
		assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
		if assetID == "" {
			assetID = strings.TrimSpace(stringValue(node.Attrs["assetId"]))
		}
		if assetID == "" {
			return Node{}, errors.New("file nodes require an asset_id")
		}
		label := strings.TrimSpace(stringValue(node.Attrs["label"]))
		if label == "" {
			label = "Download file"
		}
		contentType := strings.TrimSpace(stringValue(node.Attrs["content_type"]))
		if contentType == "" {
			contentType = strings.TrimSpace(stringValue(node.Attrs["contentType"]))
		}
		sizeBytes := intValue(node.Attrs["size_bytes"], 0)
		if sizeBytes <= 0 {
			sizeBytes = intValue(node.Attrs["sizeBytes"], 0)
		}
		return Node{
			ID:   id,
			Type: "file",
			Attrs: map[string]any{
				"asset_id":     assetID,
				"label":        label,
				"content_type": contentType,
				"size_bytes":   sizeBytes,
			},
		}, nil
	case "embed":
		normalized, err := normalizeEmbedNodeAttrs(node.Attrs)
		if err != nil {
			return Node{}, err
		}
		return Node{
			ID:    id,
			Type:  "embed",
			Attrs: normalized,
		}, nil
	case "details":
		summaryRaw, contentRaw, err := normalizeDetailsChildren(node.Children)
		if err != nil {
			return Node{}, err
		}
		summaryChildren, err := normalizeInlineChildren(summaryRaw.Children, summaryRaw.Text)
		if err != nil {
			return Node{}, fmt.Errorf("details summary: %w", err)
		}
		if strings.TrimSpace(textFromNodes(summaryChildren, summaryRaw.Text)) == "" {
			return Node{}, errors.New("details summary text is required")
		}
		contentChildren, err := normalizeBlockContainerChildren(contentRaw.Children, contentRaw.Text, allowed, depth+1, "detailsContent")
		if err != nil {
			return Node{}, fmt.Errorf("details content: %w", err)
		}
		return Node{
			ID:   id,
			Type: "details",
			Attrs: map[string]any{
				"open": boolValue(node.Attrs["open"]),
			},
			Children: []Node{
				{
					Type:     "detailsSummary",
					Children: summaryChildren,
				},
				{
					Type:     "detailsContent",
					Children: contentChildren,
				},
			},
		}, nil
	case "blockmath":
		latex := strings.TrimSpace(stringValue(node.Attrs["latex"]))
		if latex == "" {
			latex = strings.TrimSpace(node.Text)
		}
		if latex == "" {
			return Node{}, errors.New("math block latex is required")
		}
		return Node{
			ID:   id,
			Type: "blockMath",
			Attrs: map[string]any{
				"latex": latex,
			},
		}, nil
	case "mermaid":
		code := strings.TrimSpace(stringValue(node.Attrs["code"]))
		if code == "" {
			code = strings.TrimSpace(node.Text)
		}
		if code == "" {
			return Node{}, errors.New("mermaid nodes require diagram source")
		}
		title := strings.TrimSpace(stringValue(node.Attrs["title"]))
		if title == "" {
			title = "Mermaid diagram"
		}
		return Node{
			ID:   id,
			Type: "mermaid",
			Attrs: map[string]any{
				"code":  code,
				"title": title,
			},
		}, nil
	case "youtube":
		src := strings.TrimSpace(stringValue(node.Attrs["src"]))
		if src == "" {
			return Node{}, errors.New("youtube nodes require a src")
		}
		sourceURL := strings.TrimSpace(stringValue(node.Attrs["sourceUrl"]))
		if sourceURL == "" {
			sourceURL = src
		}
		width := intValue(node.Attrs["width"], 640)
		height := intValue(node.Attrs["height"], 480)
		start := intValue(node.Attrs["start"], 0)
		if width <= 0 {
			width = 640
		}
		if height <= 0 {
			height = 480
		}
		if start < 0 {
			start = 0
		}
		return Node{
			ID:   id,
			Type: "youtube",
			Attrs: map[string]any{
				"src":       src,
				"sourceUrl": sourceURL,
				"width":     width,
				"height":    height,
				"start":     start,
			},
		}, nil
	case "twitch":
		src := strings.TrimSpace(stringValue(node.Attrs["src"]))
		if src == "" {
			return Node{}, errors.New("twitch nodes require a src")
		}
		sourceURL := strings.TrimSpace(stringValue(node.Attrs["sourceUrl"]))
		if sourceURL == "" {
			sourceURL = src
		}
		width := intValue(node.Attrs["width"], 640)
		height := intValue(node.Attrs["height"], 480)
		if width <= 0 {
			width = 640
		}
		if height <= 0 {
			height = 480
		}
		return Node{
			ID:   id,
			Type: "twitch",
			Attrs: map[string]any{
				"src":       src,
				"sourceUrl": sourceURL,
				"width":     width,
				"height":    height,
				"autoplay":  boolValue(node.Attrs["autoplay"]),
				"muted":     boolValue(node.Attrs["muted"]),
				"time":      strings.TrimSpace(stringValue(node.Attrs["time"])),
			},
		}, nil
	default:
		definition, ok := extensionNodeDefinitions[nodeType]
		if !ok {
			return Node{}, fmt.Errorf("unsupported node type %s", nodeType)
		}
		data := map[string]any{}
		for key, value := range node.Attrs {
			data[key] = value
		}
		if text := strings.TrimSpace(textFromNodes(node.Children, node.Text)); text != "" {
			data["text"] = text
		}
		normalizedAttrs, err := extensionspec.ValidateFields(data, definition.Fields, nil)
		if err != nil {
			return Node{}, err
		}
		return Node{
			ID:    id,
			Type:  nodeType,
			Attrs: normalizedAttrs,
		}, nil
	}
}

func renderNodes(ctx context.Context, nodes []Node, resolveAsset AssetResolver, depth int) (string, error) {
	var out strings.Builder
	for _, node := range nodes {
		rendered, err := renderNode(ctx, node, resolveAsset, depth)
		if err != nil {
			return "", err
		}
		out.WriteString(rendered)
	}
	return out.String(), nil
}

func normalizeBlockContainerChildren(rawChildren []Node, fallbackText string, allowed map[string]struct{}, depth int, parentType string) ([]Node, error) {
	if len(rawChildren) == 0 {
		if strings.TrimSpace(fallbackText) != "" {
			return nil, fmt.Errorf("%s nodes require block children", parentType)
		}
		return nil, nil
	}

	inlineOnly := true
	for _, child := range rawChildren {
		if strings.TrimSpace(strings.ToLower(child.Type)) != "text" {
			inlineOnly = false
			break
		}
	}
	if inlineOnly {
		return nil, fmt.Errorf("%s nodes require block children", parentType)
	}

	children := make([]Node, 0, len(rawChildren))
	for index, child := range rawChildren {
		normalizedChild, err := normalizeNode(child, allowed, depth, parentType)
		if err != nil {
			return nil, fmt.Errorf("node %d: %w", index+1, err)
		}
		children = append(children, normalizedChild)
	}
	return trimTrailingEmptyParagraphs(children), nil
}

func normalizeInlineChildren(rawChildren []Node, fallbackText string) ([]Node, error) {
	if len(rawChildren) == 0 {
		if fallbackText == "" {
			return nil, nil
		}
		return []Node{textNode(fallbackText)}, nil
	}
	children := make([]Node, 0, len(rawChildren))
	for index, child := range rawChildren {
		normalizedChild, err := normalizeInlineNode(child)
		if err != nil {
			return nil, fmt.Errorf("inline node %d: %w", index+1, err)
		}
		children = append(children, normalizedChild)
	}
	return children, nil
}

func normalizeInlineNode(node Node) (Node, error) {
	nodeType := strings.TrimSpace(strings.ToLower(node.Type))
	switch nodeType {
	case "text":
		attrs := normalizeInlineTextAttrs(node.Attrs)
		normalized := Node{
			Type: "text",
			Text: node.Text,
		}
		if len(attrs) > 0 {
			normalized.Attrs = attrs
		}
		return normalized, nil
	case "inlinemath":
		latex := strings.TrimSpace(stringValue(node.Attrs["latex"]))
		if latex == "" {
			latex = strings.TrimSpace(node.Text)
		}
		if latex == "" {
			return Node{}, errors.New("inline math latex is required")
		}
		return Node{
			Type: "inlineMath",
			Attrs: map[string]any{
				"latex": latex,
			},
		}, nil
	case "mention":
		label := strings.TrimSpace(stringValue(node.Attrs["label"]))
		id := strings.TrimSpace(stringValue(node.Attrs["id"]))
		if label == "" {
			label = strings.TrimSpace(node.Text)
		}
		if label == "" && id == "" {
			return Node{}, errors.New("mention label is required")
		}
		if id == "" {
			id = slugifyMentionID(label)
		}
		char := strings.TrimSpace(stringValue(node.Attrs["mentionSuggestionChar"]))
		if char == "" {
			char = "@"
		}
		return Node{
			Type: "mention",
			Attrs: map[string]any{
				"id":                    id,
				"label":                 label,
				"mentionSuggestionChar": char,
			},
		}, nil
	case "emoji":
		name := strings.TrimSpace(stringValue(node.Attrs["name"]))
		emoji := strings.TrimSpace(stringValue(node.Attrs["emoji"]))
		if name == "" {
			name = strings.Trim(strings.TrimSpace(node.Text), ":")
		}
		if name == "" && emoji == "" {
			return Node{}, errors.New("emoji name is required")
		}
		return Node{
			Type: "emoji",
			Attrs: map[string]any{
				"name":  name,
				"emoji": emoji,
			},
		}, nil
	default:
		return Node{}, fmt.Errorf("inline content only supports text, inlineMath, mention, and emoji nodes, got %s", node.Type)
	}
}

func normalizeInlineTextAttrs(attrs map[string]any) map[string]any {
	if len(attrs) == 0 {
		return nil
	}
	normalized := map[string]any{}
	for _, key := range []string{"bold", "italic", "underline", "strike", "code", "subscript", "superscript"} {
		if boolValue(attrs[key]) {
			normalized[key] = true
		}
	}
	if href := strings.TrimSpace(stringValue(attrs["href"])); href != "" {
		normalized["href"] = href
	}
	if highlight := normalizeHighlightColor(attrs["highlight"]); highlight != "" {
		normalized["highlight"] = highlight
	}
	if color := strings.TrimSpace(stringValue(attrs["color"])); color != "" {
		normalized["color"] = color
	}
	if backgroundColor := strings.TrimSpace(stringValue(attrs["backgroundColor"])); backgroundColor != "" {
		normalized["backgroundColor"] = backgroundColor
	}
	if fontFamily := normalizeInlineFontFamily(attrs["fontFamily"]); fontFamily != "" {
		normalized["fontFamily"] = fontFamily
	}
	if fontSize := normalizeInlineFontSize(attrs["fontSize"]); fontSize != "" {
		normalized["fontSize"] = fontSize
	}
	if lineHeight := normalizeInlineLineHeight(attrs["lineHeight"]); lineHeight != "" {
		normalized["lineHeight"] = lineHeight
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

func normalizeHighlightColor(value any) string {
	switch typed := value.(type) {
	case bool:
		if typed {
			return "#fef08a"
		}
	case string:
		if trimmed := strings.TrimSpace(typed); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func normalizeInlineFontFamily(value any) string {
	fontFamily := strings.TrimSpace(stringValue(value))
	if fontFamily == "" {
		return ""
	}
	if strings.ContainsAny(fontFamily, ";<>") {
		return ""
	}
	return fontFamily
}

func normalizeInlineFontSize(value any) string {
	fontSize := strings.TrimSpace(strings.ToLower(stringValue(value)))
	if fontSize == "" {
		return ""
	}
	if regexp.MustCompile(`^\d+(\.\d+)?(px|rem|em|%)$`).MatchString(fontSize) {
		return fontSize
	}
	return ""
}

func normalizeInlineLineHeight(value any) string {
	lineHeight := strings.TrimSpace(strings.ToLower(stringValue(value)))
	if lineHeight == "" {
		return ""
	}
	if regexp.MustCompile(`^\d+(\.\d+)?$`).MatchString(lineHeight) {
		return lineHeight
	}
	if regexp.MustCompile(`^\d+(\.\d+)?(px|rem|em|%)$`).MatchString(lineHeight) {
		return lineHeight
	}
	return ""
}

func normalizeTextAlign(attrs map[string]any) string {
	value := strings.TrimSpace(strings.ToLower(stringValue(attrs["textAlign"])))
	if value == "" {
		value = strings.TrimSpace(strings.ToLower(stringValue(attrs["text_align"])))
	}
	switch value {
	case "left", "center", "right", "justify":
		return value
	default:
		return ""
	}
}

func hasExplicitFalse(attrs map[string]any, key string) bool {
	value, ok := attrs[key]
	if !ok {
		return false
	}
	if boolTyped, ok := value.(bool); ok {
		return !boolTyped
	}
	if stringTyped, ok := value.(string); ok {
		return strings.EqualFold(strings.TrimSpace(stringTyped), "false")
	}
	return false
}

func slugifyMentionID(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(normalized, "-")
	normalized = strings.Trim(normalized, "-")
	if normalized == "" {
		return "mention"
	}
	return normalized
}

func normalizeDetailsChildren(children []Node) (Node, Node, error) {
	var summary Node
	var content Node
	for _, child := range children {
		switch strings.TrimSpace(strings.ToLower(child.Type)) {
		case "detailssummary":
			summary = child
		case "detailscontent":
			content = child
		case "":
			continue
		default:
			return Node{}, Node{}, fmt.Errorf("details nodes may only contain detailsSummary and detailsContent nodes")
		}
	}
	if summary.Type == "" {
		return Node{}, Node{}, errors.New("details nodes require a detailsSummary child")
	}
	if content.Type == "" {
		content = Node{Type: "detailsContent"}
	}
	return summary, content, nil
}

func trimTrailingEmptyParagraphs(nodes []Node) []Node {
	end := len(nodes)
	for end > 0 && isEmptyParagraph(nodes[end-1]) {
		end--
	}
	return nodes[:end]
}

func isEmptyParagraph(node Node) bool {
	return node.Type == "paragraph" && strings.TrimSpace(nodeText(node)) == ""
}

func renderNode(ctx context.Context, node Node, resolveAsset AssetResolver, depth int) (string, error) {
	if depth > maxNestedNodeDepth {
		return "", fmt.Errorf("nested node depth exceeds maximum of %d", maxNestedNodeDepth)
	}

	attrs := renderNodeAttributes(node)
	switch node.Type {
	case "paragraph":
		return "<p" + attrs + ">" + renderInlineChildren(node.Children, node.Text) + "</p>", nil
	case "heading":
		level := intValue(node.Attrs["level"], 2)
		if level < 1 || level > 6 {
			level = 2
		}
		return fmt.Sprintf("<h%d%s>%s</h%d>", level, attrs, renderInlineChildren(node.Children, node.Text), level), nil
	case "quote":
		text := renderInlineChildren(node.Children, node.Text)
		citation := strings.TrimSpace(stringValue(node.Attrs["citation"]))
		if citation == "" {
			return "<blockquote" + attrs + `><p class="dhi-block__quote-text">` + text + "</p></blockquote>", nil
		}
		return "<blockquote" + attrs + `><p class="dhi-block__quote-text">` + text + `</p><footer class="dhi-block__quote-citation">` + html.EscapeString(citation) + "</footer></blockquote>", nil
	case "code":
		language := normalizeLanguage(stringValue(node.Attrs["language"]))
		code := html.EscapeString(nodeText(node))
		if language == "" {
			return `<pre` + attrs + `><code class="dhi-block__code-body">` + code + "</code></pre>", nil
		}
		return `<pre` + attrs + `><code class="dhi-block__code-body language-` + html.EscapeString(language) + `" data-language="` + html.EscapeString(language) + `">` + code + "</code></pre>", nil
	case "image":
		if resolveAsset == nil {
			return "", errors.New("image node rendering requires asset resolution")
		}
		assetID := stringValue(node.Attrs["asset_id"])
		asset, err := resolveAsset(ctx, assetID)
		if err != nil {
			return "", err
		}
		alt := strings.TrimSpace(stringValue(node.Attrs["alt"]))
		if alt == "" {
			alt = asset.OriginalName
		}
		caption := strings.TrimSpace(stringValue(node.Attrs["caption"]))
		figure := `<figure` + attrs + `><img class="dhi-block__image" src="` + html.EscapeString(asset.URL) + `" alt="` + html.EscapeString(alt) + `" loading="lazy" decoding="async">`
		if caption != "" {
			figure += `<figcaption class="dhi-block__caption">` + html.EscapeString(caption) + `</figcaption>`
		}
		figure += `</figure>`
		return figure, nil
	case "audio":
		return renderAudio(ctx, node, resolveAsset)
	case "file":
		return renderFile(ctx, node, resolveAsset)
	case "embed":
		return renderEmbed(node)
	case "list":
		style := strings.TrimSpace(strings.ToLower(stringValue(node.Attrs["style"])))
		items := node.Children
		switch style {
		case "ordered":
			return renderList(ctx, node, "ol", items, resolveAsset, depth+1)
		case "checklist":
			return renderChecklist(ctx, node, items, resolveAsset, depth+1)
		default:
			return renderList(ctx, node, "ul", items, resolveAsset, depth+1)
		}
	case "divider":
		return "<hr" + attrs + ">", nil
	case "table":
		return renderTable(ctx, node, resolveAsset, depth+1)
	case "grid":
		return renderGrid(ctx, node, resolveAsset, depth+1)
	case "details":
		return renderDetails(ctx, node, resolveAsset, depth+1)
	case "youtube":
		return renderYouTube(node), nil
	case "twitch":
		return renderTwitch(node), nil
	case "mermaid":
		return renderMermaid(node), nil
	case "blockMath":
		return renderBlockMath(node), nil
	default:
		if definition, ok := extensionNodeDefinitions[node.Type]; ok {
			return renderExtensionNode(definition, node), nil
		}
		return "", fmt.Errorf("unsupported node type %s", node.Type)
	}
}

func plainTextNodes(nodes []Node) string {
	parts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		switch node.Type {
		case "paragraph", "quote", "heading", "code":
			if text := strings.TrimSpace(nodeText(node)); text != "" {
				parts = append(parts, text)
			}
		case "details":
			if text := strings.TrimSpace(plainTextNodes(node.Children)); text != "" {
				parts = append(parts, text)
			}
		case "image":
			if caption := strings.TrimSpace(stringValue(node.Attrs["caption"])); caption != "" {
				parts = append(parts, caption)
			} else if alt := strings.TrimSpace(stringValue(node.Attrs["alt"])); alt != "" {
				parts = append(parts, alt)
			}
		case "audio":
			if label := strings.TrimSpace(stringValue(node.Attrs["label"])); label != "" {
				parts = append(parts, label)
			} else if src := strings.TrimSpace(stringValue(node.Attrs["src"])); src != "" {
				parts = append(parts, src)
			}
		case "file":
			if label := strings.TrimSpace(stringValue(node.Attrs["label"])); label != "" {
				parts = append(parts, label)
			}
		case "embed":
			if text := strings.TrimSpace(stringValue(node.Attrs["url"])); text != "" {
				parts = append(parts, text)
			}
		case "mermaid":
			if title := strings.TrimSpace(stringValue(node.Attrs["title"])); title != "" {
				parts = append(parts, title)
			}
		case "list":
			for _, item := range node.Children {
				if text := strings.TrimSpace(nodeText(item)); text != "" {
					parts = append(parts, text)
				}
			}
		case "table":
			for _, row := range node.Children {
				cells := make([]string, 0, len(row.Children))
				for _, cell := range row.Children {
					if text := strings.TrimSpace(nodeText(cell)); text != "" {
						cells = append(cells, text)
					}
				}
				if len(cells) > 0 {
					parts = append(parts, strings.Join(cells, " | "))
				}
			}
		case "grid", "gridColumn":
			if text := strings.TrimSpace(plainTextNodes(node.Children)); text != "" {
				parts = append(parts, text)
			}
		case "youtube", "twitch", "blockMath", "inlineMath":
			if text := strings.TrimSpace(stringValue(node.Attrs["src"])); text != "" {
				parts = append(parts, text)
			} else if latex := strings.TrimSpace(stringValue(node.Attrs["latex"])); latex != "" {
				parts = append(parts, latex)
			}
		default:
			if definition, ok := extensionNodeDefinitions[node.Type]; ok {
				if text := extensionNodePlainText(definition, node); text != "" {
					parts = append(parts, text)
				}
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func nodeText(node Node) string {
	return textFromNodes(node.Children, node.Text)
}

func rawNodeMaps(value any) ([]map[string]any, bool) {
	switch typed := value.(type) {
	case []any:
		nodes := make([]map[string]any, 0, len(typed))
		for _, rawChild := range typed {
			rawNode, ok := rawChild.(map[string]any)
			if !ok {
				return nil, false
			}
			nodes = append(nodes, rawNode)
		}
		return nodes, true
	case []map[string]any:
		nodes := make([]map[string]any, 0, len(typed))
		nodes = append(nodes, typed...)
		return nodes, true
	default:
		return nil, false
	}
}

func rawNodeToNode(raw map[string]any) Node {
	return Node{
		ID:       stringValue(raw["id"]),
		Type:     strings.TrimSpace(strings.ToLower(stringValue(raw["type"]))),
		Text:     stringValue(raw["text"]),
		Attrs:    mapValue(raw["attrs"]),
		Children: nodeChildren(raw["children"]),
	}
}

func nodeChildren(value any) []Node {
	rawChildren, ok := rawNodeMaps(value)
	if !ok {
		return nil
	}
	children := make([]Node, 0, len(rawChildren))
	for _, rawChild := range rawChildren {
		children = append(children, rawNodeToNode(rawChild))
	}
	return children
}

func textFromNodes(children []Node, fallback string) string {
	if len(children) == 0 {
		return fallback
	}
	var out strings.Builder
	for _, child := range children {
		if child.Type == "text" {
			out.WriteString(child.Text)
			continue
		}
		if strings.EqualFold(child.Type, "inlineMath") {
			out.WriteString(stringValue(child.Attrs["latex"]))
			continue
		}
		if strings.EqualFold(child.Type, "mention") {
			char := stringValue(child.Attrs["mentionSuggestionChar"])
			if strings.TrimSpace(char) == "" {
				char = "@"
			}
			label := strings.TrimSpace(stringValue(child.Attrs["label"]))
			if label == "" {
				label = strings.TrimSpace(stringValue(child.Attrs["id"]))
			}
			out.WriteString(char + label)
			continue
		}
		if strings.EqualFold(child.Type, "emoji") {
			if emoji := strings.TrimSpace(stringValue(child.Attrs["emoji"])); emoji != "" {
				out.WriteString(emoji)
				continue
			}
			if name := strings.TrimSpace(stringValue(child.Attrs["name"])); name != "" {
				out.WriteString(":" + name + ":")
				continue
			}
		}
		out.WriteString(textFromNodes(child.Children, child.Text))
	}
	if out.Len() == 0 {
		return fallback
	}
	return out.String()
}

func renderNodeAttributes(node Node) string {
	classes := []string{"dhi-block", "dhi-block-" + node.Type}
	parts := []string{
		` class="` + strings.Join(classes, " ") + `"`,
		` data-block-id="` + html.EscapeString(node.ID) + `"`,
		` data-block-type="` + html.EscapeString(node.Type) + `"`,
	}
	if strings.TrimSpace(node.ID) != "" {
		parts = append(parts, ` id="`+html.EscapeString(node.ID)+`"`)
	}
	if textAlign := normalizeTextAlign(node.Attrs); textAlign != "" {
		parts = append(parts, ` style="text-align:`+html.EscapeString(textAlign)+`"`)
	}
	return strings.Join(parts, "")
}

func renderList(ctx context.Context, node Node, tag string, items []Node, resolveAsset AssetResolver, depth int) (string, error) {
	var out strings.Builder
	out.WriteString("<" + tag + renderNodeAttributes(node) + ` data-list-style="` + html.EscapeString(tag) + `">`)
	for _, item := range items {
		content, err := renderBlockContainerHTML(ctx, item.Children, resolveAsset, depth)
		if err != nil {
			return "", err
		}
		out.WriteString(`<li class="dhi-block__list-item">` + content + "</li>")
	}
	out.WriteString("</" + tag + ">")
	return out.String(), nil
}

func renderChecklist(ctx context.Context, node Node, items []Node, resolveAsset AssetResolver, depth int) (string, error) {
	var out strings.Builder
	out.WriteString(`<ul` + renderNodeAttributes(node) + ` data-list-style="checklist">`)
	for index, item := range items {
		textID := fmt.Sprintf("%s-checklist-%d", node.ID, index)
		checked := boolValue(item.Attrs["checked"])
		content, err := renderBlockContainerHTML(ctx, item.Children, resolveAsset, depth)
		if err != nil {
			return "", err
		}
		out.WriteString(`<li class="dhi-block__list-item" data-checked="`)
		if checked {
			out.WriteString("true")
		} else {
			out.WriteString("false")
		}
		out.WriteString(`"><label class="dhi-block__checklist-label"><input type="checkbox" disabled`)
		if checked {
			out.WriteString(` checked`)
		}
		out.WriteString(` aria-labelledby="` + html.EscapeString(textID) + `"><span></span></label><span class="dhi-block__checklist-text" id="` + html.EscapeString(textID) + `">`)
		out.WriteString(content)
		out.WriteString(`</span></li>`)
	}
	out.WriteString("</ul>")
	return out.String(), nil
}

func renderTable(ctx context.Context, node Node, resolveAsset AssetResolver, depth int) (string, error) {
	rows := node.Children
	hasHeader := boolValue(node.Attrs["has_header"])
	var out strings.Builder
	out.WriteString(`<figure` + renderNodeAttributes(node) + ` tabindex="0" role="region" aria-label="Table"><table class="dhi-block__table">`)
	startRow := 0
	if hasHeader && len(rows) > 0 {
		out.WriteString("<thead><tr>")
		for _, cell := range rows[0].Children {
			content, err := renderBlockContainerHTML(ctx, cell.Children, resolveAsset, depth)
			if err != nil {
				return "", err
			}
			out.WriteString(`<th scope="col">` + content + "</th>")
		}
		out.WriteString("</tr></thead>")
		startRow = 1
	}
	out.WriteString("<tbody>")
	for _, row := range rows[startRow:] {
		out.WriteString("<tr>")
		for _, cell := range row.Children {
			content, err := renderBlockContainerHTML(ctx, cell.Children, resolveAsset, depth)
			if err != nil {
				return "", err
			}
			out.WriteString(`<td>` + content + "</td>")
		}
		out.WriteString("</tr>")
	}
	out.WriteString("</tbody></table></figure>")
	return out.String(), nil
}

func renderGrid(ctx context.Context, node Node, resolveAsset AssetResolver, depth int) (string, error) {
	if len(node.Children) == 0 {
		return "", errors.New("grid nodes require columns")
	}
	var out strings.Builder
	out.WriteString(`<section` + renderNodeAttributes(node) + ` data-grid-columns="` + strconv.Itoa(len(node.Children)) + `">`)
	for index, column := range node.Children {
		out.WriteString(`<div class="dhi-block__grid-column" data-grid-column="` + strconv.Itoa(index) + `">`)
		rendered, err := renderNodes(ctx, column.Children, resolveAsset, depth)
		if err != nil {
			return "", err
		}
		out.WriteString(rendered)
		out.WriteString(`</div>`)
	}
	out.WriteString(`</section>`)
	return out.String(), nil
}

func renderDetails(ctx context.Context, node Node, resolveAsset AssetResolver, depth int) (string, error) {
	var summary Node
	var content Node
	for _, child := range node.Children {
		switch child.Type {
		case "detailsSummary":
			summary = child
		case "detailsContent":
			content = child
		}
	}
	contentHTML, err := renderNodes(ctx, content.Children, resolveAsset, depth)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(contentHTML) == "" {
		contentHTML = "<p></p>"
	}
	openAttr := ""
	if boolValue(node.Attrs["open"]) {
		openAttr = ` open=""`
	}
	return `<details` + renderNodeAttributes(node) + openAttr + `><summary>` + renderInlineChildren(summary.Children, summary.Text) + `</summary><div data-type="detailsContent">` + contentHTML + `</div></details>`, nil
}

func renderYouTube(node Node) string {
	src := html.EscapeString(stringValue(node.Attrs["src"]))
	sourceURL := html.EscapeString(stringValue(node.Attrs["sourceUrl"]))
	if sourceURL == "" {
		sourceURL = src
	}
	width := intValue(node.Attrs["width"], 640)
	height := intValue(node.Attrs["height"], 480)
	start := intValue(node.Attrs["start"], 0)
	return `<div data-youtube-video` + renderNodeAttributes(node) + `><iframe src="` + src + `" data-source-url="` + sourceURL + `" width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `" data-start="` + strconv.Itoa(start) + `" allowfullscreen="true"></iframe></div>`
}

func renderTwitch(node Node) string {
	src := html.EscapeString(stringValue(node.Attrs["src"]))
	sourceURL := html.EscapeString(stringValue(node.Attrs["sourceUrl"]))
	if sourceURL == "" {
		sourceURL = src
	}
	width := intValue(node.Attrs["width"], 640)
	height := intValue(node.Attrs["height"], 480)
	autoplay := "false"
	if boolValue(node.Attrs["autoplay"]) {
		autoplay = "true"
	}
	muted := "false"
	if boolValue(node.Attrs["muted"]) {
		muted = "true"
	}
	timeValue := strings.TrimSpace(stringValue(node.Attrs["time"]))
	timeAttr := ""
	if timeValue != "" {
		timeAttr = ` data-time="` + html.EscapeString(timeValue) + `"`
	}
	return `<div data-twitch-video` + renderNodeAttributes(node) + `><iframe src="` + src + `" data-source-url="` + sourceURL + `" width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `" data-autoplay="` + autoplay + `" data-muted="` + muted + `"` + timeAttr + ` allowfullscreen="true"></iframe></div>`
}

func renderEmbed(node Node) (string, error) {
	normalized, err := normalizeEmbedNodeAttrs(node.Attrs)
	if err != nil {
		return "", err
	}
	provider := stringValue(normalized["provider"])
	providerLabel := embedProviderLabel(provider)
	height := intValue(normalized["height"], 420)
	if height < 240 {
		height = 240
	}
	title := strings.TrimSpace(stringValue(normalized["title"]))
	if title == "" {
		title = providerLabel
	}
	payload, err := embedRenderPayload(normalized)
	if err != nil {
		return "", err
	}
	frameAttrs := []string{
		`class="dhi-embed__frame"`,
		`title="` + html.EscapeString(title) + `"`,
		`loading="lazy"`,
		`referrerpolicy="no-referrer-when-downgrade"`,
		`style="height:` + strconv.Itoa(height) + `px"`,
	}
	if payload.src != "" {
		frameAttrs = append(frameAttrs, `src="`+html.EscapeString(payload.src)+`"`)
	}
	if payload.srcdoc != "" {
		frameAttrs = append(frameAttrs, `srcdoc="`+html.EscapeString(payload.srcdoc)+`"`)
	}
	if payload.allow != "" {
		frameAttrs = append(frameAttrs, `allow="`+html.EscapeString(payload.allow)+`"`, `allowfullscreen="true"`)
	}
	if payload.sandbox != "" {
		frameAttrs = append(frameAttrs, `sandbox="`+html.EscapeString(payload.sandbox)+`"`)
	}
	return `<div class="dhi-embed"` + renderNodeAttributes(node) + ` data-embed-provider="` + html.EscapeString(provider) + `" data-embed-url="` + html.EscapeString(stringValue(normalized["url"])) + `" data-embed-title="` + html.EscapeString(title) + `" data-embed-height="` + strconv.Itoa(height) + `"><div class="dhi-embed__header"><span class="dhi-embed__provider">` + html.EscapeString(providerLabel) + `</span><span class="dhi-embed__url">` + html.EscapeString(stringValue(normalized["url"])) + `</span></div><iframe ` + strings.Join(frameAttrs, " ") + `></iframe></div>`, nil
}

func renderMermaid(node Node) string {
	code := strings.TrimSpace(stringValue(node.Attrs["code"]))
	title := strings.TrimSpace(stringValue(node.Attrs["title"]))
	if title == "" {
		title = "Mermaid diagram"
	}
	return `<div class="dhi-mermaid"` + renderNodeAttributes(node) + ` data-mermaid-code="` + html.EscapeString(code) + `" data-mermaid-title="` + html.EscapeString(title) + `"><div class="dhi-mermaid__header">` + html.EscapeString(title) + `</div><div class="dhi-mermaid__preview" data-mermaid-render="true"><pre class="dhi-mermaid__code" data-mermaid-source="true"><code>` + html.EscapeString(code) + `</code></pre></div></div>`
}

func renderBlockMath(node Node) string {
	latex := stringValue(node.Attrs["latex"])
	return `<div data-type="block-math"` + renderNodeAttributes(node) + ` data-latex="` + html.EscapeString(latex) + `">` + html.EscapeString(latex) + `</div>`
}

func renderAudio(ctx context.Context, node Node, resolveAsset AssetResolver) (string, error) {
	src := strings.TrimSpace(stringValue(node.Attrs["src"]))
	assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
	if assetID != "" && resolveAsset != nil {
		asset, err := resolveAsset(ctx, assetID)
		if err != nil {
			return "", err
		}
		src = asset.URL
	}
	if src == "" {
		return "", errors.New("audio nodes require a resolvable src")
	}
	label := strings.TrimSpace(stringValue(node.Attrs["label"]))
	if label == "" && assetID != "" && resolveAsset != nil {
		if asset, err := resolveAsset(ctx, assetID); err == nil {
			label = asset.OriginalName
		}
	}
	contentType := strings.TrimSpace(stringValue(node.Attrs["content_type"]))
	sizeBytes := intValue(node.Attrs["size_bytes"], 0)
	metaParts := make([]string, 0, 2)
	if contentType != "" {
		metaParts = append(metaParts, html.EscapeString(contentType))
	}
	if sizeBytes > 0 {
		metaParts = append(metaParts, html.EscapeString(formatAttachmentBytes(sizeBytes)))
	}
	meta := ""
	if len(metaParts) > 0 {
		meta = `<p class="dhi-audio-embed__meta">` + strings.Join(metaParts, " • ") + `</p>`
	}
	controls := ""
	if !hasExplicitFalse(node.Attrs, "controls") {
		controls = ` controls=""`
	}
	autoplay := ""
	if boolValue(node.Attrs["autoplay"]) {
		autoplay = ` autoplay=""`
	}
	loop := ""
	if boolValue(node.Attrs["loop"]) {
		loop = ` loop=""`
	}
	muted := ""
	if boolValue(node.Attrs["muted"]) {
		muted = ` muted=""`
	}
	preload := strings.TrimSpace(stringValue(node.Attrs["preload"]))
	preloadAttr := ""
	if preload != "" {
		preloadAttr = ` preload="` + html.EscapeString(preload) + `"`
	}
	labelHTML := ""
	if label != "" {
		labelHTML = `<p class="dhi-audio-embed__label">` + html.EscapeString(label) + `</p>`
	}
	return `<div class="dhi-audio-embed"` + renderNodeAttributes(node) + ` data-audio-player="" data-asset-id="` + html.EscapeString(assetID) + `" data-content-type="` + html.EscapeString(contentType) + `" data-size-bytes="` + strconv.Itoa(sizeBytes) + `" data-label="` + html.EscapeString(label) + `"><audio class="dhi-audio-embed__player" src="` + html.EscapeString(src) + `"` + controls + autoplay + loop + muted + preloadAttr + `></audio>` + labelHTML + meta + `</div>`, nil
}

func renderFile(ctx context.Context, node Node, resolveAsset AssetResolver) (string, error) {
	if resolveAsset == nil {
		return "", errors.New("file node rendering requires asset resolution")
	}
	assetID := strings.TrimSpace(stringValue(node.Attrs["asset_id"]))
	if assetID == "" {
		return "", errors.New("file nodes require an asset_id")
	}
	asset, err := resolveAsset(ctx, assetID)
	if err != nil {
		return "", err
	}
	label := strings.TrimSpace(stringValue(node.Attrs["label"]))
	if label == "" {
		label = asset.OriginalName
	}
	if label == "" {
		label = "Download file"
	}
	contentType := strings.TrimSpace(stringValue(node.Attrs["content_type"]))
	sizeBytes := intValue(node.Attrs["size_bytes"], 0)
	metaParts := make([]string, 0, 2)
	if contentType != "" {
		metaParts = append(metaParts, html.EscapeString(contentType))
	}
	if sizeBytes > 0 {
		metaParts = append(metaParts, html.EscapeString(formatAttachmentBytes(sizeBytes)))
	}
	meta := ""
	if len(metaParts) > 0 {
		meta = `<p class="dhi-file-attachment__meta">` + strings.Join(metaParts, " • ") + `</p>`
	}
	return `<div` + renderNodeAttributes(node) + ` data-asset-id="` + html.EscapeString(assetID) + `" data-file-label="` + html.EscapeString(label) + `" data-file-content-type="` + html.EscapeString(contentType) + `" data-file-size-bytes="` + strconv.Itoa(sizeBytes) + `"><a data-file-link="true" class="dhi-file-attachment__link" href="` + html.EscapeString(asset.URL) + `" download>` + html.EscapeString(label) + `</a>` + meta + `</div>`, nil
}

type embedPayload struct {
	src     string
	srcdoc  string
	allow   string
	sandbox string
}

func normalizeEmbedNodeAttrs(attrs map[string]any) (map[string]any, error) {
	url := strings.TrimSpace(stringValue(attrs["url"]))
	if url == "" {
		url = strings.TrimSpace(stringValue(attrs["src"]))
	}
	if url == "" {
		return nil, errors.New("embed nodes require a url")
	}
	provider := strings.TrimSpace(strings.ToLower(stringValue(attrs["provider"])))
	if provider == "" {
		provider = detectEmbedProvider(url)
	}
	if provider == "" {
		return nil, errors.New("unsupported embed provider")
	}
	switch provider {
	case "codepen":
		normalized, ok := normalizeCodePenURL(url)
		if !ok {
			return nil, errors.New("invalid CodePen URL")
		}
		url = normalized
	case "github_gist":
		normalized, ok := normalizeGitHubGistURL(url)
		if !ok {
			return nil, errors.New("invalid GitHub Gist URL")
		}
		url = normalized
	default:
		return nil, errors.New("unsupported embed provider")
	}
	height := intValue(attrs["height"], 0)
	if height < 240 {
		if provider == "github_gist" {
			height = 380
		} else {
			height = 420
		}
	}
	title := strings.TrimSpace(stringValue(attrs["title"]))
	if title == "" {
		title = embedProviderLabel(provider)
	}
	return map[string]any{
		"provider": provider,
		"url":      url,
		"title":    title,
		"height":   height,
	}, nil
}

func detectEmbedProvider(url string) string {
	switch {
	case codePenURLRe.MatchString(url):
		return "codepen"
	case githubGistURLRe.MatchString(url):
		return "github_gist"
	default:
		return ""
	}
}

func normalizeCodePenURL(url string) (string, bool) {
	accountPath, penID, ok := parseCodePenURL(url)
	if !ok {
		return "", false
	}
	return "https://codepen.io/" + accountPath + "/pen/" + penID, true
}

func normalizeGitHubGistURL(raw string) (string, bool) {
	match := githubGistURLRe.FindStringSubmatch(strings.TrimSpace(raw))
	if len(match) < 3 {
		return "", false
	}
	if strings.TrimSpace(match[3]) != "" {
		return "https://gist.github.com/" + match[1] + "/" + match[2] + "?file=" + url.QueryEscape(match[3]), true
	}
	return "https://gist.github.com/" + match[1] + "/" + match[2], true
}

func embedProviderLabel(provider string) string {
	switch strings.TrimSpace(strings.ToLower(provider)) {
	case "codepen":
		return "CodePen"
	case "github_gist":
		return "GitHub Gist"
	default:
		return "Embed"
	}
}

func embedRenderPayload(attrs map[string]any) (embedPayload, error) {
	provider := strings.TrimSpace(strings.ToLower(stringValue(attrs["provider"])))
	url := strings.TrimSpace(stringValue(attrs["url"]))
	switch provider {
	case "codepen":
		return embedPayload{
			src:     buildCodePenEmbedSrc(url),
			allow:   "accelerometer; autoplay; camera; clipboard-write; encrypted-media; fullscreen; geolocation; gyroscope; microphone; midi; payment; picture-in-picture; xr-spatial-tracking",
			sandbox: "allow-forms allow-modals allow-pointer-lock allow-popups allow-popups-to-escape-sandbox allow-presentation allow-same-origin allow-scripts",
		}, nil
	case "github_gist":
		return embedPayload{
			srcdoc:  buildGitHubGistSrcDoc(url),
			sandbox: "allow-popups allow-popups-to-escape-sandbox allow-scripts",
		}, nil
	default:
		return embedPayload{}, errors.New("unsupported embed provider")
	}
}

func buildCodePenEmbedSrc(url string) string {
	accountPath, penID, ok := parseCodePenURL(url)
	if !ok {
		return url
	}
	return "https://codepen.io/" + accountPath + "/embed/" + penID + "?default-tab=result"
}

func parseCodePenURL(raw string) (string, string, bool) {
	value := strings.TrimSpace(raw)
	if !codePenURLRe.MatchString(value) {
		return "", "", false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", "", false
	}
	host := strings.TrimSpace(strings.ToLower(parsed.Hostname()))
	if host != "codepen.io" && host != "www.codepen.io" {
		return "", "", false
	}
	parts := strings.FieldsFunc(parsed.Path, func(r rune) bool { return r == '/' })
	if len(parts) < 3 {
		return "", "", false
	}
	switch {
	case parts[0] == "team" && len(parts) >= 4:
		if !isCodePenMode(parts[2]) {
			return "", "", false
		}
		return "team/" + parts[1], parts[3], true
	case isCodePenMode(parts[1]):
		return parts[0], parts[2], true
	default:
		return "", "", false
	}
}

func isCodePenMode(value string) bool {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "pen", "full", "details", "embed", "debug":
		return true
	default:
		return false
	}
}

func buildGitHubGistSrcDoc(raw string) string {
	match := githubGistURLRe.FindStringSubmatch(strings.TrimSpace(raw))
	if len(match) < 3 {
		return ""
	}
	scriptURL := "https://gist.github.com/" + match[1] + "/" + match[2] + ".js"
	if strings.TrimSpace(match[3]) != "" {
		scriptURL += "?file=" + url.QueryEscape(match[3])
	}
	return `<!doctype html><html><head><meta charset="utf-8"><base target="_blank"><style>html,body{margin:0;padding:0;background:transparent;color:inherit;font:14px/1.6 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}.gist,.gist-file,.gist-data,.gist-meta{margin:0!important}.gist .gist-file{border:0!important;border-radius:0!important}</style></head><body><script src="` + scriptURL + `"></script></body></html>`
}

func formatAttachmentBytes(bytes int) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
}

func renderBlockContainerHTML(ctx context.Context, children []Node, resolveAsset AssetResolver, depth int) (string, error) {
	if len(children) == 0 {
		return "<p></p>", nil
	}
	content, err := renderNodes(ctx, children, resolveAsset, depth)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return "<p></p>", nil
	}
	return content, nil
}

func renderInlineChildren(children []Node, fallback string) string {
	if len(children) == 0 {
		if fallback == "" {
			return ""
		}
		children = []Node{textNode(fallback)}
	}
	var out strings.Builder
	for _, child := range children {
		out.WriteString(renderInlineNode(child))
	}
	return out.String()
}

func renderInlineNode(node Node) string {
	switch node.Type {
	case "inlineMath":
		latex := stringValue(node.Attrs["latex"])
		return `<span data-type="inline-math" data-latex="` + html.EscapeString(latex) + `">` + html.EscapeString(latex) + `</span>`
	case "mention":
		char := strings.TrimSpace(stringValue(node.Attrs["mentionSuggestionChar"]))
		if char == "" {
			char = "@"
		}
		id := strings.TrimSpace(stringValue(node.Attrs["id"]))
		label := strings.TrimSpace(stringValue(node.Attrs["label"]))
		if label == "" {
			label = id
		}
		return `<span class="dhi-mention" data-type="mention" data-id="` + html.EscapeString(id) + `" data-label="` + html.EscapeString(label) + `" data-mention-suggestion-char="` + html.EscapeString(char) + `">` + html.EscapeString(char+label) + `</span>`
	case "emoji":
		name := strings.TrimSpace(stringValue(node.Attrs["name"]))
		emoji := strings.TrimSpace(stringValue(node.Attrs["emoji"]))
		if emoji == "" {
			emoji = ":" + name + ":"
		}
		return `<span class="dhi-emoji" data-type="emoji" data-name="` + html.EscapeString(name) + `">` + html.EscapeString(emoji) + `</span>`
	case "text":
		content := html.EscapeString(node.Text)
		if boolValue(node.Attrs["subscript"]) {
			content = "<sub>" + content + "</sub>"
		}
		if boolValue(node.Attrs["superscript"]) {
			content = "<sup>" + content + "</sup>"
		}
		if boolValue(node.Attrs["code"]) {
			content = "<code>" + content + "</code>"
		}
		if boolValue(node.Attrs["bold"]) {
			content = "<strong>" + content + "</strong>"
		}
		if boolValue(node.Attrs["italic"]) {
			content = "<em>" + content + "</em>"
		}
		if boolValue(node.Attrs["underline"]) {
			content = "<u>" + content + "</u>"
		}
		if boolValue(node.Attrs["strike"]) {
			content = "<s>" + content + "</s>"
		}
		if highlight := strings.TrimSpace(stringValue(node.Attrs["highlight"])); highlight != "" {
			content = `<mark style="background-color:` + html.EscapeString(highlight) + `">` + content + `</mark>`
		}
		if color := strings.TrimSpace(stringValue(node.Attrs["color"])); color != "" ||
			strings.TrimSpace(stringValue(node.Attrs["backgroundColor"])) != "" ||
			normalizeInlineFontFamily(node.Attrs["fontFamily"]) != "" ||
			normalizeInlineFontSize(node.Attrs["fontSize"]) != "" ||
			normalizeInlineLineHeight(node.Attrs["lineHeight"]) != "" {
			styles := []string{}
			if color != "" {
				styles = append(styles, "color:"+html.EscapeString(color))
			}
			if backgroundColor := strings.TrimSpace(stringValue(node.Attrs["backgroundColor"])); backgroundColor != "" {
				styles = append(styles, "background-color:"+html.EscapeString(backgroundColor))
			}
			if fontFamily := normalizeInlineFontFamily(node.Attrs["fontFamily"]); fontFamily != "" {
				styles = append(styles, "font-family:"+html.EscapeString(fontFamily))
			}
			if fontSize := normalizeInlineFontSize(node.Attrs["fontSize"]); fontSize != "" {
				styles = append(styles, "font-size:"+html.EscapeString(fontSize))
			}
			if lineHeight := normalizeInlineLineHeight(node.Attrs["lineHeight"]); lineHeight != "" {
				styles = append(styles, "line-height:"+html.EscapeString(lineHeight))
			}
			if len(styles) > 0 {
				content = `<span style="` + strings.Join(styles, ";") + `">` + content + `</span>`
			}
		}
		if href := strings.TrimSpace(stringValue(node.Attrs["href"])); href != "" {
			content = `<a href="` + html.EscapeString(href) + `">` + content + `</a>`
		}
		return content
	default:
		return html.EscapeString(nodeText(node))
	}
}

func renderExtensionNode(definition extensionspec.BlockType, node Node) string {
	switch extensionNodeRenderSupport(definition) {
	case extensionRenderSupportComplete:
	case extensionRenderSupportPartial:
		return renderExtensionPlaceholder(definition, node.Type, "This extension node is preserved, but this surface cannot safely edit every field yet.")
	default:
		return renderExtensionPlaceholder(definition, node.Type, "This extension node is preserved, but this surface does not support it yet.")
	}

	switch definition.Style {
	case "callout":
		tone := html.EscapeString(stringValue(node.Attrs["tone"]))
		if tone == "" {
			tone = "info"
		}
		title := html.EscapeString(stringValue(node.Attrs["title"]))
		body := html.EscapeString(stringValue(node.Attrs["body"]))
		var out strings.Builder
		out.WriteString(`<aside class="dhi-callout dhi-callout--`)
		out.WriteString(tone)
		out.WriteString(`" data-extension-block="callout" data-extension-key="`)
		out.WriteString(html.EscapeString(node.Type))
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
		label := html.EscapeString(stringValue(node.Attrs["label"]))
		target := html.EscapeString(stringValue(node.Attrs["url"]))
		variant := html.EscapeString(stringValue(node.Attrs["variant"]))
		if variant == "" {
			variant = "primary"
		}
		if label == "" {
			label = "Open"
		}
		return `<p data-extension-block-wrapper="button"><a class="dhi-button dhi-button--` + variant + `" data-extension-block="button" data-extension-key="` + html.EscapeString(node.Type) + `" data-variant="` + variant + `" href="` + target + `">` + label + `</a></p>`
	default:
		return renderExtensionPlaceholder(definition, node.Type, "This extension node is preserved, but this surface does not support it yet.")
	}
}

type extensionRenderSupportLevel string

const (
	extensionRenderSupportComplete    extensionRenderSupportLevel = "complete"
	extensionRenderSupportPartial     extensionRenderSupportLevel = "partial"
	extensionRenderSupportUnsupported extensionRenderSupportLevel = "unsupported"
)

func extensionNodeRenderSupport(definition extensionspec.BlockType) extensionRenderSupportLevel {
	switch extensionsupport.BlockLevel(definition) {
	case extensionsupport.SupportLevelComplete:
		return extensionRenderSupportComplete
	case extensionsupport.SupportLevelPartial:
		return extensionRenderSupportPartial
	default:
		return extensionRenderSupportUnsupported
	}
}

func renderExtensionPlaceholder(definition extensionspec.BlockType, nodeType, description string) string {
	label := strings.TrimSpace(definition.EditorLabel)
	if label == "" {
		label = strings.TrimSpace(definition.Name)
	}
	if label == "" {
		label = nodeType
	}
	level := extensionNodeRenderSupport(definition)
	var out strings.Builder
	out.WriteString(`<div class="dhi-extension-block-placeholder dhi-extension-block-placeholder--`)
	out.WriteString(html.EscapeString(string(level)))
	out.WriteString(`" data-extension-block-placeholder="true" data-extension-key="`)
	out.WriteString(html.EscapeString(nodeType))
	out.WriteString(`" data-extension-support-level="`)
	out.WriteString(html.EscapeString(string(level)))
	out.WriteString(`"><p class="dhi-extension-block-placeholder__eyebrow">Extension node</p><strong class="dhi-extension-block-placeholder__title">`)
	out.WriteString(html.EscapeString(label))
	out.WriteString(`</strong><p class="dhi-extension-block-placeholder__description">`)
	out.WriteString(html.EscapeString(description))
	out.WriteString(`</p></div>`)
	return out.String()
}

func extensionNodePlainText(definition extensionspec.BlockType, node Node) string {
	switch extensionNodeRenderSupport(definition) {
	case extensionRenderSupportComplete:
		switch definition.Style {
		case "callout":
			parts := []string{}
			if title := strings.TrimSpace(stringValue(node.Attrs["title"])); title != "" {
				parts = append(parts, title)
			}
			if body := strings.TrimSpace(stringValue(node.Attrs["body"])); body != "" {
				parts = append(parts, body)
			}
			return strings.Join(parts, " ")
		case "button":
			return strings.TrimSpace(stringValue(node.Attrs["label"]))
		}
	}

	keys := make([]string, 0, len(node.Attrs))
	for key := range node.Attrs {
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
		if text := strings.TrimSpace(stringValue(node.Attrs[key])); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func allowedNodeSet(allowed []string) map[string]struct{} {
	if len(allowed) == 0 {
		allowed = SupportedNodeTypes()
	}
	set := make(map[string]struct{}, len(allowed))
	for _, nodeType := range allowed {
		nodeType = strings.TrimSpace(strings.ToLower(nodeType))
		if nodeType == "" {
			continue
		}
		set[nodeType] = struct{}{}
	}
	return set
}

func normalizeNodeID(id string) string {
	return strings.TrimSpace(id)
}

func normalizeVersion(value any) int {
	version := intValue(value, CurrentVersion)
	if version <= 0 {
		return CurrentVersion
	}
	return version
}

func textNode(value string) Node {
	return Node{
		Type: "text",
		Text: value,
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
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

func mapValue(value any) map[string]any {
	if mapped, ok := value.(map[string]any); ok {
		return mapped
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

func toMap(value any) (map[string]any, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil, err
	}
	return out, nil
}
