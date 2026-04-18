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
    readOnly = false,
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
  }: {
    value?: unknown;
    readOnly?: boolean;
    onchange?: (value: CanonicalDocument, origin?: "local" | "remote") => void;
    onselectionchange?: (selection: ReviewThreadAnchor | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    onreviewanchorclick?: (threadId: string) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: { from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null;
    reviewAnchors?: Array<{ id: string; from: number; to: number; status: "open" | "resolved"; suggestionState?: "pending" | "applied"; active?: boolean; quote?: string }>;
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
  {applySelectionReplacement}
  {reviewAnchors}
  onchange={(html, origin) => onchange?.(editorHtmlToDocument(html, customBlocks), origin)}
  onselectionchange={onselectionchange}
  onapplyresult={onapplyresult}
  onreviewanchorclick={onreviewanchorclick}
/>
