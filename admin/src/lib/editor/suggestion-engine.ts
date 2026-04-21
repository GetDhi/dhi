/**
 * Suggestion Engine for TipTap Document Editor
 *
 * Mark-based tracked changes that persist in the document. Suggestion marks
 * remain as real document content (cursor-traversable, editable) whether
 * the user is actively typing in suggest mode or viewing committed suggestions.
 *
 * Architecture:
 *   - Active typing in suggest mode creates marks with a local suggestionId
 *   - On commit, marks are tagged with a threadId linking them to review threads
 *   - On page load, marks are materialized from review threads into the document
 *   - Accept/reject operates on marks directly (no decoration-based rendering)
 *   - Serialization strips marks before saving (clean document)
 *
 * Public API:
 *   - SuggestionMark              TipTap Mark extension
 *   - SuggestionModeExtension     TipTap Extension (input handling plugin)
 *   - setSuggestionMode(editor, enabled)
 *   - isSuggestionMode(editor)
 *   - hasPendingSuggestions(editor)
 *   - commitAllSuggestions(editor)       -> ExtractedSuggestion[] (non-destructive)
 *   - tagSuggestionMarks(editor, suggestionId, threadId)
 *   - materializeSuggestion(editor, thread)
 *   - acceptSuggestionMarks(editor, threadId)
 *   - rejectSuggestionMarks(editor, threadId)
 *   - stripSuggestionMarksFromHtml(root)
 */

import { Extension, Mark, mergeAttributes } from "@tiptap/core";
import { Plugin, PluginKey, TextSelection } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";
import type { Editor } from "@tiptap/core";
import type { ReviewSuggestionKind } from "$lib/api/content";

// ---------------------------------------------------------------------------
// Mark: data-suggestion-mark with {suggestionId, type, threadId}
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
      threadId: {
        default: "",
        parseHTML: (el) => el.getAttribute("data-suggestion-thread-id") ?? "",
        renderHTML: (attrs) => {
          const threadId = String(attrs.threadId ?? "");
          return threadId ? { "data-suggestion-thread-id": threadId } : {};
        },
      },
    };
  },
  parseHTML() {
    return [{ tag: 'span[data-suggestion-mark="true"]' }];
  },
  renderHTML({ HTMLAttributes }) {
    const type = String(HTMLAttributes["data-suggestion-type"] ?? "insert");
    const threadId = String(HTMLAttributes["data-suggestion-thread-id"] ?? "");
    return [
      "span",
      mergeAttributes(
        {
          "data-suggestion-mark": "true",
          class: `suggestion-mark suggestion-mark-${type}`,
          ...(threadId ? { "data-suggestion-thread-id": threadId } : {}),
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
  const docSize = view.state.doc.content.size;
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
// Public API: mode management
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
    if (node.marks.some((m) => m.type === markType && !m.attrs.threadId)) {
      found = true;
    }
  });
  return found;
}

// ---------------------------------------------------------------------------
// Commit: read suggestion data from marks WITHOUT modifying the document
// ---------------------------------------------------------------------------

export type ExtractedSuggestion = {
  suggestionId: string;
  kind: ReviewSuggestionKind;
  /** Anchor position in the CLEAN document (insert text removed, delete text present) */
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
 * Collect all mark spans from the document.
 */
function collectMarkSpans(editor: Editor): RawSpan[] {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return [];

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
  return spans;
}

/**
 * Merge adjacent spans with same suggestionId and type.
 */
function mergeSpans(spans: RawSpan[]): RawSpan[] {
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
  return merged;
}

/**
 * Scan the document for all UNCOMMITTED suggestion marks (no threadId),
 * extract them into ExtractedSuggestion objects. The document is NOT modified.
 *
 * Positions are computed relative to the "clean" document (what you'd get
 * if all insert-marked text were removed and delete marks stripped).
 */
export function commitAllSuggestions(editor: Editor): ExtractedSuggestion[] {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return [];

  // Collect only uncommitted spans (no threadId)
  const allSpans: RawSpan[] = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find((m) => m.type === markType && !m.attrs.threadId);
    if (!mark) return;
    allSpans.push({
      suggestionId: String(mark.attrs.suggestionId),
      type: mark.attrs.type as "insert" | "delete",
      from: pos,
      to: pos + node.nodeSize,
      text: node.text ?? "",
    });
  });

  if (allSpans.length === 0) return [];

  const merged = mergeSpans(allSpans);

  // Group by suggestionId
  const groups = new Map<string, RawSpan[]>();
  for (const span of merged) {
    const group = groups.get(span.suggestionId) ?? [];
    group.push(span);
    groups.set(span.suggestionId, group);
  }

  // Collect ALL insert spans in the document (including committed ones)
  // to compute the offset for clean-document positions
  const allInsertSpans: Array<{ from: number; to: number }> = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find((m) => m.type === markType && m.attrs.type === "insert");
    if (mark) {
      allInsertSpans.push({ from: pos, to: pos + node.nodeSize });
    }
  });
  // Merge adjacent insert spans
  const mergedInserts: Array<{ from: number; to: number }> = [];
  for (const span of allInsertSpans) {
    const last = mergedInserts.at(-1);
    if (last && last.to === span.from) {
      mergedInserts[mergedInserts.length - 1] = { from: last.from, to: span.to };
    } else {
      mergedInserts.push({ ...span });
    }
  }

  /**
   * Map a position in the current (with-marks) document to the clean document.
   * Clean document = all insert text removed, delete marks stripped.
   * We subtract the total length of insert-marked text before this position.
   */
  function toCleanPos(pos: number): number {
    let offset = 0;
    for (const ins of mergedInserts) {
      if (ins.to <= pos) {
        offset += ins.to - ins.from;
      } else if (ins.from < pos) {
        offset += pos - ins.from;
      }
    }
    return pos - offset;
  }

  // Build extracted suggestions with clean-document positions
  const suggestions: ExtractedSuggestion[] = [];
  for (const [suggestionId, group] of groups) {
    const inserts = group.filter((s) => s.type === "insert");
    const deletes = group.filter((s) => s.type === "delete");

    if (deletes.length > 0 && inserts.length > 0) {
      // Replace
      const deleteFrom = Math.min(...deletes.map((s) => s.from));
      const deleteTo = Math.max(...deletes.map((s) => s.to));
      const insertedText = inserts.map((s) => s.text).join("");
      const quote = deletes.map((s) => s.text).join("");
      suggestions.push({
        suggestionId,
        kind: "replace",
        from: toCleanPos(deleteFrom),
        to: toCleanPos(deleteTo),
        quote,
        suggestedText: insertedText,
      });
    } else if (inserts.length > 0) {
      // Pure insert
      const insertFrom = Math.min(...inserts.map((s) => s.from));
      const insertedText = inserts.map((s) => s.text).join("");
      const cleanPos = toCleanPos(insertFrom);
      suggestions.push({
        suggestionId,
        kind: "insert",
        from: cleanPos,
        to: cleanPos,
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
        from: toCleanPos(deleteFrom),
        to: toCleanPos(deleteTo),
        quote,
        suggestedText: "",
      });
    }
  }

  return suggestions;
}

// ---------------------------------------------------------------------------
// Tag marks with thread ID after creating review threads
// ---------------------------------------------------------------------------

/**
 * Update all marks with a given suggestionId to include the threadId.
 * This links the marks to a persisted review thread.
 */
export function tagSuggestionMarks(editor: Editor, suggestionId: string, threadId: string) {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return;

  const spans: Array<{ from: number; to: number; type: string }> = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find(
      (m) => m.type === markType && m.attrs.suggestionId === suggestionId,
    );
    if (mark) {
      spans.push({ from: pos, to: pos + node.nodeSize, type: mark.attrs.type });
    }
  });

  if (spans.length === 0) return;

  let tr = editor.state.tr;
  for (const span of spans) {
    // Remove old mark and add new one with threadId
    tr = tr.removeMark(span.from, span.to, markType);
    tr = tr.addMark(
      span.from,
      span.to,
      markType.create({ suggestionId, type: span.type, threadId }),
    );
  }
  editor.view.dispatch(tr);
}

// ---------------------------------------------------------------------------
// Materialize: insert suggestion marks from review threads into document
// ---------------------------------------------------------------------------

export type MaterializableThread = {
  id: string;
  suggestion_kind?: ReviewSuggestionKind | null;
  suggested_text?: string | null;
  anchor?: { from: number; to: number; quote?: string } | null;
  status?: string;
  suggestion_applied_at?: string | null;
};

/**
 * Check if a thread's suggestion is already materialized as marks in the document.
 */
export function isSuggestionMaterialized(editor: Editor, threadId: string): boolean {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return false;
  let found = false;
  editor.state.doc.descendants((node) => {
    if (found) return false;
    if (!node.isText) return;
    if (node.marks.some((m) => m.type === markType && m.attrs.threadId === threadId)) {
      found = true;
    }
  });
  return found;
}

/**
 * Materialize a text suggestion from a review thread into the document as marks.
 * This makes the suggestion visible as real, editable text.
 *
 * Must be called on a clean document (without existing marks for this thread).
 * Returns true if materialization succeeded.
 *
 * IMPORTANT: When materializing multiple threads, process from end of document
 * to start to avoid position shifts. The caller should sort threads by
 * anchor position descending before calling this.
 */
export function materializeSuggestion(editor: Editor, thread: MaterializableThread): boolean {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return false;
  if (!thread.anchor || !thread.suggestion_kind) return false;
  if (thread.suggestion_applied_at) return false; // Already applied, don't materialize

  // Skip if already materialized
  if (isSuggestionMaterialized(editor, thread.id)) return false;

  const docSize = editor.state.doc.content.size;
  const from = Math.max(1, Math.min(thread.anchor.from, docSize));
  const to = Math.max(from, Math.min(thread.anchor.to, docSize));
  const kind = thread.suggestion_kind;
  const suggestedText = thread.suggested_text ?? "";
  const expectedQuote = thread.anchor.quote?.trim() ?? "";

  // Verify the anchor quote matches before materializing
  if (expectedQuote && from < to) {
    const actualText = editor.state.doc.textBetween(from, to, " ").trim();
    if (actualText !== expectedQuote) {
      return false; // Document has changed since thread was created
    }
  }

  let tr = editor.state.tr;
  const suggestionId = `thread_${thread.id}`;

  switch (kind) {
    case "delete": {
      if (from >= to) return false;
      tr = tr.addMark(from, to, markType.create({
        suggestionId,
        type: "delete",
        threadId: thread.id,
      }));
      break;
    }
    case "insert": {
      if (!suggestedText) return false;
      tr = tr.insertText(suggestedText, from, from);
      const insertEnd = from + suggestedText.length;
      tr = tr.addMark(from, insertEnd, markType.create({
        suggestionId,
        type: "insert",
        threadId: thread.id,
      }));
      break;
    }
    case "replace": {
      if (from >= to && !suggestedText) return false;
      // Wrap original text in delete mark
      if (from < to) {
        tr = tr.addMark(from, to, markType.create({
          suggestionId,
          type: "delete",
          threadId: thread.id,
        }));
      }
      // Insert replacement text with insert mark after the delete-marked range
      if (suggestedText) {
        tr = tr.insertText(suggestedText, to, to);
        const insertEnd = to + suggestedText.length;
        tr = tr.addMark(to, insertEnd, markType.create({
          suggestionId,
          type: "insert",
          threadId: thread.id,
        }));
      }
      break;
    }
    default:
      return false; // Format suggestions don't get materialized as marks
  }

  editor.view.dispatch(tr);
  return true;
}

/**
 * Materialize multiple threads into the document. Processes from end to start
 * to avoid position shifts.
 */
export function materializeAllSuggestions(editor: Editor, threads: MaterializableThread[]): number {
  // Filter to materializable text suggestions
  const textSuggestions = threads.filter(
    (t) =>
      t.anchor &&
      t.suggestion_kind &&
      t.suggestion_kind !== "format" &&
      !t.suggestion_applied_at &&
      t.status === "open",
  );

  if (textSuggestions.length === 0) return 0;

  // Sort by anchor position descending (process from end to avoid shifts)
  const sorted = [...textSuggestions].sort((a, b) => {
    const aFrom = a.anchor?.from ?? 0;
    const bFrom = b.anchor?.from ?? 0;
    return bFrom - aFrom;
  });

  let count = 0;
  for (const thread of sorted) {
    if (materializeSuggestion(editor, thread)) {
      count++;
    }
  }
  return count;
}

// ---------------------------------------------------------------------------
// Accept/Reject: operate on marks in the document
// ---------------------------------------------------------------------------

/**
 * Accept a suggestion: insert-marked text becomes permanent (mark stripped),
 * delete-marked text is removed entirely.
 */
export function acceptSuggestionMarks(editor: Editor, threadId: string): boolean {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return false;

  // Collect all spans for this thread
  const spans: Array<{ from: number; to: number; type: string }> = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find(
      (m) => m.type === markType && m.attrs.threadId === threadId,
    );
    if (mark) {
      spans.push({ from: pos, to: pos + node.nodeSize, type: mark.attrs.type });
    }
  });

  if (spans.length === 0) return false;

  // Merge adjacent spans
  const merged: Array<{ from: number; to: number; type: string }> = [];
  for (const span of spans) {
    const last = merged.at(-1);
    if (last && last.type === span.type && last.to === span.from) {
      merged[merged.length - 1] = { ...last, to: span.to };
    } else {
      merged.push({ ...span });
    }
  }

  // Process from end to start to maintain positions
  const sorted = [...merged].sort((a, b) => b.from - a.from);
  let tr = editor.state.tr;

  for (const span of sorted) {
    if (span.type === "delete") {
      // Accept delete: remove the text
      tr = tr.delete(span.from, span.to);
    } else if (span.type === "insert") {
      // Accept insert: strip the mark (keep the text)
      tr = tr.removeMark(span.from, span.to, markType);
    }
  }

  editor.view.dispatch(tr);
  return true;
}

/**
 * Reject a suggestion: insert-marked text is removed entirely,
 * delete-marked text has its mark stripped (original text restored).
 */
export function rejectSuggestionMarks(editor: Editor, threadId: string): boolean {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return false;

  // Collect all spans for this thread
  const spans: Array<{ from: number; to: number; type: string }> = [];
  editor.state.doc.descendants((node, pos) => {
    if (!node.isText) return;
    const mark = node.marks.find(
      (m) => m.type === markType && m.attrs.threadId === threadId,
    );
    if (mark) {
      spans.push({ from: pos, to: pos + node.nodeSize, type: mark.attrs.type });
    }
  });

  if (spans.length === 0) return false;

  // Merge adjacent spans
  const merged: Array<{ from: number; to: number; type: string }> = [];
  for (const span of spans) {
    const last = merged.at(-1);
    if (last && last.type === span.type && last.to === span.from) {
      merged[merged.length - 1] = { ...last, to: span.to };
    } else {
      merged.push({ ...span });
    }
  }

  // Process from end to start to maintain positions
  const sorted = [...merged].sort((a, b) => b.from - a.from);
  let tr = editor.state.tr;

  for (const span of sorted) {
    if (span.type === "insert") {
      // Reject insert: remove the text
      tr = tr.delete(span.from, span.to);
    } else if (span.type === "delete") {
      // Reject delete: strip the mark (keep original text)
      tr = tr.removeMark(span.from, span.to, markType);
    }
  }

  editor.view.dispatch(tr);
  return true;
}

// ---------------------------------------------------------------------------
// Query: get thread IDs of materialized suggestions
// ---------------------------------------------------------------------------

/**
 * Get the set of thread IDs that have materialized marks in the document.
 */
export function getMaterializedThreadIds(editor: Editor): Set<string> {
  const markType = editor.state.schema.marks.suggestionMark;
  if (!markType) return new Set();
  const ids = new Set<string>();
  editor.state.doc.descendants((node) => {
    if (!node.isText) return;
    for (const mark of node.marks) {
      if (mark.type === markType && mark.attrs.threadId) {
        ids.add(String(mark.attrs.threadId));
      }
    }
  });
  return ids;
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
