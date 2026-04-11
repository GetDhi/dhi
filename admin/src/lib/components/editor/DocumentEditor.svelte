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
    onapplyresult,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
    applySelectionReplacement = null,
  }: {
    value?: unknown;
    onchange?: (value: CanonicalDocument) => void;
    onselectionchange?: (selection: ReviewThreadAnchor | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: { from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null;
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
  {applySelectionReplacement}
  onchange={(html) => onchange?.(editorHtmlToDocument(html))}
  onselectionchange={onselectionchange}
  onapplyresult={onapplyresult}
/>
