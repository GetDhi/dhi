import { Extension } from "@tiptap/core";
import type { Editor } from "@tiptap/core";
import { NodeSelection, Plugin, PluginKey, Selection as PMSelection, TextSelection } from "@tiptap/pm/state";

export type VimEditorMode = "insert" | "normal";

type VimStorage = {
  enabled: boolean;
  mode: VimEditorMode;
  pending: "g" | "d" | null;
};

const VIM_PLUGIN_KEY = new PluginKey("dhiVimMode");
const DEFAULT_LINE_STEP = 24;

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    dhiVimMode: {
      toggleVimMode: () => ReturnType;
      setVimMode: (mode: VimEditorMode) => ReturnType;
    };
  }

  interface Storage {
    dhiVimMode: VimStorage;
  }
}

export const DhiVimMode = Extension.create({
  name: "dhiVimMode",

  priority: 1000,

  addStorage(): VimStorage {
    return {
      enabled: false,
      mode: "insert",
      pending: null,
    };
  },

  addCommands() {
    return {
      toggleVimMode:
        () =>
        ({ editor }) => {
          const storage = editor.storage.dhiVimMode as VimStorage;
          const enabled = !storage.enabled;
          storage.enabled = enabled;
          storage.mode = enabled ? "normal" : "insert";
          storage.pending = null;
          if (enabled && editor.isEditable) {
            editor.commands.focus(undefined, { scrollIntoView: false });
          }
          dispatchVimRefresh(editor);
          return true;
        },
      setVimMode:
        (mode) =>
        ({ editor }) => {
          const storage = editor.storage.dhiVimMode as VimStorage;
          storage.enabled = true;
          storage.mode = mode;
          storage.pending = null;
          if (editor.isEditable) {
            editor.commands.focus(undefined, { scrollIntoView: false });
          }
          dispatchVimRefresh(editor);
          return true;
        },
    };
  },

  addKeyboardShortcuts() {
    const editor = this.editor;
    return {
      Escape: () => setVimModeFromShortcut(editor, "normal"),
      Esc: () => setVimModeFromShortcut(editor, "normal"),
    };
  },

  addProseMirrorPlugins() {
    const editor = this.editor;

    return [
      new Plugin({
        key: VIM_PLUGIN_KEY,
        view(view) {
          let lastPointerDownAt = 0;
          const handleEscapeKeydown: EventListener = (event) => {
            if (event instanceof KeyboardEvent) {
              handleVimEscapeEvent(editor, view, event);
            }
          };
          const handlePointerIntent: EventListener = () => {
            lastPointerDownAt = Date.now();
          };
          const handleFocusOut: EventListener = (event) => {
            handleVimEditorFocusOut(editor, view, event, lastPointerDownAt);
          };
          const root = view.root;
          const ownerDocument = view.dom.ownerDocument;
          const ownerWindow = ownerDocument.defaultView;

          ownerWindow?.addEventListener("keydown", handleEscapeKeydown, true);
          ownerWindow?.addEventListener("pointerdown", handlePointerIntent, true);
          ownerWindow?.addEventListener("mousedown", handlePointerIntent, true);
          ownerWindow?.addEventListener("touchstart", handlePointerIntent, true);
          root.addEventListener("keydown", handleEscapeKeydown, true);
          root.addEventListener("pointerdown", handlePointerIntent, true);
          root.addEventListener("mousedown", handlePointerIntent, true);
          root.addEventListener("touchstart", handlePointerIntent, true);
          if (root !== ownerDocument) {
            ownerDocument.addEventListener("keydown", handleEscapeKeydown, true);
            ownerDocument.addEventListener("pointerdown", handlePointerIntent, true);
            ownerDocument.addEventListener("mousedown", handlePointerIntent, true);
            ownerDocument.addEventListener("touchstart", handlePointerIntent, true);
          }
          view.dom.addEventListener("keydown", handleEscapeKeydown, true);
          view.dom.addEventListener("focusout", handleFocusOut, true);
          syncVimDomState(editor, view.dom);
          return {
            update() {
              syncVimDomState(editor, view.dom);
            },
            destroy() {
              ownerWindow?.removeEventListener("keydown", handleEscapeKeydown, true);
              ownerWindow?.removeEventListener("pointerdown", handlePointerIntent, true);
              ownerWindow?.removeEventListener("mousedown", handlePointerIntent, true);
              ownerWindow?.removeEventListener("touchstart", handlePointerIntent, true);
              root.removeEventListener("keydown", handleEscapeKeydown, true);
              root.removeEventListener("pointerdown", handlePointerIntent, true);
              root.removeEventListener("mousedown", handlePointerIntent, true);
              root.removeEventListener("touchstart", handlePointerIntent, true);
              if (root !== ownerDocument) {
                ownerDocument.removeEventListener("keydown", handleEscapeKeydown, true);
                ownerDocument.removeEventListener("pointerdown", handlePointerIntent, true);
                ownerDocument.removeEventListener("mousedown", handlePointerIntent, true);
                ownerDocument.removeEventListener("touchstart", handlePointerIntent, true);
              }
              view.dom.removeEventListener("keydown", handleEscapeKeydown, true);
              view.dom.removeEventListener("focusout", handleFocusOut, true);
              delete view.dom.dataset.vimEnabled;
              delete view.dom.dataset.vimMode;
            },
          };
        },
        props: {
          handleDOMEvents: {
            keydown(view, event) {
              const storage = editor.storage.dhiVimMode as VimStorage;
              if (!editor.isEditable || !storage.enabled) return false;
              if (storage.mode !== "insert" || !isEscapeKey(event)) return false;
              event.preventDefault();
              event.stopPropagation();
              setVimMode(editor, view, "normal", { restoreFocus: "async" });
              return true;
            },
          },
          handleKeyDown(view, event) {
            const storage = editor.storage.dhiVimMode as VimStorage;
            if (!editor.isEditable || !storage.enabled) return false;

            if (storage.mode === "insert") {
              if (isEscapeKey(event)) {
                event.preventDefault();
                setVimMode(editor, view, "normal", { restoreFocus: "async" });
                return true;
              }
              return false;
            }

            const pending = storage.pending;
            if (pending === "g") {
              storage.pending = null;
              if (event.key === "g") {
                event.preventDefault();
                return moveToDocumentBoundary(view, "start");
              }
            } else if (pending === "d") {
              storage.pending = null;
              if (event.key === "d") {
                event.preventDefault();
                return deleteCurrentBlock(editor, view);
              }
            }

            if ((event.ctrlKey || event.metaKey || event.altKey) && !(event.ctrlKey && event.key === "r")) {
              return false;
            }

            switch (event.key) {
              case "Escape":
              case "Esc":
                event.preventDefault();
                storage.pending = null;
                return true;
              case "i":
                event.preventDefault();
                setVimMode(editor, view, "insert");
                return true;
              case "a":
                event.preventDefault();
                moveToAppendPosition(view, 1);
                setVimMode(editor, view, "insert");
                return true;
              case "A":
                event.preventDefault();
                moveToLineBoundary(view, "end");
                setVimMode(editor, view, "insert");
                return true;
              case "o":
                event.preventDefault();
                if (!openParagraphNear(view, "after")) return false;
                setVimMode(editor, view, "insert");
                return true;
              case "O":
                event.preventDefault();
                if (!openParagraphNear(view, "before")) return false;
                setVimMode(editor, view, "insert");
                return true;
              case "h":
                event.preventDefault();
                return moveLikeArrowKey(view, "ArrowLeft");
              case "l":
                event.preventDefault();
                return moveLikeArrowKey(view, "ArrowRight");
              case "j":
                event.preventDefault();
                return moveLikeArrowKey(view, "ArrowDown");
              case "k":
                event.preventDefault();
                return moveLikeArrowKey(view, "ArrowUp");
              case "w":
                event.preventDefault();
                return moveByWord(view, "forward");
              case "b":
                event.preventDefault();
                return moveByWord(view, "backward");
              case "0":
                event.preventDefault();
                return moveToLineBoundary(view, "start");
              case "$":
                event.preventDefault();
                return moveToLineBoundary(view, "end");
              case "G":
                event.preventDefault();
                return moveToDocumentBoundary(view, "end");
              case "g":
                event.preventDefault();
                storage.pending = "g";
                return true;
              case "d":
                event.preventDefault();
                storage.pending = "d";
                return true;
              case "x":
                event.preventDefault();
                return deleteCharacterForward(view);
              case "u":
                event.preventDefault();
                return editor.commands.undo();
              case "r":
                if (event.ctrlKey) {
                  event.preventDefault();
                  return editor.commands.redo();
                }
                break;
            }

            if (shouldConsumeNormalModeKey(event)) {
              event.preventDefault();
              storage.pending = null;
              return true;
            }

            return false;
          },
        },
      }),
    ];
  },
});

export function readVimModeState(ed: Editor | undefined | null) {
  const storage = (ed?.storage?.dhiVimMode as VimStorage | undefined);
  return {
    enabled: Boolean(storage?.enabled),
    mode: storage?.enabled ? storage.mode : "insert" as VimEditorMode,
  };
}

export function toggleEditorVimMode(ed: Editor) {
  return ed.commands.toggleVimMode();
}

export function setEditorVimMode(ed: Editor, mode: VimEditorMode) {
  return ed.commands.setVimMode(mode);
}

function setVimMode(
  editor: Editor,
  view: Editor["view"],
  mode: VimEditorMode,
  options: {
    refresh?: "sync" | "async";
    restoreFocus?: "sync" | "async" | false;
  } = {},
) {
  const storage = editor.storage.dhiVimMode as VimStorage;
  storage.enabled = true;
  storage.mode = mode;
  storage.pending = null;
  syncVimDomState(editor, view.dom);
  if (options.restoreFocus === "sync") {
    view.focus();
  } else if (options.restoreFocus === "async") {
    restoreEditorFocusSoon(view);
  }
  if (options.refresh === "async") {
    dispatchVimRefreshSoon(editor, view);
  } else {
    dispatchVimRefresh(editor, view);
  }
}

function dispatchVimRefresh(editor: Editor, view = editor.view) {
  if (view.isDestroyed) return;
  const tr = view.state.tr
    .setMeta("addToHistory", false)
    .setMeta(VIM_PLUGIN_KEY, { refreshedAt: Date.now() });
  view.dispatch(tr);
}

function dispatchVimRefreshSoon(editor: Editor, view = editor.view) {
  if (typeof window === "undefined") {
    dispatchVimRefresh(editor, view);
    return;
  }
  window.setTimeout(() => {
    dispatchVimRefresh(editor, view);
  }, 0);
}

function syncVimDomState(editor: Editor, dom: HTMLElement) {
  const storage = editor.storage.dhiVimMode as VimStorage;
  dom.dataset.vimEnabled = storage.enabled ? "true" : "false";
  dom.dataset.vimMode = storage.enabled ? storage.mode : "off";
}

function shouldConsumeNormalModeKey(event: KeyboardEvent) {
  if (event.key.length === 1) return true;
  return [
    "Enter",
    "Backspace",
    "Delete",
    "Tab",
    " ",
  ].includes(event.key);
}

function isEscapeKey(event: KeyboardEvent) {
  return event.key === "Escape"
    || event.key === "Esc"
    || event.code === "Escape"
    || event.keyCode === 27
    || event.which === 27;
}

function handleVimEscapeEvent(editor: Editor, view: Editor["view"], event: KeyboardEvent) {
  const storage = editor.storage.dhiVimMode as VimStorage;
  if (!editor.isEditable || !storage.enabled || storage.mode !== "insert") return false;
  if (!isEscapeKey(event)) return false;
  if (isTextInputOutsideEditor(view, event.target)) return false;

  event.preventDefault();
  event.stopPropagation();
  event.stopImmediatePropagation();
  setVimMode(editor, view, "normal", { restoreFocus: "async" });
  return true;
}

function handleVimEditorFocusOut(
  editor: Editor,
  view: Editor["view"],
  event: Event,
  lastPointerDownAt: number,
) {
  const storage = editor.storage.dhiVimMode as VimStorage;
  if (!editor.isEditable || !storage.enabled || storage.mode !== "insert") return false;
  const relatedTarget = event instanceof FocusEvent ? event.relatedTarget : null;
  if (relatedTarget && eventTargetInsideEditor(view, relatedTarget)) return false;

  const wasPointerDriven = Date.now() - lastPointerDownAt < 350;
  if (wasPointerDriven) return false;

  setVimMode(editor, view, "normal", {
    refresh: "async",
    restoreFocus: "async",
  });
  return true;
}

function setVimModeFromShortcut(editor: Editor, mode: VimEditorMode) {
  const storage = editor.storage.dhiVimMode as VimStorage;
  if (!editor.isEditable || !storage.enabled) return false;
  setVimMode(editor, editor.view, mode, { restoreFocus: "async" });
  return true;
}

function eventTargetInsideEditor(view: Editor["view"], target: EventTarget | null) {
  if (!(target instanceof Node)) return false;
  const targetNode = target.nodeType === Node.TEXT_NODE ? target.parentNode : target;
  return Boolean(targetNode && view.dom.contains(targetNode));
}

function isTextInputOutsideEditor(view: Editor["view"], target: EventTarget | null) {
  if (!(target instanceof Node)) return false;
  const targetNode = target.nodeType === Node.TEXT_NODE ? target.parentNode : target;
  if (!targetNode || view.dom.contains(targetNode)) return false;
  if (!(targetNode instanceof HTMLElement)) return false;
  return Boolean(targetNode.closest("input, textarea, select, [contenteditable='true']"));
}

function clampPos(view: Editor["view"], pos: number) {
  return Math.max(0, Math.min(pos, view.state.doc.content.size));
}

function moveSelectionNear(view: Editor["view"], pos: number, bias: -1 | 1 = 1) {
  const nextPos = clampPos(view, pos);
  const selection = PMSelection.near(view.state.doc.resolve(nextPos), bias);
  view.dispatch(view.state.tr.setSelection(selection).scrollIntoView());
  return true;
}

function moveHorizontally(view: Editor["view"], delta: -1 | 1) {
  const selection = view.state.selection;
  if (selection instanceof NodeSelection) {
    const pos = delta < 0 ? selection.from - 1 : selection.to + 1;
    return moveSelectionNear(view, pos, delta < 0 ? -1 : 1);
  }
  const anchor = delta < 0 ? selection.from - 1 : selection.to + 1;
  return moveSelectionNear(view, anchor, delta < 0 ? -1 : 1);
}

function moveVertically(view: Editor["view"], direction: -1 | 1) {
  const selection = view.state.selection;
  if (selection instanceof NodeSelection) {
    const pos = direction < 0 ? selection.from - 1 : selection.to + 1;
    return moveSelectionNear(view, pos, direction);
  }

  const coords = view.coordsAtPos(selection.from);
  const target = view.posAtCoords({
    left: coords.left + 1,
    top: direction < 0 ? coords.top - DEFAULT_LINE_STEP : coords.bottom + DEFAULT_LINE_STEP,
  });

  if (target?.pos != null) {
    return moveSelectionNear(view, target.pos, direction);
  }

  const fallbackPos = direction < 0 ? selection.from - 1 : selection.to + 1;
  return moveSelectionNear(view, fallbackPos, direction);
}

function moveLikeArrowKey(
  view: Editor["view"],
  key: "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown",
) {
  view.focus();

  const fallback = () => {
    switch (key) {
      case "ArrowLeft":
        return moveHorizontally(view, -1);
      case "ArrowRight":
        return moveHorizontally(view, 1);
      case "ArrowUp":
        return moveVertically(view, -1);
      case "ArrowDown":
        return moveVertically(view, 1);
    }
  };

  if (dispatchArrowKeyThroughProseMirror(view, key)) {
    return true;
  }

  return moveDomSelectionLikeArrow(view, key) || fallback();
}

function dispatchArrowKeyThroughProseMirror(
  view: Editor["view"],
  key: "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown",
) {
  const before = view.state.selection;
  const event = createArrowKeyboardEvent(key);
  view.dispatchEvent(event);

  if (!view.state.selection.eq(before)) {
    return true;
  }

  if (event.defaultPrevented) {
    flushDomObserver(view);
    return true;
  }

  return false;
}

function createArrowKeyboardEvent(key: "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown") {
  const keyCode = {
    ArrowLeft: 37,
    ArrowUp: 38,
    ArrowRight: 39,
    ArrowDown: 40,
  }[key];
  const event = new KeyboardEvent("keydown", {
    key,
    code: key,
    bubbles: true,
    cancelable: true,
  });

  Object.defineProperties(event, {
    keyCode: { get: () => keyCode },
    which: { get: () => keyCode },
  });

  return event;
}

function moveDomSelectionLikeArrow(
  view: Editor["view"],
  key: "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown",
) {
  const selection = readRootSelection(view);
  const modify = selection && "modify" in selection
    ? (selection as Selection & {
      modify?: (alter: "move", direction: string, granularity: "character" | "line") => void;
    }).modify
    : undefined;
  if (!selection || !modify) return false;

  if (!selectionBelongsToEditor(view, selection)) {
    view.focus();
  }

  const before = readDomSelectionSnapshot(selection);
  const direction = {
    ArrowLeft: "left",
    ArrowRight: "right",
    ArrowUp: "up",
    ArrowDown: "down",
  }[key];
  const granularity = key === "ArrowLeft" || key === "ArrowRight" ? "character" : "line";

  modify.call(selection, "move", direction, granularity);
  if (domSelectionSnapshotEquals(before, readDomSelectionSnapshot(selection))) {
    return false;
  }

  flushDomObserver(view);
  return true;
}

function readRootSelection(view: Editor["view"]) {
  const root = view.root as (Document | ShadowRoot) & {
    getSelection?: () => Selection | null;
  };
  return root.getSelection?.() ?? view.dom.ownerDocument.getSelection();
}

function readDomSelectionSnapshot(selection: Selection) {
  return {
    anchorNode: selection.anchorNode,
    anchorOffset: selection.anchorOffset,
    focusNode: selection.focusNode,
    focusOffset: selection.focusOffset,
  };
}

function domSelectionSnapshotEquals(
  left: ReturnType<typeof readDomSelectionSnapshot>,
  right: ReturnType<typeof readDomSelectionSnapshot>,
) {
  return left.anchorNode === right.anchorNode
    && left.anchorOffset === right.anchorOffset
    && left.focusNode === right.focusNode
    && left.focusOffset === right.focusOffset;
}

function selectionBelongsToEditor(view: Editor["view"], selection: Selection) {
  const anchorNode = selection.anchorNode;
  const focusNode = selection.focusNode;
  return Boolean(
    anchorNode
      && focusNode
      && view.dom.contains(anchorNode.nodeType === Node.TEXT_NODE ? anchorNode.parentNode : anchorNode)
      && view.dom.contains(focusNode.nodeType === Node.TEXT_NODE ? focusNode.parentNode : focusNode),
  );
}

function flushDomObserver(view: Editor["view"]) {
  (view as unknown as { domObserver?: { flush: () => void } }).domObserver?.flush();
}

function restoreEditorFocusSoon(view: Editor["view"]) {
  if (typeof window === "undefined") return;
  window.setTimeout(() => {
    if (view.isDestroyed || view.hasFocus()) return;
    view.focus();
  }, 0);
}

function moveToLineBoundary(view: Editor["view"], boundary: "start" | "end") {
  const selection = view.state.selection;
  if (selection instanceof NodeSelection) {
    const pos = boundary === "start" ? selection.from : selection.to;
    return moveSelectionNear(view, pos, boundary === "start" ? -1 : 1);
  }
  const { $from } = selection;
  if (!$from.parent.isTextblock) {
    const pos = boundary === "start" ? selection.from : selection.to;
    return moveSelectionNear(view, pos, boundary === "start" ? -1 : 1);
  }
  const pos = boundary === "start" ? $from.start() : $from.end();
  const nextSelection = TextSelection.create(view.state.doc, clampPos(view, pos));
  view.dispatch(view.state.tr.setSelection(nextSelection).scrollIntoView());
  return true;
}

function moveToDocumentBoundary(view: Editor["view"], boundary: "start" | "end") {
  const pos = boundary === "start" ? 0 : view.state.doc.content.size;
  return moveSelectionNear(view, pos, boundary === "start" ? 1 : -1);
}

function moveByWord(view: Editor["view"], direction: "forward" | "backward") {
  const selection = view.state.selection;
  if (selection instanceof NodeSelection) {
    const pos = direction === "forward" ? selection.to + 1 : selection.from - 1;
    return moveSelectionNear(view, pos, direction === "forward" ? 1 : -1);
  }

  const { $from } = selection;
  if (!$from.parent.isTextblock) {
    const pos = direction === "forward" ? selection.to + 1 : selection.from - 1;
    return moveSelectionNear(view, pos, direction === "forward" ? 1 : -1);
  }

  const text = $from.parent.textBetween(0, $from.parent.content.size, undefined, "\ufffc");
  const offset = $from.parentOffset;
  const nextOffset = direction === "forward"
    ? findNextWordOffset(text, offset)
    : findPreviousWordOffset(text, offset);

  if (nextOffset == null) {
    const pos = direction === "forward" ? $from.end() : $from.start();
    return moveSelectionNear(view, pos, direction === "forward" ? 1 : -1);
  }

  const pos = $from.start() + nextOffset;
  const nextSelection = TextSelection.create(view.state.doc, clampPos(view, pos));
  view.dispatch(view.state.tr.setSelection(nextSelection).scrollIntoView());
  return true;
}

function findNextWordOffset(text: string, offset: number) {
  for (let index = Math.max(0, offset + 1); index < text.length; index += 1) {
    if (isWordBoundaryStart(text, index)) {
      return index;
    }
  }
  return null;
}

function findPreviousWordOffset(text: string, offset: number) {
  const start = Math.min(text.length - 1, Math.max(0, offset - 1));
  for (let index = start; index >= 0; index -= 1) {
    if (isWordBoundaryStart(text, index)) {
      return index;
    }
  }
  return 0;
}

function isWordBoundaryStart(text: string, index: number) {
  const current = text[index];
  if (!isWordChar(current)) return false;
  const previous = text[index - 1];
  return index === 0 || !isWordChar(previous);
}

function isWordChar(value: string | undefined) {
  return Boolean(value && /[A-Za-z0-9_]/.test(value));
}

function moveToAppendPosition(view: Editor["view"], delta = 1) {
  const selection = view.state.selection;
  if (selection instanceof NodeSelection) {
    moveSelectionNear(view, selection.to + Math.max(0, delta - 1), 1);
    return;
  }
  const { $from } = selection;
  let pos = clampPos(view, selection.from + delta);
  if ($from.parent.isTextblock) {
    pos = clampPos(view, Math.min(selection.from + delta, $from.end()));
  }
  view.dispatch(
    view.state.tr.setSelection(TextSelection.create(view.state.doc, pos)).scrollIntoView(),
  );
}

function openParagraphNear(view: Editor["view"], direction: "before" | "after") {
  const paragraph = view.state.schema.nodes.paragraph?.createAndFill();
  if (!paragraph) return false;
  const target = findInsertionTarget(view, direction);
  if (!target) return false;
  const tr = view.state.tr.insert(target.pos, paragraph);
  const selection = TextSelection.create(tr.doc, target.pos + 1);
  view.dispatch(tr.setSelection(selection).scrollIntoView());
  return true;
}

function findInsertionTarget(view: Editor["view"], direction: "before" | "after") {
  const { $from } = view.state.selection;
  const paragraphType = view.state.schema.nodes.paragraph;
  if (!paragraphType) return null;

  for (let depth = $from.depth; depth >= 1; depth -= 1) {
    const parent = $from.node(depth - 1);
    const index = $from.index(depth - 1);
    const canInsert = direction === "before"
      ? parent.canReplaceWith(index, index, paragraphType)
      : parent.canReplaceWith(index + 1, index + 1, paragraphType);
    if (!canInsert) continue;
    return {
      pos: direction === "before" ? $from.before(depth) : $from.after(depth),
    };
  }

  return null;
}

function deleteCharacterForward(view: Editor["view"]) {
  const selection = view.state.selection;
  const tr = view.state.tr;

  if (!selection.empty) {
    view.dispatch(tr.deleteSelection().scrollIntoView());
    return true;
  }

  if (selection instanceof NodeSelection) {
    view.dispatch(tr.deleteSelection().scrollIntoView());
    ensureDocumentHasParagraph(view);
    return true;
  }

  if (selection.from >= selection.$from.end()) return false;
  view.dispatch(tr.delete(selection.from, selection.from + 1).scrollIntoView());
  ensureDocumentHasParagraph(view);
  return true;
}

function deleteCurrentBlock(editor: Editor, view: Editor["view"]) {
  const selection = view.state.selection;
  const tr = view.state.tr;

  if (selection instanceof NodeSelection) {
    view.dispatch(tr.deleteSelection().scrollIntoView());
    ensureDocumentHasParagraph(view);
    return true;
  }

  const range = findCurrentBlockRange(selection);
  if (!range) return false;
  const nextTr = tr.delete(range.from, range.to);
  if (nextTr.doc.childCount === 0) {
    const paragraph = editor.schema.nodes.paragraph?.createAndFill();
    if (paragraph) {
      nextTr.insert(0, paragraph);
    }
  }
  const nextPos = Math.max(0, Math.min(range.from, nextTr.doc.content.size));
  view.dispatch(nextTr.setSelection(PMSelection.near(nextTr.doc.resolve(nextPos), -1)).scrollIntoView());
  return true;
}

function findCurrentBlockRange(selection: PMSelection) {
  const { $from } = selection;
  for (let depth = $from.depth; depth >= 1; depth -= 1) {
    const node = $from.node(depth);
    if (!node.isBlock) continue;
    return {
      from: $from.before(depth),
      to: $from.after(depth),
    };
  }
  return null;
}

function ensureDocumentHasParagraph(view: Editor["view"]) {
  if (view.state.doc.childCount > 0) return;
  const paragraph = view.state.schema.nodes.paragraph?.createAndFill();
  if (!paragraph) return;
  const tr = view.state.tr.insert(0, paragraph);
  view.dispatch(tr.setSelection(TextSelection.create(tr.doc, 1)));
}
