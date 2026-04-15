package document

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"dhi/internal/blocks"
)

var (
	ErrInvalid = errors.New("invalid document value")
)

const CurrentVersion = 1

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

func NormalizeValue(value any, allowed []string) (map[string]any, []blocks.Block, error) {
	blockList, err := validateRawValue(value, allowed)
	if err != nil {
		return nil, nil, err
	}

	doc := FromBlocks(blockList)
	normalized, err := toMap(doc)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: normalize document: %v", ErrInvalid, err)
	}
	return normalized, blockList, nil
}

func RenderHTML(ctx context.Context, value any, allowed []string, resolveAsset blocks.AssetResolver) (string, error) {
	blockList, err := validateRawValue(value, allowed)
	if err != nil {
		return "", err
	}
	return blocks.RenderHTML(ctx, blockList, resolveAsset)
}

func PlainText(value any, allowed []string) (string, error) {
	blockList, err := validateRawValue(value, allowed)
	if err != nil {
		return "", err
	}
	return blocks.PlainText(blockList), nil
}

func FromBlocks(blockList []blocks.Block) Document {
	children := make([]Node, 0, len(blockList))
	for _, block := range blockList {
		children = append(children, blockToNode(block))
	}
	return Document{
		Version:  CurrentVersion,
		Type:     "doc",
		Children: children,
	}
}

func validateRawValue(value any, allowed []string) ([]blocks.Block, error) {
	switch typed := value.(type) {
	case []any:
		blockList, err := blocks.ValidateValue(typed, allowed)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		return blockList, nil
	case map[string]any:
		rawBlocks, err := rawBlocksFromMap(typed)
		if err != nil {
			return nil, err
		}
		blockList, err := blocks.ValidateValue(rawBlocks, allowed)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		return blockList, nil
	default:
		return nil, fmt.Errorf("%w: document fields must be canonical document objects or legacy block arrays", ErrInvalid)
	}
}

func rawBlocksFromMap(value map[string]any) ([]any, error) {
	docType := strings.TrimSpace(strings.ToLower(stringValue(value["type"])))
	if docType != "doc" {
		return nil, fmt.Errorf("%w: document root type must be doc", ErrInvalid)
	}
	children, ok := rawNodeMaps(value["children"])
	if !ok {
		return nil, fmt.Errorf("%w: document children must be arrays", ErrInvalid)
	}
	rawBlocks := make([]any, 0, len(children))
	for _, child := range children {
		rawBlock, err := rawBlockFromNode(child)
		if err != nil {
			return nil, err
		}
		rawBlocks = append(rawBlocks, rawBlock)
	}
	return rawBlocks, nil
}

func rawBlockFromNode(node map[string]any) (map[string]any, error) {
	nodeType := strings.TrimSpace(strings.ToLower(stringValue(node["type"])))
	if nodeType == "" {
		return nil, fmt.Errorf("%w: document nodes require a type", ErrInvalid)
	}

	id := strings.TrimSpace(stringValue(node["id"]))
	attrs, _ := node["attrs"].(map[string]any)
	children := nodeChildren(node["children"])
	text := strings.TrimSpace(stringValue(node["text"]))

	raw := map[string]any{
		"type": nodeType,
		"id":   id,
	}

	switch nodeType {
	case "paragraph":
		raw["data"] = map[string]any{"text": textFromNodes(children, text)}
	case "heading":
		raw["data"] = map[string]any{
			"text":  textFromNodes(children, text),
			"level": attrs["level"],
		}
	case "quote":
		raw["data"] = map[string]any{
			"text":     textFromNodes(children, text),
			"citation": stringValue(attrs["citation"]),
		}
	case "code":
		raw["data"] = map[string]any{
			"code":     textFromNodes(children, text),
			"language": stringValue(attrs["language"]),
		}
	case "list":
		items := make([]string, 0, len(children))
		checked := make([]bool, 0, len(children))
		for _, child := range children {
			if child.Type != "listItem" {
				return nil, fmt.Errorf("%w: list nodes may only contain listItem nodes", ErrInvalid)
			}
			items = append(items, textFromNodes(child.Children, child.Text))
			checked = append(checked, boolValue(child.Attrs["checked"]))
		}
		raw["data"] = map[string]any{
			"style":   stringValue(attrs["style"]),
			"items":   items,
			"checked": checked,
		}
	case "divider":
		raw["data"] = map[string]any{}
	case "table":
		rows := make([][]string, 0, len(children))
		for _, row := range children {
			if row.Type != "tableRow" {
				return nil, fmt.Errorf("%w: table nodes may only contain tableRow nodes", ErrInvalid)
			}
			cells := make([]string, 0, len(row.Children))
			for _, cell := range row.Children {
				if cell.Type != "tableCell" {
					return nil, fmt.Errorf("%w: table rows may only contain tableCell nodes", ErrInvalid)
				}
				cells = append(cells, textFromNodes(cell.Children, cell.Text))
			}
			rows = append(rows, cells)
		}
		raw["data"] = map[string]any{
			"rows":       rows,
			"has_header": boolValue(attrs["has_header"]),
		}
	case "grid":
		columns := make([]any, 0, len(children))
		for _, column := range children {
			if column.Type != "gridColumn" {
				return nil, fmt.Errorf("%w: grid nodes may only contain gridColumn nodes", ErrInvalid)
			}
			nested := make([]any, 0, len(column.Children))
			for _, child := range column.Children {
				rawChild, err := rawBlockFromNode(nodeToMap(child))
				if err != nil {
					return nil, err
				}
				nested = append(nested, rawChild)
			}
			columns = append(columns, nested)
		}
		raw["data"] = map[string]any{"columns": columns}
	case "image":
		raw["data"] = map[string]any{
			"asset_id": stringValue(attrs["asset_id"]),
			"alt":      stringValue(attrs["alt"]),
			"caption":  stringValue(attrs["caption"]),
		}
	default:
		data := map[string]any{}
		for key, rawValue := range attrs {
			data[key] = rawValue
		}
		if textContent := textFromNodes(children, text); textContent != "" {
			data["text"] = textContent
		}
		raw["data"] = data
	}
	return raw, nil
}

func blockToNode(block blocks.Block) Node {
	switch block.Type {
	case "paragraph":
		return Node{
			ID:       block.ID,
			Type:     "paragraph",
			Children: []Node{textNode(stringValue(block.Data["text"]))},
		}
	case "heading":
		return Node{
			ID:   block.ID,
			Type: "heading",
			Attrs: map[string]any{
				"level": block.Data["level"],
			},
			Children: []Node{textNode(stringValue(block.Data["text"]))},
		}
	case "quote":
		return Node{
			ID:   block.ID,
			Type: "quote",
			Attrs: map[string]any{
				"citation": stringValue(block.Data["citation"]),
			},
			Children: []Node{textNode(stringValue(block.Data["text"]))},
		}
	case "code":
		return Node{
			ID:   block.ID,
			Type: "code",
			Attrs: map[string]any{
				"language": stringValue(block.Data["language"]),
			},
			Children: []Node{textNode(stringValue(block.Data["code"]))},
		}
	case "list":
		items, _ := block.Data["items"].([]string)
		if len(items) == 0 {
			items = stringSlice(block.Data["items"])
		}
		checked := boolSlice(block.Data["checked"], len(items))
		children := make([]Node, 0, len(items))
		for index, item := range items {
			children = append(children, Node{
				ID:   fmt.Sprintf("%s-item-%d", block.ID, index+1),
				Type: "listItem",
				Attrs: map[string]any{
					"checked": checked[index],
				},
				Children: []Node{textNode(item)},
			})
		}
		return Node{
			ID:   block.ID,
			Type: "list",
			Attrs: map[string]any{
				"style": stringValue(block.Data["style"]),
			},
			Children: children,
		}
	case "divider":
		return Node{ID: block.ID, Type: "divider"}
	case "table":
		rows := tableRows(block.Data["rows"])
		rowNodes := make([]Node, 0, len(rows))
		for rowIndex, row := range rows {
			cellNodes := make([]Node, 0, len(row))
			for cellIndex, cell := range row {
				cellNodes = append(cellNodes, Node{
					ID:       fmt.Sprintf("%s-cell-%d-%d", block.ID, rowIndex+1, cellIndex+1),
					Type:     "tableCell",
					Children: []Node{textNode(cell)},
				})
			}
			rowNodes = append(rowNodes, Node{
				ID:       fmt.Sprintf("%s-row-%d", block.ID, rowIndex+1),
				Type:     "tableRow",
				Children: cellNodes,
			})
		}
		return Node{
			ID:   block.ID,
			Type: "table",
			Attrs: map[string]any{
				"has_header": boolValue(block.Data["has_header"]),
			},
			Children: rowNodes,
		}
	case "grid":
		columns := blockColumns(block.Data["columns"])
		columnNodes := make([]Node, 0, len(columns))
		for index, column := range columns {
			childNodes := make([]Node, 0, len(column))
			for _, nested := range column {
				childNodes = append(childNodes, blockToNode(nested))
			}
			columnNodes = append(columnNodes, Node{
				ID:       fmt.Sprintf("%s-column-%d", block.ID, index+1),
				Type:     "gridColumn",
				Children: childNodes,
			})
		}
		return Node{
			ID:       block.ID,
			Type:     "grid",
			Children: columnNodes,
		}
	case "image":
		return Node{
			ID:   block.ID,
			Type: "image",
			Attrs: map[string]any{
				"asset_id": stringValue(block.Data["asset_id"]),
				"alt":      stringValue(block.Data["alt"]),
				"caption":  stringValue(block.Data["caption"]),
			},
		}
	default:
		attrs := map[string]any{}
		for key, value := range block.Data {
			attrs[key] = value
		}
		return Node{
			ID:    block.ID,
			Type:  block.Type,
			Attrs: attrs,
		}
	}
}

func textNode(value string) Node {
	return Node{
		Type: "text",
		Text: value,
	}
}

func nodeChildren(value any) []Node {
	rawChildren, ok := rawNodeMaps(value)
	if !ok {
		return nil
	}
	children := make([]Node, 0, len(rawChildren))
	for _, rawChild := range rawChildren {
		children = append(children, Node{
			ID:       stringValue(rawChild["id"]),
			Type:     stringValue(rawChild["type"]),
			Text:     stringValue(rawChild["text"]),
			Attrs:    mapValue(rawChild["attrs"]),
			Children: nodeChildren(rawChild["children"]),
		})
	}
	return children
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

func nodeToMap(node Node) map[string]any {
	out := map[string]any{
		"type": node.Type,
	}
	if node.ID != "" {
		out["id"] = node.ID
	}
	if node.Text != "" {
		out["text"] = node.Text
	}
	if len(node.Attrs) > 0 {
		out["attrs"] = node.Attrs
	}
	if len(node.Children) > 0 {
		children := make([]map[string]any, 0, len(node.Children))
		for _, child := range node.Children {
			children = append(children, nodeToMap(child))
		}
		out["children"] = children
	}
	return out
}

func textFromNodes(children []Node, fallback string) string {
	if len(children) == 0 {
		return strings.TrimSpace(fallback)
	}
	parts := make([]string, 0, len(children))
	for _, child := range children {
		if child.Type == "text" {
			if strings.TrimSpace(child.Text) != "" {
				parts = append(parts, child.Text)
			}
			continue
		}
		text := textFromNodes(child.Children, child.Text)
		if strings.TrimSpace(text) != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return strings.TrimSpace(fallback)
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func boolValue(value any) bool {
	boolean, _ := value.(bool)
	return boolean
}

func mapValue(value any) map[string]any {
	if mapped, ok := value.(map[string]any); ok {
		return mapped
	}
	return nil
}

func stringSlice(value any) []string {
	if items, ok := value.([]string); ok {
		return items
	}
	rawItems, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(rawItems))
	for _, item := range rawItems {
		text := strings.TrimSpace(stringValue(item))
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func boolSlice(value any, expected int) []bool {
	out := make([]bool, expected)
	rawItems, ok := value.([]any)
	if !ok {
		if items, ok := value.([]bool); ok {
			copy(out, items)
		}
		return out
	}
	for index, item := range rawItems {
		if index >= expected {
			break
		}
		boolean, _ := item.(bool)
		out[index] = boolean
	}
	return out
}

func tableRows(value any) [][]string {
	rows := make([][]string, 0)
	rawRows, ok := value.([]any)
	if !ok {
		if typedRows, ok := value.([][]string); ok {
			return typedRows
		}
		return rows
	}
	for _, rawRow := range rawRows {
		rowValues, ok := rawRow.([]any)
		if !ok {
			continue
		}
		row := make([]string, 0, len(rowValues))
		for _, cell := range rowValues {
			row = append(row, strings.TrimSpace(stringValue(cell)))
		}
		rows = append(rows, row)
	}
	return rows
}

func blockColumns(value any) [][]blocks.Block {
	rawColumns, ok := value.([]any)
	if !ok {
		if typedColumns, ok := value.([][]blocks.Block); ok {
			out := make([][]blocks.Block, len(typedColumns))
			for index, column := range typedColumns {
				copyColumn := make([]blocks.Block, len(column))
				copy(copyColumn, column)
				out[index] = copyColumn
			}
			return out
		}
		return nil
	}
	columns := make([][]blocks.Block, 0, len(rawColumns))
	for _, rawColumn := range rawColumns {
		items, ok := rawColumn.([]any)
		if !ok {
			continue
		}
		column := make([]blocks.Block, 0, len(items))
		for _, item := range items {
			rawBlock, ok := item.(map[string]any)
			if !ok {
				continue
			}
			data, _ := rawBlock["data"].(map[string]any)
			column = append(column, blocks.Block{
				ID:   stringValue(rawBlock["id"]),
				Type: stringValue(rawBlock["type"]),
				Data: data,
			})
		}
		columns = append(columns, column)
	}
	return columns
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
