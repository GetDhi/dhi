<script lang="ts">
  import { onMount } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type ReviewThread, type ReviewThreadAnchor } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import type { EditorViewportRect } from "$lib/editor/tiptap-document-runtime";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import {
    reviewSuggestionDisplayText,
    reviewSuggestionKind,
    suggestionPayloadLabel,
    threadHasSuggestion,
  } from "$lib/components/entries/entry-editor-review-utils";
  import { Check, MessageSquarePlus, Send, Sparkles, X } from "@lucide/svelte";

  type ComposerMode = "comment" | "suggestion";

  let {
    collectionName,
    entryId,
    field,
    activeLocale = "",
    selectionAnchor = null,
    anchorRect = null,
    mode = "comment",
    thread = null,
    threadId = "",
    sessionMode = "edit",
    reloadKey = "",
    canapplysuggestion,
    onapplysuggestion,
    onapplyandresolve,
    onresolvereviewthread,
    onreopenreviewthread,
    onrejectreviewsuggestion,
    onmarksuggestionpending,
    onthreadfocus,
    onthreadschange,
    onthreadsloaded,
    onclose,
    onclearselection,
  }: {
    collectionName: string;
    entryId: string;
    field: CollectionField | null;
    activeLocale?: string;
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
    anchorRect?: EditorViewportRect | null;
    mode?: ComposerMode;
    thread?: ReviewThread | null;
    threadId?: string;
    sessionMode?: "edit" | "suggest" | "view";
    reloadKey?: string | number;
    canapplysuggestion?: (thread: ReviewThread) => boolean;
    onapplysuggestion?: (thread: ReviewThread) => void;
    onapplyandresolve?: (thread: ReviewThread) => void;
    onresolvereviewthread?: (threadId: string) => Promise<void> | void;
    onreopenreviewthread?: (threadId: string) => Promise<void> | void;
    onrejectreviewsuggestion?: (threadId: string) => Promise<void> | void;
    onmarksuggestionpending?: (threadId: string) => Promise<void> | void;
    onthreadfocus?: (thread: ReviewThread) => void;
    onthreadschange?: () => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
    onclose?: () => void;
    onclearselection?: () => void;
  } = $props();

  let viewportWidth = $state(0);
  let viewportHeight = $state(0);
  let cardElement: HTMLDivElement | undefined = $state();
  let cardHeight = $state(0);
  let loading = $state(false);
  let creating = $state(false);
  let replying = $state(false);
  let acting = $state(false);
  let noteDraft = $state("");
  let suggestionDraft = $state("");
  let replyDraft = $state("");
  let loadedThread = $state<ReviewThread | null>(null);
  let lastLoadSignature = $state("");

  let activeThread = $derived(thread ?? loadedThread);
  let composerMode = $derived(activeThread ? (threadHasSuggestion(activeThread) ? "suggestion" : "comment") : mode);
  let threadMessages = $derived(activeThread?.messages ?? []);
  let fieldLabel = $derived(field?.label || field?.name || "Document");
  let scopeLabel = $derived.by(() => {
    if (!field) return "Entry";
    if (field.localized && activeLocale) return `${fieldLabel} · ${activeLocale}`;
    return fieldLabel;
  });
  let anchorQuote = $derived(activeThread?.anchor?.quote || selectionAnchor?.anchor?.quote || "");
  let canReply = $derived(sessionMode !== "view" && Boolean(activeThread?.status === "open"));
  let isComposer = $derived(!activeThread);
  let showSuggestionInput = $derived(
    isComposer
      ? composerMode === "suggestion"
      : Boolean(reviewSuggestionDisplayText(activeThread?.suggested_text, reviewSuggestionKind(activeThread ?? {}))),
  );
  let requestKey = $derived(app.currentSpace?.slug && entryId ? `${app.currentSpace.slug}:${collectionName}:${entryId}` : "");
  let placement = $derived.by(() => {
    const mobile = viewportWidth > 0 && viewportWidth < 960;
    if (mobile) {
      return {
        style: "position: fixed; left: 1rem; right: 1rem; bottom: 1rem; max-height: min(34rem, calc(100dvh - 7rem));",
        arrowClass: "",
      };
    }

    if (!anchorRect || viewportWidth === 0 || viewportHeight === 0) {
      return {
        style: "position: fixed; top: 6.5rem; right: 1.5rem; width: 24rem; max-height: calc(100dvh - 8rem);",
        arrowClass: "",
      };
    }

    const cardWidth = 384;
    const gap = 18;
    const margin = 16;
    const estimatedHeight = cardHeight || 420;
    let left = anchorRect.right + gap;
    let arrowClass = "left-[-0.38rem] border-l border-t";
    if (left + cardWidth > viewportWidth - margin) {
      left = anchorRect.left - cardWidth - gap;
      arrowClass = "right-[-0.38rem] border-r border-b";
    }
    left = Math.max(margin, Math.min(left, viewportWidth - cardWidth - margin));
    let top = anchorRect.top - 18;
    top = Math.max(88, Math.min(top, viewportHeight - Math.min(estimatedHeight, viewportHeight - 120) - margin));
    const maxHeight = Math.max(240, viewportHeight - top - margin);
    return {
      style: `position: fixed; top: ${top}px; left: ${left}px; width: ${cardWidth}px; max-height: ${maxHeight}px;`,
      arrowClass,
    };
  });

  $effect(() => {
    thread;
    if (thread) {
      loadedThread = {
        ...thread,
        messages: thread.messages ?? [],
      };
    }
  });

  $effect(() => {
    if (!cardElement) return;
    const nextHeight = cardElement.getBoundingClientRect().height;
    if (Math.abs(nextHeight - cardHeight) > 1) {
      cardHeight = nextHeight;
    }
  });

  $effect(() => {
    const signature = `${requestKey}:${threadId}:${String(reloadKey)}`;
    if (!threadId || !requestKey) {
      if (!thread) {
        loadedThread = null;
      }
      lastLoadSignature = "";
      return;
    }
    if (thread?.id === threadId && signature === lastLoadSignature) return;
    if (signature === lastLoadSignature) return;
    lastLoadSignature = signature;
    void loadThreads(threadId);
  });

  onMount(() => {
    const updateViewport = () => {
      viewportWidth = window.innerWidth;
      viewportHeight = window.innerHeight;
    };
    updateViewport();
    window.addEventListener("resize", updateViewport);
    return () => {
      window.removeEventListener("resize", updateViewport);
    };
  });

  function initials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean).slice(0, 2);
    if (parts.length === 0) return "CM";
    return parts.map((part) => part[0]?.toUpperCase() ?? "").join("");
  }

  function formatTimestamp(value: string): string {
    return new Date(value).toLocaleString();
  }

  async function loadThreads(targetThreadId = threadId) {
    if (!requestKey || !app.currentSpace?.slug) return;
    loading = true;
    try {
      const res = await contentApi.listReviewThreads(app.currentSpace.slug, collectionName, entryId);
      const normalizedThreads = res.threads.map((item) => ({
        ...item,
        messages: item.messages ?? [],
      }));
      onthreadsloaded?.(normalizedThreads);
      loadedThread = targetThreadId ? normalizedThreads.find((item) => item.id === targetThreadId) ?? null : null;
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to load discussion.");
    } finally {
      loading = false;
    }
  }

  async function createThread() {
    if (!app.currentSpace?.slug || sessionMode === "view") return;
    const body = noteDraft.trim();
    if (!body) {
      toast.error("Add a note before posting.");
      return;
    }
    if (composerMode === "suggestion" && !selectionAnchor?.anchor) {
      toast.error("Select text in the document before suggesting a change.");
      return;
    }

    creating = true;
    try {
      const res = await contentApi.createReviewThread(app.currentSpace.slug, collectionName, entryId, {
        field_name: selectionAnchor?.field_name || field?.name || undefined,
        locale: selectionAnchor?.locale || (field?.localized ? activeLocale : undefined),
        anchor: selectionAnchor?.anchor,
        body,
        suggestion_kind: composerMode === "suggestion" ? "replace" : undefined,
        suggested_text: composerMode === "suggestion" ? suggestionDraft : undefined,
      });
      noteDraft = "";
      suggestionDraft = "";
      loadedThread = {
        ...res.thread,
        messages: res.thread.messages ?? [],
      };
      onthreadschange?.();
      await loadThreads(res.thread.id);
      onthreadfocus?.({
        ...res.thread,
        messages: res.thread.messages ?? [],
      });
      onclearselection?.();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to post the discussion.");
    } finally {
      creating = false;
    }
  }

  async function sendReply() {
    if (!app.currentSpace?.slug || !activeThread) return;
    const body = replyDraft.trim();
    if (!body) {
      toast.error("Write a reply before sending it.");
      return;
    }
    replying = true;
    try {
      await contentApi.addReviewThreadMessage(app.currentSpace.slug, collectionName, entryId, activeThread.id, { body });
      replyDraft = "";
      onthreadschange?.();
      await loadThreads(activeThread.id);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to send the reply.");
    } finally {
      replying = false;
    }
  }

  async function runAction(action: () => Promise<void> | void) {
    if (!activeThread) return;
    acting = true;
    try {
      await action();
      onthreadschange?.();
      await loadThreads(activeThread.id);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Failed to update the thread.");
    } finally {
      acting = false;
    }
  }
</script>

<div
  bind:this={cardElement}
  class="z-[70] overflow-hidden rounded-[18px] border border-border/80 bg-popover text-popover-foreground shadow-[0_24px_60px_-28px_rgba(15,23,42,0.32),0_10px_24px_-18px_rgba(15,23,42,0.18)]"
  style={placement.style}
  role="dialog"
  aria-label={isComposer ? "Write comment or suggestion" : "Review thread"}
>
  {#if placement.arrowClass}
    <div class={`absolute top-6 size-3 rotate-45 border-border/80 bg-popover ${placement.arrowClass}`}></div>
  {/if}

  <div class="flex max-h-[inherit] flex-col">
    {#if isComposer}
      <header class="flex items-start justify-between gap-4 border-b border-border/70 px-5 py-4">
        <div class="space-y-1">
          <div class="flex items-center gap-2">
            <h2 class="text-[15px] font-semibold text-foreground">{scopeLabel}</h2>
            <Badge variant={composerMode === "suggestion" ? "secondary" : "outline"}>
              {composerMode === "suggestion" ? "Suggestion" : "Comment"}
            </Badge>
          </div>
          <p class="text-sm leading-5 text-muted-foreground">
            {composerMode === "suggestion"
              ? "Suggest a replacement without changing the draft directly."
              : "Leave context directly beside the selected text."}
          </p>
        </div>
        <Button variant="ghost" size="icon-sm" onclick={() => onclose?.()} aria-label="Close discussion popover">
          <X class="size-4" />
        </Button>
      </header>

      <div class="space-y-4 overflow-y-auto px-5 py-4">
        {#if anchorQuote}
          <div class="rounded-2xl border border-border/70 bg-muted/30 px-4 py-3">
            <p class="text-sm leading-6 text-foreground">"{anchorQuote}"</p>
          </div>
        {/if}

        <div class="space-y-2">
          <label class="text-sm font-medium text-foreground" for="inline-discussion-note">Message</label>
          <textarea
            id="inline-discussion-note"
            class="min-h-[124px] w-full resize-y rounded-xl border border-input bg-background px-3 py-3 text-sm leading-6 outline-none transition focus:border-primary/50 focus:ring-2 focus:ring-primary/10"
            bind:value={noteDraft}
            placeholder={composerMode === "suggestion" ? "Explain why this change should be made..." : "Add context for the team..."}
          ></textarea>
        </div>

        {#if composerMode === "suggestion"}
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground" for="inline-discussion-suggestion">Suggested replacement</label>
            <textarea
              id="inline-discussion-suggestion"
              class="min-h-[124px] w-full resize-y rounded-xl border border-input bg-background px-3 py-3 text-sm leading-6 outline-none transition focus:border-primary/50 focus:ring-2 focus:ring-primary/10"
              bind:value={suggestionDraft}
              placeholder="Write the replacement text for the selected passage..."
            ></textarea>
          </div>
        {/if}
      </div>

      <footer class="flex items-center justify-between gap-3 border-t border-border/70 px-5 py-4">
        <Button variant="ghost" onclick={() => { onclearselection?.(); onclose?.(); }}>
          Cancel
        </Button>
        <Button onclick={() => void createThread()} disabled={creating || (composerMode === "suggestion" && !selectionAnchor?.anchor)}>
          {#if creating}
            Posting...
          {:else if composerMode === "suggestion"}
            <Sparkles class="mr-2 size-4" />
            Add suggestion
          {:else}
            <MessageSquarePlus class="mr-2 size-4" />
            Add comment
          {/if}
        </Button>
      </footer>
    {:else if activeThread}
      {@const threadView = activeThread}
      <header class="flex items-start justify-between gap-4 border-b border-border/70 px-5 py-4">
        <div class="flex min-w-0 items-start gap-3">
          <div class="flex size-10 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-semibold text-foreground">
            {initials(threadView.created_by_name)}
          </div>
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="truncate text-[15px] font-semibold text-foreground">{threadView.created_by_name}</h2>
              <Badge variant={threadView.status === "open" ? "default" : "outline"}>
                {threadView.status === "open" ? "Open" : "Resolved"}
              </Badge>
              <Badge variant={threadHasSuggestion(threadView) ? "secondary" : "outline"}>
                {threadHasSuggestion(threadView) ? "Suggestion" : "Comment"}
              </Badge>
            </div>
            <p class="mt-1 text-sm text-muted-foreground">{formatTimestamp(threadView.updated_at)}</p>
          </div>
        </div>

        <div class="flex items-center gap-2">
          {#if threadView.status === "open" && onresolvereviewthread}
            <Button variant="outline" size="sm" onclick={() => void runAction(() => onresolvereviewthread?.(threadView.id))} disabled={acting}>
              Resolve
            </Button>
          {:else if threadView.status === "resolved" && onreopenreviewthread}
            <Button variant="outline" size="sm" onclick={() => void runAction(() => onreopenreviewthread?.(threadView.id))} disabled={acting}>
              Reopen
            </Button>
          {/if}
          <Button variant="ghost" size="icon-sm" onclick={() => onclose?.()} aria-label="Close discussion popover">
            <X class="size-4" />
          </Button>
        </div>
      </header>

      <div class="space-y-4 overflow-y-auto px-5 py-4">
        <div class="text-sm text-muted-foreground">{scopeLabel}</div>

        {#if threadView.anchor?.quote}
          <div class="rounded-2xl border border-border/70 bg-muted/30 px-4 py-3">
            <p class="text-sm leading-6 text-foreground">"{threadView.anchor.quote}"</p>
          </div>
        {/if}

        {#if reviewSuggestionDisplayText(threadView.suggested_text, reviewSuggestionKind(threadView))}
          <div class="rounded-2xl border border-border/70 bg-background px-4 py-3">
            <p class="text-xs font-medium uppercase tracking-[0.12em] text-muted-foreground">
              {reviewSuggestionKind(threadView) === "insert" ? "Inserted text" : "Replacement text"}
            </p>
            <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">
              {reviewSuggestionDisplayText(threadView.suggested_text, reviewSuggestionKind(threadView))}
            </p>
          </div>
        {:else if reviewSuggestionKind(threadView) === "delete"}
          <div class="rounded-2xl border border-rose-200/70 bg-rose-50/70 px-4 py-3">
            <p class="text-xs font-medium uppercase tracking-[0.12em] text-rose-700/80">Deleted text</p>
            <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground line-through decoration-rose-500/70">
              {threadView.anchor?.quote}
            </p>
          </div>
        {:else if threadView.suggestion_payload}
          <div class="rounded-2xl border border-border/70 bg-background px-4 py-3">
            <p class="text-xs font-medium uppercase tracking-[0.12em] text-muted-foreground">Suggested change</p>
            <p class="mt-2 text-sm leading-6 text-foreground">{suggestionPayloadLabel(threadView.suggestion_payload)}</p>
            {#if threadView.suggestion_payload.style === "link" && threadView.suggestion_payload.href}
              <p class="mt-2 break-all text-xs text-muted-foreground">{threadView.suggestion_payload.href}</p>
            {/if}
          </div>
        {/if}

        <div class="space-y-3">
          {#each threadMessages as message}
            <article class="rounded-2xl border border-border/70 bg-background px-4 py-3">
              <div class="flex items-center justify-between gap-3">
                <p class="text-sm font-medium text-foreground">{message.user_name}</p>
                <p class="text-xs text-muted-foreground">{formatTimestamp(message.updated_at)}</p>
              </div>
              <p class="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">{message.body}</p>
            </article>
          {/each}
        </div>

        {#if threadHasSuggestion(threadView) && !threadView.suggestion_applied_at && canapplysuggestion?.(threadView) && sessionMode === "edit"}
          <div class="flex flex-wrap gap-2 rounded-2xl border border-border/70 bg-muted/20 p-3">
            <Button size="sm" onclick={() => onapplysuggestion?.(threadView)}>
              <Check class="mr-2 size-4" />
              Apply
            </Button>
            <Button size="sm" variant="outline" onclick={() => onapplyandresolve?.(threadView)}>
              Apply and resolve
            </Button>
            {#if onrejectreviewsuggestion}
              <Button size="sm" variant="ghost" onclick={() => void runAction(() => onrejectreviewsuggestion?.(threadView.id))} disabled={acting}>
                Reject
              </Button>
            {/if}
          </div>
        {:else if threadHasSuggestion(threadView) && threadView.suggestion_applied_at && onmarksuggestionpending}
          <div class="rounded-2xl border border-border/70 bg-muted/20 p-3">
            <Button size="sm" variant="outline" onclick={() => void runAction(() => onmarksuggestionpending?.(threadView.id))} disabled={acting}>
              Mark pending again
            </Button>
          </div>
        {/if}

        {#if canReply}
          <div class="space-y-3 border-t border-border/70 pt-4">
            <textarea
              class="min-h-[110px] w-full resize-y rounded-xl border border-input bg-background px-3 py-3 text-sm leading-6 outline-none transition focus:border-primary/50 focus:ring-2 focus:ring-primary/10"
              bind:value={replyDraft}
              placeholder="Reply here..."
            ></textarea>
            <div class="flex justify-end">
              <Button onclick={() => void sendReply()} disabled={replying || !replyDraft.trim()}>
                <Send class="mr-2 size-4" />
                {replying ? "Sending..." : "Reply"}
              </Button>
            </div>
          </div>
        {/if}
      </div>
    {:else}
      <div class="px-5 py-10 text-center text-sm text-muted-foreground">
        Loading discussion…
      </div>
    {/if}

    {#if loading}
      <div class="border-t border-border/70 px-5 py-3 text-xs text-muted-foreground">Refreshing discussion…</div>
    {/if}
  </div>
</div>
