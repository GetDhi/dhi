<script lang="ts">
  import type { ExtensionNodeType } from "$lib/api/extensions";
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
    customNodes = [],
    allowedNodes = undefined,
    focusSelection = null,
  }: {
    value?: unknown;
    readOnly?: boolean;
    onchange?: (value: CanonicalDocument, origin?: "local" | "remote", userInitiated?: boolean) => void;
    placeholder?: string;
    customNodes?: ExtensionNodeType[];
    allowedNodes?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
  } = $props();

  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue, customNodes, "editor"));
</script>

<BlockEditor
  content={editorHtml}
  {readOnly}
  {placeholder}
  {customNodes}
  {allowedNodes}
  {focusSelection}
  onchange={(html, origin, userInitiated) => onchange?.(editorHtmlToDocument(html, customNodes), origin, userInitiated)}
/>
