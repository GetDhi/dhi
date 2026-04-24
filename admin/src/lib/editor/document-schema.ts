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

export type DocumentRenderSurface =
  | "editor"
  | "read_only"
  | "preview"
  | "diff"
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

export function flattenDocumentNodes(value: unknown): CanonicalNode[] {
  const out: CanonicalNode[] = [];
  const visit = (nodes: CanonicalNode[]) => {
    for (const node of nodes) {
      out.push(node);
      if (node.children?.length) {
        visit(node.children);
      }
    }
  };
  visit(normalizeDocumentValue(value).children);
  return out;
}

export function documentToHtml(
  value: unknown,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  return renderDocumentNodes(normalizeDocumentValue(value).children, customBlocks, surface);
}

export function editorHtmlToDocument(html: string, customBlocks: ExtensionBlockType[] = []): CanonicalDocument {
  const doc = new DOMParser().parseFromString(html || "", "text/html");
  return {
    version: 1,
    type: "doc",
    children: htmlRootToDocumentNodes(doc.body, customBlocks),
  };
}

export function documentSummary(value: unknown): string {
  const text = documentText(value);
  if (!text) return "Empty document";
  if (text.length <= 160) return text;
  return `${text.slice(0, 157).trimEnd()}...`;
}

export function documentText(value: unknown): string {
  return flattenDocumentNodes(value)
    .filter((node) => isContentNode(node.type))
    .map((node) => nodePlainText(node))
    .filter(Boolean)
    .join(" ")
    .replace(/\s+/g, " ")
    .trim();
}

export function documentOutline(value: unknown): Array<{ id: string; level: number; text: string }> {
  return normalizeDocumentValue(value).children
    .filter((node) => node.type === "heading")
    .map((node, index) => ({
      id: String(node.id || `heading-${index + 1}`),
      level: Math.max(1, Math.min(6, Number(node.attrs?.level) || 2)),
      text: nodeText(node).trim() || `Heading ${index + 1}`,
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

function renderDocumentNodes(
  nodes: CanonicalNode[],
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  return nodes.map((node) => renderDocumentNode(node, customBlocks, surface)).join("");
}

function renderDocumentNode(
  node: CanonicalNode,
  customBlocks: ExtensionBlockType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  const attrs = node.attrs ?? {};

  switch (node.type) {
    case "paragraph":
      return `<p>${escapeHtml(nodeText(node))}</p>`;
    case "heading": {
      const level = Math.min(6, Math.max(1, Number(attrs.level) || 2));
      return `<h${level}>${escapeHtml(nodeText(node))}</h${level}>`;
    }
    case "quote": {
      const text = `<p>${escapeHtml(nodeText(node))}</p>`;
      const citation = String(attrs.citation ?? "").trim();
      return `<blockquote>${text}${citation ? `<footer>${escapeHtml(citation)}</footer>` : ""}</blockquote>`;
    }
    case "code":
      return `<pre><code>${escapeHtml(nodeText(node))}</code></pre>`;
    case "list": {
      const style = String(attrs.style ?? "unordered");
      const items = (node.children ?? []).filter((child) => child.type === "listItem");
      if (style === "checklist") {
        const listItems = items
          .map((item) => {
            const checked = Boolean(item.attrs?.checked);
            const isChecked = checked ? "true" : "false";
            const checkedAttr = checked ? " checked" : "";
            return `<li data-type="taskItem" data-checked="${isChecked}"><label contenteditable="false"><input type="checkbox"${checkedAttr}><span></span></label><div><p>${escapeHtml(nodeText(item))}</p></div></li>`;
          })
          .join("");
        return `<ul data-type="taskList">${listItems}</ul>`;
      }
      const tag = style === "ordered" ? "ol" : "ul";
      const listItems = items.map((item) => `<li>${escapeHtml(nodeText(item))}</li>`).join("");
      return `<${tag}>${listItems}</${tag}>`;
    }
    case "divider":
      return "<hr>";
    case "table": {
      const rows = (node.children ?? []).filter((child) => child.type === "tableRow");
      const hasHeader = Boolean(attrs.has_header);
      const headerRow = hasHeader ? rows[0] : undefined;
      const bodyRows = hasHeader ? rows.slice(1) : rows;
      const thead = headerRow
        ? `<thead><tr>${(headerRow.children ?? [])
            .filter((cell) => cell.type === "tableCell")
            .map((cell) => `<th>${escapeHtml(nodeText(cell))}</th>`)
            .join("")}</tr></thead>`
        : "";
      const tbody = `<tbody>${bodyRows
        .map((row) => `<tr>${(row.children ?? [])
          .filter((cell) => cell.type === "tableCell")
          .map((cell) => `<td>${escapeHtml(nodeText(cell))}</td>`)
          .join("")}</tr>`)
        .join("")}</tbody>`;
      return `<table>${thead}${tbody}</table>`;
    }
    case "grid": {
      const columns = (node.children ?? []).filter((child) => child.type === "gridColumn");
      const normalizedColumns = columns.length >= 2 ? columns : [{ type: "gridColumn", children: [] }, { type: "gridColumn", children: [] }];
      const renderedColumns = normalizedColumns
        .map((column, index) => {
          const content = renderDocumentNodes(column.children ?? [], customBlocks, surface);
          const fallback = content.trim() ? content : "<p></p>";
          return `<div class="dhi-block__grid-column" data-grid-column="${index}">${fallback}</div>`;
        })
        .join("");
      return `<section class="dhi-block dhi-block-grid" data-block-type="grid" data-grid-columns="${normalizedColumns.length}">${renderedColumns}</section>`;
    }
    case "image": {
      const assetId = String(attrs.asset_id ?? "").trim();
      const caption = String(attrs.caption ?? "").trim();
      const image = `<img src="/uploads/${escapeHtml(assetId)}" data-asset-id="${escapeHtml(assetId)}" alt="${escapeHtml(String(attrs.alt ?? ""))}">`;
      return `<figure>${image}${caption ? `<figcaption>${escapeHtml(caption)}</figcaption>` : ""}</figure>`;
    }
    case "text":
      return "";
    default: {
      const support = extensionBlockSupportInfo(node.type, customBlocks);
      const data = { ...(attrs ?? {}), ...(nodeText(node).trim() ? { text: nodeText(node) } : {}) };
      if (support.definition || support.style) {
        const supportMode = support.definition
          ? extensionBlockSupportMode(support.definition, documentSurfaceToSupportKey(surface))
          : "native";
        if (supportMode === "native") {
          return renderExtensionBlockHtml(node.type, data, customBlocks) ?? "";
        }
        return renderExtensionBlockPlaceholderHtml(node.type, data, customBlocks);
      }
      return renderExtensionBlockPlaceholderHtml(node.type, data, customBlocks);
    }
  }
}

function htmlRootToDocumentNodes(root: ParentNode, customBlocks: ExtensionBlockType[] = []): CanonicalNode[] {
  const nodes: CanonicalNode[] = [];

  for (const child of Array.from(root.children)) {
    const tag = child.tagName.toLowerCase();

    if (/^h[1-6]$/.test(tag)) {
      nodes.push({
        type: "heading",
        attrs: { level: Number(tag.slice(1)) },
        children: [textNode(child.textContent ?? "")],
      });
      continue;
    }

    if (tag === "blockquote") {
      nodes.push({
        type: "quote",
        attrs: {
          citation: child.querySelector("footer")?.textContent ?? "",
        },
        children: [textNode(child.querySelector("p")?.textContent ?? child.textContent ?? "")],
      });
      continue;
    }

    if (tag === "pre") {
      const code = child.querySelector("code");
      nodes.push({
        type: "code",
        attrs: { language: "" },
        children: [textNode(code?.textContent ?? child.textContent ?? "")],
      });
      continue;
    }

    if (tag === "ul" || tag === "ol") {
      const listItems = [...child.querySelectorAll(":scope > li")];
      const checklist =
        child.getAttribute("data-type") === "taskList" ||
        listItems.some((item) => item.getAttribute("data-checked") !== null);
      const items = listItems
        .map((item, index) => {
          const text = checklist
            ? item.querySelector("div")?.textContent ?? item.textContent ?? ""
            : item.textContent ?? "";
          if (!text.length) return null;
          return {
            id: `item-${index + 1}`,
            type: "listItem",
            attrs: checklist ? { checked: item.getAttribute("data-checked") === "true" } : undefined,
            children: [textNode(text)],
          } satisfies CanonicalNode;
        })
        .filter(Boolean) as CanonicalNode[];
      if (items.length) {
        nodes.push({
          type: "list",
          attrs: { style: checklist ? "checklist" : tag === "ol" ? "ordered" : "unordered" },
          children: items,
        });
      }
      continue;
    }

    if (tag === "hr") {
      nodes.push({ type: "divider" });
      continue;
    }

    if (tag === "section" && child.getAttribute("data-block-type") === "grid") {
      const columns = [...child.querySelectorAll(":scope > [data-grid-column]")];
      nodes.push({
        type: "grid",
        children: columns.map((column, index) => ({
          id: `grid-column-${index + 1}`,
          type: "gridColumn",
          children: htmlRootToDocumentNodes(column, customBlocks),
        })),
      });
      continue;
    }

    if (tag === "table" && child.getAttribute("data-block-type") === "grid") {
      const cells = [...child.querySelectorAll(":scope > tbody > tr > td, :scope > tr > td")];
      nodes.push({
        type: "grid",
        children: cells.map((cell, index) => ({
          id: `grid-column-${index + 1}`,
          type: "gridColumn",
          children: htmlRootToDocumentNodes(cell, customBlocks),
        })),
      });
      continue;
    }

    if (tag === "table") {
      const rows = [...child.querySelectorAll("tr")]
        .map((row, rowIndex) => ({
          id: `row-${rowIndex + 1}`,
          type: "tableRow",
          children: [...row.querySelectorAll("th, td")].map((cell, cellIndex) => ({
            id: `cell-${rowIndex + 1}-${cellIndex + 1}`,
            type: "tableCell",
            children: [textNode(cell.textContent ?? "")],
          })),
        }))
        .filter((row) => row.children.length > 0);
      if (rows.length) {
        nodes.push({
          type: "table",
          attrs: { has_header: child.querySelector("thead") !== null },
          children: rows,
        });
      }
      continue;
    }

    if (tag === "figure") {
      const img = child.querySelector("img");
      if (img) {
        nodes.push({
          type: "image",
          attrs: {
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

    const extensionNode = parseExtensionBlockElement(child);
    if (extensionNode) {
      nodes.push({
        type: extensionNode.type,
        attrs: extensionNode.data,
      });
      continue;
    }

    if (tag === "p") {
      nodes.push({ type: "paragraph", children: [textNode(child.textContent ?? "")] });
      continue;
    }

    const text = child.textContent ?? "";
    if (text.trim()) {
      nodes.push({ type: "paragraph", children: [textNode(text)] });
    }
  }

  return nodes;
}

function documentSurfaceToSupportKey(
  surface: DocumentRenderSurface,
): "editor_node_view" | "read_only" | "public_render" | "diff" | "restore" | "export" | "localization" {
  switch (surface) {
    case "read_only":
      return "read_only";
    case "preview":
      return "public_render";
    case "diff":
      return "diff";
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

function nodeText(node: CanonicalNode): string {
  return textFromChildren(node.children ?? [], node.text ?? "");
}

function nodePlainText(node: CanonicalNode): string {
  switch (node.type) {
    case "heading":
    case "paragraph":
    case "quote":
    case "code":
      return nodeText(node).trim();
    case "list":
      return (node.children ?? []).map((child) => nodeText(child).trim()).filter(Boolean).join(" ");
    case "table":
      return (node.children ?? [])
        .map((row) => (row.children ?? []).map((cell) => nodeText(cell).trim()).filter(Boolean).join(" "))
        .filter(Boolean)
        .join(" ");
    case "grid":
    case "gridColumn":
      return (node.children ?? []).map((child) => nodePlainText(child)).filter(Boolean).join(" ");
    case "image":
      return String(node.attrs?.caption ?? node.attrs?.alt ?? "").trim();
    default:
      return Object.values(node.attrs ?? {})
        .map((item) => (typeof item === "string" ? item.trim() : ""))
        .filter(Boolean)
        .join(" ");
  }
}

function isContentNode(type: string): boolean {
  return type !== "text" && type !== "listItem" && type !== "tableRow" && type !== "tableCell" && type !== "gridColumn";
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

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}
