<script lang="ts">
  import type { Editor } from "@tiptap/core";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import type {
    GridAction,
    SelectedExtensionBlockState,
    SelectedImageAttrs,
    TableAction,
  } from "$lib/editor/tiptap-document-runtime";
  import EditorToolbar from "./EditorToolbar.svelte";
  import BlockEditorInspector from "./BlockEditorInspector.svelte";
  import BlockEditorOverlays from "./BlockEditorOverlays.svelte";
  import BlockEditorStatusBar from "./BlockEditorStatusBar.svelte";

  let {
    editor,
    allowedBlocks = undefined,
    onopenimagepicker,
    oninsertgrid,
    tableSelected = false,
    gridSelected = false,
    selectedGridColumns = 0,
    ongridaction,
    ontableaction,
    selectedExtensionBlock = null,
    onextensionattrchange,
    onremoveextensionblock,
    selectedImageAttrs = null,
    onimagealtchange,
    onremoveimage,
    editorElement = $bindable<HTMLDivElement | undefined>(undefined),
    slashMenuOpen = false,
    slashMenuPos = { x: 0, y: 0 },
    customBlocks = [],
    onslashcommand,
    oncloseslashmenu,
    assetPickerOpen = $bindable(false),
    onselectasset,
    wordCount = 0,
    readingTime = "0 min",
  }: {
    editor: Editor | undefined;
    allowedBlocks?: string[] | undefined;
    onopenimagepicker?: () => void;
    oninsertgrid?: () => void;
    tableSelected?: boolean;
    gridSelected?: boolean;
    selectedGridColumns?: number;
    ongridaction?: (action: GridAction) => void;
    ontableaction?: (action: TableAction) => void;
    selectedExtensionBlock?: SelectedExtensionBlockState | null;
    onextensionattrchange?: (key: string, value: string) => void;
    onremoveextensionblock?: () => void;
    selectedImageAttrs?: SelectedImageAttrs | null;
    onimagealtchange?: (alt: string) => void;
    onremoveimage?: () => void;
    editorElement?: HTMLDivElement | undefined;
    slashMenuOpen?: boolean;
    slashMenuPos?: { x: number; y: number };
    customBlocks?: ExtensionBlockType[];
    onslashcommand?: (command: string) => void;
    oncloseslashmenu?: () => void;
    assetPickerOpen?: boolean;
    onselectasset?: (asset: import("$lib/api/assets").Asset, mode: "replace" | "insert") => void;
    wordCount?: number;
    readingTime?: string;
  } = $props();
</script>

<div class="rounded-lg border bg-background">
  {#if editor}
    <EditorToolbar {editor} {allowedBlocks} oninsertimage={() => onopenimagepicker?.()} oninsertgrid={() => oninsertgrid?.()} />
  {/if}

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
    onopenimagepicker={() => onopenimagepicker?.()}
    onremoveimage={() => onremoveimage?.()}
  />

  <div bind:this={editorElement} class="relative"></div>

  <BlockEditorOverlays
    {slashMenuOpen}
    {slashMenuPos}
    {customBlocks}
    {allowedBlocks}
    bind:assetPickerOpen
    {selectedImageAttrs}
    onslashcommand={(command) => onslashcommand?.(command)}
    oncloseslashmenu={() => oncloseslashmenu?.()}
    onselectasset={(asset, mode) => onselectasset?.(asset, mode)}
  />

  <BlockEditorStatusBar {wordCount} {readingTime} />
</div>
