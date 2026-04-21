import type { ExtensionBlockType } from "$lib/api/extensions";
import {
  extensionBlockSupportInfo,
  extensionBlockSupportMode,
  parseExtensionBlockElement,
  renderExtensionBlockPlaceholderHtml,
  renderExtensionBlockHtml,
} from "./extension-blocks";

export interface CanonicalDocument {
  version: number;
  type: "doc";
  children: CanonicalNode[];
}

export interface CanonicalNode {
  id?: string;
  type: string;
  text?: string;
  attrs?: Record<string, unknown>;
  children?: CanonicalNode[];
}

export interface LegacyBlock {
  id?: string;
  type: string;
  data?: Record<string, unknown>;
}

export type DocumentRenderSurface =
  | "editor"
  | "read_only"
  | "preview"
  | "diff"
  | "review"
  | "restore"
  | "export"
  | "localization";

export function createEmptyDocument(): CanonicalDocument {
  return {
    version: 1,
    type: "doc",
    children: [],
  };
}

export function normalizeDocumentValue(value: unknown): CanonicalDocument {
  if (isCanonicalDocument(value)) {
    return canonicalizeDocument(value);
  }
  return createEmptyDocument();
}

export function documentToHtml(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  return legacyBlocksToHtml(documentToBlocks(normalizeDocumentValue(value)), customBlocks, surface);
}

export function editorHtmlToDocument(html: string, customBlocks: ExtensionBlockType[] = []): CanonicalDocument {
  const doc = new DOMParser().parseFromString(html || "", "text/html");
  stripEditorSuggestionPresentation(doc.body);
  return blocksToDocument(htmlToLegacyBlocksFromRoot(doc.body, customBlocks));
}

export function legacyBlocksToHtml(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  if (!Array.isArray(value)) return "";
  return value.map((rawBlock) => serializeSingleBlock(rawBlock, customBlocks, surface)).join("");
}

export function htmlToLegacyBlocks(html: string, customBlocks: ExtensionBlockType[] = []): LegacyBlock[] {
  const doc = new DOMParser().parseFromString(html || "", "text/html");
  return htmlToLegacyBlocksFromRoot(doc.body, customBlocks);
}

export function documentToBlocks(document: CanonicalDocument): LegacyBlock[] {
  return document.children.map((child) => nodeToBlock(child)).filter(Boolean) as LegacyBlock[];
}

export function blocksToDocument(value: unknown): CanonicalDocument {
  if (!Array.isArray(value)) return createEmptyDocument();
  return {
    version: 1,
    type: "doc",
    children: value.map((item, index) => blockToNode(item, index)).filter(Boolean) as CanonicalNode[],
  };
}

export function documentSummary(value: unknown): string {
  const text = documentText(value);
  if (!text) return "Empty document";
  if (text.length <= 160) return text;
  return `${text.slice(0, 157).trimEnd()}...`;
}

export function documentText(value: unknown): string {
  return documentToBlocks(normalizeDocumentValue(value))
    .map((block) => {
      const data = block.data ?? {};
      switch (block.type) {
        case "heading":
        case "paragraph":
        case "quote":
          return String(data.text ?? "").trim();
        case "code":
          return String(data.code ?? "").trim();
        case "list":
          return Array.isArray(data.items) ? data.items.map(String).join(" ") : "";
        case "table":
          return Array.isArray(data.rows)
            ? data.rows
                .map((row) => (Array.isArray(row) ? row.map(String).join(" ") : ""))
                .join(" ")
            : "";
        case "grid":
          return Array.isArray(data.columns)
            ? data.columns
                .map((column) => documentText(blocksToDocument(Array.isArray(column) ? column : [])))
                .join(" ")
            : "";
        case "image":
          return String(data.caption ?? data.alt ?? "").trim();
        default:
          return Object.values(data)
            .map((item) => (typeof item === "string" ? item.trim() : ""))
            .filter(Boolean)
            .join(" ");
      }
    })
    .filter(Boolean)
    .join(" ")
    .replace(/\s+/g, " ")
    .trim();
}

export function documentOutline(value: unknown): Array<{ id: string; level: number; text: string }> {
  return documentToBlocks(normalizeDocumentValue(value))
    .filter((block) => block.type === "heading")
    .map((block, index) => ({
      id: String(block.id || `heading-${index + 1}`),
      level: Math.max(1, Math.min(6, Number(block.data?.level) || 2)),
      text: String(block.data?.text ?? "").trim() || `Heading ${index + 1}`,
    }));
}

function isCanonicalDocument(value: unknown): value is CanonicalDocument {
  return Boolean(
    value &&
      typeof value === "object" &&
      (value as { type?: string }).type === "doc" &&
      Array.isArray((value as { children?: unknown[] }).children),
  );
}

function canonicalizeDocument(document: CanonicalDocument): CanonicalDocument {
  return {
    version: Number(document.version) || 1,
    type: "doc",
    children: Array.isArray(document.children)
      ? document.children.map((child) => canonicalizeNode(child)).filter(Boolean) as CanonicalNode[]
      : [],
  };
}

function canonicalizeNode(node: CanonicalNode | unknown): CanonicalNode | null {
  if (!node || typeof node !== "object") return null;
  const typed = node as CanonicalNode;
  const type = String(typed.type ?? "").trim();
  if (!type) return null;
  return {
    id: typed.id ? String(typed.id) : undefined,
    type,
    text: typed.text ? String(typed.text) : undefined,
    attrs: typed.attrs && typeof typed.attrs === "object" ? { ...typed.attrs } : undefined,
    children: Array.isArray(typed.children)
      ? typed.children.map((child) => canonicalizeNode(child)).filter(Boolean) as CanonicalNode[]
      : undefined,
  };
}

function blockToNode(value: unknown, index: number): CanonicalNode | null {
  if (!value || typeof value !== "object") return null;
  const block = value as LegacyBlock;
  const data = block.data ?? {};
  const id = block.id ? String(block.id) : `node-${index + 1}`;

  switch (block.type) {
    case "paragraph":
      return { id, type: "paragraph", children: [textNode(String(data.text ?? ""))] };
    case "heading":
      return {
        id,
        type: "heading",
        attrs: { level: Number(data.level) || 2 },
        children: [textNode(String(data.text ?? ""))],
      };
    case "quote":
      return {
        id,
        type: "quote",
        attrs: { citation: String(data.citation ?? "") },
        children: [textNode(String(data.text ?? ""))],
      };
    case "code":
      return {
        id,
        type: "code",
        attrs: { language: String(data.language ?? "") },
        children: [textNode(String(data.code ?? ""))],
      };
    case "list": {
      const items = Array.isArray(data.items) ? data.items : [];
      const checked = Array.isArray(data.checked) ? data.checked : [];
      return {
        id,
        type: "list",
        attrs: { style: String(data.style ?? "unordered") },
        children: items.map((item, itemIndex) => ({
          id: `${id}-item-${itemIndex + 1}`,
          type: "listItem",
          attrs: { checked: Boolean(checked[itemIndex]) },
          children: [textNode(String(item ?? ""))],
        })),
      };
    }
    case "divider":
      return { id, type: "divider" };
    case "table": {
      const rows = Array.isArray(data.rows) ? data.rows : [];
      return {
        id,
        type: "table",
        attrs: { has_header: Boolean(data.has_header) },
        children: rows.map((row, rowIndex) => ({
          id: `${id}-row-${rowIndex + 1}`,
          type: "tableRow",
          children: Array.isArray(row)
            ? row.map((cell, cellIndex) => ({
                id: `${id}-cell-${rowIndex + 1}-${cellIndex + 1}`,
                type: "tableCell",
                children: [textNode(String(cell ?? ""))],
              }))
            : [],
        })),
      };
    }
    case "grid": {
      const columns = Array.isArray(data.columns) ? data.columns : [];
      return {
        id,
        type: "grid",
        children: columns.map((column, columnIndex) => ({
          id: `${id}-column-${columnIndex + 1}`,
          type: "gridColumn",
          children: Array.isArray(column)
            ? column
                .map((child, childIndex) => blockToNode(child, childIndex))
                .filter(Boolean) as CanonicalNode[]
            : [],
        })),
      };
    }
    case "image":
      return {
        id,
        type: "image",
        attrs: {
          asset_id: String(data.asset_id ?? ""),
          alt: String(data.alt ?? ""),
          caption: String(data.caption ?? ""),
        },
      };
    default:
      return {
        id,
        type: block.type,
        attrs: { ...data },
      };
  }
}

function nodeToBlock(node: CanonicalNode): LegacyBlock | null {
  const attrs = node.attrs ?? {};
  const children = node.children ?? [];
  const text = textFromChildren(children, node.text);

  switch (node.type) {
    case "paragraph":
      return { id: node.id, type: "paragraph", data: { text } };
    case "heading":
      return {
        id: node.id,
        type: "heading",
        data: { text, level: Number(attrs.level) || 2 },
      };
    case "quote":
      return {
        id: node.id,
        type: "quote",
        data: { text, citation: String(attrs.citation ?? "") },
      };
    case "code":
      return {
        id: node.id,
        type: "code",
        data: { code: text, language: String(attrs.language ?? "") },
      };
    case "list":
      return {
        id: node.id,
        type: "list",
        data: {
          style: String(attrs.style ?? "unordered"),
          items: children
            .filter((child) => child.type === "listItem")
            .map((child) => textFromChildren(child.children ?? [], child.text)),
          checked: children
            .filter((child) => child.type === "listItem")
            .map((child) => Boolean(child.attrs?.checked)),
        },
      };
    case "divider":
      return { id: node.id, type: "divider", data: {} };
    case "table":
      return {
        id: node.id,
        type: "table",
        data: {
          rows: children
            .filter((child) => child.type === "tableRow")
            .map((row) =>
              (row.children ?? [])
                .filter((cell) => cell.type === "tableCell")
                .map((cell) => textFromChildren(cell.children ?? [], cell.text)),
            ),
          has_header: Boolean(attrs.has_header),
        },
      };
    case "grid":
      return {
        id: node.id,
        type: "grid",
        data: {
          columns: children
            .filter((child) => child.type === "gridColumn")
            .map((column) =>
              (column.children ?? [])
                .map((child) => nodeToBlock(child))
                .filter(Boolean) as LegacyBlock[],
            ),
        },
      };
    case "image":
      return {
        id: node.id,
        type: "image",
        data: {
          asset_id: String(attrs.asset_id ?? ""),
          alt: String(attrs.alt ?? ""),
          caption: String(attrs.caption ?? ""),
        },
      };
    case "text":
      return null;
    default:
      return {
        id: node.id,
        type: node.type,
        data: {
          ...attrs,
          ...(text ? { text } : {}),
        },
      };
  }
}

function textNode(text: string): CanonicalNode {
  return {
    type: "text",
    text,
  };
}

function textFromChildren(children: CanonicalNode[], fallback = ""): string {
  if (!children.length) return fallback || "";
  const content = children
    .map((child) => (child.type === "text" ? child.text ?? "" : textFromChildren(child.children ?? [], child.text ?? "")))
    .join("");
  return content || fallback;
}

function serializeSingleBlock(
  rawBlock: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  if (!rawBlock || typeof rawBlock !== "object") return "";
  const block = rawBlock as LegacyBlock;
  const data = block.data ?? {};

  switch (block.type) {
    case "paragraph":
      return `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
    case "heading": {
      const level = Math.min(6, Math.max(1, Number(data.level) || 2));
      return `<h${level}>${escapeHtml(String(data.text ?? ""))}</h${level}>`;
    }
    case "quote": {
      const text = `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
      const citation = String(data.citation ?? "").trim();
      return `<blockquote>${text}${citation ? `<footer>${escapeHtml(citation)}</footer>` : ""}</blockquote>`;
    }
    case "code":
      return `<pre><code>${escapeHtml(String(data.code ?? ""))}</code></pre>`;
    case "list": {
      const style = String(data.style ?? "unordered");
      const items = Array.isArray(data.items) ? data.items : [];
      const checked = Array.isArray(data.checked) ? data.checked : [];
      if (style === "checklist") {
        const listItems = items
          .map((item, index) => {
            const isChecked = checked[index] ? "true" : "false";
            const checkedAttr = checked[index] ? " checked" : "";
            return `<li data-type="taskItem" data-checked="${isChecked}"><label contenteditable="false"><input type="checkbox"${checkedAttr}><span></span></label><div><p>${escapeHtml(String(item ?? ""))}</p></div></li>`;
          })
          .join("");
        return `<ul data-type="taskList">${listItems}</ul>`;
      }
      const tag = style === "ordered" ? "ol" : "ul";
      const listItems = items.map((item) => `<li>${escapeHtml(String(item ?? ""))}</li>`).join("");
      return `<${tag}>${listItems}</${tag}>`;
    }
    case "divider":
      return "<hr>";
    case "table": {
      const rows = Array.isArray(data.rows) ? data.rows : [];
      const hasHeader = Boolean(data.has_header);
      const headerRow = hasHeader && Array.isArray(rows[0]) ? rows[0] : [];
      const bodyRows = hasHeader ? rows.slice(1) : rows;
      const thead = headerRow.length
        ? `<thead><tr>${headerRow.map((cell) => `<th>${escapeHtml(String(cell ?? ""))}</th>`).join("")}</tr></thead>`
        : "";
      const tbody = `<tbody>${bodyRows
        .map((row) =>
          Array.isArray(row)
            ? `<tr>${row.map((cell) => `<td>${escapeHtml(String(cell ?? ""))}</td>`).join("")}</tr>`
            : "",
        )
        .join("")}</tbody>`;
      return `<table>${thead}${tbody}</table>`;
    }
    case "grid": {
      const rawColumns = Array.isArray(data.columns) ? data.columns : [];
      const columns = rawColumns.length >= 2 ? rawColumns : [[], []];
      const renderedColumns = columns
        .map((column, index) => {
          const content = legacyBlocksToHtml(column, customBlocks, surface);
          const fallback = content.trim() ? content : "<p></p>";
          return `<div class="dhi-block__grid-column" data-grid-column="${index}">${fallback}</div>`;
        })
        .join("");
      return `<section class="dhi-block dhi-block-grid" data-block-type="grid" data-grid-columns="${columns.length}">${renderedColumns}</section>`;
    }
    case "image": {
      const assetId = String(data.asset_id ?? "").trim();
      const caption = String(data.caption ?? "").trim();
      const image = `<img src="/uploads/${escapeHtml(assetId)}" data-asset-id="${escapeHtml(assetId)}" alt="${escapeHtml(String(data.alt ?? ""))}">`;
      return `<figure>${image}${caption ? `<figcaption>${escapeHtml(caption)}</figcaption>` : ""}</figure>`;
    }
    default: {
      const support = extensionBlockSupportInfo(block.type, customBlocks);
      if (support.definition || support.style) {
        const supportMode = support.definition
          ? extensionBlockSupportMode(support.definition, documentSurfaceToSupportKey(surface))
          : "native";
        if (supportMode === "native") {
          return renderExtensionBlockHtml(block.type, data, customBlocks) ?? "";
        }
        return renderExtensionBlockPlaceholderHtml(block.type, data, customBlocks);
      }
      return renderExtensionBlockPlaceholderHtml(block.type, data, customBlocks);
    }
  }
}

function documentSurfaceToSupportKey(
  surface: DocumentRenderSurface,
): "editor_node_view" | "read_only" | "public_render" | "diff" | "review" | "restore" | "export" | "localization" {
  switch (surface) {
    case "read_only":
      return "read_only";
    case "preview":
      return "public_render";
    case "diff":
      return "diff";
    case "review":
      return "review";
    case "restore":
      return "restore";
    case "export":
      return "export";
    case "localization":
      return "localization";
    default:
      return "editor_node_view";
  }
}

function htmlToLegacyBlocksFromRoot(root: ParentNode, customBlocks: ExtensionBlockType[] = []): LegacyBlock[] {
  const blocks: LegacyBlock[] = [];

  for (const child of Array.from(root.children)) {
    const tag = child.tagName.toLowerCase();

    if (/^h[1-6]$/.test(tag)) {
      blocks.push({
        type: "heading",
        data: {
          text: child.textContent ?? "",
          level: Number(tag.slice(1)),
        },
      });
      continue;
    }

    if (tag === "blockquote") {
      blocks.push({
        type: "quote",
        data: {
          text: child.querySelector("p")?.textContent ?? child.textContent ?? "",
          citation: child.querySelector("footer")?.textContent ?? "",
        },
      });
      continue;
    }

    if (tag === "pre") {
      const code = child.querySelector("code");
      blocks.push({
        type: "code",
        data: {
          code: code?.textContent ?? child.textContent ?? "",
          language: "",
        },
      });
      continue;
    }

    if (tag === "ul" || tag === "ol") {
      const listItems = [...child.querySelectorAll(":scope > li")];
      const checklist =
        child.getAttribute("data-type") === "taskList" ||
        listItems.some((item) => item.getAttribute("data-checked") !== null);
      const items = listItems
        .map((item) =>
          checklist
            ? item.querySelector("div")?.textContent ?? item.textContent ?? ""
            : item.textContent ?? "",
        )
        .filter((item) => item.length > 0);
      if (items.length) {
        blocks.push({
          type: "list",
          data: {
            style: checklist ? "checklist" : tag === "ol" ? "ordered" : "unordered",
            items,
            checked: checklist
              ? listItems.map((item) => item.getAttribute("data-checked") === "true")
              : undefined,
          },
        });
      }
      continue;
    }

    if (tag === "hr") {
      blocks.push({ type: "divider", data: {} });
      continue;
    }

    if (tag === "section" && child.getAttribute("data-block-type") === "grid") {
      const columns = [...child.querySelectorAll(":scope > [data-grid-column]")];
      blocks.push({
        type: "grid",
        data: {
          columns: columns.map((column) => htmlToLegacyBlocksFromRoot(column, customBlocks)),
        },
      });
      continue;
    }

    if (tag === "table" && child.getAttribute("data-block-type") === "grid") {
      const cells = [...child.querySelectorAll(":scope > tbody > tr > td, :scope > tr > td")];
      blocks.push({
        type: "grid",
        data: {
          columns: cells.map((cell) => htmlToLegacyBlocksFromRoot(cell, customBlocks)),
        },
      });
      continue;
    }

    if (tag === "table") {
      const rows = [...child.querySelectorAll("tr")]
        .map((row) => [...row.querySelectorAll("th, td")].map((cell) => cell.textContent ?? ""))
        .filter((row) => row.length > 0);
      if (rows.length) {
        blocks.push({
          type: "table",
          data: {
            rows,
            has_header: child.querySelector("thead") !== null,
          },
        });
      }
      continue;
    }

    if (tag === "figure") {
      const img = child.querySelector("img");
      if (img) {
        blocks.push({
          type: "image",
          data: {
            asset_id:
              img.getAttribute("data-asset-id") ||
              img.getAttribute("src")?.split("/").filter(Boolean).at(-1) ||
              "",
            alt: img.getAttribute("alt") ?? "",
            caption: child.querySelector("figcaption")?.textContent ?? "",
          },
        });
      }
      continue;
    }

    const extensionBlock = parseExtensionBlockElement(child);
    if (extensionBlock) {
      blocks.push({
        type: extensionBlock.type,
        data: extensionBlock.data,
      });
      continue;
    }

    if (tag === "p") {
      blocks.push({ type: "paragraph", data: { text: child.textContent ?? "" } });
      continue;
    }

    const text = child.textContent ?? "";
    if (text.trim()) {
      blocks.push({ type: "paragraph", data: { text } });
    }
  }

  return blocks;
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function stripEditorSuggestionPresentation(root: ParentNode) {
  // Track which block elements contain insert-only content so we can clean up empties
  const blockTags = new Set(["P", "H1", "H2", "H3", "H4", "H5", "H6", "LI", "BLOCKQUOTE"]);
  const insertSpans = Array.from(
    root.querySelectorAll?.('[data-suggestion-mark="true"][data-suggestion-type="insert"]') ?? [],
  );
  const parentsBefore = new Set<Element>();
  for (const span of insertSpans) {
    const parent = span.parentElement;
    if (parent && blockTags.has(parent.tagName)) {
      parentsBefore.add(parent);
    }
  }

  // Remove insert suggestion marks (proposed text that hasn't been committed)
  for (const span of insertSpans) {
    span.remove();
  }

  // Remove block elements that became empty because all their content was insert-marked
  for (const parent of parentsBefore) {
    if (!parent.parentNode) continue;
    const text = parent.textContent?.trim() ?? "";
    const hasChildElements = parent.querySelector("img, table, section, div, aside, pre") !== null;
    if (!text && !hasChildElements) {
      parent.remove();
    }
  }

  // Unwrap delete suggestion marks (keep original text)
  const deleteSpans = root.querySelectorAll?.('[data-suggestion-mark="true"][data-suggestion-type="delete"]') ?? [];
  for (const span of Array.from(deleteSpans)) {
    const parent = span.parentNode;
    if (!parent) continue;
    while (span.firstChild) {
      parent.insertBefore(span.firstChild, span);
    }
    parent.removeChild(span);
  }

  // Backwards compat: remove old suggestion preview marks
  const previewNodes = root.querySelectorAll?.('[data-suggestion-preview="true"]') ?? [];
  for (const node of Array.from(previewNodes)) {
    node.remove();
  }
}
