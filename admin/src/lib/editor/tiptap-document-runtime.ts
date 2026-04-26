import { Editor, type JSONContent } from "@tiptap/core";
import StarterKit from "@tiptap/starter-kit";
import Audio from "@tiptap/extension-audio";
import CharacterCount from "@tiptap/extension-character-count";
import {
  BackgroundColor,
  Color,
  FontFamily,
  FontSize,
  LineHeight,
  TextStyle,
} from "@tiptap/extension-text-style";
import TextAlign from "@tiptap/extension-text-align";
import Highlight from "@tiptap/extension-highlight";
import Mention from "@tiptap/extension-mention";
import Emoji from "@tiptap/extension-emoji";
import Subscript from "@tiptap/extension-subscript";
import Superscript from "@tiptap/extension-superscript";
import { FileHandler } from "@tiptap/extension-file-handler";
import BubbleMenu from "@tiptap/extension-bubble-menu";
import { Details, DetailsContent, DetailsSummary } from "@tiptap/extension-details";
import { Mathematics } from "@tiptap/extension-mathematics";
import Typography from "@tiptap/extension-typography";
import InvisibleCharacters from "@tiptap/extension-invisible-characters";
import Youtube from "@tiptap/extension-youtube";
import Twitch from "@tiptap/extension-twitch";
import UniqueID from "@tiptap/extension-unique-id";
import { Focus, Selection } from "@tiptap/extensions";
import { NodeRange } from "@tiptap/extension-node-range";
import { DragHandle } from "@tiptap/extension-drag-handle";
import Link from "@tiptap/extension-link";
import Placeholder from "@tiptap/extension-placeholder";
import TaskList from "@tiptap/extension-task-list";
import TaskItem from "@tiptap/extension-task-item";
import { Table, TableView } from "@tiptap/extension-table";
import { TableRow } from "@tiptap/extension-table-row";
import { TableCell } from "@tiptap/extension-table-cell";
import { TableHeader } from "@tiptap/extension-table-header";
import CodeBlockLowlight from "@tiptap/extension-code-block-lowlight";
import Collaboration from "@tiptap/extension-collaboration";
import CollaborationCursor from "@tiptap/extension-collaboration-cursor";
import Underline from "@tiptap/extension-underline";
import { NodeSelection, TextSelection } from "@tiptap/pm/state";
import { ySyncPluginKey } from "@tiptap/y-tiptap";
import { common, createLowlight } from "lowlight";
import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
import type { ExtensionNodeType } from "$lib/api/extensions";
import { normalizeEmbedInput } from "./embed-providers";
import {
  isBlockEditorCommandAllowed,
  type BlockEditorGridAction,
  type BlockEditorSelectedExtensionBlock,
  type BlockEditorSelectedImage,
  type BlockEditorSlashCommandId,
  type BlockEditorTableAction,
  type BlockEditorToolbarAction,
  type BlockEditorToolbarState,
} from "./document-editor-contract";
import {
  CMSImage,
  AttachmentFileNode,
  createGridContent,
  EmbedNode,
  emptyGridColumn,
  ExtensionButtonNode,
  ExtensionCalloutNode,
  ExtensionPlaceholderNode,
  GridColumnNode,
  GridNode,
  MermaidNode,
  normalizeLegacyGridMarkup,
  normalizeGridColumn,
  replaceNodeWithParagraphSelection,
  type ExtensionEditorNodeType,
} from "./tiptap-document-extensions";
import {
  extensionNodeDefaults,
  extensionNodeSupportLevel,
  resolveExtensionNodeType,
} from "./extension-nodes";

export type GridSelectionContext = {
  gridNode: any;
  gridPos: number;
  columnIndex: number;
};

export type SelectedGridHandle = {
  gridPos: number;
  columnIndex: number;
  columnCount: number;
};

export type ExtensionSelectionContext = {
  node: any;
  nodePos: number;
  nodeType: ExtensionEditorNodeType;
};

export type EditorViewportRect = {
  top: number;
  bottom: number;
  left: number;
  right: number;
};

export type SelectedExtensionBlockHandle = {
  nodeType: ExtensionEditorNodeType;
  nodePos: number;
  attrs: Record<string, unknown>;
  definition: ExtensionNodeType | null;
  supportLevel?: "complete" | "partial" | "unsupported";
};

export type SlashCommandExecutionResult =
  | { kind: "handled" }
  | { kind: "open_image_picker" }
  | { kind: "open_audio_picker" }
  | { kind: "open_file_picker" }
  | { kind: "blocked" }
  | { kind: "unhandled" };

export type ToolbarActionExecutionResult =
  | { kind: "handled" }
  | { kind: "open_image_picker" }
  | { kind: "open_audio_picker" }
  | { kind: "open_file_picker" }
  | { kind: "blocked" };

export type EditorSurfaceSnapshot = {
  characterCount: number;
  wordCount: number;
  readingTime: string;
  selectedImage: BlockEditorSelectedImage | null;
  selectedExtensionBlock: BlockEditorSelectedExtensionBlock | null;
  selectedExtensionHandle: SelectedExtensionBlockHandle | null;
  selectedGridHandle: SelectedGridHandle | null;
  inspectorSelectionKey: string | null;
  tableSelected: boolean;
  gridSelected: boolean;
  selectedGridColumns: number;
  invisibleCharactersVisible: boolean;
  toolbarState: BlockEditorToolbarState;
};

export type MenuPosition = {
  x: number;
  y: number;
};

export type FocusSelectionRequest = {
  from: number;
  to: number;
  requestKey: string;
};

export type DocumentEditorUpdateOrigin = "local" | "remote";

const MAX_LIST_NESTING_DEPTH = 4;

export type CreateDocumentEditorOptions = {
  element: HTMLElement;
  bubbleMenuElement?: HTMLElement | null;
  content: string;
  placeholder: string;
  editable?: boolean;
  collaborationSession?: DocumentCollabSession | null;
  onHandleAssetFiles?: (files: File[], pos?: number) => void;
  onRequestSlashMenu: (position: MenuPosition) => void;
  onUpdate: (payload: {
    editor: Editor;
    html: string;
    origin: DocumentEditorUpdateOrigin;
  }) => void;
  onSelectionUpdate: (editor: Editor) => void;
};

export function normalizeDocumentEditorContent(content: string) {
  return normalizeLegacyGridMarkup(content || "");
}

export function createDocumentEditor(options: CreateDocumentEditorOptions) {
  const lowlight = createLowlight(common);
  const normalizedContent = normalizeDocumentEditorContent(options.content);
  let editor: Editor;

  editor = new Editor({
    element: options.element,
    editable: options.editable ?? true,
    extensions: buildDocumentEditorExtensions({
      bubbleMenuElement: options.bubbleMenuElement,
      placeholder: options.placeholder,
      lowlight,
      collaborationSession: options.collaborationSession,
      onHandleAssetFiles: options.onHandleAssetFiles,
    }),
    content: normalizedContent || "",
    editorProps: buildDocumentEditorProps({
      getEditor: () => editor,
      onRequestSlashMenu: options.onRequestSlashMenu,
    }),
    onUpdate: ({ editor: ed, transaction }) => {
      const html = ed.getHTML();
      const origin: DocumentEditorUpdateOrigin =
        options.collaborationSession && transaction.getMeta(ySyncPluginKey)
          ? "remote"
          : "local";
      options.onUpdate({ editor: ed, html, origin });
    },
    onSelectionUpdate: ({ editor: ed }) => {
      options.onSelectionUpdate(ed);
    },
  });

  return {
    editor,
    normalizedContent,
  };
}

export function syncDocumentEditorContent(
  editor: Editor,
  content: string,
  currentContent?: string,
) {
  const normalizedContent = normalizeDocumentEditorContent(content);
  if (normalizedContent === (currentContent ?? "")) {
    return {
      changed: false,
      normalizedContent,
    };
  }
  const selection = editor.state.selection;
  const restoreFrom = selection.from;
  const restoreTo = selection.to;
  const hadFocus = editor.view.hasFocus();
  editor.commands.setContent(normalizedContent, { emitUpdate: false });
  const nextDocSize = editor.state.doc.content.size;
  const nextFrom = Math.max(1, Math.min(restoreFrom, nextDocSize));
  const nextTo = Math.max(nextFrom, Math.min(restoreTo, nextDocSize));
  editor.view.dispatch(
    editor.state.tr.setSelection(TextSelection.create(editor.state.doc, nextFrom, nextTo)),
  );
  if (hadFocus) {
    editor.commands.focus(undefined, { scrollIntoView: false });
  }
  return {
    changed: true,
    normalizedContent,
  };
}

export function buildDocumentEditorExtensions({
  bubbleMenuElement,
  placeholder,
  lowlight,
  collaborationSession,
  onHandleAssetFiles,
}: {
  bubbleMenuElement?: HTMLElement | null;
  placeholder: string;
  lowlight: any;
  collaborationSession?: DocumentCollabSession | null;
  onHandleAssetFiles?: (files: File[], pos?: number) => void;
}) {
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

  return [
    StarterKit.configure({
      codeBlock: false,
      undoRedo: collaborationSession ? false : undefined,
      heading: { levels: [1, 2, 3, 4, 5, 6] },
    }),
    CharacterCount,
    BubbleMenu.configure({
      element: bubbleMenuElement ?? null,
      updateDelay: 0,
      appendTo:
        typeof document !== "undefined"
          ? () => document.body
          : undefined,
      options: {
        strategy: "fixed",
        placement: "top",
        offset: 10,
      },
      shouldShow: ({ editor, state, from, to }) => {
        if (!bubbleMenuElement || !editor.isEditable) return false;
        if (bubbleMenuElement.dataset.hasActions !== "true") return false;
        if (state.selection.empty || from === to) return false;
        if (state.selection instanceof NodeSelection) return false;
        const text = state.doc.textBetween(from, to, " ");
        if (!text.trim()) return false;
        if (editor.isActive("image") || editor.isActive("table")) return false;
        return true;
      },
    }),
    TextStyle,
    FontFamily,
    FontSize,
    LineHeight,
    Color,
    BackgroundColor,
    Typography,
    Selection.configure({
      className: "dhi-editor-selection-preview",
    }),
    Focus.configure({
      className: "dhi-has-focus",
      mode: "deepest",
    }),
    InvisibleCharacters.configure({
      visible: false,
    }),
    TextAlign.configure({
      types: ["paragraph", "heading", "blockquote"],
      defaultAlignment: "left",
    }),
    Highlight.configure({ multicolor: true }),
    Mention.configure({
      HTMLAttributes: { class: "dhi-mention" },
      suggestion: {
        allow: () => false,
      },
    }),
    Emoji.configure({
      HTMLAttributes: { class: "dhi-emoji" },
      suggestion: {
        allow: () => false,
      },
    }),
    Subscript,
    Superscript,
    Link.configure({
      openOnClick: false,
      HTMLAttributes: { class: "text-primary underline underline-offset-4" },
    }),
    Underline,
    Details.configure({
      persist: true,
      HTMLAttributes: { class: "dhi-details" },
      renderToggleButton: ({ element, isOpen }) => {
        element.className = "dhi-details__toggle";
        element.setAttribute("type", "button");
        element.setAttribute(
          "aria-label",
          isOpen ? "Collapse details content" : "Expand details content",
        );
        element.setAttribute("aria-expanded", isOpen ? "true" : "false");
        element.innerHTML = `<span class="dhi-details__toggle-icon" aria-hidden="true"></span>`;
      },
    }),
    DetailsSummary.configure({
      HTMLAttributes: { class: "dhi-details__summary" },
    }),
    DetailsContent.configure({
      HTMLAttributes: { class: "dhi-details__content" },
    }),
    Mathematics.configure({
      katexOptions: {
        throwOnError: false,
        strict: "ignore",
      },
    }),
    Audio.extend({
      addAttributes() {
        return {
          ...this.parent?.(),
          assetId: {
            default: "",
            parseHTML: (element) => element.getAttribute("data-asset-id") || "",
            renderHTML: (attributes) =>
              attributes.assetId ? { "data-asset-id": String(attributes.assetId) } : {},
          },
          contentType: {
            default: "",
            parseHTML: (element) => element.getAttribute("data-content-type") || "",
            renderHTML: (attributes) =>
              attributes.contentType ? { "data-content-type": String(attributes.contentType) } : {},
          },
          sizeBytes: {
            default: 0,
            parseHTML: (element) => Number(element.getAttribute("data-size-bytes") || 0),
            renderHTML: (attributes) =>
              attributes.sizeBytes ? { "data-size-bytes": String(attributes.sizeBytes) } : {},
          },
          label: {
            default: "",
            parseHTML: (element) => element.getAttribute("data-label") || "",
            renderHTML: (attributes) =>
              attributes.label ? { "data-label": String(attributes.label) } : {},
          },
        };
      },
    }).configure({
      controls: true,
      preload: "metadata",
      HTMLAttributes: { class: "dhi-audio-embed" },
    }),
    Youtube.configure({
      controls: true,
      modestBranding: true,
      nocookie: true,
    }),
    Twitch.configure({
      parent: typeof window !== "undefined" ? window.location.hostname || "localhost" : "localhost",
      HTMLAttributes: { class: "dhi-twitch-embed" },
    }),
    UniqueID.configure({
      attributeName: "id",
      types: ["heading", "details", "audio", "embed", "youtube", "twitch", "mermaid", "blockMath"],
    }),
    FileHandler.configure({
      onPaste: (_editor, files) => {
        onHandleAssetFiles?.(files);
      },
      onDrop: (_editor, files, pos) => {
        onHandleAssetFiles?.(files, pos);
      },
    }),
    CMSImage.configure({
      HTMLAttributes: { class: "rounded-lg max-w-full" },
    }),
    AttachmentFileNode,
    EmbedNode,
    MermaidNode,
    Placeholder.configure({ placeholder }),
    TaskList,
    TaskItem.configure({ nested: true }),
    GridNode,
    GridColumnNode,
    ExtensionCalloutNode,
    ExtensionButtonNode,
    ExtensionPlaceholderNode,
    Table.configure({
      resizable: true,
      allowTableNodeSelection: true,
      View: SelectableTableView,
    }),
    TableRow,
    TableCell,
    TableHeader,
    CodeBlockLowlight.configure({ lowlight }),
    NodeRange,
    DragHandle.configure({
      computePositionConfig: {
        placement: "left-start",
        strategy: "fixed",
      },
      render() {
        const element = document.createElement("button");
        element.type = "button";
        element.className = "dhi-drag-handle";
        element.setAttribute("aria-label", "Drag block");
        element.innerHTML = `
          <svg
            class="dhi-drag-handle__icon"
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
            aria-hidden="true"
          >
            <circle cx="9" cy="12" r="1"></circle>
            <circle cx="9" cy="5" r="1"></circle>
            <circle cx="9" cy="19" r="1"></circle>
            <circle cx="15" cy="12" r="1"></circle>
            <circle cx="15" cy="5" r="1"></circle>
            <circle cx="15" cy="19" r="1"></circle>
          </svg>
        `;
        return element;
      },
    }),
    ...collaborationExtensions,
  ];
}

class SelectableTableView extends TableView {
  selectNode() {
    this.dom.classList.add("ProseMirror-selectednode", "is-selected");
    this.table.classList.add("is-selected");
  }

  deselectNode() {
    this.dom.classList.remove("ProseMirror-selectednode", "is-selected");
    this.table.classList.remove("is-selected");
  }
}

export function buildDocumentEditorProps(options: {
  getEditor: () => Editor | undefined;
  onRequestSlashMenu: (position: MenuPosition) => void;
}) {
  return {
    attributes: {
      class:
        "editor-document max-w-none min-h-[320px] px-8 py-8 focus:outline-none",
    },
    handleKeyDown: (_view: unknown, event: KeyboardEvent) => {
      const editor = options.getEditor();
      if (!editor) return false;

      if (event.key === "Enter" && insertParagraphAfterSelectedStructuralNode(editor)) {
        event.preventDefault();
        return true;
      }

      if (
        (event.key === "Backspace" || event.key === "Delete") &&
        replaceSelectedStructuralNodeWithParagraph(editor)
      ) {
        event.preventDefault();
        return true;
      }

      if (event.key === "Backspace" && selectAdjacentStructuralNode(editor, "backward")) {
        event.preventDefault();
        return true;
      }

      if (event.key === "Delete" && selectAdjacentStructuralNode(editor, "forward")) {
        event.preventDefault();
        return true;
      }

      if (event.key === "Tab" && !event.shiftKey && wouldExceedListNestingDepth(editor)) {
        event.preventDefault();
        return true;
      }

      if (event.key !== "/") return false;
      if (!editor.state.selection.empty) return false;
      const nextMenuPosition = readSlashMenuPosition(editor);
      if (nextMenuPosition) {
        setTimeout(() => {
          options.onRequestSlashMenu(nextMenuPosition);
        }, 0);
      }
      return false;
    },
    handleClickOn: (
      _view: unknown,
      pos: number,
      node: { type?: { name?: string }; attrs?: Record<string, unknown> },
      _nodePos: number,
      event: MouseEvent,
    ) => {
      const editor = options.getEditor();
      if (!editor || !editor.isEditable) return false;

      const nodeType = node.type?.name;
      if (nodeType === "inlineMath" || nodeType === "blockMath") {
        event.preventDefault();

        const currentLatex = String(node.attrs?.latex ?? "");
        const nextLatex = prompt("LaTeX:", currentLatex);
        if (nextLatex === null) {
          return true;
        }

        const normalizedLatex = nextLatex.trim();
        if (!normalizedLatex) {
          return true;
        }

        editor.commands.focus(undefined, { scrollIntoView: false });
        if (nodeType === "inlineMath") {
          editor.commands.updateInlineMath({ pos, latex: normalizedLatex });
          return true;
        }

        editor.commands.updateBlockMath({ pos, latex: normalizedLatex });
        return true;
      }

      if (nodeType === "mermaid") {
        event.preventDefault();
        const currentCode = String(node.attrs?.code ?? "");
        const nextCode = prompt("Mermaid source:", currentCode);
        if (nextCode === null) return true;
        const normalizedCode = nextCode.trim();
        if (!normalizedCode) return true;
        const currentNode = editor.state.doc.nodeAt(pos);
        if (!currentNode) return true;
        const tr = editor.state.tr.setNodeMarkup(pos, undefined, {
          ...currentNode.attrs,
          code: normalizedCode,
        });
        editor.view.dispatch(tr.scrollIntoView());
        editor.commands.focus(undefined, { scrollIntoView: false });
        return true;
      }

      if (nodeType === "embed") {
        event.preventDefault();
        const currentUrl = String(node.attrs?.url ?? "");
        const nextUrl = prompt(
          "Embed URL (supported: CodePen, GitHub Gist):",
          currentUrl,
        );
        if (nextUrl === null) return true;
        const normalizedEmbed = normalizeEmbedInput(nextUrl);
        if (!normalizedEmbed) return true;
        const currentNode = editor.state.doc.nodeAt(pos);
        if (!currentNode) return true;
        const tr = editor.state.tr.setNodeMarkup(pos, undefined, {
          ...currentNode.attrs,
          ...normalizedEmbed,
        });
        editor.view.dispatch(tr.scrollIntoView());
        editor.commands.focus(undefined, { scrollIntoView: false });
        return true;
      }

      if (nodeType === "mention") {
        event.preventDefault();
        const currentLabel = String(node.attrs?.label ?? node.attrs?.id ?? "").trim();
        const nextLabel = prompt("Mention label:", currentLabel);
        if (nextLabel === null) {
          return true;
        }
        const normalizedLabel = nextLabel.trim();
        if (!normalizedLabel) {
          return true;
        }
        const currentNode = editor.state.doc.nodeAt(pos);
        if (!currentNode) return true;
        const tr = editor.state.tr.setNodeMarkup(pos, undefined, {
          ...currentNode.attrs,
          id: slugifyMentionID(normalizedLabel),
          label: normalizedLabel,
          mentionSuggestionChar: String(currentNode.attrs.mentionSuggestionChar ?? "@"),
        });
        editor.view.dispatch(tr.scrollIntoView());
        editor.commands.focus(undefined, { scrollIntoView: false });
        return true;
      }

      return false;
    },
    handleClick: (_view: unknown, _pos: number, event: MouseEvent) => {
      return false;
    },
  };
}

function wouldExceedListNestingDepth(ed: Editor) {
  const depth = currentListNestingDepth(ed);
  return depth >= MAX_LIST_NESTING_DEPTH;
}

function currentListNestingDepth(ed: Editor) {
  const { $from } = ed.state.selection;
  let depth = 0;
  for (let level = 0; level <= $from.depth; level += 1) {
    const node = $from.node(level);
    if (node.type.name === "listItem" || node.type.name === "taskItem") {
      depth += 1;
    }
  }
  return depth;
}

function slugifyMentionID(value: string) {
  const normalized = value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
  return normalized || "mention";
}

function isStructuralNodeName(nodeName: string) {
  return [
    "image",
    "audio",
    "embed",
    "table",
    "horizontalRule",
    "grid",
    "mermaid",
    "twitch",
    "youtube",
    "extensionCallout",
    "extensionButton",
    "extensionPlaceholder",
  ].includes(nodeName);
}

function readSelectedStructuralNode(ed: Editor) {
  const selection = ed.state.selection;
  if (!(selection instanceof NodeSelection)) return null;
  if (!isStructuralNodeName(selection.node.type.name)) return null;
  return {
    node: selection.node,
    from: selection.from,
    to: selection.to,
  };
}

function insertParagraphAfterSelectedStructuralNode(ed: Editor) {
  const selected = readSelectedStructuralNode(ed);
  if (!selected) return false;
  const paragraph = ed.state.schema.nodes.paragraph?.create();
  if (!paragraph) return false;
  let tr = ed.state.tr.insert(selected.to, paragraph);
  const focusPos = Math.max(1, Math.min(selected.to + 1, tr.doc.content.size));
  tr = tr.setSelection(TextSelection.near(tr.doc.resolve(focusPos)));
  ed.view.dispatch(tr.scrollIntoView());
  ed.commands.focus(undefined, { scrollIntoView: false });
  return true;
}

function replaceSelectedStructuralNodeWithParagraph(ed: Editor) {
  const selected = readSelectedStructuralNode(ed);
  if (!selected) return false;
  const tr = replaceNodeWithParagraphSelection(
    ed.state.tr,
    selected.from,
    selected.node.nodeSize,
    ed.state.schema,
  );
  ed.view.dispatch(tr.scrollIntoView());
  ed.commands.focus(undefined, { scrollIntoView: false });
  return true;
}

function selectAdjacentStructuralNode(
  ed: Editor,
  direction: "backward" | "forward",
) {
  const selection = ed.state.selection;
  if (!selection.empty) return false;
  const { $from } = selection;
  if (!$from.parent.isTextblock) return false;
  const parentDepth = $from.depth - 1;
  if (parentDepth < 0) return false;
  const parentNode = $from.node(parentDepth);
  const indexInParent = $from.index(parentDepth);

  if (direction === "backward") {
    if ($from.parentOffset !== 0 || indexInParent === 0) return false;
    const previousNode = parentNode.child(indexInParent - 1);
    if (!isStructuralNodeName(previousNode.type.name)) return false;
    const previousPos = $from.posAtIndex(indexInParent - 1, parentDepth);
    ed.view.dispatch(ed.state.tr.setSelection(NodeSelection.create(ed.state.doc, previousPos)));
    return true;
  }

  if ($from.parentOffset !== $from.parent.content.size || indexInParent >= parentNode.childCount) {
    return false;
  }
  const nextNode = parentNode.child(indexInParent);
  if (!isStructuralNodeName(nextNode.type.name)) return false;
  const nextPos = $from.posAtIndex(indexInParent, parentDepth);
  ed.view.dispatch(ed.state.tr.setSelection(NodeSelection.create(ed.state.doc, nextPos)));
  return true;
}

export function getSelectedGridContext(ed: Editor): GridSelectionContext | null {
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

export function replaceGridSelection(
  ed: Editor,
  mutate: (
    columns: JSONContent[],
    context: GridSelectionContext,
  ) => { columns: JSONContent[]; focusColumnIndex: number } | null,
  contextOverride?: SelectedGridHandle | null,
) {
  const liveContext = getSelectedGridContext(ed);
  const context = liveContext ?? (contextOverride
    ? {
      gridNode: ed.state.doc.nodeAt(contextOverride.gridPos),
      gridPos: contextOverride.gridPos,
      columnIndex: contextOverride.columnIndex,
    }
    : null);
  if (!context) return false;
  if (!context.gridNode || context.gridNode.type.name !== "grid") return false;

  const currentColumns = Array.from({ length: context.gridNode.childCount }, (_, index) =>
    normalizeGridColumn(context.gridNode.child(index).toJSON(), index)
  );
  const next = mutate(currentColumns, context);
  if (!next) return false;

  const replacement = ed.state.schema.nodeFromJSON({
    type: "grid",
    content: next.columns.map((column, index) => normalizeGridColumn(column, index)),
  });
  let tr = ed.state.tr.replaceWith(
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
  ed.view.dispatch(tr.scrollIntoView());
  ed.commands.focus();
  return true;
}

export function deleteSelectedGrid(ed: Editor) {
  return deleteSelectedGridWithContext(ed, null);
}

export function deleteSelectedGridWithContext(ed: Editor, contextOverride?: SelectedGridHandle | null) {
  const liveContext = getSelectedGridContext(ed);
  const context = liveContext ?? (contextOverride
    ? {
      gridNode: ed.state.doc.nodeAt(contextOverride.gridPos),
      gridPos: contextOverride.gridPos,
      columnIndex: contextOverride.columnIndex,
    }
    : null);
  if (!context) return false;
  if (!context.gridNode || context.gridNode.type.name !== "grid") return false;
  const tr = replaceNodeWithParagraphSelection(
    ed.state.tr,
    context.gridPos,
    context.gridNode.nodeSize,
    ed.state.schema,
  );
  ed.view.dispatch(tr.scrollIntoView());
  ed.commands.focus();
  return true;
}

export function performGridAction(
  ed: Editor,
  action: BlockEditorGridAction,
  contextOverride?: SelectedGridHandle | null,
) {
  switch (action) {
    case "addColumn":
      return replaceGridSelection(ed, (columns, context) => {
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
      }, contextOverride);
    case "removeColumn":
      return replaceGridSelection(ed, (columns, context) => {
        if (columns.length <= 2) {
          return null;
        }
        const removalIndex = Math.max(0, Math.min(context.columnIndex, columns.length - 1));
        const nextColumns = columns.filter((_, index) => index !== removalIndex);
        return {
          columns: nextColumns,
          focusColumnIndex: Math.max(0, removalIndex - 1),
        };
      }, contextOverride);
    case "deleteGrid":
      return deleteSelectedGridWithContext(ed, contextOverride);
  }
}

export function getSelectedExtensionContext(ed: Editor): ExtensionSelectionContext | null {
  const resolvedFrom = ed.state.selection.$from;
  const nodeAfter = resolvedFrom.nodeAfter;
  if (
    nodeAfter &&
    (nodeAfter.type.name === "extensionCallout" ||
      nodeAfter.type.name === "extensionButton" ||
      nodeAfter.type.name === "extensionPlaceholder")
  ) {
    return {
      node: nodeAfter,
      nodePos: ed.state.selection.from,
      nodeType: nodeAfter.type.name as ExtensionEditorNodeType,
    };
  }
  for (let depth = resolvedFrom.depth; depth >= 0; depth -= 1) {
    const current = resolvedFrom.node(depth);
    if (
      current.type.name === "extensionCallout" ||
      current.type.name === "extensionButton" ||
      current.type.name === "extensionPlaceholder"
    ) {
      return {
        node: current,
        nodePos: resolvedFrom.before(depth),
        nodeType: current.type.name as ExtensionEditorNodeType,
      };
    }
  }
  return null;
}

export function focusEditorSelection(ed: Editor, selection: FocusSelectionRequest) {
  const docSize = ed.state.doc.content.size;
  const from = Math.max(1, Math.min(selection.from, docSize));
  const to = Math.max(from, Math.min(selection.to, docSize));
  ed.chain().focus().setTextSelection({ from, to }).scrollIntoView().run();
}

export function computeReadingStats(ed: Editor): { wordCount: number; readingTime: string } {
  const text = ed.state.doc.textContent;
  const wordCount =
    typeof ed.storage.characterCount?.words === "function"
      ? Number(ed.storage.characterCount.words())
      : text.split(/\s+/).filter((word) => word.length > 0).length;
  return {
    wordCount,
    readingTime: `${Math.max(1, Math.ceil(wordCount / 200))} min read`,
  };
}

export function computeCharacterCount(ed: Editor): number {
  if (typeof ed.storage.characterCount?.characters === "function") {
    return Number(ed.storage.characterCount.characters());
  }
  return ed.state.doc.textContent.length;
}

export function readEditorSurfaceSnapshot(
  ed: Editor,
  customNodes: ExtensionNodeType[],
  allowedNodes?: string[],
): EditorSurfaceSnapshot {
  const readingStats = computeReadingStats(ed);
  const selectedGrid = getSelectedGridContext(ed);
  const gridSelected = Boolean(selectedGrid);
  const selectedExtensionHandle = readSelectedExtensionHandle(ed, customNodes);

  return {
    characterCount: computeCharacterCount(ed),
    wordCount: readingStats.wordCount,
    readingTime: readingStats.readingTime,
    selectedImage: readSelectedImage(ed),
    selectedExtensionBlock: buildSelectedExtensionBlock(selectedExtensionHandle),
    selectedExtensionHandle,
    selectedGridHandle: selectedGrid
      ? {
        gridPos: selectedGrid.gridPos,
        columnIndex: selectedGrid.columnIndex,
        columnCount: selectedGrid.gridNode.childCount ?? 0,
      }
      : null,
    inspectorSelectionKey: readInspectorSelectionKey(ed, selectedGrid, selectedExtensionHandle),
    tableSelected: !gridSelected && ed.isActive("table"),
    gridSelected,
    selectedGridColumns: selectedGrid?.gridNode.childCount ?? 0,
    invisibleCharactersVisible: readInvisibleCharactersVisible(ed),
    toolbarState: readEditorToolbarState(ed, allowedNodes),
  };
}

function readInspectorSelectionKey(
  ed: Editor,
  selectedGrid: GridSelectionContext | null,
  selectedExtensionHandle: SelectedExtensionBlockHandle | null,
) {
  if (selectedGrid) {
    return `grid:${selectedGrid.gridPos}:${selectedGrid.columnIndex}:${selectedGrid.gridNode.childCount ?? 0}`;
  }
  if (selectedExtensionHandle) {
    return `extension:${selectedExtensionHandle.nodePos}:${selectedExtensionHandle.nodeType}`;
  }
  const selection = ed.state.selection;
  if (selection instanceof NodeSelection) {
    if (selection.node.type.name === "table") {
      return `table:${selection.from}`;
    }
    if (selection.node.type.name === "image") {
      return `image:${selection.from}`;
    }
  }
  if (ed.isActive("image")) {
    return `image:${selection.from}`;
  }
  return null;
}

export function readSelectedImage(ed: Editor): BlockEditorSelectedImage | null {
  if (!ed.isActive("image")) return null;
  const attrs = ed.getAttributes("image");
  return {
    src: String(attrs.src ?? ""),
    alt: typeof attrs.alt === "string" ? attrs.alt : "",
    assetId: typeof attrs.assetId === "string" ? attrs.assetId : "",
  };
}

export function readCurrentTextColor(ed: Editor): string | null {
  const color = String(ed.getAttributes("textStyle").color ?? "").trim();
  return color || null;
}

export function readCurrentFontFamily(ed: Editor): string | null {
  const fontFamily = String(ed.getAttributes("textStyle").fontFamily ?? "").trim();
  return fontFamily || null;
}

export function readCurrentFontSize(ed: Editor): string | null {
  const fontSize = String(ed.getAttributes("textStyle").fontSize ?? "").trim();
  return fontSize || null;
}

export function readCurrentLineHeight(ed: Editor): string | null {
  const lineHeight = String(ed.getAttributes("textStyle").lineHeight ?? "").trim();
  return lineHeight || null;
}

export function readCurrentBackgroundColor(ed: Editor): string | null {
  const backgroundColor = String(ed.getAttributes("textStyle").backgroundColor ?? "").trim();
  return backgroundColor || null;
}

export function readInvisibleCharactersVisible(ed: Editor): boolean {
  const visibility = ed.storage.invisibleCharacters?.visibility;
  return typeof visibility === "function" ? Boolean(visibility()) : false;
}

export function readSlashMenuPosition(ed: Editor): MenuPosition | null {
  if (!ed.state.selection.empty) return null;
  const { from } = ed.state.selection;
  const textBefore = ed.state.doc.textBetween(Math.max(0, from - 1), from);
  if (!(from === 1 || textBefore === "" || /\s/.test(textBefore))) {
    return null;
  }
  const coords = ed.view.coordsAtPos(from);
  return {
    x: coords.left,
    y: coords.bottom + 4,
  };
}

export function readSelectedExtensionHandle(
  ed: Editor,
  customNodes: ExtensionNodeType[],
): SelectedExtensionBlockHandle | null {
  const context = getSelectedExtensionContext(ed);
  if (!context) return null;
  const extensionKey = typeof context.node.attrs.extensionKey === "string"
    ? context.node.attrs.extensionKey
    : "";
  const supportLevel =
    context.nodeType === "extensionPlaceholder"
      ? String(context.node.attrs.supportLevel || "unsupported")
      : "complete";
  return {
    nodeType: context.nodeType,
    nodePos: context.nodePos,
    attrs: { ...context.node.attrs },
    definition: resolveExtensionNodeType(extensionKey, customNodes),
    supportLevel: supportLevel as "complete" | "partial" | "unsupported",
  };
}

export function buildSelectedExtensionBlock(
  handle: SelectedExtensionBlockHandle | null,
): BlockEditorSelectedExtensionBlock | null {
  if (!handle) return null;
  return {
    kind:
      handle.nodeType === "extensionCallout"
        ? "callout"
        : handle.nodeType === "extensionButton"
          ? "button"
          : "placeholder",
    attrs: { ...handle.attrs },
    displayLabel:
      handle.definition?.editor_label ||
      handle.definition?.name ||
      String(handle.attrs.label || handle.attrs.extensionKey || "Custom block"),
    extensionKey:
      typeof handle.attrs.extensionKey === "string" ? handle.attrs.extensionKey : undefined,
    supportLevel: handle.supportLevel,
  };
}

export function updateSelectedExtensionNodeAttrs(
  ed: Editor,
  nodePos: number,
  nodeType: ExtensionEditorNodeType,
  attrs: Record<string, unknown>,
) {
  const node = ed.state.doc.nodeAt(nodePos);
  if (!node || node.type.name !== nodeType) return false;
  const tr = ed.state.tr.setNodeMarkup(nodePos, undefined, {
    ...node.attrs,
    ...attrs,
  });
  ed.view.dispatch(tr);
  ed.commands.focus();
  return true;
}

export function readEditorToolbarState(
  ed: Editor,
  allowedNodes?: string[],
): BlockEditorToolbarState {
  const focusContext = readToolbarFocusContext(ed);
  const selectedNodeType = focusContext.nodeSelectionType;
  const hasNodeSelection = Boolean(selectedNodeType);
  const isMediaLikeNodeSelection =
    hasNodeSelection &&
    !["paragraph", "heading", "blockquote", "codeBlock", "listItem", "taskItem"].includes(
      selectedNodeType!,
    );
  const inCodeLikeBlock =
    focusContext.ancestorTypes.has("codeBlock") || focusContext.ancestorTypes.has("blockMath");
  const inListItem =
    focusContext.ancestorTypes.has("listItem") || focusContext.ancestorTypes.has("taskItem");
  const textFormattingVisible = !hasNodeSelection && !inCodeLikeBlock;
  const blockTransformVisible = !isMediaLikeNodeSelection;
  const alignmentVisible =
    textFormattingVisible &&
    !inListItem &&
    (ed.isActive("paragraph") || ed.isActive("heading") || ed.isActive("blockquote"));

  return {
    active: {
      bold: ed.isActive("bold"),
      italic: ed.isActive("italic"),
      underline: ed.isActive("underline"),
      strike: ed.isActive("strike"),
      highlight: ed.isActive("highlight"),
      mention: ed.isActive("mention"),
      inlineMath: ed.isActive("inlineMath"),
      subscript: ed.isActive("subscript"),
      superscript: ed.isActive("superscript"),
      inlineCode: ed.isActive("code"),
      toggleLink: ed.isActive("link"),
      alignLeft: ed.isActive({ textAlign: "left" }),
      alignCenter: ed.isActive({ textAlign: "center" }),
      alignRight: ed.isActive({ textAlign: "right" }),
      heading1: ed.isActive("heading", { level: 1 }),
      heading2: ed.isActive("heading", { level: 2 }),
      heading3: ed.isActive("heading", { level: 3 }),
      bulletList: ed.isActive("bulletList"),
      orderedList: ed.isActive("orderedList"),
      taskList: ed.isActive("taskList"),
      blockquote: ed.isActive("blockquote"),
      codeBlock: ed.isActive("codeBlock"),
    },
    visible: {
      bold: textFormattingVisible,
      italic: textFormattingVisible,
      underline: textFormattingVisible,
      strike: textFormattingVisible,
      highlight: textFormattingVisible,
      mention: textFormattingVisible,
      inlineMath: textFormattingVisible,
      subscript: textFormattingVisible,
      superscript: textFormattingVisible,
      inlineCode: textFormattingVisible,
      toggleLink: textFormattingVisible,
      heading1: blockTransformVisible && isBlockEditorCommandAllowed("heading1", allowedNodes),
      heading2: blockTransformVisible && isBlockEditorCommandAllowed("heading2", allowedNodes),
      heading3: blockTransformVisible && isBlockEditorCommandAllowed("heading3", allowedNodes),
      bulletList: blockTransformVisible && isBlockEditorCommandAllowed("bulletList", allowedNodes),
      orderedList:
        blockTransformVisible && isBlockEditorCommandAllowed("orderedList", allowedNodes),
      taskList: blockTransformVisible && isBlockEditorCommandAllowed("taskList", allowedNodes),
      blockquote: blockTransformVisible && isBlockEditorCommandAllowed("blockquote", allowedNodes),
      codeBlock: blockTransformVisible && isBlockEditorCommandAllowed("codeBlock", allowedNodes),
      alignLeft: alignmentVisible,
      alignCenter: alignmentVisible,
      alignRight: alignmentVisible,
      divider: blockTransformVisible && isBlockEditorCommandAllowed("divider", allowedNodes),
      insertImage: isBlockEditorCommandAllowed("insertImage", allowedNodes),
      insertAudio: isBlockEditorCommandAllowed("insertAudio", allowedNodes),
      insertFile: isBlockEditorCommandAllowed("insertFile", allowedNodes),
      insertEmbed: isBlockEditorCommandAllowed("insertEmbed", allowedNodes),
      insertTwitch: isBlockEditorCommandAllowed("insertTwitch", allowedNodes),
      insertTable: isBlockEditorCommandAllowed("insertTable", allowedNodes),
      insertGrid: isBlockEditorCommandAllowed("insertGrid", allowedNodes),
    },
    disabled: {
      undo: !ed.can().undo(),
      redo: !ed.can().redo(),
    },
  };
}

function readToolbarFocusContext(ed: Editor): {
  nodeSelectionType: string | null;
  ancestorTypes: Set<string>;
} {
  const selection = ed.state.selection;
  const ancestorTypes = new Set<string>();
  for (let depth = 0; depth <= selection.$from.depth; depth += 1) {
    ancestorTypes.add(selection.$from.node(depth).type.name);
  }
  return {
    nodeSelectionType: selection instanceof NodeSelection ? selection.node.type.name : null,
    ancestorTypes,
  };
}

export function executeToolbarAction(
  ed: Editor,
  action: BlockEditorToolbarAction,
  options: {
    allowedNodes?: string[];
    requestLinkValue?: (currentHref: string) => string | null | undefined;
  } = {},
): ToolbarActionExecutionResult {
  if (!isBlockEditorCommandAllowed(action, options.allowedNodes)) {
    return { kind: "blocked" };
  }
  switch (action) {
    case "undo":
      ed.chain().focus().undo().run();
      return { kind: "handled" };
    case "redo":
      ed.chain().focus().redo().run();
      return { kind: "handled" };
    case "bold":
      ed.chain().focus().toggleBold().run();
      return { kind: "handled" };
    case "italic":
      ed.chain().focus().toggleItalic().run();
      return { kind: "handled" };
    case "underline":
      ed.chain().focus().toggleUnderline().run();
      return { kind: "handled" };
    case "strike":
      ed.chain().focus().toggleStrike().run();
      return { kind: "handled" };
    case "highlight":
      ed.chain().focus().toggleHighlight({ color: "#fef08a" }).run();
      return { kind: "handled" };
    case "mention": {
      const { from, to } = ed.state.selection;
      const selectedText = ed.state.doc.textBetween(from, to, " ").trim();
      const label = selectedText || prompt("Mention label:", "")?.trim() || "";
      if (!label) return { kind: "blocked" };
      if (from !== to) {
        ed.chain().focus().deleteSelection().insertContent({
          type: "mention",
          attrs: {
            id: slugifyMentionID(label),
            label,
            mentionSuggestionChar: "@",
          },
        }).run();
        return { kind: "handled" };
      }
      ed.chain().focus().insertContent({
        type: "mention",
        attrs: {
          id: slugifyMentionID(label),
          label,
          mentionSuggestionChar: "@",
        },
      }).run();
      return { kind: "handled" };
    }
    case "inlineMath": {
      const { from, to } = ed.state.selection;
      const selectedText = ed.state.doc.textBetween(from, to, "");
      if (from !== to) {
        const latex = selectedText.trim();
        if (!latex) return { kind: "blocked" };
        ed
          .chain()
          .focus()
          .deleteSelection()
          .insertInlineMath({ latex })
          .run();
        return { kind: "handled" };
      }
      const latex = prompt("Inline LaTeX:", "")?.trim() ?? "";
      if (!latex) return { kind: "blocked" };
      ed.chain().focus().insertInlineMath({ latex }).run();
      return { kind: "handled" };
    }
    case "subscript":
      ed.chain().focus().toggleSubscript().run();
      return { kind: "handled" };
    case "superscript":
      ed.chain().focus().toggleSuperscript().run();
      return { kind: "handled" };
    case "inlineCode":
      ed.chain().focus().toggleCode().run();
      return { kind: "handled" };
    case "toggleLink":
      if (ed.isActive("link")) {
        ed.chain().focus().unsetLink().run();
        return { kind: "handled" };
      }
      {
        const currentHref = String(ed.getAttributes("link").href ?? "");
        const nextHref = options.requestLinkValue?.(currentHref)?.trim() ?? "";
        if (!nextHref) return { kind: "blocked" };
        ed.chain().focus().setLink({ href: nextHref }).run();
        return { kind: "handled" };
      }
    case "alignLeft":
      ed.chain().focus().setTextAlign("left").run();
      return { kind: "handled" };
    case "alignCenter":
      ed.chain().focus().setTextAlign("center").run();
      return { kind: "handled" };
    case "alignRight":
      ed.chain().focus().setTextAlign("right").run();
      return { kind: "handled" };
    case "heading1":
      ed.chain().focus().toggleHeading({ level: 1 }).run();
      return { kind: "handled" };
    case "heading2":
      ed.chain().focus().toggleHeading({ level: 2 }).run();
      return { kind: "handled" };
    case "heading3":
      ed.chain().focus().toggleHeading({ level: 3 }).run();
      return { kind: "handled" };
    case "bulletList":
      ed.chain().focus().toggleBulletList().run();
      return { kind: "handled" };
    case "orderedList":
      ed.chain().focus().toggleOrderedList().run();
      return { kind: "handled" };
    case "taskList":
      ed.chain().focus().toggleTaskList().run();
      return { kind: "handled" };
    case "blockquote":
      ed.chain().focus().toggleBlockquote().run();
      return { kind: "handled" };
    case "codeBlock":
      ed.chain().focus().toggleCodeBlock().run();
      return { kind: "handled" };
    case "divider":
      ed.chain().focus().setHorizontalRule().run();
      return { kind: "handled" };
    case "insertImage":
      return { kind: "open_image_picker" };
    case "insertAudio":
      return { kind: "open_audio_picker" };
    case "insertFile":
      return { kind: "open_file_picker" };
    case "insertEmbed": {
      const nextUrl = prompt("Embed URL (supported: CodePen, GitHub Gist):", "")?.trim() ?? "";
      if (!nextUrl) return { kind: "blocked" };
      return insertEmbedIntoEditor(ed, nextUrl) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "insertTwitch": {
      const nextUrl = prompt("Twitch URL:", "")?.trim() ?? "";
      if (!nextUrl) return { kind: "blocked" };
      return insertTwitchIntoEditor(ed, nextUrl) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "insertTable":
      insertTableIntoEditor(ed);
      return { kind: "handled" };
    case "insertGrid":
      insertGridIntoEditor(ed);
      return { kind: "handled" };
  }
}

export function setEditorTextColor(ed: Editor, color: string) {
  ed.chain().focus().setColor(color).run();
}

export function clearEditorTextColor(ed: Editor) {
  ed.chain().focus().unsetColor().run();
}

export function setEditorBackgroundColor(ed: Editor, color: string) {
  ed.chain().focus().setBackgroundColor(color).run();
}

export function clearEditorBackgroundColor(ed: Editor) {
  ed.chain().focus().unsetBackgroundColor().run();
}

export function setEditorFontFamily(ed: Editor, fontFamily: string) {
  ed.chain().focus().setFontFamily(fontFamily).run();
}

export function clearEditorFontFamily(ed: Editor) {
  ed.chain().focus().unsetFontFamily().run();
}

export function setEditorFontSize(ed: Editor, fontSize: string) {
  ed.chain().focus().setFontSize(fontSize).run();
}

export function clearEditorFontSize(ed: Editor) {
  ed.chain().focus().unsetFontSize().run();
}

export function setEditorLineHeight(ed: Editor, lineHeight: string) {
  ed.chain().focus().setLineHeight(lineHeight).run();
}

export function clearEditorLineHeight(ed: Editor) {
  ed.chain().focus().unsetLineHeight().run();
}

export function toggleEditorInvisibleCharacters(ed: Editor) {
  ed.chain().focus().toggleInvisibleCharacters().run();
}

export function insertEmojiIntoEditor(ed: Editor, shortcode: string) {
  const normalized = shortcode.trim().replace(/^:+|:+$/g, "");
  if (!normalized) return false;
  return ed.chain().focus().setEmoji(normalized).run();
}

export function deleteSelectedExtensionBlock(
  ed: Editor,
  selection: SelectedExtensionBlockHandle,
) {
  const node = ed.state.doc.nodeAt(selection.nodePos);
  if (!node || node.type.name !== selection.nodeType) return false;
  const tr = replaceNodeWithParagraphSelection(
    ed.state.tr,
    selection.nodePos,
    node.nodeSize,
    ed.state.schema,
  );
  ed.view.dispatch(tr.scrollIntoView());
  ed.commands.focus();
  return true;
}

export function insertAssetImageIntoEditor(
  ed: Editor,
  image: { src: string; alt?: string; assetId?: string },
) {
  ed
    .chain()
    .focus()
    .insertContent([
      {
        type: "image",
        attrs: {
          src: image.src,
          alt: image.alt ?? "",
          assetId: image.assetId ?? "",
        },
      },
      { type: "paragraph" },
    ])
    .run();
}

export function insertAssetFileIntoEditor(
  ed: Editor,
  file: { href: string; label: string; assetId?: string; contentType?: string; sizeBytes?: number },
) {
  ed
    .chain()
    .focus()
    .insertContent([
      {
        type: "file",
        attrs: {
          href: file.href,
          label: file.label,
          assetId: file.assetId ?? "",
          contentType: file.contentType ?? "",
          sizeBytes: file.sizeBytes ?? 0,
        },
      },
      { type: "paragraph" },
    ])
    .run();
}

export function insertAssetAudioIntoEditor(
  ed: Editor,
  audio: { src: string; label?: string; assetId?: string; contentType?: string; sizeBytes?: number },
) {
  ed
    .chain()
    .focus()
    .insertContent([
      {
        type: "audio",
        attrs: {
          src: audio.src,
          label: audio.label ?? "",
          assetId: audio.assetId ?? "",
          contentType: audio.contentType ?? "",
          sizeBytes: audio.sizeBytes ?? 0,
        },
      },
      { type: "paragraph" },
    ])
    .run();
}

export function replaceSelectedImageInEditor(
  ed: Editor,
  image: { src: string; alt?: string; assetId?: string },
) {
  ed
    .chain()
    .focus()
    .updateAttributes("image", {
      src: image.src,
      alt: image.alt ?? "",
      assetId: image.assetId ?? "",
    })
    .run();
}

export function updateSelectedImageAltInEditor(ed: Editor, alt: string) {
  ed.chain().focus().updateAttributes("image", { alt }).run();
}

export function removeSelectedImageFromEditor(ed: Editor) {
  ed.chain().focus().deleteSelection().run();
}

export function insertTableIntoEditor(ed: Editor) {
  ed
    .chain()
    .focus()
    .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
    .createParagraphNear()
    .run();
}

export function insertGridIntoEditor(ed: Editor, columns = 2) {
  ed
    .chain()
    .focus()
    .insertContent([createGridContent(columns), { type: "paragraph" }])
    .run();
}

export function insertDetailsIntoEditor(ed: Editor) {
  ed
    .chain()
    .focus()
    .insertContent({
      type: "details",
      attrs: { open: true },
      content: [
        {
          type: "detailsSummary",
          content: [{ type: "text", text: "Details summary" }],
        },
        {
          type: "detailsContent",
          content: [{ type: "paragraph", content: [{ type: "text", text: "Add expandable content here." }] }],
        },
      ],
    })
    .run();
}

export function insertYoutubeIntoEditor(ed: Editor, src: string) {
  return ed.chain().focus().setYoutubeVideo({ src }).createParagraphNear().run();
}

export function insertTwitchIntoEditor(ed: Editor, src: string) {
  return ed.chain().focus().setTwitchVideo({ src }).createParagraphNear().run();
}

export function insertEmbedIntoEditor(ed: Editor, input: string) {
  const normalized = normalizeEmbedInput(input);
  if (!normalized) return false;
  return ed
    .chain()
    .focus()
    .insertContent([
      {
        type: "embed",
        attrs: normalized,
      },
      { type: "paragraph" },
    ])
    .run();
}

export function insertMermaidIntoEditor(ed: Editor, code: string) {
  const normalizedCode = code.trim();
  if (!normalizedCode) return false;
  return ed
    .chain()
    .focus()
    .insertContent([
      {
        type: "mermaid",
        attrs: {
          code: normalizedCode,
          title: "Mermaid diagram",
        },
      },
      { type: "paragraph" },
    ])
    .run();
}

export function insertBlockMathIntoEditor(ed: Editor, latex: string) {
  return ed.chain().focus().insertBlockMath({ latex }).createParagraphNear().run();
}

export function performTableAction(ed: Editor, action: BlockEditorTableAction) {
  switch (action) {
    case "addRowBefore":
      ed.chain().focus().addRowBefore().run();
      return;
    case "addRowAfter":
      ed.chain().focus().addRowAfter().run();
      return;
    case "deleteRow":
      ed.chain().focus().deleteRow().run();
      return;
    case "addColumnBefore":
      ed.chain().focus().addColumnBefore().run();
      return;
    case "addColumnAfter":
      ed.chain().focus().addColumnAfter().run();
      return;
    case "deleteColumn":
      ed.chain().focus().deleteColumn().run();
      return;
    case "toggleHeaderRow":
      ed.chain().focus().toggleHeaderRow().run();
      return;
    case "deleteTable":
      ed.chain().focus().deleteTable().run();
      return;
  }
}

export function insertCustomBlockIntoEditor(ed: Editor, block: ExtensionNodeType) {
  if (extensionNodeSupportLevel(block) !== "complete") return false;
  const defaults = extensionNodeDefaults(block);
  switch (block.style) {
    case "callout":
      ed
        .chain()
        .focus()
        .insertContent([
          {
            type: "extensionCallout",
            attrs: {
              extensionKey: block.key,
              tone: String(defaults.tone ?? "info"),
              title: String(defaults.title ?? ""),
              body: String(defaults.body ?? ""),
            },
          },
          { type: "paragraph" },
        ])
        .run();
      return true;
    case "button":
      ed
        .chain()
        .focus()
        .insertContent([
          {
            type: "extensionButton",
            attrs: {
              extensionKey: block.key,
              label: String(defaults.label ?? "Learn more"),
              url: String(defaults.url ?? "/"),
              variant: String(defaults.variant ?? "primary"),
            },
          },
          { type: "paragraph" },
        ])
        .run();
      return true;
    default:
      return false;
  }
}

export function executeSlashCommand(
  ed: Editor,
  command: BlockEditorSlashCommandId,
  options: {
    customNodes: ExtensionNodeType[];
    allowedNodes?: string[];
  },
): SlashCommandExecutionResult {
  const { from } = ed.state.selection;
  ed.chain().focus().deleteRange({ from: from - 1, to: from }).run();
  const allowCommand = (commandId: BlockEditorSlashCommandId) =>
    isBlockEditorCommandAllowed(commandId, options.allowedNodes);

  switch (command) {
    case "paragraph":
      ed.chain().focus().setParagraph().run();
      return { kind: "handled" };
    case "heading1":
      ed.chain().focus().toggleHeading({ level: 1 }).run();
      return { kind: "handled" };
    case "heading2":
      ed.chain().focus().toggleHeading({ level: 2 }).run();
      return { kind: "handled" };
    case "heading3":
      ed.chain().focus().toggleHeading({ level: 3 }).run();
      return { kind: "handled" };
    case "bulletList":
      ed.chain().focus().toggleBulletList().run();
      return { kind: "handled" };
    case "orderedList":
      ed.chain().focus().toggleOrderedList().run();
      return { kind: "handled" };
    case "taskList":
      ed.chain().focus().toggleTaskList().run();
      return { kind: "handled" };
    case "blockquote":
      ed.chain().focus().toggleBlockquote().run();
      return { kind: "handled" };
    case "codeBlock":
      ed.chain().focus().toggleCodeBlock().run();
      return { kind: "handled" };
    case "horizontalRule":
      ed.chain().focus().setHorizontalRule().run();
      return { kind: "handled" };
    case "image":
      return allowCommand("image") ? { kind: "open_image_picker" } : { kind: "blocked" };
    case "audio":
      return allowCommand("audio") ? { kind: "open_audio_picker" } : { kind: "blocked" };
    case "file":
      return allowCommand("file") ? { kind: "open_file_picker" } : { kind: "blocked" };
    case "embed": {
      if (!allowCommand("embed")) return { kind: "blocked" };
      const nextUrl = prompt("Embed URL (supported: CodePen, GitHub Gist):")?.trim() ?? "";
      if (!nextUrl) return { kind: "blocked" };
      return insertEmbedIntoEditor(ed, nextUrl) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "table":
      if (!allowCommand("table")) return { kind: "blocked" };
      insertTableIntoEditor(ed);
      return { kind: "handled" };
    case "grid":
      if (!allowCommand("grid")) return { kind: "blocked" };
      insertGridIntoEditor(ed);
      return { kind: "handled" };
    case "details":
      if (!allowCommand("details")) return { kind: "blocked" };
      insertDetailsIntoEditor(ed);
      return { kind: "handled" };
    case "youtube": {
      if (!allowCommand("youtube")) return { kind: "blocked" };
      const nextUrl = prompt("YouTube URL:")?.trim() ?? "";
      if (!nextUrl) return { kind: "blocked" };
      return insertYoutubeIntoEditor(ed, nextUrl) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "twitch": {
      if (!allowCommand("twitch")) return { kind: "blocked" };
      const nextUrl = prompt("Twitch URL:")?.trim() ?? "";
      if (!nextUrl) return { kind: "blocked" };
      return insertTwitchIntoEditor(ed, nextUrl) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "blockMath": {
      if (!allowCommand("blockMath")) return { kind: "blocked" };
      const nextLatex = prompt("LaTeX:")?.trim() ?? "";
      if (!nextLatex) return { kind: "blocked" };
      return insertBlockMathIntoEditor(ed, nextLatex) ? { kind: "handled" } : { kind: "blocked" };
    }
    case "mermaid": {
      if (!allowCommand("mermaid")) return { kind: "blocked" };
      const nextCode = prompt("Mermaid source:")?.trim() ?? "";
      if (!nextCode) return { kind: "blocked" };
      return insertMermaidIntoEditor(ed, nextCode) ? { kind: "handled" } : { kind: "blocked" };
    }
    default: {
      const customNode = options.customNodes.find((node) => node.key === command);
      if (!customNode) return { kind: "unhandled" };
      if (!allowCommand(customNode.key)) return { kind: "blocked" };
      return insertCustomBlockIntoEditor(ed, customNode)
        ? { kind: "handled" }
        : { kind: "blocked" };
    }
  }
}

function gridColumnFocusPos(gridPos: number, gridNode: any, columnIndex: number): number {
  let pos = gridPos + 1;
  for (let index = 0; index < columnIndex; index += 1) {
    pos += gridNode.child(index).nodeSize;
  }
  return Math.min(pos + 1, gridPos + gridNode.nodeSize - 2);
}
