<script lang="ts">
  import { onMount } from "svelte";
  import type { ReviewSuggestionPayload } from "$lib/api/content";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import BlockEditorShellView from "./BlockEditorShellView.svelte";
  import type {
    EditorViewportRect,
    ReviewAnchorState,
  } from "$lib/editor/tiptap-document-runtime";
  import type { ExtractedSuggestion } from "$lib/editor/suggestion-engine";
  import { createBlockEditorShell } from "./block-editor-shell.svelte";

  let {
    content = "",
    readOnly = false,
    suggestionMode = false,
    onchange,
    onselectionchange,
    onselectionrectchange,
    onapplyresult,
    onreviewanchorclick,
    onsuggestcommit,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
    applySelectionReplacement = null,
    reviewAnchors = [],
  }: {
    content: string;
    readOnly?: boolean;
    suggestionMode?: boolean;
    onchange?: (html: string, origin?: "local" | "remote") => void;
    onselectionchange?: (selection: { kind: "text_selection"; from: number; to: number; quote: string } | null) => void;
    onselectionrectchange?: (rect: EditorViewportRect | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    onreviewanchorclick?: (payload: { threadId: string; rect: EditorViewportRect | null }) => void;
    onsuggestcommit?: (suggestions: ExtractedSuggestion[]) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: (
      | { kind?: "text"; from: number; to: number; text: string; expectedQuote?: string; requestKey: string }
      | { kind: "format"; from: number; to: number; payload: ReviewSuggestionPayload; expectedQuote?: string; requestKey: string }
    ) | null;
    reviewAnchors?: ReviewAnchorState[];
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  const shell = createBlockEditorShell({
    getContent: () => content,
    getPlaceholder: () => placeholder,
    getReadOnly: () => readOnly,
    getSuggestionMode: () => suggestionMode,
    getCustomBlocks: () => customBlocks,
    getAllowedBlocks: () => allowedBlocks,
    getFocusSelection: () => focusSelection,
    getApplySelectionReplacement: () => applySelectionReplacement,
    getReviewAnchors: () => reviewAnchors,
    onchange: (html, origin) => onchange?.(html, origin),
    onselectionchange: (selection) => onselectionchange?.(selection),
    onselectionrectchange: (rect) => onselectionrectchange?.(rect),
    onapplyresult: (result) => onapplyresult?.(result),
    onreviewanchorclick: (payload) => onreviewanchorclick?.(payload),
    onsuggestcommit: (suggestions) => onsuggestcommit?.(suggestions),
  });

  onMount(() => {
    shell.mount(editorElement);
    return () => {
      shell.destroy();
    };
  });

  $effect(() => {
    content;
    shell.syncExternalContent();
  });

  $effect(() => {
    readOnly;
    shell.syncEditable();
  });

  $effect(() => {
    suggestionMode;
    shell.syncSuggestionMode();
  });

  $effect(() => {
    focusSelection;
    shell.applyFocusSelection();
  });

  $effect(() => {
    applySelectionReplacement;
    shell.applySelectionReplacement();
  });

  $effect(() => {
    reviewAnchors;
    shell.syncReviewAnchors();
  });
</script>

<BlockEditorShellView
  readOnly={readOnly}
  toolbarState={shell.toolbarState}
  ontoolbaraction={(action) => shell.handleToolbarAction(action)}
  {allowedBlocks}
  tableSelected={shell.tableSelected}
  gridSelected={shell.gridSelected}
  selectedGridColumns={shell.selectedGridColumns}
  ongridaction={(action) => shell.gridAction(action)}
  ontableaction={(action) => shell.tableAction(action)}
  selectedExtensionBlock={shell.selectedExtensionBlock}
  onextensionattrchange={(key, value) => shell.updateSelectedExtensionAttr(key, value)}
  onremoveextensionblock={() => shell.removeSelectedExtensionBlock()}
  selectedImageAttrs={shell.selectedImage}
  onimagealtchange={(alt) => shell.updateSelectedImageAlt(alt)}
  onremoveimage={() => shell.removeSelectedImage()}
  bind:editorElement
  slashMenuOpen={shell.showSlashMenu}
  slashMenuPos={shell.slashMenuPos}
  {customBlocks}
  onslashcommand={(command) => shell.handleSlashCommand(command)}
  oncloseslashmenu={() => shell.closeSlashMenu()}
  bind:assetPickerOpen={shell.showAssetPicker}
  onselectasset={(asset, mode) => {
    if (mode === "replace") {
      shell.replaceSelectedImage(asset);
      return;
    }
    shell.insertAssetImage(asset);
  }}
  wordCount={shell.wordCount}
  readingTime={shell.readingTime}
/>
