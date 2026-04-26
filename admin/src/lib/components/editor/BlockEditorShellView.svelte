<script lang="ts">
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import type {
    BlockEditorGridAction,
    BlockEditorSelectedExtensionBlock,
    BlockEditorSelectedImage,
    BlockEditorSlashCommandId,
    BlockEditorTableAction,
    BlockEditorToolbarAction,
    BlockEditorToolbarState,
  } from "$lib/editor/document-editor-contract";
  import EditorToolbar from "./EditorToolbar.svelte";
  import EditorBubbleMenu from "./EditorBubbleMenu.svelte";
  import BlockEditorInspector from "./BlockEditorInspector.svelte";
  import BlockEditorOverlays from "./BlockEditorOverlays.svelte";
  import BlockEditorStatusBar from "./BlockEditorStatusBar.svelte";
  import BlockEditorComposerDialog from "./BlockEditorComposerDialog.svelte";
  import type { EditorDialogRequest } from "$lib/editor/tiptap-document-runtime";
  import type { VimEditorMode } from "$lib/editor/tiptap-document-runtime";

  let {
    readOnly = false,
    toolbarState,
    ontoolbaraction,
    currentTextColor = null,
    currentBackgroundColor = null,
    currentFontFamily = null,
    currentFontSize = null,
    currentLineHeight = null,
    onsettextcolor,
    oncleartextcolor,
    onsetbackgroundcolor,
    onclearbackgroundcolor,
    onsetfontfamily,
    onclearfontfamily,
    onsetfontsize,
    onclearfontsize,
    onsetlineheight,
    onclearlineheight,
    oninsertemoji,
    allowedNodes = undefined,
    tableSelected = false,
    gridSelected = false,
    selectedGridColumns = 0,
    inspectorSelectionKey = null,
    ongridaction,
    ontableaction,
    selectedExtensionBlock = null,
    onextensionattrchange,
    onremoveextensionblock,
    selectedImageAttrs = null,
    onimagealtchange,
    onremoveimage,
    editorElement = $bindable<HTMLDivElement | undefined>(undefined),
    bubbleMenuElement = $bindable<HTMLDivElement | undefined>(undefined),
    slashMenuOpen = false,
    slashMenuPos = { x: 0, y: 0 },
    customNodes = [],
    onslashcommand,
    oncloseslashmenu,
    assetPickerOpen = $bindable(false),
    assetPickerFilter = "image",
    onselectasset,
    dialogRequest = null,
    ondialogopenchange,
    onsubmitdialog,
    onremovedialogvalue,
    characterCount = 0,
    wordCount = 0,
    readingTime = "0 min",
    vimEnabled = false,
    vimMode = "insert",
    invisibleCharactersVisible = false,
    ontogglevimmode,
    ontoggleinvisiblecharacters,
  }: {
    readOnly?: boolean;
    currentTextColor?: string | null;
    currentBackgroundColor?: string | null;
    currentFontFamily?: string | null;
    currentFontSize?: string | null;
    currentLineHeight?: string | null;
    onsettextcolor?: (color: string) => void;
    oncleartextcolor?: () => void;
    onsetbackgroundcolor?: (color: string) => void;
    onclearbackgroundcolor?: () => void;
    onsetfontfamily?: (fontFamily: string) => void;
    onclearfontfamily?: () => void;
    onsetfontsize?: (fontSize: string) => void;
    onclearfontsize?: () => void;
    onsetlineheight?: (lineHeight: string) => void;
    onclearlineheight?: () => void;
    oninsertemoji?: (shortcode: string) => void;
    allowedNodes?: string[] | undefined;
    tableSelected?: boolean;
    gridSelected?: boolean;
    selectedGridColumns?: number;
    inspectorSelectionKey?: string | null;
    ongridaction?: (action: BlockEditorGridAction) => void;
    ontableaction?: (action: BlockEditorTableAction) => void;
    selectedExtensionBlock?: BlockEditorSelectedExtensionBlock | null;
    onextensionattrchange?: (key: string, value: string) => void;
    onremoveextensionblock?: () => void;
    selectedImageAttrs?: BlockEditorSelectedImage | null;
    onimagealtchange?: (alt: string) => void;
    onremoveimage?: () => void;
    editorElement?: HTMLDivElement | undefined;
    bubbleMenuElement?: HTMLDivElement | undefined;
    slashMenuOpen?: boolean;
    slashMenuPos?: { x: number; y: number };
    customNodes?: ExtensionNodeType[];
    onslashcommand?: (command: BlockEditorSlashCommandId) => void;
    oncloseslashmenu?: () => void;
    assetPickerOpen?: boolean;
    assetPickerFilter?: "image" | "audio" | "file";
    onselectasset?: (asset: import("$lib/api/assets").Asset, mode: "replace" | "insert") => void;
    dialogRequest?: EditorDialogRequest | null;
    ondialogopenchange?: (open: boolean) => void;
    onsubmitdialog?: (payload: { value: string; provider?: string }) => void;
    onremovedialogvalue?: () => void;
    characterCount?: number;
    wordCount?: number;
    readingTime?: string;
    vimEnabled?: boolean;
    vimMode?: VimEditorMode;
    invisibleCharactersVisible?: boolean;
    ontogglevimmode?: () => void;
    ontoggleinvisiblecharacters?: () => void;
    toolbarState: BlockEditorToolbarState;
    ontoolbaraction?: (action: BlockEditorToolbarAction) => void;
  } = $props();

  let stickyChromeHeight = $state(0);
  let dismissedInspectorKey = $state<string | null>(null);

  let currentInspectorKey = $derived(
    inspectorSelectionKey
      ?? (gridSelected
        ? `grid:${selectedGridColumns}`
        : tableSelected
          ? "table"
          : selectedExtensionBlock
            ? `extension:${selectedExtensionBlock.extensionKey ?? selectedExtensionBlock.displayLabel}`
            : selectedImageAttrs
              ? `image:${selectedImageAttrs.assetId ?? selectedImageAttrs.src}`
              : null),
  );

  let showInspector = $derived(Boolean(currentInspectorKey) && currentInspectorKey !== dismissedInspectorKey);

  $effect(() => {
    if (!currentInspectorKey) {
      dismissedInspectorKey = null;
    }
  });
</script>

<div class="rounded-lg border bg-background">
  {#if !readOnly}
    <div
      bind:clientHeight={stickyChromeHeight}
      class="admin-sticky-offset sticky z-20 border-b bg-background/95 shadow-sm backdrop-blur"
    >
      <EditorToolbar
        state={toolbarState}
        {currentTextColor}
        {currentBackgroundColor}
        {currentFontFamily}
        {currentFontSize}
        {currentLineHeight}
        onaction={(action) => ontoolbaraction?.(action)}
        onsettextcolor={(color) => onsettextcolor?.(color)}
        oncleartextcolor={() => oncleartextcolor?.()}
        onsetbackgroundcolor={(color) => onsetbackgroundcolor?.(color)}
        onclearbackgroundcolor={() => onclearbackgroundcolor?.()}
        onsetfontfamily={(fontFamily) => onsetfontfamily?.(fontFamily)}
        onclearfontfamily={() => onclearfontfamily?.()}
        onsetfontsize={(fontSize) => onsetfontsize?.(fontSize)}
        onclearfontsize={() => onclearfontsize?.()}
        onsetlineheight={(lineHeight) => onsetlineheight?.(lineHeight)}
        onclearlineheight={() => onclearlineheight?.()}
        oninsertemoji={(shortcode) => oninsertemoji?.(shortcode)}
      />
    </div>
  {/if}

  <div class="editor-document-shell">
    <div bind:this={editorElement} class={`relative ${readOnly ? "cursor-text" : ""}`}></div>

    <EditorBubbleMenu
      bind:element={bubbleMenuElement}
      state={toolbarState}
      onaction={(action) => ontoolbaraction?.(action)}
    />

    {#if !readOnly}
      <div class="pointer-events-none absolute inset-0 z-20">
        <div
          class="sticky ml-auto flex w-full justify-end px-4 py-4"
          style={`top: calc(var(--admin-sticky-offset, 0.75rem) + ${stickyChromeHeight}px);`}
        >
          <div class="pointer-events-auto w-full max-w-[22rem]">
            {#if showInspector}
              <BlockEditorInspector
                {tableSelected}
                {gridSelected}
                {selectedGridColumns}
                {selectedExtensionBlock}
                {selectedImageAttrs}
                ongridaction={(action) => ongridaction?.(action)}
                ontableaction={(action) => ontableaction?.(action)}
                onextensionattrchange={(key, value) => onextensionattrchange?.(key, value)}
                onremoveextensionblock={() => onremoveextensionblock?.()}
                onimagealtchange={(alt) => onimagealtchange?.(alt)}
                onopenimagepicker={() => ontoolbaraction?.("insertImage")}
                onremoveimage={() => onremoveimage?.()}
                onclose={() => {
                  dismissedInspectorKey = currentInspectorKey;
                }}
              />
            {/if}
          </div>
        </div>
      </div>
    {/if}
  </div>

  {#if !readOnly}
    <BlockEditorOverlays
      {slashMenuOpen}
      {slashMenuPos}
      {customNodes}
      {allowedNodes}
      bind:assetPickerOpen
      {assetPickerFilter}
      {selectedImageAttrs}
      onslashcommand={(command) => onslashcommand?.(command)}
      oncloseslashmenu={() => oncloseslashmenu?.()}
      onselectasset={(asset, mode) => onselectasset?.(asset, mode)}
    />

    <BlockEditorComposerDialog
      open={Boolean(dialogRequest)}
      request={dialogRequest}
      onopenchange={(open) => ondialogopenchange?.(open)}
      onsubmit={(payload) => onsubmitdialog?.(payload)}
      onremove={() => onremovedialogvalue?.()}
    />
  {/if}

  <BlockEditorStatusBar
    {characterCount}
    {wordCount}
    {readingTime}
    {vimEnabled}
    {vimMode}
    showUploadHint={!readOnly}
    {invisibleCharactersVisible}
    ontogglevimmode={() => ontogglevimmode?.()}
    ontoggleinvisiblecharacters={() => ontoggleinvisiblecharacters?.()}
  />
</div>
