import { Extension, Mark, Node, mergeAttributes } from "@tiptap/core";
import type { JSONContent } from "@tiptap/core";
import Image from "@tiptap/extension-image";
import { Plugin, PluginKey, TextSelection } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import type { ReviewSuggestionKind, ReviewSuggestionPayload } from "$lib/api/content";
import {
  extensionPlaceholderDescription,
  type ExtensionBlockSupportLevel,
} from "$lib/editor/extension-blocks";

export type ReviewAnchorDecoration = {
  id: string;
  from: number;
  to: number;
  status: "open" | "resolved";
  suggestionState?: "pending" | "applied";
  active?: boolean;
  quote?: string;
  suggestionKind?: ReviewSuggestionKind;
  suggestedText?: string;
  suggestionPayload?: ReviewSuggestionPayload;
  transient?: boolean;
};

export type ExtensionEditorNodeType =
  | "extensionCallout"
  | "extensionButton"
  | "extensionPlaceholder";

export const reviewAnchorPluginKey = new PluginKey<ReviewAnchorDecoration[]>("review-anchors");

export const SuggestionPreviewMark = Mark.create({
  name: "suggestionPreview",
  inclusive: true,
  addAttributes() {
    return {
      requestKey: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-suggestion-preview-request-key") ?? "",
        renderHTML: (attributes) =>
          attributes.requestKey
            ? { "data-suggestion-preview-request-key": String(attributes.requestKey) }
            : {},
      },
      anchorFrom: {
        default: 0,
        parseHTML: (element) => Number(element.getAttribute("data-suggestion-preview-anchor-from") ?? 0),
        renderHTML: (attributes) => ({ "data-suggestion-preview-anchor-from": String(attributes.anchorFrom ?? 0) }),
      },
      anchorTo: {
        default: 0,
        parseHTML: (element) => Number(element.getAttribute("data-suggestion-preview-anchor-to") ?? 0),
        renderHTML: (attributes) => ({ "data-suggestion-preview-anchor-to": String(attributes.anchorTo ?? 0) }),
      },
    };
  },
  parseHTML() {
    return [{ tag: 'span[data-suggestion-preview="true"]' }];
  },
  renderHTML({ HTMLAttributes }) {
    return [
      "span",
      mergeAttributes(
        {
          "data-suggestion-preview": "true",
          class: "editor-suggestion-preview",
        },
        HTMLAttributes,
      ),
      0,
    ];
  },
});

export const ReviewSuggestionTextMark = Mark.create({
  name: "reviewSuggestionText",
  inclusive: false,
  addAttributes() {
    return {
      threadId: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-review-anchor-id") ?? "",
        renderHTML: (attributes) =>
          attributes.threadId
            ? { "data-review-anchor-id": String(attributes.threadId) }
            : {},
      },
      suggestionKind: {
        default: "insert",
        parseHTML: (element) => element.getAttribute("data-review-anchor-kind") ?? "insert",
        renderHTML: (attributes) => ({ "data-review-anchor-kind": String(attributes.suggestionKind ?? "insert") }),
      },
      suggestionState: {
        default: "pending",
        parseHTML: (element) => element.getAttribute("data-review-anchor-state") ?? "pending",
        renderHTML: (attributes) => ({ "data-review-anchor-state": String(attributes.suggestionState ?? "pending") }),
      },
    };
  },
  parseHTML() {
    return [{ tag: 'span[data-review-suggestion-text="true"]' }];
  },
  renderHTML({ HTMLAttributes }) {
    const stateClass =
      HTMLAttributes["data-review-anchor-state"] === "applied"
        ? "editor-review-suggestion-inline-applied"
        : "editor-review-suggestion-inline-pending";
    return [
      "span",
      mergeAttributes(
        {
          "data-review-suggestion-text": "true",
          class: `editor-review-suggestion-inline ${stateClass}`,
        },
        HTMLAttributes,
      ),
      0,
    ];
  },
});

export const ReviewAnchorsExtension = Extension.create({
  name: "reviewAnchors",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        key: reviewAnchorPluginKey,
        state: {
          init: (): ReviewAnchorDecoration[] => [],
          apply(tr, value) {
            const next = tr.getMeta(reviewAnchorPluginKey);
            if (Array.isArray(next)) return next as ReviewAnchorDecoration[];
            if (!tr.docChanged || value.length === 0) return value;
            return value.map((anchor) => {
              const from = tr.mapping.map(anchor.from, 1);
              const to = tr.mapping.map(anchor.to, anchor.from === anchor.to ? 1 : -1);
              return {
                ...anchor,
                from,
                to: Math.max(from, to),
              };
            });
          },
        },
        props: {
          decorations(state) {
            const anchors = reviewAnchorPluginKey.getState(state) ?? [];
            if (!anchors.length) return null;
            const maxPos = state.doc.content.size;
            const decorations = anchors.flatMap((anchor) => {
              const from = Math.max(1, Math.min(anchor.from, maxPos));
              const to = Math.max(from, Math.min(anchor.to, maxPos));
              const isSuggestion = Boolean(anchor.suggestionState);
              const classes = ["editor-review-anchor"];
              const suggestionKind = anchor.suggestionKind ?? inferSuggestionKind(anchor);
              if (anchor.suggestionState === "pending") classes.push("editor-review-anchor-pending");
              if (anchor.suggestionState === "applied") classes.push("editor-review-anchor-applied");
              if (anchor.suggestionPayload) classes.push("editor-review-anchor-format");
              if (anchor.active) classes.push("editor-review-anchor-active");
              const out: Decoration[] = [];
              if (to > from) {
                out.push(
                  Decoration.inline(from, to, {
                    class: classes.join(" "),
                    "data-review-anchor-id": anchor.id,
                    "data-review-anchor-state": anchor.suggestionState ?? "comment",
                    ...(suggestionKind ? { "data-review-anchor-kind": suggestionKind } : {}),
                    ...(anchor.quote?.trim() ? { title: anchor.quote.trim() } : {}),
                  }),
                );
              }
              const widgetText =
                formatSuggestionWidgetText(anchor.suggestedText, suggestionKind)
                || formatSuggestionWidgetLabel(anchor.suggestionPayload);
              const usesInlineSuggestionText =
                (suggestionKind === "insert" || suggestionKind === "replace")
                && anchor.suggestionState === "pending"
                && Boolean(anchor.suggestedText);
              if (isSuggestion && widgetText && !usesInlineSuggestionText) {
                const isInlineTextSuggestion = suggestionKind === "insert" || suggestionKind === "replace";
                const widgetClasses = [
                  isInlineTextSuggestion
                    ? "editor-review-suggestion-inline"
                    : "editor-review-suggestion-widget",
                  anchor.suggestionState === "applied"
                    ? isInlineTextSuggestion
                      ? "editor-review-suggestion-inline-applied"
                      : "editor-review-suggestion-widget-applied"
                    : isInlineTextSuggestion
                      ? "editor-review-suggestion-inline-pending"
                      : "editor-review-suggestion-widget-pending",
                ];
                if (anchor.active) widgetClasses.push("editor-review-suggestion-widget-active");
                out.push(
                  Decoration.widget(to, () => {
                    const span = document.createElement("span");
                    span.className = widgetClasses.join(" ");
                    span.dataset.reviewAnchorId = anchor.id;
                    span.dataset.reviewAnchorState = anchor.suggestionState ?? "comment";
                    if (suggestionKind) span.dataset.reviewAnchorKind = suggestionKind;
                    span.textContent = widgetText;
                    if (isInlineTextSuggestion) {
                      span.setAttribute(
                        "aria-label",
                        suggestionKind === "insert" ? "Suggested insertion" : "Suggested replacement",
                      );
                    }
                    return span;
                  }, {
                    side: 1,
                  }),
                );
              }
              if (out.length === 0 && isSuggestion && !usesInlineSuggestionText) {
                out.push(
                  Decoration.widget(from, () => {
                    const span = document.createElement("span");
                    span.className = classes.join(" ");
                    span.dataset.reviewAnchorId = anchor.id;
                    span.dataset.reviewAnchorState = anchor.suggestionState ?? "comment";
                    if (suggestionKind) span.dataset.reviewAnchorKind = suggestionKind;
                    span.textContent = anchor.quote?.trim() ?? "";
                    return span;
                  }),
                );
              }
              return out;
            });
            return decorations.length ? DecorationSet.create(state.doc, decorations) : null;
          },
        },
      }),
    ];
  },
});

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

function formatSuggestionWidgetLabel(payload?: ReviewSuggestionPayload): string {
  if (!payload) return "";
  if (payload.scope === "inline") {
    switch (payload.style) {
      case "bold":
        return payload.enabled ? "Bold" : "Unbold";
      case "italic":
        return payload.enabled ? "Italic" : "Plain";
      case "underline":
        return payload.enabled ? "Underline" : "No underline";
      case "strike":
        return payload.enabled ? "Strike" : "No strike";
      case "inline_code":
        return payload.enabled ? "Inline code" : "Plain text";
      case "link":
        return payload.enabled ? "Add link" : "Remove link";
    }
  }
  switch (payload.style) {
    case "paragraph":
      return "Paragraph";
    case "heading":
      return `H${payload.level ?? ""}`.trim();
    case "bullet_list":
      return "Bullets";
    case "ordered_list":
      return "Numbered";
    case "task_list":
      return "Checklist";
    case "blockquote":
      return "Quote";
    case "code_block":
      return "Code block";
    default:
      return "Format";
  }
}

function inferSuggestionKind(anchor: ReviewAnchorDecoration): ReviewSuggestionKind | undefined {
  if (anchor.suggestionPayload) return "format";
  if (!anchor.suggestionState) return undefined;
  if (anchor.from === anchor.to) return "insert";
  if (typeof anchor.suggestedText === "string" && anchor.suggestedText.length === 0) return "delete";
  return "replace";
}

function formatSuggestionWidgetText(
  text: string | undefined,
  suggestionKind: ReviewSuggestionKind | undefined,
): string {
  if (suggestionKind === "delete") return "";
  if (typeof text !== "string" || text.length === 0) return "";
  return text;
}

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
        default: "Extension block",
        parseHTML: (element) => element.getAttribute("data-extension-label") || "Extension block",
        renderHTML: (attributes) => ({ "data-extension-label": String(attributes.label || "Extension block") }),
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
    const title = String(node.attrs.label || "Extension block");
    const supportLevel = String(node.attrs.supportLevel || "unsupported");
    const description = String(
      node.attrs.description || extensionPlaceholderDescription(supportLevel as ExtensionBlockSupportLevel),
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
      ["p", { class: "dhi-extension-block-placeholder__eyebrow" }, "Extension block"],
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
