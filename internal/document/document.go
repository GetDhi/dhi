package document

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dhi/internal/extensionspec"
	"dhi/internal/extensionsupport"
)

var (
	ErrInvalid = errors.New("invalid document value")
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
			if node.Type == "image" {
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
		return Node{
			Type: "text",
			Text: node.Text,
		}, nil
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
		text := textFromNodes(node.Children, node.Text)
		if strings.TrimSpace(text) == "" {
			return Node{ID: id, Type: "paragraph"}, nil
		}
		return Node{ID: id, Type: "paragraph", Children: []Node{textNode(text)}}, nil
	case "heading":
		text := strings.TrimSpace(textFromNodes(node.Children, node.Text))
		if text == "" {
			return Node{}, errors.New("heading text is required")
		}
		level := intValue(node.Attrs["level"], 2)
		if level < 1 || level > 6 {
			return Node{}, errors.New("heading level must be between 1 and 6")
		}
		return Node{
			ID:   id,
			Type: "heading",
			Attrs: map[string]any{
				"level": level,
			},
			Children: []Node{textNode(text)},
		}, nil
	case "quote":
		text := strings.TrimSpace(textFromNodes(node.Children, node.Text))
		if text == "" {
			return Node{}, errors.New("quote text is required")
		}
		return Node{
			ID:   id,
			Type: "quote",
			Attrs: map[string]any{
				"citation": strings.TrimSpace(stringValue(node.Attrs["citation"])),
			},
			Children: []Node{textNode(text)},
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
		return "<p" + attrs + ">" + html.EscapeString(nodeText(node)) + "</p>", nil
	case "heading":
		level := intValue(node.Attrs["level"], 2)
		if level < 1 || level > 6 {
			level = 2
		}
		text := html.EscapeString(nodeText(node))
		return fmt.Sprintf("<h%d%s>%s</h%d>", level, attrs, text, level), nil
	case "quote":
		text := html.EscapeString(nodeText(node))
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
	case "list":
		style := strings.TrimSpace(strings.ToLower(stringValue(node.Attrs["style"])))
		items := node.Children
		switch style {
		case "ordered":
			return renderList(node, "ol", items), nil
		case "checklist":
			return renderChecklist(node, items), nil
		default:
			return renderList(node, "ul", items), nil
		}
	case "divider":
		return "<hr" + attrs + ">", nil
	case "table":
		return renderTable(node), nil
	case "grid":
		return renderGrid(ctx, node, resolveAsset, depth+1)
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
		case "image":
			if caption := strings.TrimSpace(stringValue(node.Attrs["caption"])); caption != "" {
				parts = append(parts, caption)
			} else if alt := strings.TrimSpace(stringValue(node.Attrs["alt"])); alt != "" {
				parts = append(parts, alt)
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
		out.WriteString(textFromNodes(child.Children, child.Text))
	}
	if out.Len() == 0 {
		return fallback
	}
	return out.String()
}

func renderNodeAttributes(node Node) string {
	classes := []string{"dhi-block", "dhi-block-" + node.Type}
	return ` class="` + strings.Join(classes, " ") + `" data-block-id="` + html.EscapeString(node.ID) + `" data-block-type="` + html.EscapeString(node.Type) + `"`
}

func renderList(node Node, tag string, items []Node) string {
	var out strings.Builder
	out.WriteString("<" + tag + renderNodeAttributes(node) + ` data-list-style="` + html.EscapeString(tag) + `">`)
	for _, item := range items {
		out.WriteString(`<li class="dhi-block__list-item">` + html.EscapeString(nodeText(item)) + "</li>")
	}
	out.WriteString("</" + tag + ">")
	return out.String()
}

func renderChecklist(node Node, items []Node) string {
	var out strings.Builder
	out.WriteString(`<ul` + renderNodeAttributes(node) + ` data-list-style="checklist">`)
	for _, item := range items {
		checked := boolValue(item.Attrs["checked"])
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
		out.WriteString(`><span></span></label><span class="dhi-block__checklist-text">`)
		out.WriteString(html.EscapeString(nodeText(item)))
		out.WriteString(`</span></li>`)
	}
	out.WriteString("</ul>")
	return out.String()
}

func renderTable(node Node) string {
	rows := node.Children
	hasHeader := boolValue(node.Attrs["has_header"])
	var out strings.Builder
	out.WriteString(`<figure` + renderNodeAttributes(node) + `><table class="dhi-block__table">`)
	startRow := 0
	if hasHeader && len(rows) > 0 {
		out.WriteString("<thead><tr>")
		for _, cell := range rows[0].Children {
			out.WriteString(`<th scope="col">` + html.EscapeString(nodeText(cell)) + "</th>")
		}
		out.WriteString("</tr></thead>")
		startRow = 1
	}
	out.WriteString("<tbody>")
	for _, row := range rows[startRow:] {
		out.WriteString("<tr>")
		for _, cell := range row.Children {
			out.WriteString(`<td>` + html.EscapeString(nodeText(cell)) + "</td>")
		}
		out.WriteString("</tr>")
	}
	out.WriteString("</tbody></table></figure>")
	return out.String()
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
