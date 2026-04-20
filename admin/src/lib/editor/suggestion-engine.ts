/**
 * Suggestion Engine for TipTap Document Editor
 *
 * Mark-based tracked changes: typing in suggestion mode wraps new text in
 * insert marks and deleted text in delete marks. Persisted suggestions
 * (from review threads) render via ProseMirror decorations in ReviewAnchorsExtension.
 *
 * Public API:
 *   - SuggestionMark         TipTap Mark extension
 *   - SuggestionModeExtension  TipTap Extension (input handling plugin)
 *   - setSuggestionMode(editor, enabled)
 *   - isSuggestionMode(editor)
 *   - hasPendingSuggestions(editor)
 *   - commitAllSuggestions(editor)  -> ExtractedSuggestion[]
 *   - stripSuggestionMarksFromHtml(root)
 */

import { Extension, Mark, mergeAttributes } from "@tiptap/core";
import { Plugin, PluginKey, TextSelection } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";
import type { Editor } from "@tiptap/core";
import type { ReviewSuggestionKind } from "$lib/api/content";

// ---------------------------------------------------------------------------
// Mark: data-suggestion-mark with {suggestionId, type}
// ---------------------------------------------------------------------------

export const SuggestionMark = Mark.create({
  name: "suggestionMark",
  inclusive: false,
  excludes: "",
  addAttributes() {
    return {
      suggestionId: {
        default: "",
        parseHTML: (el) => el.getAttribute("data-suggestion-id") ?? "",
        renderHTML: (attrs) => ({ "data-suggestion-id": String(attrs.suggestionId) }),
      },
      type: {
        default: "insert",
        parseHTML: (el) => el.getAttribute("data-suggestion-type") ?? "insert",
        renderHTML: (attrs) => ({ "data-suggestion-type": String(attrs.type) }),
      },
    };
  },
  parseHTML() {
    return [{ tag: 'span[data-suggestion-mark="true"]' }];
  },
  renderHTML({ HTMLAttributes }) {
    const type = String(HTMLAttributes["data-suggestion-type"] ?? "insert");
    return [
      "span",
      mergeAttributes(
        {
          "data-suggestion-mark": "true",
          class: `suggestion-mark suggestion-mark-${type}`,
        },
        HTMLAttributes,
      ),
      0,
    ];
  },
});

// ---------------------------------------------------------------------------
// Plugin key & helpers
// ---------------------------------------------------------------------------

export const suggestionModeKey = new PluginKey<{ enabled: boolean }>("suggestion-mode");

function newSuggestionId(): string {
  return `sg_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`;
}

function getSuggestionMarkType(view: EditorView) {
  return view.state.schema.marks.suggestionMark ?? null;
}

/**
 * Find an existing insert-mark suggestion ID touching the cursor position.
 * This lets continued typing extend the same suggestion span.
 */
function activeInsertIdAtCursor(view: EditorView): string | null {
  const markType = getSuggestionMarkType(view);
  if (!markType) return null;
  const { $from } = view.state.selection;

  // Check marks at cursor (between characters)
  const storedMarks = view.state.storedMarks ?? $from.marks();
  const existing = storedMarks.find(
    (m) => m.type === markType && m.attrs.type === "insert",
  );
  if (existing) return String(existing.attrs.suggestionId);

  // Check the character just before the cursor
  if ($from.parentOffset > 0) {
    const before = $from.parent.childAfter($from.parentOffset - 1);
    if (before.node) {
      const mark = before.node.marks.find(
        (m) => m.type === markType && m.attrs.type === "insert",
      );
      if (mark) return String(mark.attrs.suggestionId);
    }
  }
  return null;
}

// ---------------------------------------------------------------------------
// Input handlers
// ---------------------------------------------------------------------------

function handleTextInput(
  view: EditorView,
  from: number,
  to: number,
  text: string,
): boolean {
  const mode = suggestionModeKey.getState(view.state);
  if (!mode?.enabled) return false;

  const markType = getSuggestionMarkType(view);
  if (!markType) return false;

  const tr = view.state.tr;

  // If there's a selection range, wrap original text in delete mark first
  if (from !== to) {
    const deleteId = newSuggestionId();
    tr.addMark(from, to, markType.create({ suggestionId: deleteId, type: "delete" }));
  }

  // Insert the new text with an insert mark
  const insertId = (from === to ? activeInsertIdAtCursor(view) : null) ?? newSuggestionId();
  const insertPos = to; // insert after the (possibly delete-marked) selection
  tr.insertText(text, insertPos, insertPos);
  const insertEnd = insertPos + text.length;
  tr.addMark(
    insertPos,
    insertEnd,
    markType.create({ suggestionId: insertId, type: "insert" }),
  );
  tr.setSelection(TextSelection.create(tr.doc, insertEnd));
  view.dispatch(tr);
  return true;
}

function handleKeyDown(view: EditorView, event: KeyboardEvent): boolean {
  const mode = suggestionModeKey.getState(view.state);
  if (!mode?.enabled) return false;

  if (event.key === "Enter" && !event.shiftKey && !event.metaKey && !event.ctrlKey && !event.altKey) {
    return handleTextInput(view, view.state.selection.from, view.state.selection.to, "\n");
  }

  if (event.key === "Backspace") {
    return handleDelete(view, "backward");
  }
  if (event.key === "Delete") {
    return handleDelete(view, "forward");
  }

  return false;
}

function handleDelete(view: EditorView, direction: "backward" | "forward"): boolean {
  const markType = getSuggestionMarkType(view);
  if (!markType) return false;

  const { from, to, empty } = view.state.selection;
  const tr = view.state.tr;

  // Non-empty selection: wrap in delete mark (or actually delete if all insert marks)
  if (!empty) {
    if (isRangeAllInsertMarked(view, from, to, markType)) {
      // Actually delete our own insert-marked text
      tr.delete(from, to);
      tr.setSelection(TextSelection.create(tr.doc, from));
    } else {
      const deleteId = newSuggestionId();
      tr.addMark(from, to, markType.create({ suggestionId: deleteId, type: "delete" }));
      const cursorPos = direction === "backward" ? from : to;
      tr.setSelection(TextSelection.create(tr.doc, cursorPos));
    }
    view.dispatch(tr);
    return true;
  }

  // Empty selection: single character delete
  const docSize = view.state.doc.content.size;

  if (direction === "backward") {
    if (from <= 1) return true; // nothing to delete
    const deleteFrom = from - 1;
    const deleteTo = from;

    // If the character before cursor has an insert mark from us, actually delete it
    if (isRangeAllInsertMarked(view, deleteFrom, deleteTo, markType)) {
      tr.delete(deleteFrom, deleteTo);
      tr.setSelection(TextSelection.create(tr.doc, deleteFrom));
    } else if (isRangeAllDeleteMarked(view, deleteFrom, deleteTo, markType)) {
      // Already delete-marked; skip cursor past it
      tr.setSelection(TextSelection.create(tr.doc, deleteFrom));
    } else {
      const deleteId = activeDeleteIdAtPos(view, deleteFrom, markType) ?? newSuggestionId();
      tr.addMark(deleteFrom, deleteTo, markType.create({ suggestionId: deleteId, type: "delete" }));
      tr.setSelection(TextSelection.create(tr.doc, deleteFrom));
    }
    view.dispatch(tr);
    return true;
  }

  // Forward delete
  if (to >= docSize) return true;
  const deleteFrom = to;
  const deleteTo = to + 1;

  if (isRangeAllInsertMarked(view, deleteFrom, deleteTo, markType)) {
    tr.delete(deleteFrom, deleteTo);
    tr.setSelection(TextSelection.create(tr.doc, deleteFrom));
  } else if (isRangeAllDeleteMarked(view, deleteFrom, deleteTo, markType)) {
    tr.setSelection(TextSelection.create(tr.doc, deleteTo));
  } else {
    const deleteId = activeDeleteIdAtPos(view, deleteFrom, markType) ?? newSuggestionId();
    tr.addMark(deleteFrom, deleteTo, markType.create({ suggestionId: deleteId, type: "delete" }));
    tr.setSelection(TextSelection.create(tr.doc, deleteTo));
  }
  view.dispatch(tr);
  return true;
}

function handlePaste(view: EditorView, event: ClipboardEvent): boolean {
  const mode = suggestionModeKey.getState(view.state);
  if (!mode?.enabled) return false;

  const text = event.clipboardData?.getData("text/plain") ?? "";
  if (!text) return false;

  const { from, to } = view.state.selection;
  return handleTextInput(view, from, to, text);
}

// ---------------------------------------------------------------------------
// Mark query helpers
// ---------------------------------------------------------------------------

function isRangeAllInsertMarked(
  view: EditorView,
  from: number,
  to: number,
  markType: ReturnType<typeof getSuggestionMarkType>,
): boolean {
  if (!markType || from >= to) return false;
  let allInsert = true;
  view.state.doc.nodesBetween(from, to, (node, pos) => {
    if (!allInsert) return false;
    if (!node.isText) return;
    const nodeFrom = Math.max(from, pos);
    const nodeTo = Math.min(to, pos + node.nodeSize);
    if (nodeFrom >= nodeTo) return;
    const hasMark = node.marks.some(
      (m) => m.type === markType && m.attrs.type === "insert",
    );
    if (!hasMark) allInsert = false;
  });
  return allInsert;
}

function isRangeAllDeleteMarked(
  view: EditorView,
  from: number,
  to: number,
  markType: ReturnType<typeof getSuggestionMarkType>,
): boolean {
  if (!markType || from >= to) return false;
  let allDelete = true;
  view.state.doc.nodesBetween(from, to, (node, pos) => {
    if (!allDelete) return false;
    if (!node.isText) return;
    const nodeFrom = Math.max(from, pos);
    const nodeTo = Math.min(to, pos + node.nodeSize);
    if (nodeFrom >= nodeTo) return;
    const hasMark = node.marks.some(
      (m) => m.type === markType && m.attrs.type === "delete",
    );
    if (!hasMark) allDelete = false;
  });
  return allDelete;
}

function activeDeleteIdAtPos(
  view: EditorView,
  pos: number,
  markType: ReturnType<typeof getSuggestionMarkType>,
): string | null {
  if (!markType) return null;
  const $pos = view.state.doc.resolve(pos);
  const after = $pos.parent.childAfter($pos.parentOffset);
  if (after.node) {
    const mark = after.node.marks.find(
      (m) => m.type === markType && m.attrs.type === "delete",
    );
    if (mark) return String(mark.attrs.suggestionId);
  }
  return null;
}

// ---------------------------------------------------------------------------
// Extension: SuggestionModeExtension
// ---------------------------------------------------------------------------

export const SuggestionModeExtension = Extension.create({
  name: "suggestionMode",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        key: suggestionModeKey,
        state: {
          init: () => ({ enabled: false }),
          apply(tr, value) {
            const meta = tr.getMeta(suggestionModeKey);
            if (meta && typeof meta.enabled === "boolean") {
              return { enabled: meta.enabled };
            }
            return value;
          },
        },
        props: {
          handleTextInput(view, from, to, text) {
            return handleTextInput(view, from, to, text);
          },
          handleKeyDown(view, event) {
            return handleKeyDown(view, event);
          },
          handlePaste(view, event) {
            return handlePaste(view, event);
          },
        },
      }),
    ];
  },
});

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

export function setSuggestionMode(editor: Editor, enabled: boolean) {
  const tr = editor.state.tr.setMeta(suggestionModeKey, { enabled });
  editor.view.dispatch(tr);
}

export function isSuggestionMode(editor: Editor): boolean {
  return suggestionModeKey.getState(editor.state)?.enabled ?? false;
}

export function hasPendingSuggestions(editor: Editor): boolean {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return false;
  let found = false;
  editor.state.doc.descendants((node) => {
    if (found) return false;
    if (!node.isText) return;
    if (node.marks.some((m) => m.type === markType)) {
      found = true;
    }
  });
  return found;
}

// ---------------------------------------------------------------------------
// Commit: extract suggestion data and remove marks from document
// ---------------------------------------------------------------------------

export type ExtractedSuggestion = {
  suggestionId: string;
  kind: ReviewSuggestionKind;
  /** Anchor in the *clean* document (after insert text removed) */
  from: number;
  to: number;
  quote: string;
  suggestedText: string;
};

type RawSpan = {
  suggestionId: string;
  type: "insert" | "delete";
  from: number;
  to: number;
  text: string;
};

/**
 * Scan the document for all suggestion marks, extract them into
 * ExtractedSuggestion objects, and clean the document:
 *   - insert-marked text is removed (it was the user's proposed addition)
 *   - delete-marked text has its marks stripped (original text restored)
 *
 * The returned suggestions have positions relative to the *cleaned* document.
 */
export function commitAllSuggestions(editor: Editor): ExtractedSuggestion[] {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return [];

  // 1. Collect all marked spans
  const spans: RawSpan[] = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find((m) => m.type === markType);
    if (!mark) return;
    spans.push({
      suggestionId: String(mark.attrs.suggestionId),
      type: mark.attrs.type as "insert" | "delete",
      from: pos,
      to: pos + node.nodeSize,
      text: node.text ?? "",
    });
  });

  if (spans.length === 0) return [];

  // 2. Merge adjacent spans with same suggestionId and type
  const merged: RawSpan[] = [];
  for (const span of spans) {
    const last = merged.at(-1);
    if (last && last.suggestionId === span.suggestionId && last.type === span.type && last.to === span.from) {
      merged[merged.length - 1] = {
        ...last,
        to: span.to,
        text: last.text + span.text,
      };
    } else {
      merged.push({ ...span });
    }
  }

  // 3. Group by suggestionId
  const groups = new Map<string, RawSpan[]>();
  for (const span of merged) {
    const group = groups.get(span.suggestionId) ?? [];
    group.push(span);
    groups.set(span.suggestionId, group);
  }

  // 4. Build extracted suggestions with positions in the CURRENT document
  //    We'll convert to clean positions after removing marks.
  const suggestions: ExtractedSuggestion[] = [];
  for (const [suggestionId, group] of groups) {
    const inserts = group.filter((s) => s.type === "insert");
    const deletes = group.filter((s) => s.type === "delete");

    if (deletes.length > 0 && inserts.length > 0) {
      // Replace: delete range + insert text
      const deleteFrom = Math.min(...deletes.map((s) => s.from));
      const deleteTo = Math.max(...deletes.map((s) => s.to));
      const insertedText = inserts.map((s) => s.text).join("");
      const quote = deletes.map((s) => s.text).join("");
      suggestions.push({
        suggestionId,
        kind: "replace",
        from: deleteFrom,
        to: deleteTo,
        quote,
        suggestedText: insertedText,
      });
    } else if (inserts.length > 0) {
      // Pure insert
      const insertFrom = Math.min(...inserts.map((s) => s.from));
      const insertedText = inserts.map((s) => s.text).join("");
      suggestions.push({
        suggestionId,
        kind: "insert",
        from: insertFrom,
        to: insertFrom, // zero-width anchor
        quote: "",
        suggestedText: insertedText,
      });
    } else if (deletes.length > 0) {
      // Pure delete
      const deleteFrom = Math.min(...deletes.map((s) => s.from));
      const deleteTo = Math.max(...deletes.map((s) => s.to));
      const quote = deletes.map((s) => s.text).join("");
      suggestions.push({
        suggestionId,
        kind: "delete",
        from: deleteFrom,
        to: deleteTo,
        quote,
        suggestedText: "",
      });
    }
  }

  // 5. Clean the document: remove insert-marked text, strip delete marks.
  //    Process from end to start so positions remain valid.
  const insertSpans = merged.filter((s) => s.type === "insert").sort((a, b) => b.from - a.from);
  const deleteSpans = merged.filter((s) => s.type === "delete").sort((a, b) => b.from - a.from);

  let tr = editor.state.tr;

  // Remove insert text (from end to start)
  for (const span of insertSpans) {
    tr = tr.delete(span.from, span.to);
  }

  // Strip delete marks (positions shifted by prior deletes, remap)
  for (const span of deleteSpans) {
    const from = tr.mapping.map(span.from);
    const to = tr.mapping.map(span.to);
    if (to > from) {
      tr = tr.removeMark(from, to, markType);
    }
  }

  editor.view.dispatch(tr);

  // 6. Remap suggestion positions to the clean document
  for (const suggestion of suggestions) {
    // For inserts: the anchor is where the insert text *was*, which after
    // removal maps to a collapsed position
    suggestion.from = tr.mapping.map(suggestion.from, 1);
    suggestion.to = tr.mapping.map(suggestion.to, -1);
    if (suggestion.to < suggestion.from) suggestion.to = suggestion.from;
  }

  return suggestions;
}

// ---------------------------------------------------------------------------
// HTML stripping (for serialization before saving)
// ---------------------------------------------------------------------------

/**
 * Strip suggestion marks from a DOM tree before serialization.
 * - Insert marks: remove the entire span and its content (not saved)
 * - Delete marks: unwrap the span, keeping the original text
 */
export function stripSuggestionMarksFromHtml(root: ParentNode) {
  // Remove insert spans (and their content)
  const insertSpans = root.querySelectorAll?.('[data-suggestion-mark="true"][data-suggestion-type="insert"]') ?? [];
  for (const span of Array.from(insertSpans)) {
    span.remove();
  }

  // Unwrap delete spans (keep content)
  const deleteSpans = root.querySelectorAll?.('[data-suggestion-mark="true"][data-suggestion-type="delete"]') ?? [];
  for (const span of Array.from(deleteSpans)) {
    const parent = span.parentNode;
    if (!parent) continue;
    while (span.firstChild) {
      parent.insertBefore(span.firstChild, span);
    }
    parent.removeChild(span);
  }

  // Also remove old suggestion preview marks (backwards compat)
  const previewNodes = root.querySelectorAll?.('[data-suggestion-preview="true"]') ?? [];
  for (const node of Array.from(previewNodes)) {
    node.remove();
  }
}
