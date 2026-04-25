<script lang="ts">
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import SlashMenu from "./SlashMenu.svelte";
  import type { Asset } from "$lib/api/assets";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import type {
    BlockEditorSelectedImage,
    BlockEditorSlashCommandId,
  } from "$lib/editor/document-editor-contract";

  let {
    slashMenuOpen = false,
    slashMenuPos = { x: 0, y: 0 },
    customNodes = [],
    allowedNodes = undefined,
    onslashcommand,
    oncloseslashmenu,
    assetPickerOpen = $bindable(false),
    assetPickerFilter = "image",
    selectedImageAttrs = null,
    onselectasset,
  }: {
    slashMenuOpen?: boolean;
    slashMenuPos?: { x: number; y: number };
    customNodes?: ExtensionNodeType[];
    allowedNodes?: string[] | undefined;
    onslashcommand?: (command: BlockEditorSlashCommandId) => void;
    oncloseslashmenu?: () => void;
    assetPickerOpen?: boolean;
    assetPickerFilter?: "image" | "audio" | "file";
    selectedImageAttrs?: BlockEditorSelectedImage | null;
    onselectasset?: (asset: Asset, mode: "replace" | "insert") => void;
  } = $props();
</script>

{#if slashMenuOpen}
  <SlashMenu
    x={slashMenuPos.x}
    y={slashMenuPos.y}
    {customNodes}
    {allowedNodes}
    onselect={(command) => onslashcommand?.(command)}
    onclose={() => oncloseslashmenu?.()}
  />
{/if}

<AssetPicker
  open={assetPickerOpen}
  onopenchange={(open) => (assetPickerOpen = open)}
  filter={assetPickerFilter}
  onselect={(asset) => {
    onselectasset?.(asset, selectedImageAttrs ? "replace" : "insert");
  }}
/>
