import type { ExtensionNodeType } from "$lib/api/extensions";
import {
  extensionNodeSupportInfo,
  extensionNodeSupportMode,
  parseExtensionNodeElement,
  renderExtensionNodePlaceholderHtml,
  renderExtensionNodeHtml,
} from "./extension-nodes";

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

type InlineTextAttrs = {
  bold?: boolean;
  italic?: boolean;
  underline?: boolean;
  strike?: boolean;
  code?: boolean;
  href?: string;
};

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
  customNodes: ExtensionNodeType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  return renderDocumentNodes(normalizeDocumentValue(value).children, customNodes, surface);
}

export function editorHtmlToDocument(html: string, customNodes: ExtensionNodeType[] = []): CanonicalDocument {
  const doc = new DOMParser().parseFromString(html || "", "text/html");
  return {
    version: 1,
    type: "doc",
    children: htmlRootToDocumentNodes(doc.body, customNodes),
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
  customNodes: ExtensionNodeType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  return nodes.map((node) => renderDocumentNode(node, customNodes, surface)).join("");
}

function renderDocumentNode(
  node: CanonicalNode,
  customNodes: ExtensionNodeType[] = [],
  surface: DocumentRenderSurface = "editor",
): string {
  const attrs = node.attrs ?? {};

  switch (node.type) {
    case "paragraph":
      return `<p>${renderInlineChildren(node.children ?? [], node.text ?? "")}</p>`;
    case "heading": {
      const level = Math.min(6, Math.max(1, Number(attrs.level) || 2));
      return `<h${level}>${renderInlineChildren(node.children ?? [], node.text ?? "")}</h${level}>`;
    }
    case "quote": {
      const text = `<p>${renderInlineChildren(node.children ?? [], node.text ?? "")}</p>`;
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
            return `<li data-type="taskItem" data-checked="${isChecked}"><label contenteditable="false"><input type="checkbox"${checkedAttr}><span></span></label><div>${renderListItemChildren(item, customNodes, surface)}</div></li>`;
          })
          .join("");
        return `<ul data-type="taskList">${listItems}</ul>`;
      }
      const tag = style === "ordered" ? "ol" : "ul";
      const listItems = items.map((item) => `<li>${renderListItemChildren(item, customNodes, surface)}</li>`).join("");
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
            .map((cell) => `<th>${renderTableCellChildren(cell, customNodes, surface)}</th>`)
            .join("")}</tr></thead>`
        : "";
      const tbody = `<tbody>${bodyRows
        .map((row) => `<tr>${(row.children ?? [])
          .filter((cell) => cell.type === "tableCell")
          .map((cell) => `<td>${renderTableCellChildren(cell, customNodes, surface)}</td>`)
          .join("")}</tr>`)
        .join("")}</tbody>`;
      return `<table>${thead}${tbody}</table>`;
    }
    case "grid": {
      const columns = (node.children ?? []).filter((child) => child.type === "gridColumn");
      const normalizedColumns = columns.length >= 2 ? columns : [{ type: "gridColumn", children: [] }, { type: "gridColumn", children: [] }];
      const renderedColumns = normalizedColumns
        .map((column, index) => {
          const content = renderDocumentNodes(column.children ?? [], customNodes, surface);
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
      const support = extensionNodeSupportInfo(node.type, customNodes);
      const data = { ...(attrs ?? {}), ...(nodeText(node).trim() ? { text: nodeText(node) } : {}) };
      if (support.definition || support.style) {
        const supportMode = support.definition
          ? extensionNodeSupportMode(support.definition, documentSurfaceToSupportKey(surface))
          : "native";
        if (supportMode === "native") {
          return renderExtensionNodeHtml(node.type, data, customNodes) ?? "";
        }
        return renderExtensionNodePlaceholderHtml(node.type, data, customNodes);
      }
      return renderExtensionNodePlaceholderHtml(node.type, data, customNodes);
    }
  }
}

function htmlRootToDocumentNodes(root: ParentNode, customNodes: ExtensionNodeType[] = []): CanonicalNode[] {
  const nodes: CanonicalNode[] = [];

  for (const child of Array.from(root.children)) {
    const tag = child.tagName.toLowerCase();

    if (/^h[1-6]$/.test(tag)) {
      nodes.push({
        type: "heading",
        attrs: { level: Number(tag.slice(1)) },
        children: parseInlineChildren(child),
      });
      continue;
    }

    if (tag === "blockquote") {
      nodes.push({
        type: "quote",
        attrs: {
          citation: child.querySelector("footer")?.textContent ?? "",
        },
        children: parseInlineChildren(child.querySelector("p") ?? child),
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
          const contentRoot = checklist
            ? item.querySelector(":scope > div") ?? item
            : item;
          const children = htmlRootToDocumentNodes(contentRoot, customNodes);
          if (!children.length) return null;
          return {
            id: `item-${index + 1}`,
            type: "listItem",
            attrs: checklist ? { checked: item.getAttribute("data-checked") === "true" } : undefined,
            children,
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
          children: htmlRootToDocumentNodes(column, customNodes),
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
          children: htmlRootToDocumentNodes(cell, customNodes),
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
            children: htmlRootToDocumentNodes(cell, customNodes),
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

    const extensionNode = parseExtensionNodeElement(child);
    if (extensionNode) {
      nodes.push({
        type: extensionNode.type,
        attrs: extensionNode.data,
      });
      continue;
    }

    if (tag === "p") {
      nodes.push({ type: "paragraph", children: parseInlineChildren(child) });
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
      return (node.children ?? []).map((child) => nodePlainText(child)).filter(Boolean).join(" ");
    case "listItem":
      return (node.children ?? []).map((child) => nodePlainText(child)).filter(Boolean).join(" ");
    case "table":
      return (node.children ?? [])
        .map((row) => (row.children ?? []).map((cell) => nodePlainText(cell)).filter(Boolean).join(" "))
        .filter(Boolean)
        .join(" ");
    case "tableRow":
    case "tableCell":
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

function textNodeWithAttrs(text: string, attrs?: InlineTextAttrs): CanonicalNode | null {
  if (!text) return null;
  const normalizedText = text.replace(/\u00a0/g, " ");
  return {
    type: "text",
    text: normalizedText,
    attrs: attrs && Object.keys(attrs).length > 0 ? attrs : undefined,
  };
}

function renderInlineChildren(children: CanonicalNode[], fallback = ""): string {
  const inlineChildren = children.length
    ? children
    : fallback
      ? [textNode(fallback)]
      : [];
  return inlineChildren.map((child) => renderInlineNode(child)).join("");
}

function renderInlineNode(node: CanonicalNode): string {
  if (node.type !== "text") {
    return escapeHtml(nodeText(node));
  }
  let content = escapeHtml(node.text ?? "");
  const attrs = (node.attrs ?? {}) as InlineTextAttrs;
  if (attrs.code) content = `<code>${content}</code>`;
  if (attrs.bold) content = `<strong>${content}</strong>`;
  if (attrs.italic) content = `<em>${content}</em>`;
  if (attrs.underline) content = `<u>${content}</u>`;
  if (attrs.strike) content = `<s>${content}</s>`;
  if (attrs.href) content = `<a href="${escapeHtml(String(attrs.href))}">${content}</a>`;
  return content;
}

function renderListItemChildren(
  node: CanonicalNode,
  customNodes: ExtensionNodeType[],
  surface: DocumentRenderSurface,
): string {
  return renderBlockContainerChildren(node.children ?? [], customNodes, surface);
}

function renderTableCellChildren(
  node: CanonicalNode,
  customNodes: ExtensionNodeType[],
  surface: DocumentRenderSurface,
): string {
  return renderBlockContainerChildren(node.children ?? [], customNodes, surface);
}

function renderBlockContainerChildren(
  children: CanonicalNode[],
  customNodes: ExtensionNodeType[],
  surface: DocumentRenderSurface,
): string {
  if (!children.length) return "<p></p>";
  const content = renderDocumentNodes(children, customNodes, surface);
  return content.trim() ? content : "<p></p>";
}

function parseInlineChildren(root: ParentNode, inheritedAttrs: InlineTextAttrs = {}): CanonicalNode[] {
  const out: CanonicalNode[] = [];
  const pushText = (text: string, attrs: InlineTextAttrs) => {
    const next = textNodeWithAttrs(text, attrs);
    if (!next) return;
    const previous = out.at(-1);
    if (
      previous?.type === "text" &&
      JSON.stringify(previous.attrs ?? {}) === JSON.stringify(next.attrs ?? {})
    ) {
      previous.text = `${previous.text ?? ""}${next.text ?? ""}`;
      return;
    }
    out.push(next);
  };

  for (const child of Array.from(root.childNodes)) {
    if (child.nodeType === Node.TEXT_NODE) {
      pushText(child.textContent ?? "", inheritedAttrs);
      continue;
    }
    if (!(child instanceof HTMLElement)) continue;
    const tag = child.tagName.toLowerCase();
    if (tag === "br") {
      pushText("\n", inheritedAttrs);
      continue;
    }
    const nextAttrs: InlineTextAttrs = { ...inheritedAttrs };
    if (tag === "strong" || tag === "b") nextAttrs.bold = true;
    if (tag === "em" || tag === "i") nextAttrs.italic = true;
    if (tag === "u") nextAttrs.underline = true;
    if (tag === "s" || tag === "strike" || tag === "del") nextAttrs.strike = true;
    if (tag === "code") nextAttrs.code = true;
    if (tag === "a") {
      const href = child.getAttribute("href")?.trim();
      if (href) nextAttrs.href = href;
    }
    const nested = parseInlineChildren(child, nextAttrs);
    if (nested.length) {
      out.push(...nested);
      continue;
    }
    pushText(child.textContent ?? "", nextAttrs);
  }

  return out.length ? out : [textNode("")];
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
