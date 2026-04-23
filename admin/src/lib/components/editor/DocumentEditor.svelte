<script lang="ts">
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import BlockEditor from "./BlockEditor.svelte";
  import {
    documentToHtml,
    editorHtmlToDocument,
    normalizeDocumentValue,
    type CanonicalDocument,
  } from "$lib/editor/document-schema";

  let {
    value = undefined,
    readOnly = false,
    onchange,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
  }: {
    value?: unknown;
    readOnly?: boolean;
    onchange?: (value: CanonicalDocument, origin?: "local" | "remote") => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
  } = $props();

  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue, customBlocks, "editor"));
</script>

<BlockEditor
  content={editorHtml}
  {readOnly}
  {placeholder}
  {customBlocks}
  {allowedBlocks}
  {focusSelection}
  onchange={(html, origin) => onchange?.(editorHtmlToDocument(html, customBlocks), origin)}
/>
