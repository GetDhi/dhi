import type { Editor } from "@tiptap/core";
import type { Asset } from "$lib/api/assets";
import { assetUrl } from "$lib/api/assets";
import type { ExtensionBlockType } from "$lib/api/extensions";
import type {
  BlockEditorGridAction,
  BlockEditorSelectedExtensionBlock,
  BlockEditorSelectedImage,
  BlockEditorSlashCommandId,
  BlockEditorTableAction,
  BlockEditorToolbarAction,
  BlockEditorToolbarState,
} from "$lib/editor/document-editor-contract";
import {
  applySelectionReplacementToEditor,
  createDocumentEditor,
  executeToolbarAction,
  syncDocumentEditorContent,
  deleteSelectedExtensionBlock,
  focusEditorSelection,
  executeSlashCommand,
  performTableAction,
  performGridAction,
  readEditorSurfaceSnapshot,
  removeSelectedImageFromEditor,
  insertGridIntoEditor,
  replaceSelectedImageInEditor,
  setReviewAnchorsOnEditor,
  insertAssetImageIntoEditor,
  type EditorViewportRect,
  type FocusSelectionRequest,
  type ReviewAnchorState,
  type SelectedExtensionBlockHandle,
  type SelectionReplacementRequest,
  updateSelectedExtensionNodeAttrs,
  updateSelectedImageAltInEditor,
} from "$lib/editor/tiptap-document-runtime";
import {
  setSuggestionMode,
  commitAllSuggestions,
  type ExtractedSuggestion,
} from "$lib/editor/suggestion-engine";

type BlockEditorShellOptions = {
  getContent: () => string;
  getPlaceholder: () => string;
  getReadOnly: () => boolean;
  getSuggestionMode: () => boolean;
  getCustomBlocks: () => ExtensionBlockType[];
  getAllowedBlocks: () => string[] | undefined;
  getFocusSelection: () => FocusSelectionRequest | null | undefined;
  getApplySelectionReplacement: () => SelectionReplacementRequest | null | undefined;
  getReviewAnchors: () => ReviewAnchorState[];
  onchange?: (html: string, origin?: "local" | "remote") => void;
  onselectionchange?: (selection: { kind: "text_selection"; from: number; to: number; quote: string } | null) => void;
  onselectionrectchange?: (rect: EditorViewportRect | null) => void;
  onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
  onreviewanchorclick?: (payload: { threadId: string; rect: EditorViewportRect | null }) => void;
  onsuggestcommit?: (suggestions: ExtractedSuggestion[]) => void;
};

type State = {
  editor: Editor | undefined;
  editorElement: HTMLDivElement | undefined;
  editable: boolean;
  suggestionMode: boolean;
  wordCount: number;
  readingTime: string;
  toolbarState: BlockEditorToolbarState;
  showAssetPicker: boolean;
  selectedImage: BlockEditorSelectedImage | null;
  selectedExtensionBlock: BlockEditorSelectedExtensionBlock | null;
  selectedExtensionHandle: SelectedExtensionBlockHandle | null;
  tableSelected: boolean;
  gridSelected: boolean;
  selectedGridColumns: number;
  showSlashMenu: boolean;
  slashMenuPos: { x: number; y: number };
  internalContent: string;
  appliedFocusSelectionKey: string;
  appliedReplacementKey: string;
  appliedReviewAnchorSignature: string;
};

export function createBlockEditorShell(options: BlockEditorShellOptions) {
  const state: State = $state({
    editor: undefined,
    editorElement: undefined,
    editable: true,
    suggestionMode: false,
    wordCount: 0,
    readingTime: "0 min",
    toolbarState: { active: {}, visible: {}, disabled: {} },
    showAssetPicker: false,
    selectedImage: null,
    selectedExtensionBlock: null,
    selectedExtensionHandle: null,
    tableSelected: false,
    gridSelected: false,
    selectedGridColumns: 0,
    showSlashMenu: false,
    slashMenuPos: { x: 0, y: 0 },
    internalContent: "",
    appliedFocusSelectionKey: "",
    appliedReplacementKey: "",
    appliedReviewAnchorSignature: "",
  });

  function reviewAnchorSignature(reviewAnchors: ReviewAnchorState[]) {
    return JSON.stringify(
      reviewAnchors.map((anchor) => [
        anchor.id,
        anchor.from,
        anchor.to,
        anchor.status,
        anchor.suggestionState ?? "",
        anchor.suggestionKind ?? "",
        anchor.active ? 1 : 0,
        anchor.quote ?? "",
        anchor.suggestedText ?? "",
        anchor.suggestionPayload ? JSON.stringify(anchor.suggestionPayload) : "",
      ]),
    );
  }

  function isBlockAllowed(blockType: string) {
    const allowedBlocks = options.getAllowedBlocks();
    if (!allowedBlocks || allowedBlocks.length === 0) return true;
    return new Set(allowedBlocks.map((item) => item.toLowerCase())).has(blockType.toLowerCase());
  }

  function syncEditorSurfaceState(ed: Editor) {
    const snapshot = readEditorSurfaceSnapshot(
      ed,
      options.getCustomBlocks(),
      options.getAllowedBlocks(),
      options.getSuggestionMode(),
    );
    state.wordCount = snapshot.wordCount;
    state.readingTime = snapshot.readingTime;
    state.toolbarState = snapshot.toolbarState;
    state.selectedImage = snapshot.selectedImage;
    state.selectedExtensionBlock = snapshot.selectedExtensionBlock;
    state.selectedExtensionHandle = snapshot.selectedExtensionHandle;
    state.tableSelected = snapshot.tableSelected;
    state.gridSelected = snapshot.gridSelected;
    state.selectedGridColumns = snapshot.selectedGridColumns;
    options.onselectionchange?.(snapshot.reviewSelection);
    options.onselectionrectchange?.(snapshot.reviewSelectionRect);
  }

  function createEditor() {
    if (!state.editorElement) return;
    const next = createDocumentEditor({
      element: state.editorElement,
      content: options.getContent(),
      placeholder: options.getPlaceholder(),
      editable: !options.getReadOnly(),
      onRequestSlashMenu: (position) => {
        state.slashMenuPos = position;
        state.showSlashMenu = true;
      },
      onReviewAnchorClick: options.onreviewanchorclick,
      onUpdate: ({ editor: ed, html, origin }) => {
        state.internalContent = html;
        options.onchange?.(html, origin);
        syncEditorSurfaceState(ed);
      },
      onSelectionUpdate: (ed) => {
        syncEditorSurfaceState(ed);
      },
    });

    state.editor = next.editor;
    state.editable = !options.getReadOnly();
    state.suggestionMode = options.getSuggestionMode();
    state.internalContent = next.normalizedContent;
    syncEditorSurfaceState(next.editor);
  }

  return {
    get editor() {
      return state.editor;
    },
    get wordCount() {
      return state.wordCount;
    },
    get readingTime() {
      return state.readingTime;
    },
    get toolbarState() {
      return state.toolbarState;
    },
    get showAssetPicker() {
      return state.showAssetPicker;
    },
    set showAssetPicker(value: boolean) {
      state.showAssetPicker = value;
    },
    get selectedImage() {
      return state.selectedImage;
    },
    get selectedExtensionBlock() {
      return state.selectedExtensionBlock;
    },
    get tableSelected() {
      return state.tableSelected;
    },
    get gridSelected() {
      return state.gridSelected;
    },
    get selectedGridColumns() {
      return state.selectedGridColumns;
    },
    get showSlashMenu() {
      return state.showSlashMenu;
    },
    get slashMenuPos() {
      return state.slashMenuPos;
    },
    mount(element: HTMLDivElement | undefined) {
      state.editorElement = element;
      createEditor();
    },
    destroy() {
      state.editor?.destroy();
      state.editor = undefined;
    },
    syncExternalContent() {
      if (!state.editor) return;
      // While the user is actively typing, avoid reloading the editor from the
      // parent-controlled value. The parent echoes a serialized document back
      // down after each local change, and forcing that through setContent()
      // causes whitespace loss and cursor jumps.
      if (state.editor.view.hasFocus()) return;
      const nextContent = syncDocumentEditorContent(
        state.editor,
        options.getContent() || "",
        state.internalContent,
      );
      if (!nextContent.changed) return;
      state.internalContent = nextContent.normalizedContent;
      syncEditorSurfaceState(state.editor);
    },
    syncEditable() {
      if (!state.editor) return;
      const nextEditable = !options.getReadOnly();
      if (state.editable === nextEditable) return;
      state.editable = nextEditable;
      state.editor.setEditable(nextEditable);
    },
    syncSuggestionMode() {
      if (!state.editor) return;
      const nextSuggestionMode = options.getSuggestionMode();
      if (state.suggestionMode === nextSuggestionMode) return;
      // Leaving suggestion mode: commit pending suggestions
      if (state.suggestionMode && !nextSuggestionMode) {
        const extracted = commitAllSuggestions(state.editor);
        if (extracted.length > 0) {
          options.onsuggestcommit?.(extracted);
        }
      }
      state.suggestionMode = nextSuggestionMode;
      setSuggestionMode(state.editor, nextSuggestionMode);
      syncEditorSurfaceState(state.editor);
    },
    applyFocusSelection() {
      const focusSelection = options.getFocusSelection();
      if (!state.editor || !focusSelection || !focusSelection.requestKey) return;
      if (focusSelection.requestKey === state.appliedFocusSelectionKey) return;
      state.appliedFocusSelectionKey = focusSelection.requestKey;
      focusEditorSelection(state.editor, focusSelection);
    },
    applySelectionReplacement() {
      const replacement = options.getApplySelectionReplacement();
      if (!state.editor || !replacement || !replacement.requestKey) return;
      if (replacement.requestKey === state.appliedReplacementKey) return;
      state.appliedReplacementKey = replacement.requestKey;
      const result = applySelectionReplacementToEditor(state.editor, replacement);
      options.onapplyresult?.({
        requestKey: replacement.requestKey,
        success: result.success,
        message: result.message,
      });
    },
    syncReviewAnchors() {
      if (!state.editor) return;
      const reviewAnchors = options.getReviewAnchors();
      const signature = reviewAnchorSignature(reviewAnchors);
      if (signature === state.appliedReviewAnchorSignature) return;
      state.appliedReviewAnchorSignature = signature;
      setReviewAnchorsOnEditor(state.editor, reviewAnchors);
    },
    openImagePicker() {
      if (!isBlockAllowed("image")) return;
      state.showSlashMenu = false;
      state.showAssetPicker = true;
    },
    insertAssetImage(asset: Asset) {
      if (!state.editor) return;
      const alt = asset.alt_text?.trim() || asset.original_name;
      insertAssetImageIntoEditor(state.editor, {
        src: assetUrl(asset),
        alt,
        assetId: asset.id,
      });
      state.showAssetPicker = false;
    },
    replaceSelectedImage(asset: Asset) {
      if (!state.editor) return;
      const alt = asset.alt_text?.trim() || asset.original_name;
      replaceSelectedImageInEditor(state.editor, {
        src: assetUrl(asset),
        alt,
        assetId: asset.id,
      });
      state.showAssetPicker = false;
    },
    updateSelectedImageAlt(alt: string) {
      state.selectedImage = state.selectedImage
        ? { ...state.selectedImage, alt }
        : state.selectedImage;
      if (!state.editor) return;
      updateSelectedImageAltInEditor(state.editor, alt);
    },
    updateSelectedExtensionAttr(key: string, value: string) {
      if (!state.editor || !state.selectedExtensionBlock || !state.selectedExtensionHandle) return;
      if (state.selectedExtensionBlock.kind === "placeholder") return;
      const nextAttrs = {
        ...state.selectedExtensionBlock.attrs,
        [key]: value,
      };
      state.selectedExtensionBlock = {
        ...state.selectedExtensionBlock,
        attrs: nextAttrs,
      };
      state.selectedExtensionHandle = {
        ...state.selectedExtensionHandle,
        attrs: nextAttrs,
      };
      updateSelectedExtensionNodeAttrs(
        state.editor,
        state.selectedExtensionHandle.nodePos,
        state.selectedExtensionHandle.nodeType,
        nextAttrs,
      );
    },
    removeSelectedExtensionBlock() {
      if (!state.editor || !state.selectedExtensionHandle) return;
      if (!deleteSelectedExtensionBlock(state.editor, state.selectedExtensionHandle)) return;
      state.selectedExtensionBlock = null;
      state.selectedExtensionHandle = null;
    },
    removeSelectedImage() {
      if (state.editor) {
        removeSelectedImageFromEditor(state.editor);
      }
      state.selectedImage = null;
    },
    insertGrid(columns = 2) {
      if (!isBlockAllowed("grid")) return;
      if (!state.editor) return;
      insertGridIntoEditor(state.editor, columns);
    },
    gridAction(action: BlockEditorGridAction) {
      if (!state.editor) return;
      if (!performGridAction(state.editor, action)) return;
      syncEditorSurfaceState(state.editor);
    },
    tableAction(action: BlockEditorTableAction) {
      if (!state.editor) return;
      performTableAction(state.editor, action);
      syncEditorSurfaceState(state.editor);
    },
    commitSuggestions() {
      if (!state.editor) return;
      const extracted = commitAllSuggestions(state.editor);
      if (extracted.length > 0) {
        options.onsuggestcommit?.(extracted);
      }
    },
    handleToolbarAction(action: BlockEditorToolbarAction) {
      if (!state.editor) return;
      const result = executeToolbarAction(state.editor, action, {
        allowedBlocks: options.getAllowedBlocks(),
        requestLinkValue: () => prompt("URL:"),
      });
      if (result.kind === "open_image_picker") {
        state.showAssetPicker = true;
      }
      syncEditorSurfaceState(state.editor);
    },
    handleSlashCommand(command: BlockEditorSlashCommandId) {
      state.showSlashMenu = false;
      if (!state.editor) return;
      const result = executeSlashCommand(state.editor, command, {
        customBlocks: options.getCustomBlocks(),
        allowedBlocks: options.getAllowedBlocks(),
      });
      switch (result.kind) {
        case "open_image_picker":
          state.showAssetPicker = true;
          return;
        case "handled":
        case "blocked":
        case "unhandled":
          return;
      }
    },
    closeSlashMenu() {
      state.showSlashMenu = false;
    },
  };
}
