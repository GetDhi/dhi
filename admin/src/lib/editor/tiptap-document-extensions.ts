import { Node, mergeAttributes } from "@tiptap/core";
import type { JSONContent } from "@tiptap/core";
import Image from "@tiptap/extension-image";
import { TextSelection } from "@tiptap/pm/state";
import {
  buildEmbedRenderPayload,
  normalizeEmbedAttrs,
  supportedEmbedProviderLabel,
} from "$lib/editor/embed-providers";
import {
  extensionPlaceholderDescription,
  type ExtensionNodeSupportLevel,
} from "$lib/editor/extension-nodes";
import { renderMermaidCode } from "$lib/editor/mermaid-preview";

export type ExtensionEditorNodeType =
  | "extensionCallout"
  | "extensionButton"
  | "extensionPlaceholder";

export const AttachmentFileNode = Node.create({
  name: "file",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      assetId: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-asset-id") || "",
        renderHTML: (attributes) =>
          attributes.assetId ? { "data-asset-id": String(attributes.assetId) } : {},
      },
      href: {
        default: "",
        parseHTML: (element) => element.querySelector("a[data-file-link]")?.getAttribute("href") || "",
      },
      label: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-file-label") || element.querySelector("a[data-file-link]")?.textContent?.trim() || "",
        renderHTML: (attributes) =>
          attributes.label ? { "data-file-label": String(attributes.label) } : {},
      },
      contentType: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-file-content-type") || "",
        renderHTML: (attributes) =>
          attributes.contentType ? { "data-file-content-type": String(attributes.contentType) } : {},
      },
      sizeBytes: {
        default: 0,
        parseHTML: (element) => Number(element.getAttribute("data-file-size-bytes") || 0),
        renderHTML: (attributes) =>
          attributes.sizeBytes ? { "data-file-size-bytes": String(attributes.sizeBytes) } : {},
      },
    };
  },
  parseHTML() {
    return [{ tag: 'div[data-block-type="file"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    const contentType = String(node.attrs.contentType || "").trim();
    const sizeBytes = Number(node.attrs.sizeBytes || 0);
    const meta: string[] = [];
    if (contentType) meta.push(contentType);
    if (sizeBytes > 0) meta.push(formatAttachmentBytes(sizeBytes));
    return [
      "div",
      mergeAttributes(
        {
          class: "dhi-file-attachment",
          "data-block-type": "file",
        },
        HTMLAttributes,
      ),
      [
        "a",
        {
          "data-file-link": "true",
          class: "dhi-file-attachment__link",
          href: String(node.attrs.href || ""),
          download: "",
        },
        String(node.attrs.label || "Download file"),
      ],
      meta.length
        ? ["p", { class: "dhi-file-attachment__meta" }, meta.join(" • ")]
        : ["p", { class: "dhi-file-attachment__meta" }, ""],
    ];
  },
});

export const EmbedNode = Node.create({
  name: "embed",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      provider: {
        default: "codepen",
        parseHTML: (element) => element.getAttribute("data-embed-provider") || "codepen",
        renderHTML: (attributes) =>
          attributes.provider ? { "data-embed-provider": String(attributes.provider) } : {},
      },
      url: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-embed-url") || "",
        renderHTML: (attributes) =>
          attributes.url ? { "data-embed-url": String(attributes.url) } : {},
      },
      title: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-embed-title") || "",
        renderHTML: (attributes) =>
          attributes.title ? { "data-embed-title": String(attributes.title) } : {},
      },
      height: {
        default: 420,
        parseHTML: (element) => Number(element.getAttribute("data-embed-height") || 420),
        renderHTML: (attributes) =>
          attributes.height ? { "data-embed-height": String(attributes.height) } : {},
      },
    };
  },
  parseHTML() {
    return [{ tag: 'div[data-block-type="embed"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    const normalized = normalizeEmbedAttrs(node.attrs);
    const providerLabel = normalized
      ? supportedEmbedProviderLabel(normalized.provider)
      : supportedEmbedProviderLabel("codepen");
    const payload = normalized ? buildEmbedRenderPayload(normalized) : null;
    const iframeAttrs = payload
      ? mergeAttributes(
        {
          class: "dhi-embed__frame",
          title: payload.title || providerLabel,
          loading: "lazy",
          referrerpolicy: "no-referrer-when-downgrade",
          style: `height:${Math.max(240, Number(payload.height || 420))}px`,
        },
        payload.src ? { src: payload.src } : {},
        payload.srcdoc ? { srcdoc: payload.srcdoc } : {},
        payload.allow ? { allow: payload.allow } : {},
        payload.sandbox ? { sandbox: payload.sandbox } : {},
        payload.allow ? { allowfullscreen: "true" } : {},
      )
      : {
        class: "dhi-embed__frame",
        title: providerLabel,
        style: `height:${Math.max(240, Number(node.attrs.height || 420))}px`,
      };
    return [
      "div",
      mergeAttributes(
        {
          class: "dhi-embed",
          "data-block-type": "embed",
        },
        HTMLAttributes,
      ),
      [
        "div",
        { class: "dhi-embed__header" },
        ["span", { class: "dhi-embed__provider" }, providerLabel],
        ["span", { class: "dhi-embed__url" }, String(node.attrs.url || "")],
      ],
      ["iframe", iframeAttrs],
    ];
  },
});

export const MermaidNode = Node.create({
  name: "mermaid",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      code: {
        default: "",
        parseHTML: (element) =>
          element.getAttribute("data-mermaid-code") ||
          element.querySelector("[data-mermaid-source] code")?.textContent ||
          "",
        renderHTML: (attributes) =>
          attributes.code ? { "data-mermaid-code": String(attributes.code) } : {},
      },
      title: {
        default: "Mermaid diagram",
        parseHTML: (element) => element.getAttribute("data-mermaid-title") || "Mermaid diagram",
        renderHTML: (attributes) =>
          attributes.title ? { "data-mermaid-title": String(attributes.title) } : {},
      },
    };
  },
  parseHTML() {
    return [{ tag: 'div[data-block-type="mermaid"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    const code = String(node.attrs.code || "");
    const title = String(node.attrs.title || "Mermaid diagram");
    return [
      "div",
      mergeAttributes(
        {
          class: "dhi-mermaid",
          "data-block-type": "mermaid",
        },
        HTMLAttributes,
      ),
      ["div", { class: "dhi-mermaid__header" }, title],
      [
        "div",
        { class: "dhi-mermaid__preview", "data-mermaid-render": "true" },
        [
          "pre",
          { class: "dhi-mermaid__code", "data-mermaid-source": "true" },
          ["code", {}, code],
        ],
      ],
    ];
  },
  addNodeView() {
    return ({ node }) => {
      const dom = document.createElement("div");
      dom.className = "dhi-mermaid";
      dom.setAttribute("data-block-type", "mermaid");

      const header = document.createElement("div");
      header.className = "dhi-mermaid__header";
      header.textContent = String(node.attrs.title || "Mermaid diagram");

      const preview = document.createElement("div");
      preview.className = "dhi-mermaid__preview";
      preview.setAttribute("data-mermaid-render", "true");

      dom.append(header, preview);

      const render = () =>
        renderMermaidCode(preview, String(node.attrs.code || ""), {
          emptyLabel: "Add Mermaid diagram source.",
        });

      void render();

      return {
        dom,
        update(updatedNode) {
          if (updatedNode.type.name !== "mermaid") return false;
          header.textContent = String(updatedNode.attrs.title || "Mermaid diagram");
          void renderMermaidCode(preview, String(updatedNode.attrs.code || ""), {
            emptyLabel: "Add Mermaid diagram source.",
          });
          return true;
        },
      };
    };
  },
});

function formatAttachmentBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export const CMSImage = Image.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      assetId: {
        default: null,
        parseHTML: (element) => element.getAttribute("data-asset-id"),
        renderHTML: (attributes) =>
          attributes.assetId
            ? { "data-asset-id": attributes.assetId }
            : {},
      },
    };
  },
});

export const GridColumnNode = Node.create({
  name: "gridColumn",
  content: "block+",
  isolating: true,
  defining: true,
  selectable: false,
  addAttributes() {
    return {
      index: {
        default: null,
        parseHTML: (element) => element.getAttribute("data-grid-column"),
        renderHTML: (attributes) =>
          attributes.index !== null && attributes.index !== undefined
            ? { "data-grid-column": String(attributes.index) }
            : {},
      },
    };
  },
  parseHTML() {
    return [{ tag: 'div[data-grid-column]' }];
  },
  renderHTML({ HTMLAttributes }) {
    return [
      "div",
      mergeAttributes(
        {
          class: "dhi-block__grid-column",
        },
        HTMLAttributes,
      ),
      0,
    ];
  },
});

export const GridNode = Node.create({
  name: "grid",
  group: "block",
  content: "gridColumn{2,4}",
  isolating: true,
  defining: true,
  selectable: true,
  draggable: true,
  parseHTML() {
    return [{ tag: 'section[data-block-type="grid"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    return [
      "section",
      mergeAttributes(
        {
          class: "dhi-block dhi-block-grid",
          "data-block-type": "grid",
          "data-grid-columns": String(node.childCount),
        },
        HTMLAttributes,
      ),
      0,
    ];
  },
});

export const ExtensionCalloutNode = Node.create({
  name: "extensionCallout",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      extensionKey: {
        default: "callout",
        parseHTML: (element) => element.getAttribute("data-extension-key") || "callout",
        renderHTML: (attributes) =>
          attributes.extensionKey ? { "data-extension-key": String(attributes.extensionKey) } : {},
      },
      tone: {
        default: "info",
        parseHTML: (element) => element.getAttribute("data-tone") || "info",
        renderHTML: (attributes) => ({ "data-tone": String(attributes.tone || "info") }),
      },
      title: {
        default: "",
        parseHTML: (element) => element.querySelector("strong")?.textContent?.trim() ?? "",
      },
      body: {
        default: "",
        parseHTML: (element) => element.querySelector("p")?.textContent?.trim() ?? element.textContent?.trim() ?? "",
      },
    };
  },
  parseHTML() {
    return [{ tag: 'aside[data-extension-block="callout"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    const title = String(node.attrs.title ?? "").trim();
    const body = String(node.attrs.body ?? "").trim();
    const content: Array<unknown> = [];
    if (title) {
      content.push(["strong", { class: "dhi-callout__title" }, title]);
    }
    content.push(["p", { class: "dhi-callout__body" }, body]);
    return [
      "aside",
      mergeAttributes(
        {
          class: `dhi-callout dhi-callout--${String(node.attrs.tone || "info")}`,
          "data-extension-block": "callout",
        },
        HTMLAttributes,
      ),
      ...content,
    ];
  },
});

export const ExtensionButtonNode = Node.create({
  name: "extensionButton",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      extensionKey: {
        default: "button",
        parseHTML: (element) =>
          element.querySelector("a[data-extension-block='button']")?.getAttribute("data-extension-key") || "button",
        renderHTML: (attributes) =>
          attributes.extensionKey ? { "data-extension-key": String(attributes.extensionKey) } : {},
      },
      label: {
        default: "Learn more",
        parseHTML: (element) =>
          element.querySelector("a[data-extension-block='button']")?.textContent?.trim() ?? "Learn more",
      },
      url: {
        default: "/",
        parseHTML: (element) =>
          element.querySelector("a[data-extension-block='button']")?.getAttribute("href") ?? "/",
      },
      variant: {
        default: "primary",
        parseHTML: (element) =>
          element.querySelector("a[data-extension-block='button']")?.getAttribute("data-variant") ?? "primary",
      },
    };
  },
  parseHTML() {
    return [{ tag: 'p[data-extension-block-wrapper="button"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    return [
      "p",
      { "data-extension-block-wrapper": "button" },
      [
        "a",
        mergeAttributes(
          {
            class: `dhi-button dhi-button--${String(node.attrs.variant || "primary")}`,
            "data-extension-block": "button",
            href: String(node.attrs.url || "/"),
          },
          HTMLAttributes,
        ),
        String(node.attrs.label || "Learn more"),
      ],
    ];
  },
});

export const ExtensionPlaceholderNode = Node.create({
  name: "extensionPlaceholder",
  group: "block",
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes() {
    return {
      extensionKey: {
        default: "extension",
        parseHTML: (element) => element.getAttribute("data-extension-key") || "extension",
        renderHTML: (attributes) =>
          attributes.extensionKey ? { "data-extension-key": String(attributes.extensionKey) } : {},
      },
      supportLevel: {
        default: "unsupported",
        parseHTML: (element) => element.getAttribute("data-extension-support-level") || "unsupported",
        renderHTML: (attributes) => ({ "data-extension-support-level": String(attributes.supportLevel || "unsupported") }),
      },
      label: {
        default: "Extension node",
        parseHTML: (element) => element.getAttribute("data-extension-label") || "Extension node",
        renderHTML: (attributes) => ({ "data-extension-label": String(attributes.label || "Extension node") }),
      },
      description: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-extension-description") || "",
        renderHTML: (attributes) =>
          attributes.description ? { "data-extension-description": String(attributes.description) } : {},
      },
      dataPayload: {
        default: encodeURIComponent("{}"),
        parseHTML: (element) => element.getAttribute("data-extension-data") || encodeURIComponent("{}"),
        renderHTML: (attributes) => ({ "data-extension-data": String(attributes.dataPayload || encodeURIComponent("{}")) }),
      },
    };
  },
  parseHTML() {
    return [{ tag: 'div[data-extension-block-placeholder="true"]' }];
  },
  renderHTML({ HTMLAttributes, node }) {
    const title = String(node.attrs.label || "Extension node");
    const supportLevel = String(node.attrs.supportLevel || "unsupported");
    const description = String(
      node.attrs.description || extensionPlaceholderDescription(supportLevel as ExtensionNodeSupportLevel),
    );
    return [
      "div",
      mergeAttributes(
        {
          class: `dhi-extension-block-placeholder dhi-extension-block-placeholder--${supportLevel}`,
          "data-extension-block-placeholder": "true",
        },
        HTMLAttributes,
      ),
      ["p", { class: "dhi-extension-block-placeholder__eyebrow" }, "Extension node"],
      ["strong", { class: "dhi-extension-block-placeholder__title" }, title],
      ["p", { class: "dhi-extension-block-placeholder__description" }, description],
    ];
  },
});

export function normalizeLegacyGridMarkup(html: string): string {
  if (!html || typeof DOMParser === "undefined") return html;

  const doc = new DOMParser().parseFromString(html, "text/html");
  const legacyGrids = Array.from(doc.body.querySelectorAll('table[data-block-type="grid"]'));
  if (!legacyGrids.length) return html;

  for (const legacyGrid of legacyGrids) {
    const section = doc.createElement("section");
    section.className = "dhi-block dhi-block-grid";
    section.setAttribute("data-block-type", "grid");

    const cells = Array.from(
      legacyGrid.querySelectorAll(":scope > tbody > tr > td, :scope > tr > td"),
    );
    const columns = cells.length >= 2 ? cells : [];
    section.setAttribute("data-grid-columns", String(columns.length || 2));

    if (!columns.length) {
      for (let index = 0; index < 2; index += 1) {
        const column = doc.createElement("div");
        column.className = "dhi-block__grid-column";
        column.setAttribute("data-grid-column", String(index));
        column.innerHTML = "<p></p>";
        section.append(column);
      }
    } else {
      columns.forEach((cell, index) => {
        const column = doc.createElement("div");
        column.className = "dhi-block__grid-column";
        column.setAttribute("data-grid-column", String(index));
        column.innerHTML = cell.innerHTML.trim() ? cell.innerHTML : "<p></p>";
        section.append(column);
      });
    }

    legacyGrid.replaceWith(section);
  }

  return doc.body.innerHTML;
}

export function emptyGridColumn(index: number, text = ""): JSONContent {
  return {
    type: "gridColumn",
    attrs: { index: String(index) },
    content: text
      ? [{ type: "paragraph", content: [{ type: "text", text }] }]
      : [{ type: "paragraph" }],
  };
}

export function normalizeGridColumn(column: JSONContent | null | undefined, index: number): JSONContent {
  const content = Array.isArray(column?.content) && column.content.length
    ? column.content
    : [{ type: "paragraph" }];
  return {
    type: "gridColumn",
    attrs: { index: String(index) },
    content,
  };
}

export function createGridContent(columns = 2): JSONContent {
  const count = Math.min(4, Math.max(2, columns));
  return {
    type: "grid",
    content: Array.from({ length: count }, (_, index) => emptyGridColumn(index, `Column ${index + 1}`)),
  };
}

export function replaceNodeWithParagraphSelection(
  tr: any,
  nodePos: number,
  nodeSize: number,
  schema: { nodeFromJSON: (value: JSONContent) => any },
) {
  const paragraph = schema.nodeFromJSON({ type: "paragraph" });
  const next = tr.replaceWith(nodePos, nodePos + nodeSize, paragraph);
  return next.setSelection(TextSelection.near(next.doc.resolve(nodePos + 1)));
}
