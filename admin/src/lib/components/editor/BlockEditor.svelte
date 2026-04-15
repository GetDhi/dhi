<script lang="ts">
  import { onMount } from "svelte";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import BlockEditorShellView from "./BlockEditorShellView.svelte";
  import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
  import type {
    ReviewAnchorState,
  } from "$lib/editor/tiptap-document-runtime";
  import { createBlockEditorShell } from "./block-editor-shell.svelte";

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
  const shell = createBlockEditorShell({
    getContent: () => content,
    getPlaceholder: () => placeholder,
    getCustomBlocks: () => customBlocks,
    getAllowedBlocks: () => allowedBlocks,
    getFocusSelection: () => focusSelection,
    getApplySelectionReplacement: () => applySelectionReplacement,
    getReviewAnchors: () => reviewAnchors,
    getCollaborationSession: () => collaborationSession,
    onchange: (html, origin) => onchange?.(html, origin),
    onselectionchange: (selection) => onselectionchange?.(selection),
    onapplyresult: (result) => onapplyresult?.(result),
    onreviewanchorclick: (threadId) => onreviewanchorclick?.(threadId),
  });

  onMount(() => {
    shell.mount(editorElement);
    return () => {
      shell.destroy();
    };
  });

  $effect(() => {
    shell.syncCollaborationSession();
  });

  $effect(() => {
    shell.syncExternalContent();
  });

  $effect(() => {
    shell.applyFocusSelection();
  });

  $effect(() => {
    shell.applySelectionReplacement();
  });

  $effect(() => {
    shell.syncReviewAnchors();
  });
</script>

<BlockEditorShellView
  editor={shell.editor}
  {allowedBlocks}
  onopenimagepicker={() => shell.openImagePicker()}
  oninsertgrid={() => shell.insertGrid()}
  tableSelected={shell.tableSelected}
  gridSelected={shell.gridSelected}
  selectedGridColumns={shell.selectedGridColumns}
  ongridaction={(action) => shell.gridAction(action)}
  ontableaction={(action) => shell.tableAction(action)}
  selectedExtensionBlock={shell.selectedExtensionBlock}
  onextensionattrchange={(key, value) => shell.updateSelectedExtensionAttr(key, value)}
  onremoveextensionblock={() => shell.removeSelectedExtensionBlock()}
  selectedImageAttrs={shell.selectedImageAttrs}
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
