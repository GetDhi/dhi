import type { ExtensionNodeType } from "$lib/api/extensions";
import {
  buildEmbedRenderPayload,
  normalizeEmbedAttrs,
  supportedEmbedProviderLabel,
} from "./embed-providers";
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
  highlight?: string;
  color?: string;
  backgroundColor?: string;
  fontFamily?: string;
  fontSize?: string;
  lineHeight?: string;
  subscript?: boolean;
  superscript?: boolean;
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
      return `<p${renderBlockAttrs(node, attrs)}>${renderInlineChildren(node.children ?? [], node.text ?? "")}</p>`;
    case "heading": {
      const level = Math.min(6, Math.max(1, Number(attrs.level) || 2));
      return `<h${level}${renderBlockAttrs(node, attrs)}>${renderInlineChildren(node.children ?? [], node.text ?? "")}</h${level}>`;
    }
    case "quote": {
      const text = `<p>${renderInlineChildren(node.children ?? [], node.text ?? "")}</p>`;
      const citation = String(attrs.citation ?? "").trim();
      return `<blockquote${renderBlockAttrs(node, attrs)}>${text}${citation ? `<footer>${escapeHtml(citation)}</footer>` : ""}</blockquote>`;
    }
    case "code":
      return `<pre${renderBlockAttrs(node, attrs)}><code>${escapeHtml(nodeText(node))}</code></pre>`;
    case "list": {
      const style = String(attrs.style ?? "unordered");
      const items = (node.children ?? []).filter((child) => child.type === "listItem");
      if (style === "checklist") {
        const listItems = items
          .map((item) => {
            const checked = Boolean(item.attrs?.checked);
            const isChecked = checked ? "true" : "false";
            const checkedAttr = checked ? " checked" : "";
            const readonlyAttr = surface === "editor" ? "" : ' disabled tabindex="-1"';
            return `<li data-type="taskItem" data-checked="${isChecked}"><label contenteditable="false"><input type="checkbox"${checkedAttr}${readonlyAttr}><span></span></label><div>${renderListItemChildren(item, customNodes, surface)}</div></li>`;
          })
          .join("");
        return `<ul data-type="taskList">${listItems}</ul>`;
      }
      const tag = style === "ordered" ? "ol" : "ul";
      const listItems = items.map((item) => `<li>${renderListItemChildren(item, customNodes, surface)}</li>`).join("");
      return `<${tag}${renderBlockAttrs(node, attrs)}>${listItems}</${tag}>`;
    }
    case "divider":
      return `<hr${renderBlockAttrs(node, attrs)}>`;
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
      return `<table${renderBlockAttrs(node, attrs)}>${thead}${tbody}</table>`;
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
      return `<section class="dhi-block dhi-block-grid" data-block-type="grid" data-grid-columns="${normalizedColumns.length}"${renderBlockAttrs(node, attrs)}>${renderedColumns}</section>`;
    }
    case "image": {
      const assetId = String(attrs.asset_id ?? "").trim();
      const caption = String(attrs.caption ?? "").trim();
      const image = `<img src="/uploads/${escapeHtml(assetId)}" data-asset-id="${escapeHtml(assetId)}" alt="${escapeHtml(String(attrs.alt ?? ""))}">`;
      return `<figure${renderBlockAttrs(node, attrs)}>${image}${caption ? `<figcaption>${escapeHtml(caption)}</figcaption>` : ""}</figure>`;
    }
    case "audio": {
      const src = String(attrs.src ?? "").trim() || (String(attrs.asset_id ?? "").trim() ? `/uploads/${String(attrs.asset_id ?? "").trim()}` : "");
      const assetId = String(attrs.asset_id ?? "").trim();
      const contentType = String(attrs.content_type ?? "").trim();
      const sizeBytes = Number(attrs.size_bytes ?? 0);
      const label = String(attrs.label ?? "").trim();
      const controls = attrs.controls !== false ? ' controls=""' : "";
      const autoplay = attrs.autoplay ? ' autoplay=""' : "";
      const loop = attrs.loop ? ' loop=""' : "";
      const muted = attrs.muted ? ' muted=""' : "";
      const preload = String(attrs.preload ?? "metadata").trim();
      return `<div class="dhi-audio-embed" data-audio-player=""${renderBlockAttrs(node, attrs)} data-asset-id="${escapeHtml(assetId)}" data-content-type="${escapeHtml(contentType)}" data-size-bytes="${escapeHtml(String(sizeBytes || 0))}" data-label="${escapeHtml(label)}"><audio class="dhi-audio-embed__player" src="${escapeHtml(src)}"${controls}${autoplay}${loop}${muted}${preload ? ` preload="${escapeHtml(preload)}"` : ""}></audio>${label ? `<p class="dhi-audio-embed__label">${escapeHtml(label)}</p>` : ""}</div>`;
    }
    case "file": {
      const label = String(attrs.label ?? "").trim() || "Download file";
      const assetId = String(attrs.asset_id ?? "").trim();
      const href = String(attrs.href ?? "").trim() || (assetId ? `/uploads/${assetId}` : "");
      const contentType = String(attrs.content_type ?? "").trim();
      const sizeBytes = Number(attrs.size_bytes ?? 0);
      const meta = [contentType, sizeBytes > 0 ? formatAttachmentBytes(sizeBytes) : ""].filter(Boolean).join(" • ");
      return `<div class="dhi-file-attachment" data-block-type="file"${renderBlockAttrs(node, attrs)} data-asset-id="${escapeHtml(assetId)}" data-file-label="${escapeHtml(label)}" data-file-content-type="${escapeHtml(contentType)}" data-file-size-bytes="${escapeHtml(String(sizeBytes || 0))}"><a data-file-link="true" class="dhi-file-attachment__link" href="${escapeHtml(href)}" download>${escapeHtml(label)}</a>${meta ? `<p class="dhi-file-attachment__meta">${escapeHtml(meta)}</p>` : ""}</div>`;
    }
    case "embed": {
      const normalized = normalizeEmbedAttrs(attrs);
      const providerLabel = normalized
        ? supportedEmbedProviderLabel(normalized.provider)
        : supportedEmbedProviderLabel("codepen");
      const payload = normalized ? buildEmbedRenderPayload(normalized) : null;
      const title = escapeHtml(payload?.title || String(attrs.title ?? providerLabel));
      const frameStyle = `height:${Math.max(240, Number(payload?.height || attrs.height || 420))}px`;
      const frameAttrs = [
        `class="dhi-embed__frame"`,
        `title="${title}"`,
        `loading="lazy"`,
        `referrerpolicy="no-referrer-when-downgrade"`,
        `style="${escapeHtml(frameStyle)}"`,
        payload?.src ? `src="${escapeHtml(payload.src)}"` : "",
        payload?.srcdoc ? `srcdoc="${escapeHtml(payload.srcdoc)}"` : "",
        payload?.allow ? `allow="${escapeHtml(payload.allow)}"` : "",
        payload?.sandbox ? `sandbox="${escapeHtml(payload.sandbox)}"` : "",
        payload?.allow ? `allowfullscreen="true"` : "",
      ]
        .filter(Boolean)
        .join(" ");
      return `<div class="dhi-embed" data-block-type="embed"${renderBlockAttrs(node, attrs)} data-embed-provider="${escapeHtml(String(attrs.provider ?? normalized?.provider ?? "codepen"))}" data-embed-url="${escapeHtml(String(attrs.url ?? normalized?.url ?? ""))}" data-embed-title="${title}" data-embed-height="${escapeHtml(String(payload?.height || attrs.height || 420))}"><div class="dhi-embed__header"><span class="dhi-embed__provider">${escapeHtml(providerLabel)}</span><span class="dhi-embed__url">${escapeHtml(String(attrs.url ?? normalized?.url ?? ""))}</span></div><iframe ${frameAttrs}></iframe></div>`;
    }
    case "details": {
      const summary = (node.children ?? []).find((child) => child.type === "detailsSummary");
      const content = (node.children ?? []).find((child) => child.type === "detailsContent");
      const open = Boolean(attrs.open);
      const openAttr = open ? ' open=""' : "";
      return `<details${renderBlockAttrs(node, attrs)}${openAttr}><summary>${renderInlineChildren(summary?.children ?? [], summary?.text ?? "")}</summary><div data-type="detailsContent">${renderDocumentNodes(content?.children ?? [], customNodes, surface)}</div></details>`;
    }
    case "mermaid": {
      const code = String(attrs.code ?? "").trim();
      const title = String(attrs.title ?? "Mermaid diagram").trim() || "Mermaid diagram";
      return `<div class="dhi-mermaid" data-block-type="mermaid"${renderBlockAttrs(node, attrs)} data-mermaid-code="${escapeHtml(code)}" data-mermaid-title="${escapeHtml(title)}"><div class="dhi-mermaid__header">${escapeHtml(title)}</div><div class="dhi-mermaid__preview" data-mermaid-render="true"><pre class="dhi-mermaid__code" data-mermaid-source="true"><code>${escapeHtml(code)}</code></pre></div></div>`;
    }
    case "blockMath":
      return `<div data-type="block-math"${renderBlockAttrs(node, attrs)} data-latex="${escapeHtml(String(attrs.latex ?? ""))}">${escapeHtml(String(attrs.latex ?? ""))}</div>`;
    case "youtube": {
      const width = Number(attrs.width) || 640;
      const height = Number(attrs.height) || 480;
      const start = Number(attrs.start) || 0;
      const src = String(attrs.src ?? "").trim();
      const sourceUrl = String(attrs.sourceUrl ?? src).trim();
      return `<div data-youtube-video${renderBlockAttrs(node, attrs)}><iframe src="${escapeHtml(src)}" data-source-url="${escapeHtml(sourceUrl)}" width="${width}" height="${height}" data-start="${start}" allowfullscreen="true"></iframe></div>`;
    }
    case "twitch": {
      const width = Number(attrs.width) || 640;
      const height = Number(attrs.height) || 480;
      const src = String(attrs.src ?? "").trim();
      const sourceUrl = String(attrs.sourceUrl ?? src).trim();
      const autoplay = attrs.autoplay ? "true" : "false";
      const muted = attrs.muted ? "true" : "false";
      const time = String(attrs.time ?? "").trim();
      return `<div data-twitch-video${renderBlockAttrs(node, attrs)}><iframe src="${escapeHtml(src)}" data-source-url="${escapeHtml(sourceUrl)}" width="${width}" height="${height}" data-autoplay="${autoplay}" data-muted="${muted}"${time ? ` data-time="${escapeHtml(time)}"` : ""} allowfullscreen="true"></iframe></div>`;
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

function renderBlockAttrs(node: CanonicalNode, attrs: Record<string, unknown>) {
  const parts: string[] = [];
  const id = String(node.id ?? "").trim();
  if (id) {
    parts.push(` id="${escapeHtml(id)}"`);
  }
  const textAlign = String(attrs.textAlign ?? attrs.text_align ?? "").trim();
  if (textAlign) {
    parts.push(` style="text-align:${escapeHtml(textAlign)}"`);
  }
  return parts.join("");
}

function htmlRootToDocumentNodes(root: ParentNode, customNodes: ExtensionNodeType[] = []): CanonicalNode[] {
  const nodes: CanonicalNode[] = [];

  for (const child of Array.from(root.children)) {
    const tag = child.tagName.toLowerCase();

    if (/^h[1-6]$/.test(tag)) {
      nodes.push({
        id: child.id || undefined,
        type: "heading",
        attrs: {
          level: Number(tag.slice(1)),
          textAlign: child instanceof HTMLElement ? child.style.textAlign || undefined : undefined,
        },
        children: parseInlineChildren(child),
      });
      continue;
    }

    if (tag === "blockquote") {
      nodes.push({
        id: child.id || undefined,
        type: "quote",
        attrs: {
          citation: child.querySelector("footer")?.textContent ?? "",
          textAlign: child instanceof HTMLElement ? child.style.textAlign || undefined : undefined,
        },
        children: parseInlineChildren(child.querySelector("p") ?? child),
      });
      continue;
    }

    if (tag === "pre") {
      const code = child.querySelector("code");
      nodes.push({
        id: child.id || undefined,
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
          id: child.id || undefined,
          type: "list",
          attrs: { style: checklist ? "checklist" : tag === "ol" ? "ordered" : "unordered" },
          children: items,
        });
      }
      continue;
    }

    if (tag === "hr") {
      nodes.push({ id: child.id || undefined, type: "divider" });
      continue;
    }

    if (tag === "section" && child.getAttribute("data-block-type") === "grid") {
      const columns = [...child.querySelectorAll(":scope > [data-grid-column]")];
      nodes.push({
        id: child.id || undefined,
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
          id: child.id || undefined,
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
          id: child.id || undefined,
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

    if (tag === "div" && child.getAttribute("data-block-type") === "file") {
      const link = child.querySelector("a[data-file-link]");
      if (link) {
        nodes.push({
          id: child.id || undefined,
          type: "file",
          attrs: {
            asset_id: child.getAttribute("data-asset-id") ?? "",
            label: child.getAttribute("data-file-label") || link.textContent?.trim() || "",
            content_type: child.getAttribute("data-file-content-type") ?? "",
            size_bytes: Number(child.getAttribute("data-file-size-bytes") ?? 0),
          },
        });
      }
      continue;
    }

    if (tag === "div" && child.getAttribute("data-block-type") === "embed") {
      nodes.push({
        id: child.id || undefined,
        type: "embed",
        attrs: {
          provider: child.getAttribute("data-embed-provider") ?? "",
          url: child.getAttribute("data-embed-url") ?? "",
          title: child.getAttribute("data-embed-title") ?? "",
          height: Number(child.getAttribute("data-embed-height") ?? 420),
        },
      });
      continue;
    }

    if ((tag === "div" && child.getAttribute("data-audio-player") !== null) || tag === "audio") {
      const audio = tag === "audio" ? child : child.querySelector("audio");
      if (audio) {
        const wrapper = tag === "audio" ? child : child;
        nodes.push({
          id: wrapper.id || undefined,
          type: "audio",
          attrs: {
            src: audio.getAttribute("src") ?? "",
            asset_id: wrapper.getAttribute("data-asset-id") ?? audio.getAttribute("data-asset-id") ?? "",
            content_type: wrapper.getAttribute("data-content-type") ?? "",
            size_bytes: Number(wrapper.getAttribute("data-size-bytes") ?? 0),
            label: wrapper.getAttribute("data-label") ?? wrapper.querySelector(".dhi-audio-embed__label")?.textContent?.trim() ?? "",
            controls: audio.hasAttribute("controls"),
            autoplay: audio.hasAttribute("autoplay"),
            loop: audio.hasAttribute("loop"),
            muted: audio.hasAttribute("muted"),
            preload: audio.getAttribute("preload") ?? "metadata",
          },
        });
      }
      continue;
    }

    if (tag === "details") {
      const summary = child.querySelector(":scope > summary");
      const content = child.querySelector(':scope > div[data-type="detailsContent"]');
      if (summary) {
        nodes.push({
          id: child.id || undefined,
          type: "details",
          attrs: { open: child.hasAttribute("open") },
          children: [
            {
              type: "detailsSummary",
              children: parseInlineChildren(summary),
            },
            {
              type: "detailsContent",
              children: htmlRootToDocumentNodes(content ?? child, customNodes),
            },
          ],
        });
      }
      continue;
    }

    if (tag === "div" && child.getAttribute("data-block-type") === "mermaid") {
      const code =
        child.getAttribute("data-mermaid-code") ??
        child.querySelector("[data-mermaid-source] code")?.textContent ??
        "";
      nodes.push({
        id: child.id || undefined,
        type: "mermaid",
        attrs: {
          code,
          title: child.getAttribute("data-mermaid-title") ?? "Mermaid diagram",
        },
      });
      continue;
    }

    if (tag === "div" && child.getAttribute("data-youtube-video") !== null) {
      const iframe = child.querySelector("iframe");
      if (iframe) {
        nodes.push({
          id: child.id || undefined,
          type: "youtube",
          attrs: {
            src: iframe.getAttribute("src") ?? "",
            sourceUrl: iframe.getAttribute("data-source-url") ?? iframe.getAttribute("src") ?? "",
            width: Number(iframe.getAttribute("width") ?? 640),
            height: Number(iframe.getAttribute("height") ?? 480),
            start: Number(iframe.getAttribute("data-start") ?? 0),
          },
        });
      }
      continue;
    }

    if (tag === "div" && child.getAttribute("data-twitch-video") !== null) {
      const iframe = child.querySelector("iframe");
      if (iframe) {
        nodes.push({
          id: child.id || undefined,
          type: "twitch",
          attrs: {
            src: iframe.getAttribute("src") ?? "",
            sourceUrl: iframe.getAttribute("data-source-url") ?? iframe.getAttribute("src") ?? "",
            width: Number(iframe.getAttribute("width") ?? 640),
            height: Number(iframe.getAttribute("height") ?? 480),
            autoplay: iframe.getAttribute("data-autoplay") === "true",
            muted: iframe.getAttribute("data-muted") === "true",
            time: iframe.getAttribute("data-time") ?? "",
          },
        });
      }
      continue;
    }

    if (tag === "div" && child.getAttribute("data-type") === "block-math") {
      nodes.push({
        id: child.id || undefined,
        type: "blockMath",
        attrs: {
          latex: child.getAttribute("data-latex") ?? "",
        },
      });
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
      const element = child instanceof HTMLElement ? child : null;
      nodes.push({
        id: child.id || undefined,
        type: "paragraph",
        attrs: { textAlign: element?.style.textAlign || undefined },
        children: parseInlineChildren(child),
      });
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
    case "details":
    case "detailsContent":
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
    case "audio":
      return String(node.attrs?.label ?? node.attrs?.src ?? "").trim();
    case "file":
      return String(node.attrs?.label ?? "").trim();
    case "embed":
      return String(node.attrs?.url ?? "").trim();
    case "mermaid":
      return String(node.attrs?.title ?? "Mermaid diagram").trim();
    case "youtube":
    case "twitch":
      return String(node.attrs?.src ?? "").trim();
    case "blockMath":
    case "inlineMath":
      return String(node.attrs?.latex ?? "").trim();
    default:
      return Object.values(node.attrs ?? {})
        .map((item) => (typeof item === "string" ? item.trim() : ""))
        .filter(Boolean)
        .join(" ");
  }
}

function isContentNode(type: string): boolean {
  return !["text", "listItem", "tableRow", "tableCell", "gridColumn", "detailsSummary"].includes(type);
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
  if (node.type === "inlineMath") {
    return `<span data-type="inline-math" data-latex="${escapeHtml(String(node.attrs?.latex ?? ""))}">${escapeHtml(String(node.attrs?.latex ?? ""))}</span>`;
  }
  if (node.type === "mention") {
    const char = String(node.attrs?.mentionSuggestionChar ?? "@");
    const label = String(node.attrs?.label ?? node.attrs?.id ?? "").trim();
    const id = String(node.attrs?.id ?? "").trim();
    return `<span class="dhi-mention" data-type="mention" data-id="${escapeHtml(id)}" data-label="${escapeHtml(label)}" data-mention-suggestion-char="${escapeHtml(char)}">${escapeHtml(`${char}${label || id}`)}</span>`;
  }
  if (node.type === "emoji") {
    const name = String(node.attrs?.name ?? "").trim();
    const emoji = String(node.attrs?.emoji ?? "").trim() || `:${name}:`;
    return `<span class="dhi-emoji" data-type="emoji" data-name="${escapeHtml(name)}">${escapeHtml(emoji)}</span>`;
  }
  if (node.type !== "text") {
    return escapeHtml(nodeText(node));
  }
  let content = escapeHtml(node.text ?? "");
  const attrs = (node.attrs ?? {}) as InlineTextAttrs;
  if (attrs.subscript) content = `<sub>${content}</sub>`;
  if (attrs.superscript) content = `<sup>${content}</sup>`;
  if (attrs.code) content = `<code>${content}</code>`;
  if (attrs.bold) content = `<strong>${content}</strong>`;
  if (attrs.italic) content = `<em>${content}</em>`;
  if (attrs.underline) content = `<u>${content}</u>`;
  if (attrs.strike) content = `<s>${content}</s>`;
  if (attrs.highlight) {
    content = `<mark${attrs.highlight ? ` style="background-color:${escapeHtml(String(attrs.highlight))}"` : ""}>${content}</mark>`;
  }
  if (attrs.color || attrs.backgroundColor || attrs.fontFamily || attrs.fontSize || attrs.lineHeight) {
    const styles = [
      attrs.color ? `color:${escapeHtml(String(attrs.color))}` : "",
      attrs.backgroundColor ? `background-color:${escapeHtml(String(attrs.backgroundColor))}` : "",
      attrs.fontFamily ? `font-family:${escapeHtml(String(attrs.fontFamily))}` : "",
      attrs.fontSize ? `font-size:${escapeHtml(String(attrs.fontSize))}` : "",
      attrs.lineHeight ? `line-height:${escapeHtml(String(attrs.lineHeight))}` : "",
    ].filter(Boolean).join(";");
    content = `<span style="${styles}">${content}</span>`;
  }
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
    if (tag === "sub") nextAttrs.subscript = true;
    if (tag === "sup") nextAttrs.superscript = true;
    if (tag === "code") nextAttrs.code = true;
    if (tag === "mark") {
      nextAttrs.highlight = child.style.backgroundColor || child.getAttribute("data-color") || "#fef08a";
    }
    if (tag === "a") {
      const href = child.getAttribute("href")?.trim();
      if (href) nextAttrs.href = href;
    }
    if (tag === "span" && child.getAttribute("data-type") === "inline-math") {
      out.push({
        type: "inlineMath",
        attrs: { latex: child.getAttribute("data-latex") ?? "" },
      });
      continue;
    }
    if (tag === "span" && child.getAttribute("data-type") === "mention") {
      out.push({
        type: "mention",
        attrs: {
          id: child.getAttribute("data-id") ?? "",
          label: child.getAttribute("data-label") ?? (child.textContent?.trim().replace(/^[@#]/, "") || ""),
          mentionSuggestionChar: child.getAttribute("data-mention-suggestion-char") ?? "@",
        },
      });
      continue;
    }
    if (tag === "span" && child.getAttribute("data-type") === "emoji") {
      out.push({
        type: "emoji",
        attrs: {
          name: child.getAttribute("data-name") ?? "",
          emoji: child.textContent?.trim() ?? "",
        },
      });
      continue;
    }
    if (child.style.color) nextAttrs.color = child.style.color;
    if (child.style.backgroundColor) nextAttrs.backgroundColor = child.style.backgroundColor;
    if (child.style.fontFamily) nextAttrs.fontFamily = child.style.fontFamily;
    if (child.style.fontSize) nextAttrs.fontSize = child.style.fontSize;
    if (child.style.lineHeight) nextAttrs.lineHeight = child.style.lineHeight;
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
    .map((child) =>
      child.type === "text"
        ? child.text ?? ""
        : child.type === "inlineMath"
          ? String(child.attrs?.latex ?? "")
          : child.type === "mention"
            ? `${String(child.attrs?.mentionSuggestionChar ?? "@")}${String(child.attrs?.label ?? child.attrs?.id ?? "")}`
            : child.type === "emoji"
              ? String(child.attrs?.emoji ?? child.text ?? `:${String(child.attrs?.name ?? "")}:`)
          : textFromChildren(child.children ?? [], child.text ?? "")
    )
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

function formatAttachmentBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
