<script lang="ts">
  import { onMount } from "svelte";
  import type { Editor } from "@tiptap/core";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import type { Asset } from "$lib/api/assets";
  import { assetUrl } from "$lib/api/assets";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import EditorToolbar from "./EditorToolbar.svelte";
  import BlockEditorInspector from "./BlockEditorInspector.svelte";
  import SlashMenu from "./SlashMenu.svelte";
  import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
  import {
    applySelectionReplacementToEditor,
    createDocumentEditor,
    syncDocumentEditorContent,
    deleteSelectedExtensionBlock,
    focusEditorSelection,
    executeSlashCommand,
    insertAssetImageIntoEditor,
    performTableAction,
    performGridAction,
    readEditorSurfaceSnapshot,
    removeSelectedImageFromEditor,
    insertGridIntoEditor,
    replaceSelectedImageInEditor,
    setReviewAnchorsOnEditor,
    type SelectedExtensionBlockState,
    type ReviewAnchorState,
    type GridAction,
    type TableAction,
    updateSelectedImageAltInEditor,
    updateSelectedExtensionNodeAttrs,
  } from "$lib/editor/tiptap-document-runtime";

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
    reviewAnchors?: ReviewAnchorState[];
    collaborationSession?: DocumentCollabSession | null;
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  let editor: Editor | undefined = $state();
  let wordCount = $state(0);
  let readingTime = $state("0 min");
  let showAssetPicker = $state(false);
  let selectedImageAttrs = $state<{ src: string; alt?: string; assetId?: string } | null>(null);
  let selectedExtensionBlock = $state<SelectedExtensionBlockState | null>(null);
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

  function createEditor() {
    if (!editorElement) return;
    const next = createDocumentEditor({
      element: editorElement,
      content,
      placeholder,
      collaborationSession,
      onRequestSlashMenu: (position) => {
        slashMenuPos = position;
        showSlashMenu = true;
      },
      onReviewAnchorClick: onreviewanchorclick,
      onUpdate: ({ editor: ed, html, origin }) => {
        internalContent = html;
        onchange?.(html, origin);
        syncEditorSurfaceState(ed);
      },
      onSelectionUpdate: (ed) => {
        syncEditorSurfaceState(ed);
      },
    });

    editor = next.editor;
    internalContent = next.normalizedContent;
    initializedCollabKey = collaborationSession?.sessionKey ?? "";
    syncEditorSurfaceState(next.editor);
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
    const nextContent = syncDocumentEditorContent(editor, content || "", internalContent);
    if (!nextContent.changed) return;
    internalContent = nextContent.normalizedContent;
    syncEditorSurfaceState(editor);
  });

  $effect(() => {
    if (!editor || !focusSelection || !focusSelection.requestKey) return;
    if (focusSelection.requestKey === appliedFocusSelectionKey) return;
    appliedFocusSelectionKey = focusSelection.requestKey;
    focusEditorSelection(editor, focusSelection);
  });

  $effect(() => {
    if (!editor || !applySelectionReplacement || !applySelectionReplacement.requestKey) return;
    if (applySelectionReplacement.requestKey === appliedReplacementKey) return;
    appliedReplacementKey = applySelectionReplacement.requestKey;
    const result = applySelectionReplacementToEditor(editor, applySelectionReplacement);
    onapplyresult?.({
      requestKey: applySelectionReplacement.requestKey,
      success: result.success,
      message: result.message,
    });
  });

  $effect(() => {
    if (!editor) return;
    setReviewAnchorsOnEditor(editor, reviewAnchors);
  });

  function openImagePicker() {
    if (!isBlockAllowed("image")) return;
    showSlashMenu = false;
    showAssetPicker = true;
  }

  function syncEditorSurfaceState(ed: Editor) {
    const snapshot = readEditorSurfaceSnapshot(ed, customBlocks);
    wordCount = snapshot.wordCount;
    readingTime = snapshot.readingTime;
    selectedImageAttrs = snapshot.selectedImageAttrs;
    selectedExtensionBlock = snapshot.selectedExtensionBlock;
    tableSelected = snapshot.tableSelected;
    gridSelected = snapshot.gridSelected;
    selectedGridColumns = snapshot.selectedGridColumns;
    onselectionchange?.(snapshot.reviewSelection);
  }

  function insertAssetImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    insertAssetImageIntoEditor(editor, {
      src: assetUrl(asset),
      alt,
      assetId: asset.id,
    });
    showAssetPicker = false;
  }

  function replaceSelectedImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    replaceSelectedImageInEditor(editor, {
      src: assetUrl(asset),
      alt,
      assetId: asset.id,
    });
    showAssetPicker = false;
  }

  function updateSelectedImageAlt(alt: string) {
    selectedImageAttrs = selectedImageAttrs
      ? { ...selectedImageAttrs, alt }
      : selectedImageAttrs;
    if (!editor) return;
    updateSelectedImageAltInEditor(editor, alt);
  }

  function updateSelectedExtensionAttr(key: string, value: string) {
    if (!editor || !selectedExtensionBlock) return;
    if (selectedExtensionBlock.nodeType === "extensionPlaceholder") return;
    const nextAttrs = {
      ...selectedExtensionBlock.attrs,
      [key]: value,
    };
    selectedExtensionBlock = {
      ...selectedExtensionBlock,
      attrs: nextAttrs,
    };
    updateSelectedExtensionNodeAttrs(
      editor,
      selectedExtensionBlock.nodePos,
      selectedExtensionBlock.nodeType,
      nextAttrs,
    );
  }

  function removeSelectedExtensionBlock() {
    if (!editor || !selectedExtensionBlock) return;
    if (!deleteSelectedExtensionBlock(editor, selectedExtensionBlock)) return;
    selectedExtensionBlock = null;
  }

  function removeSelectedImage() {
    if (editor) {
      removeSelectedImageFromEditor(editor);
    }
    selectedImageAttrs = null;
  }

  function insertGrid(columns = 2) {
    if (!isBlockAllowed("grid")) return;
    if (!editor) return;
    insertGridIntoEditor(editor, columns);
  }

  function gridAction(action: GridAction) {
    if (!editor) return;
    if (!performGridAction(editor, action)) return;
    syncEditorSurfaceState(editor);
  }

  function tableAction(action: TableAction) {
    if (!editor) return;
    performTableAction(editor, action);
  }

  function handleSlashCommand(command: string) {
    showSlashMenu = false;
    if (!editor) return;
    const result = executeSlashCommand(editor, command, {
      customBlocks,
      isBlockAllowed,
    });
    switch (result.kind) {
      case "open_image_picker":
        showAssetPicker = true;
        return;
      case "handled":
      case "blocked":
      case "unhandled":
        return;
    }
  }

  function isBlockAllowed(blockType: string): boolean {
    if (!allowedBlocks || allowedBlocks.length === 0) return true;
    return allowedBlockSet.has(blockType.toLowerCase());
  }
</script>

<div class="rounded-lg border bg-background">
  {#if editor}
    <EditorToolbar {editor} {allowedBlocks} oninsertimage={openImagePicker} oninsertgrid={insertGrid} />
  {/if}

  <BlockEditorInspector
    {tableSelected}
    {gridSelected}
    {selectedGridColumns}
    ongridaction={gridAction}
    ontableaction={tableAction}
    {selectedExtensionBlock}
    onextensionattrchange={updateSelectedExtensionAttr}
    onremoveextensionblock={removeSelectedExtensionBlock}
    {selectedImageAttrs}
    onimagealtchange={updateSelectedImageAlt}
    onopenimagepicker={openImagePicker}
    onremoveimage={removeSelectedImage}
  />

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
