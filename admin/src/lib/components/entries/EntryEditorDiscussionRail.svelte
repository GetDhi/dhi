<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type ReviewThread, type ReviewThreadAnchor } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import {
    reviewSuggestionDisplayText,
    reviewSuggestionKind,
    suggestionPayloadLabel,
    threadHasSuggestion,
  } from "$lib/components/entries/entry-editor-review-utils";
  import { Loader2 } from "@lucide/svelte";

  let {
    collectionName,
    entryId,
    fields = [],
    activeLocale = "",
    selectedFieldName = "",
    selectedThreadId = "",
    selectionAnchor = null,
    sessionMode = "edit",
    disabled = false,
    reloadKey = "",
    onclearselection,
    onthreadfocus,
    onthreadsloaded,
  }: {
    collectionName: string;
    entryId: string;
    fields?: CollectionField[];
    activeLocale?: string;
    selectedFieldName?: string;
    selectedThreadId?: string;
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
    sessionMode?: "edit" | "suggest" | "view";
    disabled?: boolean;
    reloadKey?: string | number;
    onclearselection?: () => void;
    onthreadfocus?: (thread: ReviewThread) => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
  } = $props();

  let threads = $state<ReviewThread[]>([]);
  let loading = $state(false);
  let threadVisibility = $state<"open" | "all" | "resolved">("open");
  let lastLoadSignature = $state("");

  let requestKey = $derived(app.currentSpace?.slug && entryId ? `${app.currentSpace.slug}:${collectionName}:${entryId}` : "");
  let selectedField = $derived(fields.find((field) => field.name === selectedFieldName) ?? null);
  let scopedThreads = $derived.by(() => {
    return threads.filter((thread) => {
      if (selectedFieldName && (thread.field_name ?? "") !== selectedFieldName) return false;
      const field = fields.find((item) => item.name === thread.field_name);
      if (field?.localized && activeLocale) {
        const threadLocale = thread.locale?.trim() ?? "";
        if (threadLocale && threadLocale !== activeLocale) return false;
      }
      return true;
    });
  });
  let filteredThreads = $derived.by(() =>
    scopedThreads.filter((thread) => {
      if (threadVisibility === "all") return true;
      return threadVisibility === "open" ? thread.status === "open" : thread.status === "resolved";
    }),
  );
  let sortedThreads = $derived.by(() =>
    [...filteredThreads].sort((left, right) => new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime()),
  );
  let openThreadCount = $derived(scopedThreads.filter((thread) => thread.status === "open").length);
  let resolvedThreadCount = $derived(scopedThreads.filter((thread) => thread.status === "resolved").length);

  $effect(() => {
    const signature = `${requestKey}:${disabled ? "disabled" : "enabled"}:${String(reloadKey)}`;
    if (signature === lastLoadSignature) return;
    lastLoadSignature = signature;

    if (!requestKey || disabled) {
      if (threads.length > 0) {
        threads = [];
        onthreadsloaded?.([]);
      }
      return;
    }
    void loadThreads();
  });

  function threadKind(thread: ReviewThread): string {
    return threadHasSuggestion(thread) ? "Suggestion" : "Comment";
  }

  function formatTimestamp(value: string): string {
    return new Date(value).toLocaleString();
  }

  function threadScopeLabel(thread: ReviewThread): string {
    if (!thread.field_name) return "Entry";
    const field = fields.find((item) => item.name === thread.field_name);
    const baseLabel = field?.label || thread.field_name;
    if (thread.locale?.trim()) return `${baseLabel} · ${thread.locale}`;
    return baseLabel;
  }

  function latestMessagePreview(thread: ReviewThread): string {
    const latestMessage = (thread.messages ?? []).at(-1)?.body?.trim();
    if (latestMessage) return latestMessage;
    const suggestionKind = reviewSuggestionKind(thread);
    const displayText = reviewSuggestionDisplayText(thread.suggested_text, suggestionKind);
    if (displayText) return displayText;
    if (suggestionKind === "delete") return "Deletes the selected text";
    if (thread.suggestion_payload) return suggestionPayloadLabel(thread.suggestion_payload);
    return "";
  }

  async function loadThreads() {
    if (!requestKey || !app.currentSpace?.slug || disabled) return;
    loading = true;
    try {
      const res = await contentApi.listReviewThreads(app.currentSpace.slug, collectionName, entryId);
      const normalizedThreads = res.threads.map((thread) => ({
        ...thread,
        messages: thread.messages ?? [],
      }));
      threads = normalizedThreads;
      onthreadsloaded?.(normalizedThreads);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to load discussion.");
      threads = [];
      onthreadsloaded?.([]);
    } finally {
      loading = false;
    }
  }
</script>

<div class="space-y-4">
  <section class="rounded-xl border bg-muted/20 p-4">
    <div class="flex items-start justify-between gap-4">
      <div class="space-y-1">
        <p class="text-sm font-semibold text-foreground">{selectedField ? selectedField.label || selectedField.name : "All discussion"}</p>
        <p class="text-xs leading-5 text-muted-foreground">
          {selectedField
            ? `${openThreadCount} open and ${resolvedThreadCount} resolved in this scope.`
            : "Open threads stay grouped here while writing happens beside the document."}
        </p>
      </div>
      {#if selectionAnchor?.anchor}
        <Button variant="outline" size="sm" onclick={() => onclearselection?.()}>
          Clear selection
        </Button>
      {/if}
    </div>

    {#if selectionAnchor?.anchor}
      <div class="mt-3 rounded-xl border border-border/70 bg-background px-3 py-3">
        <p class="text-sm leading-6 text-foreground">"{selectionAnchor.anchor.quote}"</p>
        <p class="mt-2 text-xs text-muted-foreground">
          A selection is active in the document. Write the comment or suggestion from the popup beside the text.
        </p>
      </div>
    {/if}

    <div class="mt-4 flex flex-wrap items-center gap-2">
      <Button variant={threadVisibility === "open" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "open")}>
        Open {openThreadCount}
      </Button>
      <Button variant={threadVisibility === "all" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "all")}>
        All
      </Button>
      <Button variant={threadVisibility === "resolved" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "resolved")}>
        Resolved {resolvedThreadCount}
      </Button>
      <div class="ml-auto text-xs text-muted-foreground">
        {sessionMode === "suggest" ? "Suggest mode" : sessionMode === "view" ? "View mode" : "Edit mode"}
      </div>
    </div>
  </section>

  {#if loading}
    <div class="flex items-center justify-center rounded-xl border bg-background py-10">
      <Loader2 class="size-5 animate-spin text-muted-foreground" />
    </div>
  {:else if sortedThreads.length === 0}
    <div class="rounded-xl border bg-background px-4 py-8 text-center">
      <p class="text-sm font-medium text-foreground">No discussion here yet.</p>
      <p class="mt-2 text-xs leading-5 text-muted-foreground">
        Select text in the document to start a comment or suggestion.
      </p>
    </div>
  {:else}
    <div class="space-y-3">
      {#each sortedThreads as thread}
        {@const preview = latestMessagePreview(thread)}
        <button
          type="button"
          class={`block w-full rounded-xl border bg-background px-4 py-4 text-left transition-colors ${selectedThreadId === thread.id ? "border-primary/50 ring-1 ring-primary/15" : "hover:border-border/80"}`}
          onclick={() => onthreadfocus?.(thread)}
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <p class="text-sm font-semibold text-foreground">{thread.created_by_name}</p>
                <Badge variant={thread.status === "open" ? "default" : "outline"}>
                  {thread.status === "open" ? "Open" : "Resolved"}
                </Badge>
                <Badge variant={threadHasSuggestion(thread) ? "secondary" : "outline"}>{threadKind(thread)}</Badge>
              </div>
              <p class="text-xs text-muted-foreground">{threadScopeLabel(thread)} · {formatTimestamp(thread.updated_at)}</p>
            </div>
          </div>

          {#if thread.anchor?.quote}
            <p class="mt-3 line-clamp-2 text-sm leading-6 text-foreground">"{thread.anchor.quote}"</p>
          {/if}

          {#if preview}
            <p class="mt-3 line-clamp-3 text-sm leading-6 text-muted-foreground">{preview}</p>
          {/if}
        </button>
      {/each}
    </div>
  {/if}
</div>
