<script lang="ts">
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import { Button } from "$lib/components/ui/button";
  import { Eye, Pencil } from "@lucide/svelte";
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
    onchange?: (value: CanonicalDocument, origin?: "local", userInitiated?: boolean) => void;
    placeholder?: string;
    customNodes?: ExtensionNodeType[];
    allowedNodes?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
  } = $props();

  let previewing = $state(false);
  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue, customNodes, "editor"));
</script>

{#if !readOnly}
  <div
    class="flex items-center justify-between gap-2 border-b px-2 py-1.5"
    aria-label="Rich text controls"
  >
    <span class="text-xs text-muted-foreground">
      {previewing ? "Rich text preview" : "Rich text"}
    </span>
    <Button
      variant="ghost"
      size="sm"
      aria-label={previewing ? "Edit rich text" : "Preview rich text"}
      onclick={() => (previewing = !previewing)}
    >
      {#if previewing}<Pencil data-icon="inline-start" />{:else}<Eye
          data-icon="inline-start"
        />{/if}
      {previewing ? "Edit" : "Preview"}
    </Button>
  </div>
{/if}

<BlockEditor
  content={editorHtml}
  readOnly={readOnly || previewing}
  {placeholder}
  {customNodes}
  {allowedNodes}
  {focusSelection}
  onchange={(html, origin, userInitiated) =>
    onchange?.(editorHtmlToDocument(html, customNodes), origin, userInitiated)}
/>
