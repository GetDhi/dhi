<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import type { EntryDiff, EntryProposal, EntryProposalEvent } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import { documentCompatibilitySurfaceTitle, documentExtensionCompatibilitySummary } from "$lib/editor/document-compatibility";
  import { enhanceMermaidHtml } from "$lib/editor/mermaid-preview";
  import { Check, FileDiff, GitBranch, Loader2, MessageSquare, ShieldAlert } from "@lucide/svelte";

  let {
    activeProposal = null,
    proposalDiff = null,
    proposalDiffError = "",
    proposalEvents = [],
    proposalEventsError = "",
    detailsLoading = false,
    canReviewProposals = false,
    visibleFields = [],
    customNodes = [],
  }: {
    activeProposal?: EntryProposal | null;
    proposalDiff?: EntryDiff | null;
    proposalDiffError?: string;
    proposalEvents?: EntryProposalEvent[];
    proposalEventsError?: string;
    detailsLoading?: boolean;
    canReviewProposals?: boolean;
    visibleFields?: CollectionField[];
    customNodes?: ExtensionNodeType[];
  } = $props();

  let fieldMap = $derived(new Map(visibleFields.map((field) => [field.name, field])));
  let changedFields = $derived.by(() => {
    if (!proposalDiff) return [] as Array<{ field: string; kind: "Added" | "Changed" | "Removed"; before?: unknown; after?: unknown }>;
    return [
      ...Object.entries(proposalDiff.added ?? {}).map(([field, after]) => ({ field, kind: "Added" as const, after })),
      ...Object.entries(proposalDiff.modified ?? {}).map(([field, [before, after]]) => ({ field, kind: "Changed" as const, before, after })),
      ...Object.entries(proposalDiff.removed ?? {}).map(([field, before]) => ({ field, kind: "Removed" as const, before })),
    ];
  });

  let reviewChecks = $derived.by(() => [
    { label: "Schema is valid for changed fields", passed: !proposalDiffError },
    { label: "No conflicts with main", passed: !activeProposal?.outdated },
    { label: canReviewProposals ? "Reviewer permission available" : "Waiting for reviewer", passed: canReviewProposals },
  ]);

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
        {#if activeProposal.outdated}
          <Badge variant="secondary">conflicts</Badge>
        {/if}
      </div>
      <h1 class="mt-2 text-xl font-semibold tracking-tight">{activeProposal.title}</h1>
      {#if activeProposal.note}
        <p class="mt-2 max-w-3xl text-sm leading-6 text-muted-foreground">{activeProposal.note}</p>
      {/if}
    </div>

    <div class="space-y-4 px-6 py-4">
      <div class="rounded-md border bg-muted/10 p-3">
        <div class="grid gap-2 text-sm">
          {#each reviewChecks as check}
            <div class="flex items-center gap-2">
              {#if check.passed}
                <Check class="size-4" />
              {:else}
                <ShieldAlert class="size-4 text-muted-foreground" />
              {/if}
              <span class={check.passed ? "text-foreground" : "text-muted-foreground"}>{check.label}</span>
            </div>
          {/each}
        </div>
      </div>

      <section class="rounded-md border">
        <div class="flex items-center justify-between gap-3 border-b bg-muted/20 px-4 py-2">
          <h2 class="flex items-center gap-2 text-sm font-medium"><FileDiff class="size-4" /> Field diff</h2>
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
                </div>
                {#if fieldIsRich(item)}
                  <div class="grid gap-3 lg:grid-cols-2">
                    {#if item.kind !== "Added"}
                      <div class="rounded-md border border-red-500/20 bg-red-500/5 p-3">
                        <p class="mb-2 text-[11px] font-medium uppercase text-red-600 dark:text-red-400">Before</p>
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
                        <p class="mb-2 text-[11px] font-medium uppercase text-green-600 dark:text-green-400">After</p>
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
                        <p class="mb-1 text-[11px] font-medium uppercase text-red-600 dark:text-red-400">Before</p>
                        <pre class="max-h-56 overflow-auto whitespace-pre-wrap rounded-md border bg-destructive/5 p-3 text-xs text-foreground">{formatValue(item.before)}</pre>
                      </div>
                    {/if}
                    {#if item.kind !== "Removed"}
                      <div>
                        <p class="mb-1 text-[11px] font-medium uppercase text-green-600 dark:text-green-400">After</p>
                        <pre class="max-h-56 overflow-auto whitespace-pre-wrap rounded-md border bg-primary/5 p-3 text-xs text-foreground">{formatValue(item.after)}</pre>
                      </div>
                    {/if}
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </section>

      <section class="rounded-md border">
        <div class="flex items-center justify-between gap-3 border-b bg-muted/20 px-4 py-2">
          <h2 class="flex items-center gap-2 text-sm font-medium"><MessageSquare class="size-4" /> Review activity</h2>
          <Badge variant="outline">{proposalEvents.length}</Badge>
        </div>
        {#if proposalEventsError}
          <p class="px-4 py-6 text-sm text-muted-foreground">{proposalEventsError}</p>
        {:else if proposalEvents.length === 0}
          <p class="px-4 py-6 text-sm text-muted-foreground">No proposal activity yet.</p>
        {:else}
          <div class="divide-y">
            {#each proposalEvents as event}
              <div class="px-4 py-3 text-sm">
                <div class="flex items-center justify-between gap-3">
                  <p class="font-medium">{event.actor_name || "Collaborator"} moved proposal to {statusLabel(event.to_status)}</p>
                  <span class="text-xs text-muted-foreground">{formatTime(event.created_at)}</span>
                </div>
                {#if event.note}
                  <p class="mt-1 text-muted-foreground">{event.note}</p>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}
</div>
