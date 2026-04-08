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
    onchange,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
  }: {
    value?: unknown;
    onchange?: (value: CanonicalDocument) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
  } = $props();

  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue));
</script>

<BlockEditor
  content={editorHtml}
  {placeholder}
  {customBlocks}
  onchange={(html) => onchange?.(editorHtmlToDocument(html))}
/>
