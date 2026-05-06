<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import type { EntryDiff, EntryProposal } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import { documentCompatibilitySurfaceTitle, documentExtensionCompatibilitySummary } from "$lib/editor/document-compatibility";
  import { enhanceMermaidHtml } from "$lib/editor/mermaid-preview";
  import EntryEditorField from "$lib/components/entries/EntryEditorField.svelte";
  import { FileDiff, GitBranch, Loader2 } from "@lucide/svelte";

  let {
    activeProposal = null,
    proposalDiff = null,
    proposalDiffError = "",
    detailsLoading = false,
    visibleFields = [],
    customNodes = [],
    fieldEditorProps = {},
    conflictResolutions = {},
    onresolvefieldconflict,
  }: {
    activeProposal?: EntryProposal | null;
    proposalDiff?: EntryDiff | null;
    proposalDiffError?: string;
    detailsLoading?: boolean;
    visibleFields?: CollectionField[];
    customNodes?: ExtensionNodeType[];
    fieldEditorProps?: Record<string, any>;
    conflictResolutions?: Record<string, "current" | "proposal" | "custom">;
    onresolvefieldconflict?: (field: string, choice: "current" | "proposal" | "custom") => void;
  } = $props();

  let fieldMap = $derived(new Map(visibleFields.map((field) => [field.name, field])));
  let isNewEntryProposal = $derived(activeProposal?.target_type === "new_entry" || !activeProposal?.entry_id);
  let changedFields = $derived.by(() => {
    if (!proposalDiff) return [] as Array<{ field: string; kind: "Added" | "Changed" | "Removed"; before?: unknown; after?: unknown }>;
    return [
      ...Object.entries(proposalDiff.added ?? {}).map(([field, after]) => ({ field, kind: "Added" as const, after })),
      ...Object.entries(proposalDiff.modified ?? {}).map(([field, [before, after]]) => ({ field, kind: "Changed" as const, before, after })),
      ...Object.entries(proposalDiff.removed ?? {}).map(([field, before]) => ({ field, kind: "Removed" as const, before })),
    ];
  });

  function statusLabel(status: string): string {
    if (status === "not_submitted") return "open";
    return status.replace(/_/g, " ");
  }

  function statusVariant(status: string): "default" | "secondary" | "outline" {
    if (status === "submitted") return "default";
    if (status === "rejected" || status === "not_submitted") return "secondary";
    return "outline";
  }

  function formatTime(value?: string | null): string {
    if (!value) return "now";
    return new Date(value).toLocaleString(undefined, { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
  }

  function formatValue(value: unknown): string {
    if (value === undefined || value === null || value === "") return "(empty)";
    if (typeof value === "object") return JSON.stringify(value, null, 2);
    return String(value);
  }

  function fieldDefinition(name: string): CollectionField | undefined {
    return fieldMap.get(name);
  }

  function fieldLabel(name: string): string {
    return fieldDefinition(name)?.label || name;
  }

  function looksLikeDocument(value: unknown): boolean {
    return Boolean(
      value
        && typeof value === "object"
        && (value as { type?: unknown; children?: unknown }).type === "doc"
        && Array.isArray((value as { children?: unknown }).children),
    );
  }

  function fieldIsRich(item: { field: string; before?: unknown; after?: unknown }): boolean {
    return fieldDefinition(item.field)?.type === "document" || looksLikeDocument(item.before) || looksLikeDocument(item.after);
  }

  function renderRichValue(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value), customNodes, "diff");
  }

  function diffCompatibilitySummary(value: unknown): string | null {
    return documentExtensionCompatibilitySummary(value, customNodes, "diff");
  }

  function fieldConflict(field: string) {
    return activeProposal?.conflicts?.find((conflict) => conflict.field === field);
  }

  function reviewStateLabel(state?: string): string {
    if (state === "needs_rebase") return "needs rebase";
    if (state === "has_conflicts") return "conflicts";
    return "";
  }
</script>

<div class="min-h-[calc(100vh-13rem)] rounded-md border bg-background">
  {#if !activeProposal}
    <div class="flex min-h-[calc(100vh-13rem)] items-center justify-center px-8 py-12 text-center">
      <div class="max-w-sm">
        <GitBranch class="mx-auto size-8 text-muted-foreground" />
        <h2 class="mt-4 text-lg font-semibold">Select a proposal</h2>
        <p class="mt-2 text-sm leading-6 text-muted-foreground">
          The proposal queue is in the left rail. Pick one to review field diffs, discussion, and merge readiness here.
        </p>
      </div>
    </div>
  {:else}
    <div class="border-b px-6 py-4">
      <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <span>Proposal #{activeProposal.id.slice(0, 6)}</span>
        <span>opened {formatTime(activeProposal.created_at)}</span>
        <Badge variant={statusVariant(activeProposal.status)}>{statusLabel(activeProposal.status)}</Badge>
        {#if activeProposal.review_state && activeProposal.review_state !== "ready"}
          <Badge variant="secondary">{reviewStateLabel(activeProposal.review_state)}</Badge>
        {/if}
      </div>
      <h1 class="mt-2 text-xl font-semibold tracking-tight">{activeProposal.title}</h1>
      {#if activeProposal.note}
        <p class="mt-2 max-w-3xl text-sm leading-6 text-muted-foreground">{activeProposal.note}</p>
      {/if}
    </div>

    <div class="space-y-4 px-6 py-4">
      <section class="rounded-md border">
        <div class="flex items-center justify-between gap-3 border-b bg-muted/20 px-4 py-2">
          <div>
            <h2 class="flex items-center gap-2 text-sm font-medium">
              <FileDiff class="size-4" />
              {isNewEntryProposal ? "Review proposed entry" : "Review against latest main"}
            </h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              {isNewEntryProposal
                ? "This proposal will create a new entry if an editor accepts it."
                : "Compare the current main entry with the proposal result."}
            </p>
          </div>
          <div class="flex items-center gap-2">
            <Badge variant="outline">{changedFields.length} changed</Badge>
            {#if detailsLoading}<Loader2 class="size-4 animate-spin text-muted-foreground" />{/if}
          </div>
        </div>
        {#if proposalDiffError}
          <p class="px-4 py-6 text-sm text-muted-foreground">{proposalDiffError}</p>
        {:else if changedFields.length === 0}
          <p class="px-4 py-6 text-sm text-muted-foreground">No field differences are available yet.</p>
        {:else}
          <div class="divide-y">
            {#each changedFields as item}
              {@const conflict = fieldConflict(item.field)}
              <div class="grid gap-3 px-4 py-3 text-sm xl:grid-cols-[12rem_minmax(0,1fr)]">
                <div>
                  <p class="font-medium text-foreground">{fieldLabel(item.field)}</p>
                  {#if fieldLabel(item.field) !== item.field}
                    <p class="mt-0.5 font-mono text-[11px] text-muted-foreground">{item.field}</p>
                  {/if}
                  <Badge variant="outline" class="mt-2 text-[10px]">{item.kind}</Badge>
                  {#if fieldIsRich(item)}
                    <Badge variant="secondary" class="mt-2 text-[10px]">Document</Badge>
                  {/if}
                  {#if conflict}
                    <Badge variant="secondary" class="mt-2 text-[10px]">Conflict</Badge>
                    <p class="mt-2 text-xs leading-5 text-muted-foreground">{conflict.message}</p>
                    {#if conflict.blocks?.length}
                      <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                        {conflict.blocks.length} block conflict{conflict.blocks.length === 1 ? "" : "s"}
                      </p>
                    {/if}
                  {/if}
                </div>
                {#if fieldIsRich(item)}
                  <div class="grid gap-3 lg:grid-cols-2">
                    {#if item.kind !== "Added"}
                      <div class="rounded-md border border-red-500/20 bg-red-500/5 p-3">
                        <p class="mb-2 text-[11px] font-medium uppercase text-red-600 dark:text-red-400">Current main</p>
                        {#if diffCompatibilitySummary(item.before)}
                          <p class="mb-2 text-[11px] leading-5 text-amber-700 dark:text-amber-300">
                            {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(item.before)}
                          </p>
                        {/if}
                        <div class="editor-document min-h-28 rounded-md border bg-background p-3" use:enhanceMermaidHtml={renderRichValue(item.before)}>
                          {@html renderRichValue(item.before)}
                        </div>
                      </div>
                    {/if}
                    {#if item.kind !== "Removed"}
                      <div class="rounded-md border border-green-500/20 bg-green-500/5 p-3">
                        <p class="mb-2 text-[11px] font-medium uppercase text-green-600 dark:text-green-400">Proposal</p>
                        {#if diffCompatibilitySummary(item.after)}
                          <p class="mb-2 text-[11px] leading-5 text-amber-700 dark:text-amber-300">
                            {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(item.after)}
                          </p>
                        {/if}
                        <div class="editor-document min-h-28 rounded-md border bg-background p-3" use:enhanceMermaidHtml={renderRichValue(item.after)}>
                          {@html renderRichValue(item.after)}
                        </div>
                      </div>
                    {/if}
                  </div>
                {:else}
                  <div class="grid gap-2 lg:grid-cols-2">
                    {#if item.kind !== "Added"}
                      <div>
                        <p class="mb-1 text-[11px] font-medium uppercase text-red-600 dark:text-red-400">Current main</p>
                        <pre class="max-h-56 overflow-auto whitespace-pre-wrap rounded-md border bg-destructive/5 p-3 text-xs text-foreground">{formatValue(item.before)}</pre>
                      </div>
                    {/if}
                    {#if item.kind !== "Removed"}
                      <div>
                        <p class="mb-1 text-[11px] font-medium uppercase text-green-600 dark:text-green-400">Proposal</p>
                        <pre class="max-h-56 overflow-auto whitespace-pre-wrap rounded-md border bg-primary/5 p-3 text-xs text-foreground">{formatValue(item.after)}</pre>
                      </div>
                    {/if}
                  </div>
                {/if}
                {#if conflict}
                  <div class="xl:col-start-2 rounded-md border bg-muted/20 p-3">
                    <p class="text-xs font-medium text-foreground">Resolve this field</p>
                    <div class="mt-3 flex flex-wrap gap-2">
                      <button
                        type="button"
                        class={`rounded-md border px-3 py-1.5 text-xs font-medium ${conflictResolutions[item.field] === "current" ? "bg-primary text-primary-foreground" : "bg-background"}`}
                        onclick={() => onresolvefieldconflict?.(item.field, "current")}
                      >
                        Use current main
                      </button>
                      <button
                        type="button"
                        class={`rounded-md border px-3 py-1.5 text-xs font-medium ${conflictResolutions[item.field] === "proposal" ? "bg-primary text-primary-foreground" : "bg-background"}`}
                        onclick={() => onresolvefieldconflict?.(item.field, "proposal")}
                      >
                        Use proposal
                      </button>
                      <button
                        type="button"
                        class={`rounded-md border px-3 py-1.5 text-xs font-medium ${conflictResolutions[item.field] === "custom" ? "bg-primary text-primary-foreground" : "bg-background"}`}
                        onclick={() => onresolvefieldconflict?.(item.field, "custom")}
                      >
                        Edit final
                      </button>
                    </div>
                    {#if conflictResolutions[item.field] === "custom"}
                      {@const editableField = fieldDefinition(item.field)}
                      {#if editableField}
                        <div class="mt-4 rounded-md border bg-background px-4 py-2">
                          <EntryEditorField
                            {...fieldEditorProps}
                            field={editableField}
                            zone="advanced"
                            width="full"
                            documentSessionMode="edit"
                            fieldReadOnly={() => false}
                            fieldScopeVariant={() => "secondary"}
                            fieldScopeLabel={() => "Final value"}
                          />
                        </div>
                      {:else}
                        <p class="mt-3 text-xs text-muted-foreground">
                          This field is no longer in the schema. Choose current main or proposal.
                        </p>
                      {/if}
                    {/if}
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}
</div>
