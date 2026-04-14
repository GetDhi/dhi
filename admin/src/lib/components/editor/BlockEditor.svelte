<script lang="ts">
  import { onMount } from "svelte";
  import { Editor, Extension, Node, mergeAttributes } from "@tiptap/core";
  import type { JSONContent } from "@tiptap/core";
  import { Plugin, PluginKey, TextSelection } from "@tiptap/pm/state";
  import { Decoration, DecorationSet } from "@tiptap/pm/view";
  import StarterKit from "@tiptap/starter-kit";
  import Image from "@tiptap/extension-image";
  import Link from "@tiptap/extension-link";
  import Placeholder from "@tiptap/extension-placeholder";
  import TaskList from "@tiptap/extension-task-list";
  import TaskItem from "@tiptap/extension-task-item";
  import { Table } from "@tiptap/extension-table";
  import { TableRow } from "@tiptap/extension-table-row";
  import { TableCell } from "@tiptap/extension-table-cell";
  import { TableHeader } from "@tiptap/extension-table-header";
  import CodeBlockLowlight from "@tiptap/extension-code-block-lowlight";
  import Collaboration from "@tiptap/extension-collaboration";
  import CollaborationCursor from "@tiptap/extension-collaboration-cursor";
  import Underline from "@tiptap/extension-underline";
  import { common, createLowlight } from "lowlight";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import type { Asset } from "$lib/api/assets";
  import { assetUrl } from "$lib/api/assets";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import EditorToolbar from "./EditorToolbar.svelte";
  import SlashMenu from "./SlashMenu.svelte";
  import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
  import { ySyncPluginKey } from "@tiptap/y-tiptap";

  let {
    content = "",
    onchange,
    onselectionchange,
    onapplyresult,
    onreviewanchorclick,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
    applySelectionReplacement = null,
    reviewAnchors = [],
    collaborationSession = null,
  }: {
    content: string;
    onchange?: (html: string, origin?: "local" | "remote") => void;
    onselectionchange?: (selection: { kind: "text_selection"; from: number; to: number; quote: string } | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    onreviewanchorclick?: (threadId: string) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: { from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null;
    reviewAnchors?: Array<{ id: string; from: number; to: number; status: "open" | "resolved"; suggestionState?: "pending" | "applied"; active?: boolean; quote?: string }>;
    collaborationSession?: DocumentCollabSession | null;
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  let editor: Editor | undefined = $state();
  let wordCount = $state(0);
  let readingTime = $state("0 min");
  let showAssetPicker = $state(false);
  let selectedImageAttrs = $state<{ src: string; alt?: string; assetId?: string } | null>(null);
  let tableSelected = $state(false);
  let gridSelected = $state(false);
  let selectedGridColumns = $state(0);

  // Slash menu state
  let showSlashMenu = $state(false);
  let slashMenuPos = $state({ x: 0, y: 0 });
  let internalContent = $state("");
  let appliedFocusSelectionKey = $state("");
  let appliedReplacementKey = $state("");
  let initializedCollabKey = $state("");
  let allowedBlockSet = $derived(new Set((allowedBlocks ?? []).map((item) => item.toLowerCase())));

  type ReviewAnchorDecoration = {
    id: string;
    from: number;
    to: number;
    status: "open" | "resolved";
    suggestionState?: "pending" | "applied";
    active?: boolean;
    quote?: string;
  };

  const reviewAnchorPluginKey = new PluginKey<ReviewAnchorDecoration[]>("review-anchors");
  const ReviewAnchorsExtension = Extension.create({
    name: "reviewAnchors",
    addProseMirrorPlugins() {
      return [
        new Plugin({
          key: reviewAnchorPluginKey,
          state: {
            init: (): ReviewAnchorDecoration[] => [],
            apply(tr, value) {
              const next = tr.getMeta(reviewAnchorPluginKey);
              return Array.isArray(next) ? (next as ReviewAnchorDecoration[]) : value;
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
                if (to <= from) return [];
                const classes = ["editor-review-anchor"];
                if (anchor.suggestionState === "pending") classes.push("editor-review-anchor-pending");
                if (anchor.suggestionState === "applied") classes.push("editor-review-anchor-applied");
                if (anchor.active) classes.push("editor-review-anchor-active");
                return [
                  Decoration.inline(from, to, {
                    class: classes.join(" "),
                    "data-review-anchor-id": anchor.id,
                    "data-review-anchor-state": anchor.suggestionState ?? "comment",
                    ...(anchor.quote?.trim() ? { title: anchor.quote.trim() } : {}),
                  }),
                ];
              });
              return decorations.length ? DecorationSet.create(state.doc, decorations) : null;
            },
          },
        }),
      ];
    },
  });

  const lowlight = createLowlight(common);
  const CMSImage = Image.extend({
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
  const GridColumnNode = Node.create({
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
  const GridNode = Node.create({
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

  function normalizeLegacyGridMarkup(html: string): string {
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

  function emptyGridColumn(index: number, text = ""): JSONContent {
    return {
      type: "gridColumn",
      attrs: { index: String(index) },
      content: text
        ? [{ type: "paragraph", content: [{ type: "text", text }] }]
        : [{ type: "paragraph" }],
    };
  }

  function normalizeGridColumn(column: JSONContent | null | undefined, index: number): JSONContent {
    const content = Array.isArray(column?.content) && column.content.length
      ? column.content
      : [{ type: "paragraph" }];
    return {
      type: "gridColumn",
      attrs: { index: String(index) },
      content,
    };
  }

  function createGridContent(columns = 2): JSONContent {
    const count = Math.min(4, Math.max(2, columns));
    return {
      type: "grid",
      content: Array.from({ length: count }, (_, index) => emptyGridColumn(index, `Column ${index + 1}`)),
    };
  }

  type GridSelectionContext = {
    gridNode: any;
    gridPos: number;
    columnIndex: number;
  };

  function getSelectedGridContext(ed: Editor): GridSelectionContext | null {
    const resolvedFrom = ed.state.selection.$from;
    let selectedColumnIndex = 0;

    for (let depth = resolvedFrom.depth; depth > 0; depth -= 1) {
      const node = resolvedFrom.node(depth);
      if (node.type.name === "table") {
        return null;
      }
      if (node.type.name === "gridColumn") {
        selectedColumnIndex = resolvedFrom.index(depth - 1);
        continue;
      }
      if (node.type.name === "grid") {
        return {
          gridNode: node,
          gridPos: resolvedFrom.before(depth),
          columnIndex: selectedColumnIndex,
        };
      }
    }

    return null;
  }

  function gridColumnFocusPos(gridPos: number, gridNode: any, columnIndex: number): number {
    let pos = gridPos + 1;
    for (let index = 0; index < columnIndex; index += 1) {
      pos += gridNode.child(index).nodeSize;
    }
    return Math.min(pos + 1, gridPos + gridNode.nodeSize - 2);
  }

  function replaceSelectedGrid(
    mutate: (
      columns: JSONContent[],
      context: GridSelectionContext,
    ) => { columns: JSONContent[]; focusColumnIndex: number } | null,
  ) {
    if (!editor) return;
    const context = getSelectedGridContext(editor);
    if (!context) return;

    const currentColumns = context.gridNode.content
      .toArray()
      .map((column: { toJSON: () => JSONContent }, index: number) =>
        normalizeGridColumn(column.toJSON(), index)
      );
    const next = mutate(currentColumns, context);
    if (!next) return;

    const replacement = editor.state.schema.nodeFromJSON({
      type: "grid",
      content: next.columns.map((column, index) => normalizeGridColumn(column, index)),
    });
    let tr = editor.state.tr.replaceWith(
      context.gridPos,
      context.gridPos + context.gridNode.nodeSize,
      replacement,
    );
    const focusPos = gridColumnFocusPos(
      context.gridPos,
      replacement,
      Math.max(0, Math.min(next.focusColumnIndex, replacement.childCount - 1)),
    );
    tr = tr.setSelection(TextSelection.near(tr.doc.resolve(focusPos)));
    editor.view.dispatch(tr.scrollIntoView());
    editor.commands.focus();
    updateStructuredSelection(editor);
  }

  function createEditor() {
    if (!editorElement) return;
    const normalizedContent = normalizeLegacyGridMarkup(content || "");
    internalContent = normalizedContent;

    const collaborationExtensions = collaborationSession
      ? [
          Collaboration.configure({
            document: collaborationSession.doc,
            field: "default",
          }),
          CollaborationCursor.configure({
            provider: collaborationSession.yProvider,
            user: collaborationSession.awareness.getLocalState()?.user ?? {
              name: "Collaborator",
              color: "#2563eb",
            },
          }),
        ]
      : [];

    editor = new Editor({
      element: editorElement,
      extensions: [
        StarterKit.configure({
          codeBlock: false, // replaced by CodeBlockLowlight
          undoRedo: collaborationSession ? false : undefined,
          heading: { levels: [1, 2, 3, 4, 5, 6] },
        }),
        Link.configure({
          openOnClick: false,
          HTMLAttributes: { class: "text-primary underline underline-offset-4" },
        }),
        Underline,
        CMSImage.configure({
          HTMLAttributes: { class: "rounded-lg max-w-full" },
        }),
        Placeholder.configure({ placeholder }),
        TaskList,
        TaskItem.configure({ nested: true }),
        GridNode,
        GridColumnNode,
        Table.configure({ resizable: true }),
        TableRow,
        TableCell,
        TableHeader,
        CodeBlockLowlight.configure({ lowlight }),
        ReviewAnchorsExtension,
        ...collaborationExtensions,
      ],
      content: normalizedContent || "",
      editorProps: {
        attributes: {
          class:
            "editor-document max-w-none min-h-[320px] px-8 py-8 focus:outline-none",
        },
        handleKeyDown: (_view, event) => {
          if (event.key === "/" && editor && editor.state.selection.empty) {
            const { from } = editor.state.selection;
            const textBefore = editor.state.doc.textBetween(
              Math.max(0, from - 1),
              from,
            );
            // Only show slash menu at start of line or after whitespace
            if (from === 1 || textBefore === "" || /\s/.test(textBefore)) {
              setTimeout(() => {
                const coords = editor!.view.coordsAtPos(from);
                slashMenuPos = { x: coords.left, y: coords.bottom + 4 };
                showSlashMenu = true;
              }, 0);
            }
          }
          return false;
        },
        handleClick: (_view, _pos, event) => {
          const target = event.target instanceof HTMLElement
            ? event.target.closest<HTMLElement>("[data-review-anchor-id]")
            : null;
          const threadId = target?.dataset.reviewAnchorId?.trim() ?? "";
          if (threadId) {
            onreviewanchorclick?.(threadId);
          }
          return false;
        },
      },
      onUpdate: ({ editor: ed, transaction }) => {
        const html = ed.getHTML();
        internalContent = html;
        const origin = collaborationSession && transaction.getMeta(ySyncPluginKey) ? "remote" : "local";
        onchange?.(html, origin);
        updateWordCount(ed);
        updateSelectedImage(ed);
        updateStructuredSelection(ed);
        emitSelection(ed);
      },
      onSelectionUpdate: ({ editor: ed }) => {
        updateSelectedImage(ed);
        updateStructuredSelection(ed);
        emitSelection(ed);
      },
    });

    initializedCollabKey = collaborationSession?.sessionKey ?? "";
    updateWordCount(editor);
    updateSelectedImage(editor);
    updateStructuredSelection(editor);
    emitSelection(editor);
  }

  onMount(() => {
    createEditor();
    return () => {
      editor?.destroy();
    };
  });

  $effect(() => {
    const nextCollabKey = collaborationSession?.sessionKey ?? "";
    if (!editorElement) return;
    if (!editor) return;
    if (nextCollabKey === initializedCollabKey) return;
    editor.destroy();
    editor = undefined;
    createEditor();
  });

  $effect(() => {
    if (!editor) return;
    const nextContent = normalizeLegacyGridMarkup(content || "");
    if (nextContent === internalContent) return;
    editor.commands.setContent(nextContent, { emitUpdate: false });
    internalContent = nextContent;
    updateWordCount(editor);
    updateSelectedImage(editor);
    updateStructuredSelection(editor);
    emitSelection(editor);
  });

  $effect(() => {
    if (!editor || !focusSelection || !focusSelection.requestKey) return;
    if (focusSelection.requestKey === appliedFocusSelectionKey) return;
    const docSize = editor.state.doc.content.size;
    const from = Math.max(1, Math.min(focusSelection.from, docSize));
    const to = Math.max(from, Math.min(focusSelection.to, docSize));
    appliedFocusSelectionKey = focusSelection.requestKey;
    editor.chain().focus().setTextSelection({ from, to }).scrollIntoView().run();
  });

  $effect(() => {
    if (!editor || !applySelectionReplacement || !applySelectionReplacement.requestKey) return;
    if (applySelectionReplacement.requestKey === appliedReplacementKey) return;
    appliedReplacementKey = applySelectionReplacement.requestKey;

    const docSize = editor.state.doc.content.size;
    const from = Math.max(1, Math.min(applySelectionReplacement.from, docSize));
    const to = Math.max(from, Math.min(applySelectionReplacement.to, docSize));
    const currentQuote = editor.state.doc.textBetween(from, to, " ").trim();
    const expectedQuote = applySelectionReplacement.expectedQuote?.trim() ?? "";
    if (expectedQuote && currentQuote !== expectedQuote) {
      onapplyresult?.({
        requestKey: applySelectionReplacement.requestKey,
        success: false,
        message: "The selected text changed since the suggestion was created. Review the latest draft before applying it.",
      });
      return;
    }
    editor.chain().focus().insertContentAt({ from, to }, applySelectionReplacement.text).run();
    onapplyresult?.({
      requestKey: applySelectionReplacement.requestKey,
      success: true,
    });
  });

  $effect(() => {
    if (!editor) return;
    editor.view.dispatch(editor.state.tr.setMeta(reviewAnchorPluginKey, reviewAnchors));
  });

  function updateWordCount(ed: Editor) {
    const text = ed.state.doc.textContent;
    const words = text
      .split(/\s+/)
      .filter((w) => w.length > 0).length;
    wordCount = words;
    readingTime = `${Math.max(1, Math.ceil(words / 200))} min read`;
  }

  function updateSelectedImage(ed: Editor) {
    if (!ed.isActive("image")) {
      selectedImageAttrs = null;
      return;
    }
    const attrs = ed.getAttributes("image");
    selectedImageAttrs = {
      src: String(attrs.src ?? ""),
      alt: typeof attrs.alt === "string" ? attrs.alt : "",
      assetId: typeof attrs.assetId === "string" ? attrs.assetId : "",
    };
  }

  function emitSelection(ed: Editor) {
    const { from, to, empty } = ed.state.selection;
    if (empty || to <= from) {
      onselectionchange?.(null);
      return;
    }
    const quote = ed.state.doc.textBetween(from, to, " ").trim();
    if (!quote) {
      onselectionchange?.(null);
      return;
    }
    onselectionchange?.({
      kind: "text_selection",
      from,
      to,
      quote,
    });
  }

  function openImagePicker() {
    if (!isBlockAllowed("image")) return;
    showSlashMenu = false;
    showAssetPicker = true;
  }

  function updateStructuredSelection(ed: Editor) {
    const selectedGrid = getSelectedGridContext(ed);
    gridSelected = Boolean(selectedGrid);
    selectedGridColumns = selectedGrid?.gridNode.childCount ?? 0;
    tableSelected = !selectedGrid && ed.isActive("table");
  }

  function insertAssetImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    editor
      .chain()
      .focus()
      .insertContent({
        type: "image",
        attrs: {
          src: assetUrl(asset),
          alt,
          assetId: asset.id,
        },
      })
      .run();
    showAssetPicker = false;
  }

  function replaceSelectedImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    editor.chain().focus().updateAttributes("image", {
      src: assetUrl(asset),
      alt,
      assetId: asset.id,
    }).run();
    showAssetPicker = false;
  }

  function updateSelectedImageAlt(alt: string) {
    selectedImageAttrs = selectedImageAttrs
      ? { ...selectedImageAttrs, alt }
      : selectedImageAttrs;
    editor?.chain().focus().updateAttributes("image", { alt }).run();
  }

  function removeSelectedImage() {
    editor?.chain().focus().deleteSelection().run();
    selectedImageAttrs = null;
  }

  function insertTable() {
    if (!isBlockAllowed("table")) return;
    editor
      ?.chain()
      .focus()
      .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
      .run();
  }

  function insertGrid(columns = 2) {
    if (!isBlockAllowed("grid")) return;
    if (!editor) return;
    editor
      .chain()
      .focus()
      .insertContent([createGridContent(columns), { type: "paragraph" }])
      .run();
  }

  function gridAction(action: "addColumn" | "removeColumn" | "deleteGrid") {
    if (!editor) return;

    switch (action) {
      case "addColumn":
        replaceSelectedGrid((columns, context) => {
          if (columns.length >= 4) {
            return null;
          }
          const insertionIndex = Math.min(columns.length, context.columnIndex + 1);
          const nextColumns = [...columns];
          nextColumns.splice(insertionIndex, 0, emptyGridColumn(insertionIndex));
          return {
            columns: nextColumns,
            focusColumnIndex: insertionIndex,
          };
        });
        break;
      case "removeColumn":
        replaceSelectedGrid((columns, context) => {
          if (columns.length <= 2) {
            return null;
          }
          const removalIndex = Math.max(0, Math.min(context.columnIndex, columns.length - 1));
          const nextColumns = columns.filter((_, index) => index !== removalIndex);
          return {
            columns: nextColumns,
            focusColumnIndex: Math.max(0, removalIndex - 1),
          };
        });
        break;
      case "deleteGrid": {
        const context = getSelectedGridContext(editor);
        if (!context) return;
        const paragraph = editor.state.schema.nodeFromJSON({ type: "paragraph" });
        let tr = editor.state.tr.replaceWith(
          context.gridPos,
          context.gridPos + context.gridNode.nodeSize,
          paragraph,
        );
        tr = tr.setSelection(TextSelection.near(tr.doc.resolve(context.gridPos + 1)));
        editor.view.dispatch(tr.scrollIntoView());
        editor.commands.focus();
        updateStructuredSelection(editor);
        break;
      }
    }
  }

  function tableAction(action: string) {
    if (!editor) return;

    switch (action) {
      case "addRowBefore":
        editor.chain().focus().addRowBefore().run();
        break;
      case "addRowAfter":
        editor.chain().focus().addRowAfter().run();
        break;
      case "deleteRow":
        editor.chain().focus().deleteRow().run();
        break;
      case "addColumnBefore":
        editor.chain().focus().addColumnBefore().run();
        break;
      case "addColumnAfter":
        editor.chain().focus().addColumnAfter().run();
        break;
      case "deleteColumn":
        editor.chain().focus().deleteColumn().run();
        break;
      case "toggleHeaderRow":
        editor.chain().focus().toggleHeaderRow().run();
        break;
      case "deleteTable":
        editor.chain().focus().deleteTable().run();
        break;
    }
  }

  function handleSlashCommand(command: string) {
    showSlashMenu = false;
    if (!editor) return;

    // Delete the "/" character that triggered the menu
    const { from } = editor.state.selection;
    editor.chain().focus().deleteRange({ from: from - 1, to: from }).run();

    switch (command) {
      case "paragraph":
        editor.chain().focus().setParagraph().run();
        break;
      case "heading1":
        editor.chain().focus().toggleHeading({ level: 1 }).run();
        break;
      case "heading2":
        editor.chain().focus().toggleHeading({ level: 2 }).run();
        break;
      case "heading3":
        editor.chain().focus().toggleHeading({ level: 3 }).run();
        break;
      case "bulletList":
        editor.chain().focus().toggleBulletList().run();
        break;
      case "orderedList":
        editor.chain().focus().toggleOrderedList().run();
        break;
      case "taskList":
        editor.chain().focus().toggleTaskList().run();
        break;
      case "blockquote":
        editor.chain().focus().toggleBlockquote().run();
        break;
      case "codeBlock":
        editor.chain().focus().toggleCodeBlock().run();
        break;
      case "horizontalRule":
        editor.chain().focus().setHorizontalRule().run();
        break;
      case "image":
        openImagePicker();
        break;
      case "table":
        insertTable();
        break;
      case "grid":
        insertGrid();
        break;
      default: {
        const customBlock = customBlocks.find((block) => block.key === command);
        if (customBlock) {
          insertCustomBlock(customBlock);
        }
        break;
      }
    }
  }

  function isBlockAllowed(blockType: string): boolean {
    if (!allowedBlocks || allowedBlocks.length === 0) return true;
    return allowedBlockSet.has(blockType.toLowerCase());
  }

  function insertCustomBlock(block: ExtensionBlockType) {
    if (!editor) return;
    if (!isBlockAllowed(block.key)) return;
    switch (block.style) {
      case "callout":
        editor
          .chain()
          .focus()
          .insertContent(
            `<aside data-extension-block="callout" data-tone="info"><strong>${block.editor_label || block.name}</strong><p>${block.editor_prompt || "Add supporting detail"}</p></aside><p></p>`,
          )
          .run();
        break;
      case "button":
        editor
          .chain()
          .focus()
          .insertContent(
            `<p><a data-extension-block="button" data-variant="primary" href="/">${block.editor_prompt || "Learn more"}</a></p><p></p>`,
          )
          .run();
        break;
    }
  }
</script>

<div class="rounded-lg border bg-background">
  {#if editor}
    <EditorToolbar {editor} {allowedBlocks} oninsertimage={openImagePicker} oninsertgrid={insertGrid} />
  {/if}

  {#if tableSelected || gridSelected}
    <div class="flex flex-wrap items-center gap-2 border-b bg-muted/20 px-4 py-3">
      {#if gridSelected}
        <div class="mr-2">
          <p class="text-xs font-medium text-muted-foreground">Grid layout</p>
          <p class="text-xs text-muted-foreground">
            {selectedGridColumns || 2} columns. Each column stores nested blocks.
          </p>
        </div>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => gridAction("addColumn")}
          disabled={selectedGridColumns >= 4}
        >
          Add column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => gridAction("removeColumn")}
          disabled={selectedGridColumns <= 2}
        >
          Remove column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
          onclick={() => gridAction("deleteGrid")}
        >
          Remove grid
        </button>
      {:else}
        <p class="mr-2 text-xs font-medium text-muted-foreground">Table controls</p>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addRowBefore")}
        >
          Row above
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addRowAfter")}
        >
          Row below
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addColumnBefore")}
        >
          Column left
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addColumnAfter")}
        >
          Column right
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("toggleHeaderRow")}
        >
          Toggle header
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("deleteRow")}
        >
          Delete row
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("deleteColumn")}
        >
          Delete column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
          onclick={() => tableAction("deleteTable")}
        >
          Remove table
        </button>
      {/if}
    </div>
  {/if}

  {#if selectedImageAttrs}
    <div class="flex flex-wrap items-end gap-3 border-b bg-muted/20 px-4 py-3">
      <div class="min-w-[220px] flex-1 space-y-1">
        <label for="selected-image-alt" class="text-xs font-medium text-muted-foreground">
          Image alt text
        </label>
        <input
          id="selected-image-alt"
          class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          value={selectedImageAttrs.alt ?? ""}
          oninput={(event) => updateSelectedImageAlt(event.currentTarget.value)}
        />
      </div>
      <div class="text-xs text-muted-foreground">
        {selectedImageAttrs.assetId ? `Asset ${selectedImageAttrs.assetId}` : "External image"}
      </div>
      <button
        class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
        onclick={openImagePicker}
      >
        Replace image
      </button>
      <button
        class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10"
        onclick={removeSelectedImage}
      >
        Remove
      </button>
    </div>
  {/if}

  <div bind:this={editorElement} class="relative"></div>

  {#if showSlashMenu}
    <SlashMenu
      x={slashMenuPos.x}
      y={slashMenuPos.y}
      {customBlocks}
      {allowedBlocks}
      onselect={handleSlashCommand}
      onclose={() => (showSlashMenu = false)}
    />
  {/if}

  <!-- Footer -->
  <div
    class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground"
  >
    <span>{wordCount} words</span>
    <span>{readingTime}</span>
  </div>
</div>

<AssetPicker
  bind:open={showAssetPicker}
  filter="image"
  onselect={(asset) => {
    if (selectedImageAttrs) {
      replaceSelectedImage(asset);
      return;
    }
    insertAssetImage(asset);
  }}
/>
