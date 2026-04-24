package document

import (
	"fmt"

	"dhi/internal/blocks"
)

// FromLegacyBlocks exists only for seed/test migration paths. Runtime document
// validation and rendering are canonical-document native.
func FromLegacyBlocks(blockList []blocks.Block) Document {
	children := make([]Node, 0, len(blockList))
	for _, block := range blockList {
		children = append(children, legacyBlockToNode(block))
	}
	return Document{
		Version:  CurrentVersion,
		Type:     "doc",
		Children: children,
	}
}

func legacyBlockToNode(block blocks.Block) Node {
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
		items := legacyStringSlice(block.Data["items"])
		checked := legacyBoolSlice(block.Data["checked"], len(items))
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
		rows := legacyTableRows(block.Data["rows"])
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
		columns := legacyBlockColumns(block.Data["columns"])
		columnNodes := make([]Node, 0, len(columns))
		for index, column := range columns {
			childNodes := make([]Node, 0, len(column))
			for _, nested := range column {
				childNodes = append(childNodes, legacyBlockToNode(nested))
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

func legacyStringSlice(value any) []string {
	if items, ok := value.([]string); ok {
		return items
	}
	rawItems, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(rawItems))
	for _, item := range rawItems {
		out = append(out, stringValue(item))
	}
	return out
}

func legacyBoolSlice(value any, expected int) []bool {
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

func legacyTableRows(value any) [][]string {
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
			row = append(row, stringValue(cell))
		}
		rows = append(rows, row)
	}
	return rows
}

func legacyBlockColumns(value any) [][]blocks.Block {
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
