<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type ReviewThread, type ReviewThreadAnchor } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Loader2, MessageSquarePlus, Send } from "@lucide/svelte";

  type ComposerMode = "comment" | "suggestion";

  let {
    collectionName,
    entryId,
    fields = [],
    activeLocale = "",
    selectedFieldName = "",
    selectedThreadId = "",
    selectionAnchor = null,
    sessionMode = "edit",
    preferredComposerMode = "comment",
    disabled = false,
    reloadKey = "",
    onclearselection,
    onthreadfocus,
    canapplysuggestion,
    onapplysuggestion,
    onapplyandresolve,
    onresolvereviewthread,
    onreopenreviewthread,
    onrejectreviewsuggestion,
    onmarksuggestionpending,
    onthreadschange,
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
    preferredComposerMode?: ComposerMode;
    disabled?: boolean;
    reloadKey?: string | number;
    onclearselection?: () => void;
    onthreadfocus?: (thread: ReviewThread) => void;
    canapplysuggestion?: (thread: ReviewThread) => boolean;
    onapplysuggestion?: (thread: ReviewThread) => void;
    onapplyandresolve?: (thread: ReviewThread) => void;
    onresolvereviewthread?: (threadId: string) => Promise<void> | void;
    onreopenreviewthread?: (threadId: string) => Promise<void> | void;
    onrejectreviewsuggestion?: (threadId: string) => Promise<void> | void;
    onmarksuggestionpending?: (threadId: string) => Promise<void> | void;
    onthreadschange?: () => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
  } = $props();

  let threads = $state<ReviewThread[]>([]);
  let loading = $state(false);
  let creating = $state(false);
  let replyingThreadId = $state("");
  let actingThreadId = $state("");
  let lastLoadSignature = $state("");
  let composerMode = $state<ComposerMode>("comment");
  let threadVisibility = $state<"open" | "all" | "resolved">("open");
  let createBody = $state("");
  let createSuggestedText = $state("");
  let replyDrafts = $state<Record<string, string>>({});

  let requestKey = $derived(app.currentSpace?.slug && entryId ? `${app.currentSpace.slug}:${collectionName}:${entryId}` : "");
  let selectedField = $derived(fields.find((field) => field.name === selectedFieldName) ?? null);
  let scopedSelection = $derived.by(() => {
    if (!selectionAnchor) return null;
    if (!selectedFieldName) return selectionAnchor;
    return selectionAnchor.field_name === selectedFieldName ? selectionAnchor : null;
  });
  let canCreateThreads = $derived(!disabled && sessionMode !== "view");
  let selectedScopeLabel = $derived.by(() => {
    if (!selectedField) return "General entry notes";
    const localePart = selectedField.localized && activeLocale ? ` · ${activeLocale}` : "";
    return `${selectedField.label || selectedField.name}${localePart}`;
  });
  let scopeDescription = $derived.by(() => {
    if (scopedSelection?.anchor?.quote) return "Selected text is ready for a comment or suggestion.";
    if (selectedField) return "Comments stay scoped to the current field.";
    return "Use this rail for document discussion without leaving the editor.";
  });
  let scopedThreads = $derived.by(() => {
    const selectedName = selectedFieldName.trim();
    return threads.filter((thread) => {
      if (selectedName && (thread.field_name ?? "") !== selectedName) return false;
      const field = fields.find((item) => item.name === (thread.field_name ?? ""));
      if (field?.localized && activeLocale) {
        const threadLocale = thread.locale?.trim() ?? "";
        if (threadLocale && threadLocale !== activeLocale) return false;
      }
      return true;
    });
  });
  let filteredThreads = $derived.by(() => {
    return scopedThreads.filter((thread) => {
      if (threadVisibility === "open") return thread.status === "open";
      if (threadVisibility === "resolved") return thread.status === "resolved";
      return true;
    });
  });
  let sortedThreads = $derived.by(() => {
    return [...filteredThreads].sort((left, right) => {
      if (left.status !== right.status) return left.status === "open" ? -1 : 1;
      return new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime();
    });
  });
  let openThreadCount = $derived(scopedThreads.filter((thread) => thread.status === "open").length);
  let resolvedThreadCount = $derived(scopedThreads.filter((thread) => thread.status === "resolved").length);

  $effect(() => {
    if (composerMode !== preferredComposerMode) {
      composerMode = preferredComposerMode;
    }
  });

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

  function formatThreadTimestamp(value: string): string {
    return new Date(value).toLocaleString();
  }

  function threadKindLabel(thread: ReviewThread): string {
    if (thread.suggested_text?.trim()) {
      return thread.suggestion_applied_at ? "Applied suggestion" : "Suggestion";
    }
    return "Comment";
  }

  function threadScopeLabel(thread: ReviewThread): string {
    if (!thread.field_name) return "Entry";
    const field = fields.find((item) => item.name === thread.field_name);
    const fieldLabel = field?.label || thread.field_name;
    if (thread.locale?.trim()) {
      return `${fieldLabel} · ${thread.locale}`;
    }
    return fieldLabel;
  }

  async function loadThreads() {
    if (!requestKey || !app.currentSpace?.slug || disabled) return;
    loading = true;
    try {
      const res = await contentApi.listReviewThreads(app.currentSpace.slug, collectionName, entryId);
      threads = res.threads;
      onthreadsloaded?.(res.threads);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load comments and suggestions.");
      threads = [];
      onthreadsloaded?.([]);
    } finally {
      loading = false;
    }
  }

  async function createThread() {
    if (!app.currentSpace?.slug || !canCreateThreads) return;
    const body = createBody.trim();
    if (!body) {
      toast.error("Add a note before creating a thread.");
      return;
    }
    if (composerMode === "suggestion" && !scopedSelection?.anchor) {
      toast.error("Select text in the document before suggesting a change.");
      return;
    }
    if (composerMode === "suggestion" && !createSuggestedText.trim()) {
      toast.error("Add the suggested replacement text.");
      return;
    }

    creating = true;
    try {
      const payload = {
        field_name: scopedSelection?.field_name || selectedFieldName || undefined,
        locale: scopedSelection?.locale || (selectedField?.localized ? activeLocale : undefined),
        anchor: scopedSelection?.anchor,
        suggested_text: composerMode === "suggestion" ? createSuggestedText.trim() : undefined,
        body,
      };
      const res = await contentApi.createReviewThread(app.currentSpace.slug, collectionName, entryId, payload);
      await loadThreads();
      onthreadschange?.();
      onthreadfocus?.(res.thread);
      createBody = "";
      createSuggestedText = "";
      onclearselection?.();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create the thread.");
    } finally {
      creating = false;
    }
  }

  async function replyToThread(thread: ReviewThread) {
    if (!app.currentSpace?.slug) return;
    const body = (replyDrafts[thread.id] ?? "").trim();
    if (!body) {
      toast.error("Write a reply before sending it.");
      return;
    }
    replyingThreadId = thread.id;
    try {
      await contentApi.addReviewThreadMessage(app.currentSpace.slug, collectionName, entryId, thread.id, { body });
      replyDrafts = { ...replyDrafts, [thread.id]: "" };
      await loadThreads();
      onthreadschange?.();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to send the reply.");
    } finally {
      replyingThreadId = "";
    }
  }

  async function runThreadAction(threadId: string, action: () => Promise<void> | void) {
    actingThreadId = threadId;
    try {
      await action();
    } finally {
      actingThreadId = "";
    }
  }
</script>

<div class="space-y-4">
  <section class="rounded-2xl border bg-muted/20 p-4">
    <div class="space-y-1">
      <p class="text-sm font-semibold text-foreground">{selectedScopeLabel}</p>
      <p class="text-xs leading-5 text-muted-foreground">{scopeDescription}</p>
    </div>

    <div class="mt-4 flex flex-wrap items-center gap-2">
      <Button
        variant={composerMode === "comment" ? "default" : "outline"}
        size="sm"
        onclick={() => (composerMode = "comment")}
        disabled={!canCreateThreads}
      >
        Comment
      </Button>
      <Button
        variant={composerMode === "suggestion" ? "default" : "outline"}
        size="sm"
        onclick={() => (composerMode = "suggestion")}
        disabled={!canCreateThreads || !scopedSelection?.anchor}
      >
        Suggest
      </Button>
      {#if scopedSelection?.anchor}
        <Button variant="ghost" size="sm" class="ml-auto text-xs" onclick={() => onclearselection?.()}>
          Clear selection
        </Button>
      {/if}
    </div>

    {#if scopedSelection?.anchor}
      <div class="mt-4 rounded-xl border bg-background px-3 py-3">
        <p class="text-[11px] font-medium uppercase tracking-[0.14em] text-muted-foreground">Selected text</p>
        <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">"{scopedSelection.anchor.quote}"</p>
      </div>
    {/if}

    <div class="mt-4 space-y-3">
      <textarea
        class="min-h-[96px] w-full rounded-xl border border-input bg-background px-3 py-3 text-sm leading-6 outline-none transition focus:border-primary/60 focus:ring-2 focus:ring-primary/10 disabled:cursor-not-allowed disabled:opacity-60"
        placeholder={composerMode === "suggestion" ? "Explain the suggested change..." : "Add context for the team..."}
        bind:value={createBody}
        disabled={!canCreateThreads}
      ></textarea>

      {#if composerMode === "suggestion"}
        <textarea
          class="min-h-[112px] w-full rounded-xl border border-input bg-background px-3 py-3 text-sm leading-6 outline-none transition focus:border-primary/60 focus:ring-2 focus:ring-primary/10 disabled:cursor-not-allowed disabled:opacity-60"
          placeholder={scopedSelection?.anchor ? "Write the replacement text for the selected passage..." : "Select text in the document to enable suggestions."}
          bind:value={createSuggestedText}
          disabled={!scopedSelection?.anchor || !canCreateThreads}
        ></textarea>
      {/if}

      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="text-xs text-muted-foreground">
          {#if sessionMode === "view"}
            View mode is read-only. Switch back to edit or suggest to add new discussion.
          {:else if composerMode === "suggestion" && !scopedSelection?.anchor}
            Select text in the document first.
          {:else if composerMode === "suggestion"}
            Suggestions keep the draft untouched until someone accepts them.
          {:else}
            Comments help reviewers discuss the current draft without changing the text.
          {/if}
        </div>
        <Button onclick={() => void createThread()} disabled={creating || !canCreateThreads || (composerMode === "suggestion" && !scopedSelection?.anchor)}>
          {#if creating}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Saving...
          {:else if composerMode === "suggestion"}
            <MessageSquarePlus class="mr-2 size-4" />
            Add suggestion
          {:else}
            <MessageSquarePlus class="mr-2 size-4" />
            Add comment
          {/if}
        </Button>
      </div>
    </div>
  </section>

  <section class="space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <Button variant={threadVisibility === "open" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "open")}>
          Open
          <Badge variant="outline" class="ml-2">{openThreadCount}</Badge>
        </Button>
        <Button variant={threadVisibility === "all" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "all")}>
          All
          <Badge variant="outline" class="ml-2">{scopedThreads.length}</Badge>
        </Button>
        <Button variant={threadVisibility === "resolved" ? "secondary" : "ghost"} size="sm" onclick={() => (threadVisibility = "resolved")}>
          Resolved
          <Badge variant="outline" class="ml-2">{resolvedThreadCount}</Badge>
        </Button>
      </div>
      <Button variant="ghost" size="sm" onclick={() => void loadThreads()} disabled={loading}>
        Refresh
      </Button>
    </div>

    {#if loading}
      <div class="flex items-center justify-center rounded-2xl border bg-background px-4 py-12">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else if sortedThreads.length === 0}
      <div class="rounded-2xl border border-dashed bg-background px-4 py-10 text-center">
        <p class="text-sm font-medium text-foreground">No discussion in this scope yet.</p>
        <p class="mt-2 text-xs leading-5 text-muted-foreground">
          Select text to start a focused comment or suggestion, or leave a general note for the entry.
        </p>
      </div>
    {:else}
      <div class="space-y-3">
        {#each sortedThreads as thread}
          <article
            class={`rounded-2xl border bg-background p-4 transition-colors ${selectedThreadId === thread.id ? "border-primary/50 ring-1 ring-primary/15" : "hover:border-border/80"}`}
          >
            <button
              type="button"
              class="w-full space-y-3 text-left"
              onclick={() => onthreadfocus?.(thread)}
            >
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="text-sm font-semibold text-foreground">{thread.created_by_name}</p>
                    <Badge variant={thread.status === "open" ? "default" : "outline"}>{thread.status === "open" ? "Open" : "Resolved"}</Badge>
                    <Badge variant={thread.suggested_text?.trim() ? "secondary" : "outline"}>{threadKindLabel(thread)}</Badge>
                    {#if thread.suggestion_applied_at}
                      <Badge variant="outline">Applied</Badge>
                    {/if}
                  </div>
                  <p class="text-xs text-muted-foreground">{threadScopeLabel(thread)} · {formatThreadTimestamp(thread.updated_at)}</p>
                </div>
              </div>

              {#if thread.anchor?.quote}
                <div class="rounded-xl border bg-muted/20 px-3 py-3">
                  <p class="text-[11px] font-medium uppercase tracking-[0.14em] text-muted-foreground">Anchor</p>
                  <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">"{thread.anchor.quote}"</p>
                </div>
              {/if}

              {#if thread.suggested_text?.trim()}
                <div class="rounded-xl border bg-background px-3 py-3">
                  <p class="text-[11px] font-medium uppercase tracking-[0.14em] text-muted-foreground">Suggested text</p>
                  <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">{thread.suggested_text}</p>
                </div>
              {/if}

              <div class="space-y-2">
                {#each thread.messages as message}
                  <div class="rounded-xl border bg-muted/10 px-3 py-3">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <p class="text-sm font-medium text-foreground">{message.user_name}</p>
                      <p class="text-[11px] text-muted-foreground">{formatThreadTimestamp(message.created_at)}</p>
                    </div>
                    <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">{message.body}</p>
                  </div>
                {/each}
              </div>
            </button>

            <div class="mt-4 flex flex-wrap items-center gap-2">
              {#if thread.suggested_text?.trim() && !thread.suggestion_applied_at && canapplysuggestion?.(thread) && sessionMode === "edit"}
                <Button size="sm" onclick={() => onapplysuggestion?.(thread)}>
                  Apply
                </Button>
                <Button size="sm" variant="outline" onclick={() => onapplyandresolve?.(thread)}>
                  Accept
                </Button>
              {/if}
              {#if thread.suggested_text?.trim() && !thread.suggestion_applied_at && onrejectreviewsuggestion}
                <Button
                  size="sm"
                  variant="outline"
                  disabled={actingThreadId === thread.id}
                  onclick={() => void runThreadAction(thread.id, () => onrejectreviewsuggestion?.(thread.id))}
                >
                  Reject
                </Button>
              {/if}
              {#if thread.suggested_text?.trim() && thread.suggestion_applied_at && onmarksuggestionpending}
                <Button
                  size="sm"
                  variant="outline"
                  disabled={actingThreadId === thread.id}
                  onclick={() => void runThreadAction(thread.id, () => onmarksuggestionpending?.(thread.id))}
                >
                  Mark pending
                </Button>
              {/if}
              {#if thread.status === "open" && onresolvereviewthread}
                <Button
                  size="sm"
                  variant="outline"
                  disabled={actingThreadId === thread.id}
                  onclick={() => void runThreadAction(thread.id, () => onresolvereviewthread?.(thread.id))}
                >
                  Resolve
                </Button>
              {:else if thread.status === "resolved" && onreopenreviewthread}
                <Button
                  size="sm"
                  variant="outline"
                  disabled={actingThreadId === thread.id}
                  onclick={() => void runThreadAction(thread.id, () => onreopenreviewthread?.(thread.id))}
                >
                  Reopen
                </Button>
              {/if}
            </div>

            {#if thread.status === "open" && canCreateThreads}
              <div class="mt-4 flex items-start gap-2">
                <Input
                  value={replyDrafts[thread.id] ?? ""}
                  oninput={(event) => {
                    replyDrafts = {
                      ...replyDrafts,
                      [thread.id]: event.currentTarget.value,
                    };
                  }}
                  placeholder="Reply to this thread..."
                />
                <Button
                  size="icon-sm"
                  variant="outline"
                  disabled={replyingThreadId === thread.id || !(replyDrafts[thread.id] ?? "").trim()}
                  onclick={() => void replyToThread(thread)}
                >
                  {#if replyingThreadId === thread.id}
                    <Loader2 class="size-4 animate-spin" />
                  {:else}
                    <Send class="size-4" />
                  {/if}
                </Button>
              </div>
            {/if}
          </article>
        {/each}
      </div>
    {/if}
  </section>
</div>
