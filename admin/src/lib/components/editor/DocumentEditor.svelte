<script lang="ts">
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import BlockEditor from "./BlockEditor.svelte";
  import {
    documentToHtml,
    editorHtmlToDocument,
    normalizeDocumentValue,
    type CanonicalDocument,
  } from "$lib/editor/document-schema";
  import type { ReviewThreadAnchor } from "$lib/api/content";

  let {
    value = undefined,
    onchange,
    onselectionchange,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
  }: {
    value?: unknown;
    onchange?: (value: CanonicalDocument) => void;
    onselectionchange?: (selection: ReviewThreadAnchor | null) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
  } = $props();

  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue));
</script>

<BlockEditor
  content={editorHtml}
  {placeholder}
  {customBlocks}
  {allowedBlocks}
  {focusSelection}
  onchange={(html) => onchange?.(editorHtmlToDocument(html))}
  onselectionchange={onselectionchange}
/>
