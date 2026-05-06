<script lang="ts">
  import { onMount } from "svelte";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import BlockEditorShellView from "./BlockEditorShellView.svelte";
  import { createBlockEditorShell } from "./block-editor-shell.svelte";

  let {
    content = "",
    readOnly = false,
    onchange,
    placeholder = "Start writing, or type / for commands...",
    customNodes = [],
    allowedNodes = undefined,
    focusSelection = null,
  }: {
    content: string;
    readOnly?: boolean;
    onchange?: (html: string, origin?: "local" | "remote", userInitiated?: boolean) => void;
    placeholder?: string;
    customNodes?: ExtensionNodeType[];
    allowedNodes?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  let bubbleMenuElement: HTMLDivElement | undefined = $state();
  const shell = createBlockEditorShell({
    getContent: () => content,
    getPlaceholder: () => placeholder,
    getReadOnly: () => readOnly,
    getCustomBlocks: () => customNodes,
    getAllowedNodes: () => allowedNodes,
    getFocusSelection: () => focusSelection,
    onchange: (html, origin, userInitiated) => onchange?.(html, origin, userInitiated),
  });

  onMount(() => {
    shell.mount(editorElement, bubbleMenuElement);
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
    focusSelection;
    shell.applyFocusSelection();
  });

  $effect(() => {
    bubbleMenuElement;
    shell.syncBubbleMenuElement(bubbleMenuElement);
  });
</script>

<BlockEditorShellView
  readOnly={readOnly}
  toolbarState={shell.toolbarState}
  currentTextColor={shell.currentTextColor}
  currentBackgroundColor={shell.currentBackgroundColor}
  currentFontFamily={shell.currentFontFamily}
  currentFontSize={shell.currentFontSize}
  currentLineHeight={shell.currentLineHeight}
  ontoolbaraction={(action) => shell.handleToolbarAction(action)}
  onsettextcolor={(color) => shell.setTextColor(color)}
  oncleartextcolor={() => shell.clearTextColor()}
  onsetbackgroundcolor={(color) => shell.setBackgroundColor(color)}
  onclearbackgroundcolor={() => shell.clearBackgroundColor()}
  onsetfontfamily={(fontFamily) => shell.setFontFamily(fontFamily)}
  onclearfontfamily={() => shell.clearFontFamily()}
  onsetfontsize={(fontSize) => shell.setFontSize(fontSize)}
  onclearfontsize={() => shell.clearFontSize()}
  onsetlineheight={(lineHeight) => shell.setLineHeight(lineHeight)}
  onclearlineheight={() => shell.clearLineHeight()}
  oninsertemoji={(shortcode) => shell.insertEmoji(shortcode)}
  {allowedNodes}
  tableSelected={shell.tableSelected}
  gridSelected={shell.gridSelected}
  selectedGridColumns={shell.selectedGridColumns}
  inspectorSelectionKey={shell.inspectorSelectionKey}
  ongridaction={(action) => shell.gridAction(action)}
  ontableaction={(action) => shell.tableAction(action)}
  selectedExtensionBlock={shell.selectedExtensionBlock}
  onextensionattrchange={(key, value) => shell.updateSelectedExtensionAttr(key, value)}
  onremoveextensionblock={() => shell.removeSelectedExtensionBlock()}
  selectedImageAttrs={shell.selectedImage}
  onimagealtchange={(alt) => shell.updateSelectedImageAlt(alt)}
  onremoveimage={() => shell.removeSelectedImage()}
  bind:editorElement
  bind:bubbleMenuElement
  slashMenuOpen={shell.showSlashMenu}
  slashMenuPos={shell.slashMenuPos}
  {customNodes}
  onslashcommand={(command) => shell.handleSlashCommand(command)}
  oncloseslashmenu={() => shell.closeSlashMenu()}
  bind:assetPickerOpen={shell.showAssetPicker}
  assetPickerFilter={shell.assetPickerFilter}
  onselectasset={(asset, mode) => {
    if (mode === "replace") {
      shell.replaceSelectedImage(asset);
      return;
    }
    if (shell.assetPickerFilter === "audio") {
      shell.insertAssetAudio(asset);
      return;
    }
    if (shell.assetPickerFilter === "file") {
      shell.insertAssetFile(asset);
      return;
    }
    shell.insertAssetImage(asset);
  }}
  dialogRequest={shell.dialogRequest}
  ondialogopenchange={(open) => {
    if (!open) {
      shell.closeDialog();
    }
  }}
  onsubmitdialog={(payload) => shell.submitDialog(payload)}
  onremovedialogvalue={() => shell.removeDialogValue()}
  wordCount={shell.wordCount}
  characterCount={shell.characterCount}
  readingTime={shell.readingTime}
  vimEnabled={shell.vimEnabled}
  vimMode={shell.vimMode}
  invisibleCharactersVisible={shell.invisibleCharactersVisible}
  ontogglevimmode={() => shell.toggleVimMode()}
  ontoggleinvisiblecharacters={() => shell.toggleInvisibleCharacters()}
/>
