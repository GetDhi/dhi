import { Editor, type JSONContent } from "@tiptap/core";
import StarterKit from "@tiptap/starter-kit";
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
import { TextSelection } from "@tiptap/pm/state";
import { ySyncPluginKey } from "@tiptap/y-tiptap";
import { common, createLowlight } from "lowlight";
import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
import type { ReviewSuggestionKind, ReviewSuggestionPayload } from "$lib/api/content";
import type { ExtensionBlockType } from "$lib/api/extensions";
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
  createGridContent,
  emptyGridColumn,
  ExtensionButtonNode,
  ExtensionCalloutNode,
  ExtensionPlaceholderNode,
  GridColumnNode,
  GridNode,
  normalizeLegacyGridMarkup,
  normalizeGridColumn,
  replaceNodeWithParagraphSelection,
  ReviewSuggestionTextMark,
  reviewAnchorPluginKey,
  ReviewAnchorsExtension,
  SuggestionPreviewMark,
  type ExtensionEditorNodeType,
} from "./tiptap-document-extensions";
import {
  extensionBlockDefaults,
  extensionBlockSupportLevel,
  resolveExtensionBlockType,
} from "./extension-blocks";

export type GridSelectionContext = {
  gridNode: any;
  gridPos: number;
  columnIndex: number;
};

export type ExtensionSelectionContext = {
  node: any;
  nodePos: number;
  nodeType: ExtensionEditorNodeType;
};

export type ReviewTextSelection = {
  kind: "text_selection";
  from: number;
  to: number;
  quote: string;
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
  definition: ExtensionBlockType | null;
  supportLevel?: "complete" | "partial" | "unsupported";
};

export type SlashCommandExecutionResult =
  | { kind: "handled" }
  | { kind: "open_image_picker" }
  | { kind: "blocked" }
  | { kind: "unhandled" };

export type ToolbarActionExecutionResult =
  | { kind: "handled" }
  | { kind: "open_image_picker" }
  | { kind: "blocked" };

export type EditorSurfaceSnapshot = {
  wordCount: number;
  readingTime: string;
  selectedImage: BlockEditorSelectedImage | null;
  selectedExtensionBlock: BlockEditorSelectedExtensionBlock | null;
  selectedExtensionHandle: SelectedExtensionBlockHandle | null;
  tableSelected: boolean;
  gridSelected: boolean;
  selectedGridColumns: number;
  reviewSelection: ReviewTextSelection | null;
  reviewSelectionRect: EditorViewportRect | null;
  toolbarState: BlockEditorToolbarState;
};

export type MenuPosition = {
  x: number;
  y: number;
};

export type ReviewAnchorState = {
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

type SuggestionPreviewState = {
  from: number;
  to: number;
  text: string;
  requestKey: string;
  anchorFrom: number;
  anchorTo: number;
};

export type FocusSelectionRequest = {
  from: number;
  to: number;
  requestKey: string;
};

export type SelectionReplacementRequest = {
  kind?: "text";
  from: number;
  to: number;
  text: string;
  expectedQuote?: string;
  requestKey: string;
} | {
  kind: "format";
  from: number;
  to: number;
  payload: ReviewSuggestionPayload;
  expectedQuote?: string;
  requestKey: string;
};

export type SuggestionCaptureRequest = {
  kind: "text";
  anchor: ReviewTextSelection;
  suggestedText: string;
  rect: EditorViewportRect | null;
  operation:
    | "insert_text"
    | "replace_text"
    | "delete_backward"
    | "delete_forward"
    | "insert_paste"
    | "insert_line_break";
} | {
  kind: "format";
  anchor: ReviewTextSelection;
  rect: EditorViewportRect | null;
  payload: ReviewSuggestionPayload;
  operation: "toolbar_action";
};

export type DocumentEditorUpdateOrigin = "local" | "remote" | "suggestion_preview";

const suggestionPreviewTransactionKey = "dhi-suggestion-preview";

export type CreateDocumentEditorOptions = {
  element: HTMLElement;
  content: string;
  placeholder: string;
  editable?: boolean;
  getSuggestionMode?: () => boolean;
  collaborationSession?: DocumentCollabSession | null;
  onRequestSlashMenu: (position: MenuPosition) => void;
  onReviewAnchorClick?: (payload: { threadId: string; rect: EditorViewportRect | null }) => void;
  onSuggestCapture?: (payload: SuggestionCaptureRequest) => void;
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
      placeholder: options.placeholder,
      lowlight,
      collaborationSession: options.collaborationSession,
    }),
    content: normalizedContent || "",
    editorProps: buildDocumentEditorProps({
      getEditor: () => editor,
      getSuggestionMode: options.getSuggestionMode ?? (() => false),
      onRequestSlashMenu: options.onRequestSlashMenu,
      onReviewAnchorClick: options.onReviewAnchorClick,
      onSuggestCapture: options.onSuggestCapture,
    }),
    onUpdate: ({ editor: ed, transaction }) => {
      const html = ed.getHTML();
      const origin =
        transaction.getMeta(suggestionPreviewTransactionKey)
          ? "suggestion_preview"
          : options.collaborationSession && transaction.getMeta(ySyncPluginKey)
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
  placeholder,
  lowlight,
  collaborationSession,
}: {
  placeholder: string;
  lowlight: any;
  collaborationSession?: DocumentCollabSession | null;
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
    ExtensionCalloutNode,
    ExtensionButtonNode,
    ExtensionPlaceholderNode,
    Table.configure({ resizable: true }),
    TableRow,
    TableCell,
    TableHeader,
    CodeBlockLowlight.configure({ lowlight }),
    SuggestionPreviewMark,
    ReviewSuggestionTextMark,
    ReviewAnchorsExtension,
    ...collaborationExtensions,
  ];
}

export function buildDocumentEditorProps(options: {
  getEditor: () => Editor | undefined;
  getSuggestionMode: () => boolean;
  onRequestSlashMenu: (position: MenuPosition) => void;
  onReviewAnchorClick?: (payload: { threadId: string; rect: EditorViewportRect | null }) => void;
  onSuggestCapture?: (payload: SuggestionCaptureRequest) => void;
}) {
  return {
    attributes: {
      class:
        "editor-document max-w-none min-h-[320px] px-8 py-8 focus:outline-none",
    },
    handleKeyDown: (_view: unknown, event: KeyboardEvent) => {
      const editor = options.getEditor();
      if (options.getSuggestionMode() && editor) {
        const activePreview = readSuggestionPreviewAtSelection(editor);
        if (event.key === "Enter" && !event.shiftKey && !event.metaKey && !event.ctrlKey && !event.altKey) {
          if (editor.state.selection.empty) {
            insertSuggestionPreviewText(editor, "\n");
            return true;
          }
          const payload = buildSuggestionCapture(editor, editor.state.selection.from, editor.state.selection.to, "\n", "insert_line_break");
          if (payload) {
            options.onSuggestCapture?.(payload);
            return true;
          }
        }
        if (event.key === "Backspace" || event.key === "Delete") {
          if (activePreview && selectionInteractsWithSuggestionPreview(editor, activePreview, event.key)) {
            deleteWithinSuggestionPreview(editor, activePreview, event.key);
            return true;
          }
          const deletionRange = readDeletionRange(editor, event.key === "Backspace" ? "backward" : "forward");
          if (deletionRange) {
            const payload = buildSuggestionCapture(
              editor,
              deletionRange.from,
              deletionRange.to,
              "",
              event.key === "Backspace" ? "delete_backward" : "delete_forward",
            );
            if (payload) {
              options.onSuggestCapture?.(payload);
              const nextCursorPos = deletionRange.from;
              setTimeout(() => {
                const liveEditor = options.getEditor();
                if (!liveEditor || liveEditor.isDestroyed) return;
                liveEditor.view.dispatch(
                  liveEditor.state.tr.setSelection(
                    TextSelection.create(liveEditor.state.doc, nextCursorPos, nextCursorPos),
                  ),
                );
              }, 0);
              return true;
            }
          }
        }
      }
      if (event.key !== "/") return false;
      if (!editor || !editor.state.selection.empty) return false;
      if (options.getSuggestionMode()) return false;
      const nextMenuPosition = readSlashMenuPosition(editor);
      if (nextMenuPosition) {
        setTimeout(() => {
          options.onRequestSlashMenu(nextMenuPosition);
        }, 0);
      }
      return false;
    },
    handleClick: (_view: unknown, _pos: number, event: MouseEvent) => {
      const reviewAnchorClick = readReviewAnchorClickFromEvent(event);
      if (reviewAnchorClick.threadId) {
        options.onReviewAnchorClick?.(reviewAnchorClick);
      }
      return false;
    },
    handleTextInput: (_view: unknown, from: number, to: number, text: string) => {
      if (!options.getSuggestionMode()) return false;
      const editor = options.getEditor();
      if (!editor) return false;
      if (from === to) {
        insertSuggestionPreviewText(editor, text);
        return true;
      }
      const payload = buildSuggestionCapture(
        editor,
        from,
        to,
        text,
        from === to ? "insert_text" : "replace_text",
      );
      if (!payload) return false;
      options.onSuggestCapture?.(payload);
      return true;
    },
    handlePaste: (_view: unknown, event: ClipboardEvent) => {
      if (!options.getSuggestionMode()) return false;
      const editor = options.getEditor();
      if (!editor) return false;
      const pastedText = event.clipboardData?.getData("text/plain") ?? "";
      if (!pastedText) return false;
      if (editor.state.selection.empty) {
        insertSuggestionPreviewText(editor, pastedText);
        return true;
      }
      const payload = buildSuggestionCapture(
        editor,
        editor.state.selection.from,
        editor.state.selection.to,
        pastedText,
        "insert_paste",
      );
      if (!payload) return false;
      options.onSuggestCapture?.(payload);
      return true;
    },
    handleDOMEvents: {
      blur: () => {
        const editor = options.getEditor();
        if (!editor || !options.getSuggestionMode()) return false;
        finalizeAllSuggestionPreviews(editor, options.onSuggestCapture);
        return false;
      },
    },
  };
}

function suggestionPreviewMarkType(ed: Editor) {
  return ed.state.schema.marks.suggestionPreview ?? null;
}

function reviewSuggestionTextMarkType(ed: Editor) {
  return ed.state.schema.marks.reviewSuggestionText ?? null;
}

function readAllSuggestionPreviews(ed: Editor): SuggestionPreviewState[] {
  const markType = suggestionPreviewMarkType(ed);
  if (!markType) return [];
  const previews: SuggestionPreviewState[] = [];
  ed.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find((item) => item.type === markType);
    if (!mark) return;
    const from = pos;
    const to = pos + node.nodeSize;
    const attrs = mark.attrs as Record<string, unknown>;
    const requestKey = String(attrs.requestKey ?? "");
    const anchorFrom = Number(attrs.anchorFrom ?? 0);
    const anchorTo = Number(attrs.anchorTo ?? 0);
    const text = node.text ?? "";
    const previous = previews.at(-1) ?? null;
    if (!previous) {
      previews.push({
        from,
        to,
        text,
        requestKey,
        anchorFrom,
        anchorTo,
      });
      return;
    }
    if (previous.requestKey === requestKey && previous.to === from) {
      previews[previews.length - 1] = {
        ...previous,
        to,
        text: `${previous.text}${text}`,
      };
      return;
    }
    previews.push({
      from,
      to,
      text,
      requestKey,
      anchorFrom,
      anchorTo,
    });
  });
  return previews;
}

function readSuggestionPreviewAtSelection(ed: Editor): SuggestionPreviewState | null {
  const { from, to, empty } = ed.state.selection;
  for (const preview of readAllSuggestionPreviews(ed)) {
    if (empty) {
      if (from >= preview.from && from <= preview.to) {
        return preview;
      }
      continue;
    }
    if (from < preview.to && to > preview.from) {
      return preview;
    }
  }
  return null;
}

function selectionInteractsWithSuggestionPreview(
  ed: Editor,
  preview: SuggestionPreviewState,
  key: "Backspace" | "Delete",
): boolean {
  const { from, to, empty } = ed.state.selection;
  if (!empty) {
    return from < preview.to && to > preview.from;
  }
  if (key === "Backspace") {
    return from > preview.from && from <= preview.to;
  }
  return from >= preview.from && from < preview.to;
}

function buildSuggestionPreviewPayload(
  ed: Editor,
  preview: SuggestionPreviewState,
): Extract<SuggestionCaptureRequest, { kind: "text" }> | null {
  if (!preview.text) return null;
  return {
    kind: "text",
    anchor: {
      kind: "text_selection",
      from: preview.anchorFrom,
      to: preview.anchorTo,
      quote: "",
    },
    suggestedText: preview.text,
    rect: readSuggestionRectForRange(ed, preview.from, preview.to),
    operation: "insert_text",
  };
}

function finalizeSuggestionPreview(
  ed: Editor,
  preview: SuggestionPreviewState,
  onSuggestCapture?: (payload: SuggestionCaptureRequest) => void,
): boolean {
  const payload = buildSuggestionPreviewPayload(ed, preview);
  const tr = ed.state.tr.delete(preview.from, preview.to).setMeta(suggestionPreviewTransactionKey, true);
  tr.setSelection(TextSelection.create(tr.doc, preview.anchorFrom, preview.anchorFrom));
  ed.view.dispatch(tr);
  if (payload) {
    onSuggestCapture?.(payload);
  }
  return true;
}

function finalizeAllSuggestionPreviews(
  ed: Editor,
  onSuggestCapture?: (payload: SuggestionCaptureRequest) => void,
): boolean {
  const previews = readAllSuggestionPreviews(ed);
  if (previews.length === 0) return false;
  for (const preview of [...previews].reverse()) {
    finalizeSuggestionPreview(ed, preview, onSuggestCapture);
  }
  return true;
}

function insertSuggestionPreviewText(
  ed: Editor,
  text: string,
): boolean {
  const markType = suggestionPreviewMarkType(ed);
  if (!markType) return false;
  const selection = ed.state.selection;
  const preview = readSuggestionPreviewAtSelection(ed);
  const insertionFrom = selection.from;
  const insertionTo = selection.to;
  const requestKey = preview?.requestKey ?? `preview:${Date.now()}:${Math.random().toString(36).slice(2, 8)}`;
  const anchorFrom = preview?.anchorFrom ?? insertionFrom;
  const anchorTo = preview?.anchorTo ?? insertionTo;
  const tr = ed.state.tr
    .insertText(text, insertionFrom, insertionTo)
    .setMeta(suggestionPreviewTransactionKey, true);
  const insertEnd = insertionFrom + text.length;
  tr.addMark(
    insertionFrom,
    insertEnd,
    markType.create({
      requestKey,
      anchorFrom,
      anchorTo,
    }),
  );
  tr.setSelection(TextSelection.create(tr.doc, insertEnd, insertEnd));
  ed.view.dispatch(tr);
  return true;
}

function deleteWithinSuggestionPreview(
  ed: Editor,
  preview: SuggestionPreviewState,
  key: "Backspace" | "Delete",
): boolean {
  const { from, to, empty } = ed.state.selection;
  let deleteFrom = from;
  let deleteTo = to;
  if (empty) {
    if (key === "Backspace") {
      deleteFrom = Math.max(preview.from, from - 1);
      deleteTo = from;
    } else {
      deleteFrom = from;
      deleteTo = Math.min(preview.to, from + 1);
    }
  }
  if (deleteTo <= deleteFrom) return true;
  const tr = ed.state.tr.delete(deleteFrom, deleteTo).setMeta(suggestionPreviewTransactionKey, true);
  const nextPos = Math.max(preview.from, deleteFrom);
  tr.setSelection(TextSelection.create(tr.doc, nextPos, nextPos));
  ed.view.dispatch(tr);
  return true;
}

export function buildSuggestionCapture(
  ed: Editor,
  from: number,
  to: number,
  suggestedText: string,
  operation: Extract<SuggestionCaptureRequest, { kind: "text" }>["operation"],
): Extract<SuggestionCaptureRequest, { kind: "text" }> | null {
  const docSize = ed.state.doc.content.size;
  const safeFrom = Math.max(1, Math.min(from, docSize));
  const safeTo = Math.max(safeFrom, Math.min(to, docSize));
  const quote = safeTo > safeFrom ? ed.state.doc.textBetween(safeFrom, safeTo, " ").trim() : "";
  const rect = readSuggestionRectForRange(ed, safeFrom, safeTo);
  return {
    kind: "text",
    anchor: {
      kind: "text_selection",
      from: safeFrom,
      to: safeTo,
      quote,
    },
    suggestedText,
    rect,
    operation,
  };
}

export function buildFormattingSuggestionCapture(
  ed: Editor,
  action: BlockEditorToolbarAction,
  options: {
    requestLinkValue?: (currentHref: string) => string | null | undefined;
  } = {},
): Extract<SuggestionCaptureRequest, { kind: "format" }> | null {
  const anchor = readFormattingSuggestionAnchor(ed, action);
  if (!anchor) return null;
  const payload = buildFormattingSuggestionPayload(ed, action, options);
  if (!payload) return null;
  const rect = readSuggestionRectForRange(ed, anchor.from, anchor.to);
  return {
    kind: "format",
    anchor,
    rect,
    payload,
    operation: "toolbar_action",
  };
}

export function readSuggestionRectForRange(ed: Editor, from: number, to: number): EditorViewportRect | null {
  const start = ed.view.coordsAtPos(from);
  const end = ed.view.coordsAtPos(to);
  return {
    top: Math.min(start.top, end.top),
    bottom: Math.max(start.bottom, end.bottom),
    left: Math.min(start.left, end.left),
    right: Math.max(start.right, end.right),
  };
}

export function readDeletionRange(
  ed: Editor,
  direction: "backward" | "forward",
): { from: number; to: number } | null {
  const { from, to, empty } = ed.state.selection;
  const docSize = ed.state.doc.content.size;
  if (!empty && to > from) {
    return { from, to };
  }
  if (direction === "backward") {
    if (from <= 1) return null;
    return { from: Math.max(1, from - 1), to: from };
  }
  if (to >= docSize) return null;
  return { from, to: Math.min(docSize, to + 1) };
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
) {
  const context = getSelectedGridContext(ed);
  if (!context) return false;

  const currentColumns = context.gridNode.content
    .toArray()
    .map((column: { toJSON: () => JSONContent }, index: number) =>
      normalizeGridColumn(column.toJSON(), index)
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
  const context = getSelectedGridContext(ed);
  if (!context) return false;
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

export function performGridAction(ed: Editor, action: BlockEditorGridAction) {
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
      });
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
      });
    case "deleteGrid":
      return deleteSelectedGrid(ed);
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

export function applySelectionReplacementToEditor(
  ed: Editor,
  replacement: SelectionReplacementRequest,
): { success: boolean; message?: string } {
  const docSize = ed.state.doc.content.size;
  const from = Math.max(1, Math.min(replacement.from, docSize));
  const to = Math.max(from, Math.min(replacement.to, docSize));
  const currentQuote = ed.state.doc.textBetween(from, to, " ").trim();
  const expectedQuote = replacement.expectedQuote?.trim() ?? "";
  if (expectedQuote && currentQuote !== expectedQuote) {
    return {
      success: false,
      message: "The selected text changed since the suggestion was created. Review the latest draft before applying it.",
    };
  }
  if (replacement.kind === "format") {
    ed.chain().focus().setTextSelection({ from, to }).run();
    return applyFormattingSuggestionToEditor(ed, replacement.payload);
  }
  ed.chain().focus().insertContentAt({ from, to }, replacement.text).run();
  return { success: true };
}

export function readReviewTextSelection(ed: Editor): ReviewTextSelection | null {
  const { from, to, empty } = ed.state.selection;
  if (empty || to <= from) return null;
  const quote = ed.state.doc.textBetween(from, to, " ").trim();
  if (!quote) return null;
  return {
    kind: "text_selection",
    from,
    to,
    quote,
  };
}

export function readReviewSelectionRect(ed: Editor): EditorViewportRect | null {
  const { from, to, empty } = ed.state.selection;
  if (empty || to <= from) return null;
  const start = ed.view.coordsAtPos(from);
  const end = ed.view.coordsAtPos(to);
  return {
    top: Math.min(start.top, end.top),
    bottom: Math.max(start.bottom, end.bottom),
    left: Math.min(start.left, end.left),
    right: Math.max(start.right, end.right),
  };
}

export function computeReadingStats(ed: Editor): { wordCount: number; readingTime: string } {
  const text = ed.state.doc.textContent;
  const wordCount = text
    .split(/\s+/)
    .filter((word) => word.length > 0).length;
  return {
    wordCount,
    readingTime: `${Math.max(1, Math.ceil(wordCount / 200))} min read`,
  };
}

export function readEditorSurfaceSnapshot(
  ed: Editor,
  customBlocks: ExtensionBlockType[],
  allowedBlocks?: string[],
  suggestionMode = false,
): EditorSurfaceSnapshot {
  const readingStats = computeReadingStats(ed);
  const selectedGrid = getSelectedGridContext(ed);
  const gridSelected = Boolean(selectedGrid);
  const selectedExtensionHandle = readSelectedExtensionHandle(ed, customBlocks);

  return {
    wordCount: readingStats.wordCount,
    readingTime: readingStats.readingTime,
    selectedImage: readSelectedImage(ed),
    selectedExtensionBlock: buildSelectedExtensionBlock(selectedExtensionHandle),
    selectedExtensionHandle,
    tableSelected: !gridSelected && ed.isActive("table"),
    gridSelected,
    selectedGridColumns: selectedGrid?.gridNode.childCount ?? 0,
    reviewSelection: readReviewTextSelection(ed),
    reviewSelectionRect: readReviewSelectionRect(ed),
    toolbarState: readEditorToolbarState(ed, allowedBlocks, suggestionMode),
  };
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

export function readReviewAnchorClickFromEvent(event: MouseEvent): { threadId: string; rect: EditorViewportRect | null } {
  const target = event.target instanceof HTMLElement
    ? event.target.closest<HTMLElement>("[data-review-anchor-id]")
    : null;
  return {
    threadId: target?.dataset.reviewAnchorId?.trim() ?? "",
    rect: target
      ? {
          top: target.getBoundingClientRect().top,
          bottom: target.getBoundingClientRect().bottom,
          left: target.getBoundingClientRect().left,
          right: target.getBoundingClientRect().right,
        }
      : null,
  };
}

export function setReviewAnchorsOnEditor(ed: Editor, reviewAnchors: ReviewAnchorState[]) {
  const suggestionTextMark = reviewSuggestionTextMarkType(ed);
  const tr = ed.state.tr
    .setMeta(reviewAnchorPluginKey, reviewAnchors)
    .setMeta(suggestionPreviewTransactionKey, true);

  if (suggestionTextMark) {
    const existingRanges: Array<{ from: number; to: number }> = [];
    ed.state.doc.descendants((node, pos) => {
      if (!node.isText) return;
      const mark = node.marks.find((item) => item.type === suggestionTextMark);
      if (!mark) return;
      const from = pos;
      const to = pos + node.nodeSize;
      const previous = existingRanges.at(-1);
      if (previous && previous.to === from) {
        previous.to = to;
        return;
      }
      existingRanges.push({ from, to });
    });
    for (const range of [...existingRanges].reverse()) {
      tr.delete(range.from, range.to);
    }

    const persistedTextAnchors = reviewAnchors
      .filter((anchor) =>
        anchor.suggestionState === "pending"
        && !anchor.transient
        && (anchor.suggestionKind === "insert" || anchor.suggestionKind === "replace")
        && typeof anchor.suggestedText === "string"
        && anchor.suggestedText.length > 0
      )
      .sort((left, right) => right.to - left.to);

    for (const anchor of persistedTextAnchors) {
      const insertionPos = Math.max(1, Math.min(anchor.to, tr.doc.content.size));
      tr.insertText(anchor.suggestedText!, insertionPos, insertionPos);
      tr.addMark(
        insertionPos,
        insertionPos + anchor.suggestedText!.length,
        suggestionTextMark.create({
          threadId: anchor.id,
          suggestionKind: anchor.suggestionKind,
          suggestionState: anchor.suggestionState,
        }),
      );
    }
  }

  ed.view.dispatch(tr);
}

export function readSelectedExtensionHandle(
  ed: Editor,
  customBlocks: ExtensionBlockType[],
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
    definition: resolveExtensionBlockType(extensionKey, customBlocks),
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
  allowedBlocks?: string[],
  suggestionMode = false,
): BlockEditorToolbarState {
  const disabledSuggestionActions = suggestionMode
    ? new Set<BlockEditorToolbarAction>([
        "undo",
        "redo",
        "divider",
        "insertImage",
        "insertTable",
        "insertGrid",
      ])
    : new Set<BlockEditorToolbarAction>();
  return {
    active: {
      bold: ed.isActive("bold"),
      italic: ed.isActive("italic"),
      underline: ed.isActive("underline"),
      strike: ed.isActive("strike"),
      inlineCode: ed.isActive("code"),
      toggleLink: ed.isActive("link"),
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
      heading1: isBlockEditorCommandAllowed("heading1", allowedBlocks),
      heading2: isBlockEditorCommandAllowed("heading2", allowedBlocks),
      heading3: isBlockEditorCommandAllowed("heading3", allowedBlocks),
      bulletList: isBlockEditorCommandAllowed("bulletList", allowedBlocks),
      orderedList: isBlockEditorCommandAllowed("orderedList", allowedBlocks),
      taskList: isBlockEditorCommandAllowed("taskList", allowedBlocks),
      blockquote: isBlockEditorCommandAllowed("blockquote", allowedBlocks),
      codeBlock: isBlockEditorCommandAllowed("codeBlock", allowedBlocks),
      divider: isBlockEditorCommandAllowed("divider", allowedBlocks),
      insertImage: isBlockEditorCommandAllowed("insertImage", allowedBlocks),
      insertTable: isBlockEditorCommandAllowed("insertTable", allowedBlocks),
      insertGrid: isBlockEditorCommandAllowed("insertGrid", allowedBlocks),
    },
    disabled: {
      undo: disabledSuggestionActions.has("undo") || !ed.can().undo(),
      redo: disabledSuggestionActions.has("redo") || !ed.can().redo(),
      bold: disabledSuggestionActions.has("bold") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "bold"))),
      italic: disabledSuggestionActions.has("italic") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "italic"))),
      underline: disabledSuggestionActions.has("underline") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "underline"))),
      strike: disabledSuggestionActions.has("strike") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "strike"))),
      inlineCode: disabledSuggestionActions.has("inlineCode") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "inlineCode"))),
      toggleLink: disabledSuggestionActions.has("toggleLink") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "toggleLink"))),
      heading1: disabledSuggestionActions.has("heading1") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "heading1"))),
      heading2: disabledSuggestionActions.has("heading2") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "heading2"))),
      heading3: disabledSuggestionActions.has("heading3") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "heading3"))),
      bulletList: disabledSuggestionActions.has("bulletList") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "bulletList"))),
      orderedList: disabledSuggestionActions.has("orderedList") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "orderedList"))),
      taskList: disabledSuggestionActions.has("taskList") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "taskList"))),
      blockquote: disabledSuggestionActions.has("blockquote") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "blockquote"))),
      codeBlock: disabledSuggestionActions.has("codeBlock") || (suggestionMode && !Boolean(readFormattingSuggestionAnchor(ed, "codeBlock"))),
      divider: disabledSuggestionActions.has("divider"),
      insertImage: disabledSuggestionActions.has("insertImage"),
      insertTable: disabledSuggestionActions.has("insertTable"),
      insertGrid: disabledSuggestionActions.has("insertGrid"),
    },
  };
}

export function executeToolbarAction(
  ed: Editor,
  action: BlockEditorToolbarAction,
  options: {
    allowedBlocks?: string[];
    requestLinkValue?: (currentHref: string) => string | null | undefined;
  } = {},
): ToolbarActionExecutionResult {
  if (!isBlockEditorCommandAllowed(action, options.allowedBlocks)) {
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
    case "insertTable":
      insertTableIntoEditor(ed);
      return { kind: "handled" };
    case "insertGrid":
      insertGridIntoEditor(ed);
      return { kind: "handled" };
  }
}

export function buildFormattingSuggestionPayload(
  ed: Editor,
  action: BlockEditorToolbarAction,
  options: {
    requestLinkValue?: (currentHref: string) => string | null | undefined;
  } = {},
): ReviewSuggestionPayload | null {
  switch (action) {
    case "bold":
      return { kind: "format_change", scope: "inline", style: "bold", enabled: !ed.isActive("bold") };
    case "italic":
      return { kind: "format_change", scope: "inline", style: "italic", enabled: !ed.isActive("italic") };
    case "underline":
      return { kind: "format_change", scope: "inline", style: "underline", enabled: !ed.isActive("underline") };
    case "strike":
      return { kind: "format_change", scope: "inline", style: "strike", enabled: !ed.isActive("strike") };
    case "inlineCode":
      return { kind: "format_change", scope: "inline", style: "inline_code", enabled: !ed.isActive("code") };
    case "toggleLink":
      if (ed.isActive("link")) {
        return { kind: "format_change", scope: "inline", style: "link", enabled: false };
      }
      {
        const currentHref = String(ed.getAttributes("link").href ?? "");
        const nextHref = options.requestLinkValue?.(currentHref)?.trim() ?? "";
        if (!nextHref) return null;
        return { kind: "format_change", scope: "inline", style: "link", enabled: true, href: nextHref };
      }
    case "heading1":
      return { kind: "format_change", scope: "block", style: ed.isActive("heading", { level: 1 }) ? "paragraph" : "heading", level: 1 };
    case "heading2":
      return { kind: "format_change", scope: "block", style: ed.isActive("heading", { level: 2 }) ? "paragraph" : "heading", level: 2 };
    case "heading3":
      return { kind: "format_change", scope: "block", style: ed.isActive("heading", { level: 3 }) ? "paragraph" : "heading", level: 3 };
    case "bulletList":
      return { kind: "format_change", scope: "block", style: ed.isActive("bulletList") ? "paragraph" : "bullet_list" };
    case "orderedList":
      return { kind: "format_change", scope: "block", style: ed.isActive("orderedList") ? "paragraph" : "ordered_list" };
    case "taskList":
      return { kind: "format_change", scope: "block", style: ed.isActive("taskList") ? "paragraph" : "task_list" };
    case "blockquote":
      return { kind: "format_change", scope: "block", style: ed.isActive("blockquote") ? "paragraph" : "blockquote" };
    case "codeBlock":
      return { kind: "format_change", scope: "block", style: ed.isActive("codeBlock") ? "paragraph" : "code_block" };
    default:
      return null;
  }
}

export function readFormattingSuggestionAnchor(
  ed: Editor,
  action: BlockEditorToolbarAction,
): ReviewTextSelection | null {
  const selection = readReviewTextSelection(ed);
  if (selection) return selection;
  switch (action) {
    case "heading1":
    case "heading2":
    case "heading3":
    case "bulletList":
    case "orderedList":
    case "taskList":
    case "blockquote":
    case "codeBlock": {
      const { $from } = ed.state.selection;
      const from = $from.start();
      const to = $from.end();
      const quote = ed.state.doc.textBetween(from, to, " ").trim();
      if (!quote) return null;
      return {
        kind: "text_selection",
        from,
        to,
        quote,
      };
    }
    default:
      return null;
  }
}

export function applyFormattingSuggestionToEditor(
  ed: Editor,
  payload: ReviewSuggestionPayload,
): { success: boolean; message?: string } {
  switch (payload.scope) {
    case "inline":
      switch (payload.style) {
        case "bold":
          payload.enabled ? ed.chain().focus().setBold().run() : ed.chain().focus().unsetBold().run();
          return { success: true };
        case "italic":
          payload.enabled ? ed.chain().focus().setItalic().run() : ed.chain().focus().unsetItalic().run();
          return { success: true };
        case "underline":
          payload.enabled ? ed.chain().focus().setUnderline().run() : ed.chain().focus().unsetUnderline().run();
          return { success: true };
        case "strike":
          payload.enabled ? ed.chain().focus().setStrike().run() : ed.chain().focus().unsetStrike().run();
          return { success: true };
        case "inline_code":
          payload.enabled ? ed.chain().focus().setCode().run() : ed.chain().focus().unsetCode().run();
          return { success: true };
        case "link":
          if (payload.enabled) {
            if (!payload.href) {
              return { success: false, message: "This link suggestion is missing a URL." };
            }
            ed.chain().focus().setLink({ href: payload.href }).run();
            return { success: true };
          }
          ed.chain().focus().unsetLink().run();
          return { success: true };
      }
      break;
    case "block":
      switch (payload.style) {
        case "paragraph":
          ed.chain().focus().setParagraph().run();
          return { success: true };
        case "heading":
          if (!payload.level) {
            return { success: false, message: "This heading suggestion is missing a level." };
          }
          ed.chain().focus().setHeading({ level: payload.level as 1 | 2 | 3 }).run();
          return { success: true };
        case "bullet_list":
          if (!ed.isActive("bulletList")) ed.chain().focus().toggleBulletList().run();
          return { success: true };
        case "ordered_list":
          if (!ed.isActive("orderedList")) ed.chain().focus().toggleOrderedList().run();
          return { success: true };
        case "task_list":
          if (!ed.isActive("taskList")) ed.chain().focus().toggleTaskList().run();
          return { success: true };
        case "blockquote":
          if (!ed.isActive("blockquote")) ed.chain().focus().toggleBlockquote().run();
          return { success: true };
        case "code_block":
          if (!ed.isActive("codeBlock")) ed.chain().focus().toggleCodeBlock().run();
          return { success: true };
      }
      break;
  }
  return { success: false, message: "This formatting suggestion is not supported." };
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
    .insertContent({
      type: "image",
      attrs: {
        src: image.src,
        alt: image.alt ?? "",
        assetId: image.assetId ?? "",
      },
    })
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
    .run();
}

export function insertGridIntoEditor(ed: Editor, columns = 2) {
  ed
    .chain()
    .focus()
    .insertContent([createGridContent(columns), { type: "paragraph" }])
    .run();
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

export function insertCustomBlockIntoEditor(ed: Editor, block: ExtensionBlockType) {
  if (extensionBlockSupportLevel(block) !== "complete") return false;
  const defaults = extensionBlockDefaults(block);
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
    customBlocks: ExtensionBlockType[];
    allowedBlocks?: string[];
  },
): SlashCommandExecutionResult {
  const { from } = ed.state.selection;
  ed.chain().focus().deleteRange({ from: from - 1, to: from }).run();
  const allowCommand = (commandId: BlockEditorSlashCommandId) =>
    isBlockEditorCommandAllowed(commandId, options.allowedBlocks);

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
    case "table":
      if (!allowCommand("table")) return { kind: "blocked" };
      insertTableIntoEditor(ed);
      return { kind: "handled" };
    case "grid":
      if (!allowCommand("grid")) return { kind: "blocked" };
      insertGridIntoEditor(ed);
      return { kind: "handled" };
    default: {
      const customBlock = options.customBlocks.find((block) => block.key === command);
      if (!customBlock) return { kind: "unhandled" };
      if (!allowCommand(customBlock.key)) return { kind: "blocked" };
      return insertCustomBlockIntoEditor(ed, customBlock)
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
