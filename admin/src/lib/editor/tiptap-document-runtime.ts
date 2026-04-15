import type { Editor } from "@tiptap/core";
import type { JSONContent } from "@tiptap/core";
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
import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
import {
  CMSImage,
  ExtensionButtonNode,
  ExtensionCalloutNode,
  ExtensionPlaceholderNode,
  GridColumnNode,
  GridNode,
  normalizeGridColumn,
  replaceNodeWithParagraphSelection,
  ReviewAnchorsExtension,
  type ExtensionEditorNodeType,
} from "./tiptap-document-extensions";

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

export type FocusSelectionRequest = {
  from: number;
  to: number;
  requestKey: string;
};

export type SelectionReplacementRequest = {
  from: number;
  to: number;
  text: string;
  expectedQuote?: string;
  requestKey: string;
};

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
    ReviewAnchorsExtension,
    ...collaborationExtensions,
  ];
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

function gridColumnFocusPos(gridPos: number, gridNode: any, columnIndex: number): number {
  let pos = gridPos + 1;
  for (let index = 0; index < columnIndex; index += 1) {
    pos += gridNode.child(index).nodeSize;
  }
  return Math.min(pos + 1, gridPos + gridNode.nodeSize - 2);
}

