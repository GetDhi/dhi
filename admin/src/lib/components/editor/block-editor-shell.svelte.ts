import type { Editor } from "@tiptap/core";
import type { Asset } from "$lib/api/assets";
import { assetUrl, assetsApi } from "$lib/api/assets";
import type { ExtensionNodeType } from "$lib/api/extensions";
import { app } from "$lib/stores/app.svelte";
import { toast } from "$lib/stores/toast.svelte";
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
  createDocumentEditor,
  executeToolbarAction,
  syncDocumentEditorContent,
  deleteSelectedExtensionBlock,
  focusEditorSelection,
  executeSlashCommand,
  performTableAction,
  performGridAction,
  readEditorSurfaceSnapshot,
  readCurrentBackgroundColor,
  readCurrentFontFamily,
  readCurrentFontSize,
  readCurrentLineHeight,
  readCurrentTextColor,
  removeSelectedImageFromEditor,
  setEditorBackgroundColor,
  setEditorFontFamily,
  setEditorFontSize,
  setEditorLineHeight,
  setEditorTextColor,
  clearEditorFontFamily,
  clearEditorFontSize,
  clearEditorLineHeight,
  clearEditorBackgroundColor,
  clearEditorTextColor,
  insertGridIntoEditor,
  insertEmojiIntoEditor,
  insertYoutubeIntoEditor,
  insertTwitchIntoEditor,
  insertEmbedIntoEditor,
  insertMermaidIntoEditor,
  insertBlockMathIntoEditor,
  replaceSelectedImageInEditor,
  insertAssetImageIntoEditor,
  insertAssetAudioIntoEditor,
  insertAssetFileIntoEditor,
  toggleEditorInvisibleCharacters,
  insertMentionIntoEditor,
  updateMentionInEditor,
  insertInlineMathIntoEditor,
  updateInlineMathInEditor,
  updateBlockMathInEditor,
  updateEmbedInEditor,
  updateMermaidInEditor,
  updateYoutubeInEditor,
  updateTwitchInEditor,
  setEditorLink,
  type FocusSelectionRequest,
  type EditorDialogRequest,
  type SelectedGridHandle,
  type SelectedExtensionBlockHandle,
  updateSelectedExtensionNodeAttrs,
  updateSelectedImageAltInEditor,
  toggleEditorVimMode,
  type VimEditorMode,
} from "$lib/editor/tiptap-document-runtime";

type BlockEditorShellOptions = {
  getContent: () => string;
  getPlaceholder: () => string;
  getReadOnly: () => boolean;
  getCustomBlocks: () => ExtensionNodeType[];
  getAllowedNodes: () => string[] | undefined;
  getFocusSelection: () => FocusSelectionRequest | null | undefined;
  onchange?: (html: string, origin?: "local", userInitiated?: boolean) => void;
};

type State = {
  editor: Editor | undefined;
  editorElement: HTMLDivElement | undefined;
  bubbleMenuElement: HTMLDivElement | undefined;
  editable: boolean;
  characterCount: number;
  currentTextColor: string | null;
  currentBackgroundColor: string | null;
  currentFontFamily: string | null;
  currentFontSize: string | null;
  currentLineHeight: string | null;
  wordCount: number;
  readingTime: string;
  vimEnabled: boolean;
  vimMode: VimEditorMode;
  toolbarState: BlockEditorToolbarState;
  showAssetPicker: boolean;
  assetPickerFilter: "image" | "audio" | "file";
  invisibleCharactersVisible: boolean;
  selectedImage: BlockEditorSelectedImage | null;
  selectedExtensionBlock: BlockEditorSelectedExtensionBlock | null;
  selectedExtensionHandle: SelectedExtensionBlockHandle | null;
  selectedGridHandle: SelectedGridHandle | null;
  inspectorSelectionKey: string | null;
  tableSelected: boolean;
  gridSelected: boolean;
  selectedGridColumns: number;
  showSlashMenu: boolean;
  slashMenuPos: { x: number; y: number };
  dialogRequest: EditorDialogRequest | null;
  internalContent: string;
  appliedFocusSelectionKey: string;
};

export function createBlockEditorShell(options: BlockEditorShellOptions) {
  const state: State = $state({
    editor: undefined,
    editorElement: undefined,
    bubbleMenuElement: undefined,
    editable: true,
    characterCount: 0,
    currentTextColor: null,
    currentBackgroundColor: null,
    currentFontFamily: null,
    currentFontSize: null,
    currentLineHeight: null,
    wordCount: 0,
    readingTime: "0 min",
    vimEnabled: false,
    vimMode: "insert",
    toolbarState: { active: {}, visible: {}, disabled: {} },
    showAssetPicker: false,
    assetPickerFilter: "image",
    invisibleCharactersVisible: false,
    selectedImage: null,
    selectedExtensionBlock: null,
    selectedExtensionHandle: null,
    selectedGridHandle: null,
    inspectorSelectionKey: null,
    tableSelected: false,
    gridSelected: false,
    selectedGridColumns: 0,
    showSlashMenu: false,
    slashMenuPos: { x: 0, y: 0 },
    dialogRequest: null,
    internalContent: "",
    appliedFocusSelectionKey: "",
  });

  function isBlockAllowed(blockType: string) {
    const allowedNodes = options.getAllowedNodes();
    if (!allowedNodes || allowedNodes.length === 0) return true;
    return new Set(allowedNodes.map((item) => item.toLowerCase())).has(blockType.toLowerCase());
  }

  function syncEditorSurfaceState(ed: Editor) {
    const snapshot = readEditorSurfaceSnapshot(
      ed,
      options.getCustomBlocks(),
      options.getAllowedNodes(),
    );
    state.characterCount = snapshot.characterCount;
    state.currentTextColor = readCurrentTextColor(ed);
    state.currentBackgroundColor = readCurrentBackgroundColor(ed);
    state.currentFontFamily = readCurrentFontFamily(ed);
    state.currentFontSize = readCurrentFontSize(ed);
    state.currentLineHeight = readCurrentLineHeight(ed);
    state.wordCount = snapshot.wordCount;
    state.readingTime = snapshot.readingTime;
    state.vimEnabled = snapshot.vimEnabled;
    state.vimMode = snapshot.vimMode;
    state.toolbarState = snapshot.toolbarState;
    state.selectedImage = snapshot.selectedImage;
    state.selectedExtensionBlock = snapshot.selectedExtensionBlock;
    state.selectedExtensionHandle = snapshot.selectedExtensionHandle;
    state.selectedGridHandle = snapshot.selectedGridHandle;
    state.inspectorSelectionKey = snapshot.inspectorSelectionKey;
    state.tableSelected = snapshot.tableSelected;
    state.gridSelected = snapshot.gridSelected;
    state.selectedGridColumns = snapshot.selectedGridColumns;
    state.invisibleCharactersVisible = snapshot.invisibleCharactersVisible;
  }

  function createEditor() {
    if (!state.editorElement) return;
    const next = createDocumentEditor({
      element: state.editorElement,
      bubbleMenuElement: state.bubbleMenuElement,
      content: options.getContent(),
      placeholder: options.getPlaceholder(),
      editable: !options.getReadOnly(),
      customNodes: options.getCustomBlocks(),
      onHandleAssetFiles: (files, pos) => {
        void shell.handleAssetFiles(files, pos);
      },
      onRequestSlashMenu: (position) => {
        state.slashMenuPos = position;
        state.showSlashMenu = true;
      },
      onRequestDialog: (request) => {
        state.showSlashMenu = false;
        state.dialogRequest = request;
      },
      onUpdate: ({ editor: ed, html, origin }) => {
        state.internalContent = html;
        options.onchange?.(html, origin, origin === "local" && ed.view.hasFocus());
        syncEditorSurfaceState(ed);
      },
      onSelectionUpdate: (ed) => {
        syncEditorSurfaceState(ed);
      },
    });

    state.editor = next.editor;
    state.editable = !options.getReadOnly();
    state.internalContent = next.normalizedContent;
    syncEditorSurfaceState(next.editor);
  }

  const shell = {
    get editor() {
      return state.editor;
    },
    get characterCount() {
      return state.characterCount;
    },
    get wordCount() {
      return state.wordCount;
    },
    get currentTextColor() {
      return state.currentTextColor;
    },
    get currentBackgroundColor() {
      return state.currentBackgroundColor;
    },
    get currentFontFamily() {
      return state.currentFontFamily;
    },
    get currentFontSize() {
      return state.currentFontSize;
    },
    get currentLineHeight() {
      return state.currentLineHeight;
    },
    get readingTime() {
      return state.readingTime;
    },
    get vimEnabled() {
      return state.vimEnabled;
    },
    get vimMode() {
      return state.vimMode;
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
    get assetPickerFilter() {
      return state.assetPickerFilter;
    },
    get invisibleCharactersVisible() {
      return state.invisibleCharactersVisible;
    },
    get selectedImage() {
      return state.selectedImage;
    },
    get selectedExtensionBlock() {
      return state.selectedExtensionBlock;
    },
    get inspectorSelectionKey() {
      return state.inspectorSelectionKey;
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
    get dialogRequest() {
      return state.dialogRequest;
    },
    mount(element: HTMLDivElement | undefined, bubbleMenuElement?: HTMLDivElement | undefined) {
      state.editorElement = element;
      state.bubbleMenuElement = bubbleMenuElement;
      createEditor();
    },
    syncBubbleMenuElement(element: HTMLDivElement | undefined) {
      if (state.bubbleMenuElement === element) return;
      state.bubbleMenuElement = element;
      if (!state.editorElement) return;
      state.editor?.destroy();
      state.editor = undefined;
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
    applyFocusSelection() {
      const focusSelection = options.getFocusSelection();
      if (!state.editor || !focusSelection || !focusSelection.requestKey) return;
      if (focusSelection.requestKey === state.appliedFocusSelectionKey) return;
      state.appliedFocusSelectionKey = focusSelection.requestKey;
      focusEditorSelection(state.editor, focusSelection);
    },
    openImagePicker() {
      if (!isBlockAllowed("image")) return;
      state.showSlashMenu = false;
      state.assetPickerFilter = "image";
      state.showAssetPicker = true;
    },
    openFilePicker() {
      if (!isBlockAllowed("file")) return;
      state.showSlashMenu = false;
      state.assetPickerFilter = "file";
      state.showAssetPicker = true;
    },
    openAudioPicker() {
      if (!isBlockAllowed("audio")) return;
      state.showSlashMenu = false;
      state.assetPickerFilter = "audio";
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
    insertAssetFile(asset: Asset) {
      if (!state.editor) return;
      insertAssetFileIntoEditor(state.editor, {
        href: assetUrl(asset),
        label: asset.original_name,
        assetId: asset.id,
        contentType: asset.content_type,
        sizeBytes: asset.size_bytes,
      });
      state.showAssetPicker = false;
    },
    insertAssetAudio(asset: Asset) {
      if (!state.editor) return;
      insertAssetAudioIntoEditor(state.editor, {
        src: assetUrl(asset),
        label: asset.original_name,
        assetId: asset.id,
        contentType: asset.content_type,
        sizeBytes: asset.size_bytes,
      });
      state.showAssetPicker = false;
    },
    async handleAssetFiles(files: File[], pos?: number) {
      if (!state.editor || !app.currentSpace || files.length === 0) return;
      let uploaded = 0;
      for (const file of files) {
        try {
          const res = await assetsApi.upload(app.currentSpace.slug, file);
          if (typeof pos === "number") {
            const docSize = state.editor.state.doc.content.size;
            const nextPos = Math.max(1, Math.min(pos, docSize));
            state.editor.chain().focus().setTextSelection(nextPos).run();
          }
          if (res.asset.content_type.startsWith("image/")) {
            insertAssetImageIntoEditor(state.editor, {
              src: assetUrl(res.asset),
              alt: res.asset.alt_text?.trim() || res.asset.original_name,
              assetId: res.asset.id,
            });
          } else if (res.asset.content_type.startsWith("audio/")) {
            insertAssetAudioIntoEditor(state.editor, {
              src: assetUrl(res.asset),
              label: res.asset.original_name,
              assetId: res.asset.id,
              contentType: res.asset.content_type,
              sizeBytes: res.asset.size_bytes,
            });
          } else {
            insertAssetFileIntoEditor(state.editor, {
              href: assetUrl(res.asset),
              label: res.asset.original_name,
              assetId: res.asset.id,
              contentType: res.asset.content_type,
              sizeBytes: res.asset.size_bytes,
            });
          }
          uploaded += 1;
        } catch {
          toast.error(`Failed to upload ${file.name}`);
        }
      }
      if (uploaded > 0) {
        toast.success(`${uploaded} file${uploaded === 1 ? "" : "s"} inserted`);
      }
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
      if (!performGridAction(state.editor, action, state.selectedGridHandle)) return;
      syncEditorSurfaceState(state.editor);
    },
    tableAction(action: BlockEditorTableAction) {
      if (!state.editor) return;
      performTableAction(state.editor, action);
      syncEditorSurfaceState(state.editor);
    },
    handleToolbarAction(action: BlockEditorToolbarAction) {
      if (!state.editor) return;
      const result = executeToolbarAction(state.editor, action, {
        allowedNodes: options.getAllowedNodes(),
      });
      if (result.kind === "open_image_picker") {
        state.assetPickerFilter = "image";
        state.showAssetPicker = true;
      }
      if (result.kind === "open_audio_picker") {
        state.assetPickerFilter = "audio";
        state.showAssetPicker = true;
      }
      if (result.kind === "open_file_picker") {
        state.assetPickerFilter = "file";
        state.showAssetPicker = true;
      }
      if (result.kind === "request_dialog") {
        state.dialogRequest = result.request;
      }
      syncEditorSurfaceState(state.editor);
    },
    setTextColor(color: string) {
      if (!state.editor) return;
      setEditorTextColor(state.editor, color);
      syncEditorSurfaceState(state.editor);
    },
    clearTextColor() {
      if (!state.editor) return;
      clearEditorTextColor(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    setBackgroundColor(color: string) {
      if (!state.editor) return;
      setEditorBackgroundColor(state.editor, color);
      syncEditorSurfaceState(state.editor);
    },
    clearBackgroundColor() {
      if (!state.editor) return;
      clearEditorBackgroundColor(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    setFontFamily(fontFamily: string) {
      if (!state.editor) return;
      setEditorFontFamily(state.editor, fontFamily);
      syncEditorSurfaceState(state.editor);
    },
    clearFontFamily() {
      if (!state.editor) return;
      clearEditorFontFamily(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    setFontSize(fontSize: string) {
      if (!state.editor) return;
      setEditorFontSize(state.editor, fontSize);
      syncEditorSurfaceState(state.editor);
    },
    clearFontSize() {
      if (!state.editor) return;
      clearEditorFontSize(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    setLineHeight(lineHeight: string) {
      if (!state.editor) return;
      setEditorLineHeight(state.editor, lineHeight);
      syncEditorSurfaceState(state.editor);
    },
    clearLineHeight() {
      if (!state.editor) return;
      clearEditorLineHeight(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    insertEmoji(shortcode: string) {
      if (!state.editor) return;
      if (!insertEmojiIntoEditor(state.editor, shortcode)) return;
      syncEditorSurfaceState(state.editor);
    },
    toggleInvisibleCharacters() {
      if (!state.editor) return;
      toggleEditorInvisibleCharacters(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    toggleVimMode() {
      if (!state.editor) return;
      toggleEditorVimMode(state.editor);
      syncEditorSurfaceState(state.editor);
    },
    handleSlashCommand(command: BlockEditorSlashCommandId) {
      state.showSlashMenu = false;
      if (!state.editor) return;
      const result = executeSlashCommand(state.editor, command, {
        customNodes: options.getCustomBlocks(),
        allowedNodes: options.getAllowedNodes(),
      });
      switch (result.kind) {
        case "open_image_picker":
          state.assetPickerFilter = "image";
          state.showAssetPicker = true;
          return;
        case "open_audio_picker":
          state.assetPickerFilter = "audio";
          state.showAssetPicker = true;
          return;
        case "open_file_picker":
          state.assetPickerFilter = "file";
          state.showAssetPicker = true;
          return;
        case "request_dialog":
          state.dialogRequest = result.request;
          return;
        case "handled":
        case "blocked":
        case "unhandled":
          return;
      }
    },
    closeDialog() {
      state.dialogRequest = null;
    },
    submitDialog(payload: { value: string; provider?: string }) {
      if (!state.editor || !state.dialogRequest) return;
      const request = state.dialogRequest;
      const nextValue = payload.value.trim();
      let handled = false;

      switch (request.kind) {
        case "link":
          handled = setEditorLink(state.editor, nextValue);
          break;
        case "mention":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateMentionInEditor(state.editor, request.pos, nextValue)
              : insertMentionIntoEditor(state.editor, nextValue);
          break;
        case "inlineMath":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateInlineMathInEditor(state.editor, request.pos, nextValue)
              : insertInlineMathIntoEditor(state.editor, nextValue);
          break;
        case "blockMath":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateBlockMathInEditor(state.editor, request.pos, nextValue)
              : insertBlockMathIntoEditor(state.editor, nextValue);
          break;
        case "embed":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateEmbedInEditor(state.editor, request.pos, nextValue)
              : insertEmbedIntoEditor(state.editor, nextValue);
          break;
        case "mermaid":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateMermaidInEditor(state.editor, request.pos, nextValue)
              : insertMermaidIntoEditor(state.editor, nextValue);
          break;
        case "youtube":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateYoutubeInEditor(state.editor, request.pos, nextValue)
              : insertYoutubeIntoEditor(state.editor, nextValue);
          break;
        case "twitch":
          handled =
            request.mode === "edit" && typeof request.pos === "number"
              ? updateTwitchInEditor(state.editor, request.pos, nextValue)
              : insertTwitchIntoEditor(state.editor, nextValue);
          break;
      }

      if (!handled) {
        toast.error(`Couldn't ${request.mode === "edit" ? "update" : "insert"} ${request.kind}.`);
        return;
      }

      state.dialogRequest = null;
      syncEditorSurfaceState(state.editor);
    },
    removeDialogValue() {
      if (!state.editor || !state.dialogRequest) return;
      const request = state.dialogRequest;
      let handled = false;
      if (request.kind === "link") {
        handled = state.editor.chain().focus().extendMarkRange("link").unsetLink().run();
      }
      if (!handled) return;
      state.dialogRequest = null;
      syncEditorSurfaceState(state.editor);
    },
    closeSlashMenu() {
      state.showSlashMenu = false;
    },
  };

  return shell;
}
