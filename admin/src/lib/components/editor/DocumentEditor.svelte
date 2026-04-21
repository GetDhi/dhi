<script lang="ts">
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import BlockEditor from "./BlockEditor.svelte";
  import {
    documentToHtml,
    editorHtmlToDocument,
    normalizeDocumentValue,
    type CanonicalDocument,
  } from "$lib/editor/document-schema";
  import type { ReviewSuggestionKind, ReviewSuggestionPayload, ReviewThreadAnchor } from "$lib/api/content";
  import type { EditorViewportRect } from "$lib/editor/tiptap-document-runtime";
  import type { ExtractedSuggestion, MaterializableThread } from "$lib/editor/suggestion-engine";

  let {
    value = undefined,
    readOnly = false,
    suggestionMode = false,
    onchange,
    onselectionchange,
    onselectionrectchange,
    onapplyresult,
    onreviewanchorclick,
    onsuggestcommit,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
    applySelectionReplacement = null,
    reviewAnchors = [],
    materializableThreads = [],
    acceptSuggestionRequest = null,
    rejectSuggestionRequest = null,
  }: {
    value?: unknown;
    readOnly?: boolean;
    suggestionMode?: boolean;
    onchange?: (value: CanonicalDocument, origin?: "local" | "remote") => void;
    onselectionchange?: (selection: ReviewThreadAnchor | null) => void;
    onselectionrectchange?: (rect: EditorViewportRect | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    onreviewanchorclick?: (payload: { threadId: string; rect: EditorViewportRect | null }) => void;
    onsuggestcommit?: (suggestions: ExtractedSuggestion[], tagMark: (suggestionId: string, threadId: string) => void) => Promise<void> | void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: (
      | { kind?: "text"; from: number; to: number; text: string; expectedQuote?: string; requestKey: string }
      | { kind: "format"; from: number; to: number; payload: ReviewSuggestionPayload; expectedQuote?: string; requestKey: string }
    ) | null;
    reviewAnchors?: Array<{
      id: string;
      from: number;
      to: number;
      status: "open" | "resolved";
      suggestionState?: "pending" | "applied";
      active?: boolean;
      quote?: string;
      suggestionKind?: ReviewSuggestionKind;
      suggestedText?: string;
      suggestionPayload?: ReviewSuggestionPayload;
      transient?: boolean;
    }>;
    materializableThreads?: MaterializableThread[];
    acceptSuggestionRequest?: { threadId: string; requestKey: string } | null;
    rejectSuggestionRequest?: { threadId: string; requestKey: string } | null;
  } = $props();

  let normalizedValue = $derived(normalizeDocumentValue(value));
  let editorHtml = $derived(documentToHtml(normalizedValue, customBlocks, "editor"));
</script>

<BlockEditor
  content={editorHtml}
  {readOnly}
  {suggestionMode}
  {placeholder}
  {customBlocks}
  {allowedBlocks}
  {focusSelection}
  {applySelectionReplacement}
  {reviewAnchors}
  {materializableThreads}
  {acceptSuggestionRequest}
  {rejectSuggestionRequest}
  onchange={(html, origin) => onchange?.(editorHtmlToDocument(html, customBlocks), origin)}
  onselectionchange={onselectionchange}
  onselectionrectchange={onselectionrectchange}
  onapplyresult={onapplyresult}
  onreviewanchorclick={onreviewanchorclick}
  onsuggestcommit={onsuggestcommit}
/>
