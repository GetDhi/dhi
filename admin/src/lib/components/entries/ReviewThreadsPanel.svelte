<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    contentApi,
    type ReviewThread,
    type ReviewThreadAnchor,
  } from "$lib/api/content";
  import type { PresenceUser } from "$lib/api/collaboration";
  import {
    collaborationActivityCounts,
    collaborationActivityLabel as collaboratorActivityLabel,
  } from "$lib/collaboration/presence";
  import type { CollectionField } from "$lib/api/spaces";
  import * as Card from "$lib/components/ui/card";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Select from "$lib/components/ui/select";
  import {
    Loader2,
    MessageSquarePlus,
    Send,
    CheckCircle2,
    RotateCcw,
  } from "@lucide/svelte";

  let {
    collectionName,
    entryId,
    fields = [],
    activeLocale = "",
    disabled = false,
    reloadKey = "",
    reviewPolicy = "optional",
    focusedFieldName = "",
    focusedThreadId = "",
    entryCollaborators = [],
    focusedFieldCollaborators = [],
    focusedThreadCollaborators = [],
    preferredThreadFilter = "all",
    selectionAnchor = null,
    onclearselectionanchor,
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
    disabled?: boolean;
    reloadKey?: string | number;
    reviewPolicy?: string;
    focusedFieldName?: string;
    focusedThreadId?: string;
    entryCollaborators?: PresenceUser[];
    focusedFieldCollaborators?: PresenceUser[];
    focusedThreadCollaborators?: PresenceUser[];
    preferredThreadFilter?: "all" | "pending_suggestions" | "applied_suggestions" | "comments";
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
    onclearselectionanchor?: () => void;
    onthreadfocus?: (thread: ReviewThread) => void;
    canapplysuggestion?: (thread: ReviewThread) => boolean;
    onapplysuggestion?: (thread: ReviewThread) => void;
    onapplyandresolve?: (thread: ReviewThread) => void;
    onresolvereviewthread?: (threadId: string) => void;
    onreopenreviewthread?: (threadId: string) => void;
    onrejectreviewsuggestion?: (threadId: string) => void;
    onmarksuggestionpending?: (threadId: string) => void;
    onthreadschange?: () => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
  } = $props();

  let threads = $state<ReviewThread[]>([]);
  let loading = $state(false);
  let creating = $state(false);
  let updatingThreadId = $state("");
  let replyingThreadId = $state("");
  let createBody = $state("");
  let createSuggestedText = $state("");
  let createFieldName = $state("");
  let localeVisibility = $state<"current" | "all">("current");
  let threadFilter = $state<"all" | "pending_suggestions" | "applied_suggestions" | "comments">("all");
  let taskMode = $state<"next_action" | "suggestions" | "decision_queue" | "comments">("next_action");
  let replyDrafts = $state<Record<string, string>>({});

  let requestKey = $derived(app.currentSpace?.slug && entryId ? `${app.currentSpace.slug}:${collectionName}:${entryId}` : "");
  let availableFields = $derived([
    { value: "", label: "General entry feedback" },
    ...fields.map((field) => ({
      value: field.name,
      label: field.label || field.name,
      localized: Boolean(field.localized),
    })),
  ]);
  let openThreads = $derived(threads.filter((thread) => thread.status === "open"));
  let resolvedThreads = $derived(threads.filter((thread) => thread.status === "resolved"));
  let canReview = $derived(Boolean(app.currentSpace?.capabilities?.review_entries));
  let canResolve = $derived(Boolean(app.currentSpace?.capabilities?.resolve_reviews));
  let normalizedFocusedFieldName = $derived(focusedFieldName?.trim() ?? "");
  let selectedField = $derived(fields.find((field) => field.name === createFieldName) ?? null);
  let focusedField = $derived(fields.find((field) => field.name === normalizedFocusedFieldName) ?? null);
  let createLocaleScoped = $derived(Boolean(activeLocale && selectedField?.localized));
  let focusedLocaleScoped = $derived(Boolean(activeLocale && focusedField?.localized));
  let activeSelectionAnchor = $derived.by(() => {
    if (!selectionAnchor) return null;
    if ((selectionAnchor.field_name ?? "") !== createFieldName) return null;
    const normalizedSelectionLocale = selectionAnchor.locale?.trim() ?? "";
    const normalizedCreateLocale = createLocaleScoped ? activeLocale : "";
    if ((normalizedSelectionLocale || normalizedCreateLocale) && normalizedSelectionLocale !== normalizedCreateLocale) {
      return null;
    }
    return selectionAnchor;
  });
  let fieldFilteredThreads = $derived.by(() => {
    if (!normalizedFocusedFieldName) return threads;
    return threads.filter((thread) => (thread.field_name ?? "") === normalizedFocusedFieldName);
  });
  let hiddenOtherLocaleThreadCount = $derived.by(() => {
    if (!focusedLocaleScoped || localeVisibility !== "current" || !activeLocale) return 0;
    return fieldFilteredThreads.filter((thread) => threadLocale(thread) && threadLocale(thread) !== activeLocale).length;
  });
  let localeScopedThreads = $derived.by(() =>
    !focusedLocaleScoped || localeVisibility === "all" || !activeLocale
      ? fieldFilteredThreads
      : fieldFilteredThreads.filter((thread) => {
          const locale = threadLocale(thread);
          return !locale || locale === activeLocale;
        }),
  );
  let suggestionThreadCount = $derived(localeScopedThreads.filter((thread) => Boolean(thread.suggested_text?.trim())).length);
  let pendingSuggestionThreadCount = $derived(
    localeScopedThreads.filter((thread) => Boolean(thread.suggested_text?.trim()) && !thread.suggestion_applied_at).length,
  );
  let appliedSuggestionThreadCount = $derived(
    localeScopedThreads.filter((thread) => Boolean(thread.suggested_text?.trim()) && Boolean(thread.suggestion_applied_at)).length,
  );
  let commentOnlyThreadCount = $derived(localeScopedThreads.filter((thread) => !thread.suggested_text?.trim()).length);
  let nextActionModeSummary = $derived.by(() => {
    if (pendingSuggestionThreadCount > 0) {
      return {
        label: "Pending suggestions first",
        description: `${pendingSuggestionThreadCount} pending suggestion${pendingSuggestionThreadCount === 1 ? "" : "s"} can be accepted, applied, or rejected inline.`,
      };
    }
    if (appliedSuggestionThreadCount > 0) {
      return {
        label: "Applied suggestions need decisions",
        description: `${appliedSuggestionThreadCount} applied suggestion${appliedSuggestionThreadCount === 1 ? "" : "s"} are already in the draft and can now be resolved or moved back to pending.`,
      };
    }
    if (commentOnlyThreadCount > 0) {
      return {
        label: "Comment review queue",
        description: `${commentOnlyThreadCount} comment thread${commentOnlyThreadCount === 1 ? "" : "s"} still need reviewer attention.`,
      };
    }
    return {
      label: "Review queue is clear",
      description: "No active reviewer tasks are waiting in this scope right now.",
    };
  });
  let activeCollaborationBreakdown = $derived.by(() =>
    collaborationActivityCounts(
      focusedThreadCollaborators.length > 0
        ? focusedThreadCollaborators
        : focusedFieldCollaborators.length > 0
          ? focusedFieldCollaborators
          : entryCollaborators,
    ),
  );
  let visibleThreads = $derived.by(() => {
    const filteredByType = localeScopedThreads.filter((thread) => {
      if (threadFilter === "pending_suggestions") return Boolean(thread.suggested_text?.trim()) && !thread.suggestion_applied_at;
      if (threadFilter === "applied_suggestions") return Boolean(thread.suggested_text?.trim()) && Boolean(thread.suggestion_applied_at);
      if (threadFilter === "comments") return !thread.suggested_text?.trim();
      return true;
    });
    return [...filteredByType].sort((left, right) => {
      const suggestionDiff = Number(Boolean(right.suggested_text?.trim())) - Number(Boolean(left.suggested_text?.trim()));
      if (suggestionDiff !== 0) return suggestionDiff;
      const appliedDiff = Number(Boolean(left.suggestion_applied_at)) - Number(Boolean(right.suggestion_applied_at));
      if (appliedDiff !== 0) return appliedDiff;
      if (left.status !== right.status) return left.status === "open" ? -1 : 1;
      return new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime();
    });
  });
  let visibleOpenThreads = $derived(visibleThreads.filter((thread) => thread.status === "open"));
  let visibleResolvedThreads = $derived(visibleThreads.filter((thread) => thread.status === "resolved"));
  let normalizedFocusedThreadId = $derived(focusedThreadId?.trim() ?? "");
  let normalizedPreferredThreadFilter = $derived(preferredThreadFilter ?? "all");

  $effect(() => {
    if (!requestKey || disabled) {
      threads = [];
      loading = false;
      onthreadsloaded?.([]);
      return;
    }
    reloadKey;
    void loadThreads();
  });

  $effect(() => {
    if (normalizedFocusedFieldName) {
      createFieldName = normalizedFocusedFieldName;
    }
  });

  $effect(() => {
    if (focusedLocaleScoped && activeLocale) {
      localeVisibility = "current";
    }
  });

  $effect(() => {
    if (threadFilter === "pending_suggestions" && pendingSuggestionThreadCount === 0) {
      threadFilter = appliedSuggestionThreadCount > 0 ? "applied_suggestions" : commentOnlyThreadCount > 0 ? "comments" : "all";
    } else if (threadFilter === "applied_suggestions" && appliedSuggestionThreadCount === 0) {
      threadFilter = pendingSuggestionThreadCount > 0 ? "pending_suggestions" : commentOnlyThreadCount > 0 ? "comments" : "all";
    } else if (threadFilter === "comments" && commentOnlyThreadCount === 0) {
      threadFilter = pendingSuggestionThreadCount > 0 ? "pending_suggestions" : appliedSuggestionThreadCount > 0 ? "applied_suggestions" : "all";
    }
  });

  $effect(() => {
    if (normalizedPreferredThreadFilter === "all") return;
    if (threadFilter !== normalizedPreferredThreadFilter) {
      threadFilter = normalizedPreferredThreadFilter;
    }
  });

  function applyTaskMode(nextMode: "next_action" | "suggestions" | "decision_queue" | "comments") {
    taskMode = nextMode;
    if (nextMode === "suggestions") {
      threadFilter = pendingSuggestionThreadCount > 0 ? "pending_suggestions" : appliedSuggestionThreadCount > 0 ? "applied_suggestions" : "all";
      return;
    }
    if (nextMode === "decision_queue") {
      threadFilter = appliedSuggestionThreadCount > 0 ? "applied_suggestions" : commentOnlyThreadCount > 0 ? "comments" : "all";
      return;
    }
    if (nextMode === "comments") {
      threadFilter = commentOnlyThreadCount > 0 ? "comments" : "all";
      return;
    }
    threadFilter = pendingSuggestionThreadCount > 0
      ? "pending_suggestions"
      : appliedSuggestionThreadCount > 0
        ? "applied_suggestions"
        : commentOnlyThreadCount > 0
          ? "comments"
          : "all";
  }

  $effect(() => {
    if (!normalizedFocusedThreadId) return;
    const focusedThread = threads.find((thread) => thread.id === normalizedFocusedThreadId);
    if (!focusedThread) return;
    if (focusedThread.field_name && normalizedFocusedFieldName !== focusedThread.field_name) return;
    if (focusedThread.suggested_text?.trim()) {
      threadFilter = focusedThread.suggestion_applied_at ? "applied_suggestions" : "pending_suggestions";
    } else {
      threadFilter = "comments";
    }
    if (focusedLocaleScoped && activeLocale && threadLocale(focusedThread) && threadLocale(focusedThread) !== activeLocale) {
      localeVisibility = "all";
    }
  });

  $effect(() => {
    if (!normalizedFocusedThreadId || loading) return;
    const element = document.getElementById(`review-thread-${normalizedFocusedThreadId}`);
    if (!element) return;
    requestAnimationFrame(() => {
      element.scrollIntoView({ behavior: "smooth", block: "center" });
    });
  });

  function fieldMeta(fieldName: string | undefined) {
    return availableFields.find((field) => field.value === (fieldName ?? "")) ?? availableFields[0];
  }

  function threadLocale(thread: ReviewThread): string {
    return thread.locale?.trim() ? thread.locale : "";
  }

  function localeBadgeLabel(locale: string): string {
    return locale || "Shared";
  }

  function canResetSuggestion(thread: ReviewThread): boolean {
    if (!thread.field_name || !thread.anchor || !thread.suggested_text?.trim() || thread.status !== "open" || !thread.suggestion_applied_at) {
      return false;
    }
    if (canapplysuggestion) {
      return canapplysuggestion({ ...thread, suggestion_applied_at: undefined });
    }
    return canReview;
  }

  function formatDate(value: string): string {
    return new Date(value).toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function collaboratorInitials(user: PresenceUser): string {
    return user.name.split(" ").map((part) => part[0] ?? "").join("").slice(0, 2).toUpperCase();
  }

  async function loadThreads() {
    if (!app.currentSpace || !entryId || disabled) return;
    loading = true;
    try {
      const res = await contentApi.listReviewThreads(app.currentSpace.slug, collectionName, entryId);
      threads = res.threads ?? [];
      onthreadsloaded?.(threads);
    } catch {
      toast.error("Failed to load review threads");
    } finally {
      loading = false;
    }
  }

  async function createThread() {
    if (!app.currentSpace || !entryId || creating) return;
    const body = createBody.trim();
    if (!body) {
      toast.error("Add a review note first");
      return;
    }
    creating = true;
    try {
      const locale = createLocaleScoped ? activeLocale : "";
      const res = await contentApi.createReviewThread(app.currentSpace.slug, collectionName, entryId, {
        field_name: createFieldName || undefined,
        locale: locale || undefined,
        anchor: activeSelectionAnchor?.anchor,
        suggested_text: createSuggestedText.trim() || undefined,
        body,
      });
      threads = [res.thread, ...threads];
      onthreadschange?.();
      onthreadsloaded?.(threads);
      createBody = "";
      createSuggestedText = "";
      createFieldName = normalizedFocusedFieldName;
      onclearselectionanchor?.();
      toast.success("Review thread created");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create review thread");
    } finally {
      creating = false;
    }
  }

  async function updateThreadStatus(threadId: string, status: "open" | "resolved") {
    if (!app.currentSpace || !entryId || updatingThreadId) return;
    updatingThreadId = threadId;
    try {
      const res = await contentApi.updateReviewThread(app.currentSpace.slug, collectionName, entryId, threadId, { status });
      threads = threads.map((thread) => (thread.id === threadId ? res.thread : thread));
      onthreadschange?.();
      onthreadsloaded?.(threads);
      toast.success(status === "resolved" ? "Thread resolved" : "Thread reopened");
    } catch {
      toast.error("Failed to update review thread");
    } finally {
      updatingThreadId = "";
    }
  }

  async function submitReply(threadId: string) {
    if (!app.currentSpace || !entryId || replyingThreadId) return;
    const body = replyDrafts[threadId]?.trim();
    if (!body) {
      toast.error("Reply cannot be empty");
      return;
    }
    replyingThreadId = threadId;
    try {
      const res = await contentApi.addReviewThreadMessage(app.currentSpace.slug, collectionName, entryId, threadId, { body });
      threads = threads.map((thread) => (thread.id === threadId ? res.thread : thread));
      onthreadsloaded?.(threads);
      replyDrafts = {
        ...replyDrafts,
        [threadId]: "",
      };
      toast.success("Reply added");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to add reply");
    } finally {
      replyingThreadId = "";
    }
  }

  async function updateSuggestionApplied(threadId: string, suggestionApplied: boolean) {
    if (!app.currentSpace || !entryId || updatingThreadId) return;
    updatingThreadId = threadId;
    try {
      const res = await contentApi.updateReviewThread(app.currentSpace.slug, collectionName, entryId, threadId, {
        suggestion_applied: suggestionApplied,
      });
      threads = threads.map((thread) => (thread.id === threadId ? res.thread : thread));
      onthreadschange?.();
      onthreadsloaded?.(threads);
      toast.success(suggestionApplied ? "Suggestion marked applied" : "Suggestion moved back to pending");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update suggestion state");
    } finally {
      updatingThreadId = "";
    }
  }
</script>

<Card.Root>
  <Card.Header>
    <div class="flex items-center justify-between gap-3">
      <div>
        <Card.Title class="text-sm">Review Threads</Card.Title>
        <Card.Description>
          Capture editorial feedback by field or for the whole entry.
        </Card.Description>
      </div>
      <Badge variant={reviewPolicy === "required" ? "default" : "outline"}>
        {reviewPolicy === "required" ? "Required" : "Optional"}
      </Badge>
    </div>
  </Card.Header>
  <Card.Content class="space-y-4">
    {#if disabled}
      <div class="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
        Save the entry first to start review threads.
      </div>
    {:else}
      <div class="space-y-3 rounded-lg border bg-muted/20 p-3">
        {#if normalizedFocusedFieldName}
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-md border bg-background px-3 py-2 text-xs">
            <div>
              <p class="font-medium text-foreground">{fieldMeta(normalizedFocusedFieldName).label}</p>
              <p class="text-muted-foreground">Showing review threads for this field.</p>
            </div>
            <Badge variant="outline">
              {visibleOpenThreads.length} open
            </Badge>
          </div>
        {/if}
        {#if canReview}
          <Select.Root
            type="single"
            value={createFieldName}
            onValueChange={(value) => {
              createFieldName = value ?? "";
            }}
          >
            <Select.Trigger class="w-full">
              {fieldMeta(createFieldName).label}
            </Select.Trigger>
            <Select.Content>
              {#each availableFields as field}
                <Select.Item value={field.value}>{field.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
          <textarea
            class="min-h-[88px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            placeholder="Add a review note, question, or change request..."
            value={createBody}
            oninput={(event) => (createBody = event.currentTarget.value)}
          ></textarea>
          {#if activeSelectionAnchor}
            <div class="rounded-md border border-dashed bg-background px-3 py-2 text-xs text-muted-foreground">
              <p class="font-medium text-foreground">Anchored selection</p>
              <p class="mt-1 line-clamp-3 whitespace-pre-wrap">"{activeSelectionAnchor.anchor.quote}"</p>
            </div>
            <div class="space-y-2">
              <label for="review-thread-suggested-text" class="text-xs font-medium text-foreground">Suggested replacement</label>
              <textarea
                id="review-thread-suggested-text"
                class="min-h-[72px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                placeholder="Optionally suggest replacement text for this selection..."
                value={createSuggestedText}
                oninput={(event) => (createSuggestedText = event.currentTarget.value)}
              ></textarea>
            </div>
          {/if}
          <div class="flex items-center justify-between gap-3">
            <p class="text-xs text-muted-foreground">
              {#if createFieldName}
                Thread will be attached to {fieldMeta(createFieldName).label}
                {#if createLocaleScoped && activeLocale}
                  for the {activeLocale} locale.
                {:else}
                  .
                {/if}
                {#if activeSelectionAnchor}
                  It will also stay anchored to the selected text.
                  {#if createSuggestedText.trim()}
                    It includes a suggested replacement.
                  {/if}
                {/if}
              {:else}
                Thread will apply to the whole entry.
              {/if}
            </p>
            <Button size="sm" onclick={() => void createThread()} disabled={creating}>
              {#if creating}
                <Loader2 class="mr-2 size-3 animate-spin" />
              {:else}
                <MessageSquarePlus class="mr-2 size-3" />
              {/if}
              New thread
            </Button>
          </div>
        {:else}
          <div class="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
            Your role can read review history here, but cannot start new review threads.
          </div>
        {/if}
      </div>

      <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <Badge variant="secondary">{visibleOpenThreads.length} open</Badge>
        <Badge variant="outline">{visibleResolvedThreads.length} resolved</Badge>
        {#if pendingSuggestionThreadCount > 0}
          <Badge variant="outline">{pendingSuggestionThreadCount} pending suggestions</Badge>
        {/if}
        {#if appliedSuggestionThreadCount > 0}
          <Badge variant="outline">{appliedSuggestionThreadCount} applied suggestions</Badge>
        {/if}
        {#if normalizedFocusedFieldName}
          <Badge variant="outline">{fieldMeta(normalizedFocusedFieldName).label}</Badge>
        {/if}
        {#if focusedLocaleScoped && activeLocale}
          <Badge variant="outline">{activeLocale} locale</Badge>
          {#if hiddenOtherLocaleThreadCount > 0}
            <Badge variant="secondary">{hiddenOtherLocaleThreadCount} other locale</Badge>
          {/if}
        {/if}
      </div>

      {#if focusedThreadCollaborators.length > 0 || focusedFieldCollaborators.length > 0 || entryCollaborators.length > 0}
        <div class="rounded-lg border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
          <div class="flex flex-wrap items-center gap-2">
            <p class="font-medium text-foreground">Live collaboration</p>
            {#if normalizedFocusedFieldName}
              <Badge variant="secondary">{fieldMeta(normalizedFocusedFieldName).label}</Badge>
            {/if}
            <Badge variant="outline">
              {focusedThreadCollaborators.length > 0
                ? `${focusedThreadCollaborators.length} in focused thread`
                : focusedFieldCollaborators.length > 0
                  ? `${focusedFieldCollaborators.length} in focused field`
                  : `${entryCollaborators.length} on this entry`}
            </Badge>
          </div>
          <p class="mt-2 leading-5">
            {#if focusedThreadCollaborators.length > 0}
              {focusedThreadCollaborators[0].name}
              {#if focusedThreadCollaborators.length > 1}
                {" "}and {focusedThreadCollaborators.length - 1} other collaborator{focusedThreadCollaborators.length - 1 === 1 ? "" : "s"}
              {/if}
              {" "}are active in this focused review thread right now.
            {:else if focusedFieldCollaborators.length > 0}
              {focusedFieldCollaborators[0].name}
              {#if focusedFieldCollaborators.length > 1}
                {" "}and {focusedFieldCollaborators.length - 1} other collaborator{focusedFieldCollaborators.length - 1 === 1 ? "" : "s"}
              {/if}
              {" "}are active in this review field right now.
            {:else}
              {entryCollaborators[0].name}
              {#if entryCollaborators.length > 1}
                {" "}and {entryCollaborators.length - 1} other collaborator{entryCollaborators.length - 1 === 1 ? "" : "s"}
              {/if}
              {" "}are active elsewhere in this entry.
            {/if}
          </p>
          {#if activeCollaborationBreakdown.length > 0}
            <div class="mt-3 flex flex-wrap items-center gap-2">
              {#each activeCollaborationBreakdown as item}
                <Badge variant="outline" class="text-[10px]">{item.count} {item.label.toLowerCase()}</Badge>
              {/each}
            </div>
          {/if}
          <div class="mt-3 flex flex-wrap items-center gap-2">
            {#each (focusedThreadCollaborators.length > 0
              ? focusedThreadCollaborators
              : focusedFieldCollaborators.length > 0
                ? focusedFieldCollaborators
                : entryCollaborators).slice(0, 4) as collaborator}
              <div class="flex items-center gap-2 rounded-full border bg-background px-2.5 py-1">
                <span class="inline-flex size-5 items-center justify-center rounded-full bg-muted text-[10px] font-medium text-foreground">
                  {collaboratorInitials(collaborator)}
                </span>
                <span class="font-medium text-foreground">{collaborator.name}</span>
                <span>{collaboratorActivityLabel(collaborator)}</span>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      {#if focusedLocaleScoped && activeLocale}
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-muted/20 px-3 py-2 text-xs text-muted-foreground">
          <p>
            Showing {fieldMeta(normalizedFocusedFieldName).label} feedback for the {activeLocale} locale by default.
          </p>
          <div class="flex items-center gap-2">
            <Button
              size="sm"
              variant={localeVisibility === "current" ? "default" : "outline"}
              onclick={() => (localeVisibility = "current")}
            >
              Current locale
            </Button>
            <Button
              size="sm"
              variant={localeVisibility === "all" ? "default" : "outline"}
              onclick={() => (localeVisibility = "all")}
            >
              All locales
            </Button>
          </div>
        </div>
      {/if}

      {#if suggestionThreadCount > 0 || commentOnlyThreadCount > 0}
        <div class="rounded-lg border bg-muted/20 px-3 py-3">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Reviewer task mode</p>
              <p class="mt-1 text-sm font-medium text-foreground">{nextActionModeSummary.label}</p>
              <p class="mt-1 text-xs leading-5 text-muted-foreground">{nextActionModeSummary.description}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <Button size="sm" variant={taskMode === "next_action" ? "default" : "outline"} onclick={() => applyTaskMode("next_action")}>
                Next action
              </Button>
              {#if suggestionThreadCount > 0}
                <Button size="sm" variant={taskMode === "suggestions" ? "default" : "outline"} onclick={() => applyTaskMode("suggestions")}>
                  Suggestions
                </Button>
              {/if}
              {#if appliedSuggestionThreadCount > 0 || commentOnlyThreadCount > 0}
                <Button size="sm" variant={taskMode === "decision_queue" ? "default" : "outline"} onclick={() => applyTaskMode("decision_queue")}>
                  Needs decision
                </Button>
              {/if}
              {#if commentOnlyThreadCount > 0}
                <Button size="sm" variant={taskMode === "comments" ? "default" : "outline"} onclick={() => applyTaskMode("comments")}>
                  Comments
                </Button>
              {/if}
            </div>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            variant={threadFilter === "all" ? "default" : "outline"}
            onclick={() => (threadFilter = "all")}
          >
            All threads
          </Button>
          {#if pendingSuggestionThreadCount > 0}
            <Button
              size="sm"
              variant={threadFilter === "pending_suggestions" ? "default" : "outline"}
              onclick={() => (threadFilter = "pending_suggestions")}
            >
              Pending suggestions
            </Button>
          {/if}
          {#if appliedSuggestionThreadCount > 0}
            <Button
              size="sm"
              variant={threadFilter === "applied_suggestions" ? "default" : "outline"}
              onclick={() => (threadFilter = "applied_suggestions")}
            >
              Applied suggestions
            </Button>
          {/if}
          {#if commentOnlyThreadCount > 0}
            <Button
              size="sm"
              variant={threadFilter === "comments" ? "default" : "outline"}
              onclick={() => (threadFilter = "comments")}
            >
              Comments
            </Button>
          {/if}
        </div>
      {/if}

      {#if loading}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-4 animate-spin text-muted-foreground" />
        </div>
      {:else if visibleThreads.length === 0}
        <div class="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
          {#if normalizedFocusedFieldName}
            No review threads for this field yet.
          {:else}
            No review threads yet.
          {/if}
        </div>
      {:else}
        <div class="space-y-3">
          {#each visibleThreads as thread}
            <section
              id={`review-thread-${thread.id}`}
              class={`rounded-lg border bg-card transition-colors ${normalizedFocusedThreadId === thread.id ? "border-primary/50 bg-primary/5 ring-1 ring-primary/20" : ""}`}
            >
              <div class="flex flex-wrap items-center justify-between gap-2 border-b px-3 py-3">
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="text-sm font-medium">{fieldMeta(thread.field_name).label}</p>
                    <Badge variant={thread.status === "open" ? "secondary" : "outline"}>
                      {thread.status}
                    </Badge>
                    {#if normalizedFocusedThreadId === thread.id}
                      <Badge variant="outline">Focused</Badge>
                    {/if}
                    {#if threadLocale(thread)}
                      <Badge variant={threadLocale(thread) === activeLocale ? "default" : "outline"}>
                        {localeBadgeLabel(threadLocale(thread))}
                      </Badge>
                    {/if}
                  </div>
                  <p class="mt-1 text-xs text-muted-foreground">
                    Opened by {thread.created_by_name} on {formatDate(thread.created_at)}
                    {#if thread.status === "resolved" && thread.resolved_by_name}
                      . Resolved by {thread.resolved_by_name}
                    {/if}
                  </p>
                  {#if thread.anchor?.quote}
                    <div class="mt-2 rounded-md border border-dashed bg-muted/30 px-2 py-2 text-xs text-muted-foreground">
                      <p class="font-medium text-foreground">Anchored selection</p>
                      <p class="mt-1 line-clamp-3 whitespace-pre-wrap">"{thread.anchor.quote}"</p>
                    </div>
                  {/if}
                  {#if thread.suggested_text}
                    <div class="mt-2 rounded-md border border-dashed bg-background px-2 py-2 text-xs text-muted-foreground">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="font-medium text-foreground">Suggested replacement</p>
                        {#if thread.suggestion_applied_at}
                          <Badge variant="secondary">Applied</Badge>
                        {/if}
                      </div>
                      <p class="mt-1 whitespace-pre-wrap text-foreground">{thread.suggested_text}</p>
                      {#if thread.suggestion_applied_at}
                        <p class="mt-2 text-[11px] text-muted-foreground">
                          Applied
                          {#if thread.suggestion_applied_by_name}
                            by {thread.suggestion_applied_by_name}
                          {/if}
                          on {formatDate(thread.suggestion_applied_at)}.
                        </p>
                      {/if}
                    </div>
                  {/if}
                </div>
                <div class="flex flex-wrap items-center justify-end gap-2">
                  {#if thread.anchor && thread.field_name && thread.suggested_text && thread.status === "open" && !thread.suggestion_applied_at && canapplysuggestion?.(thread)}
                    {#if canResolve}
                      <Button
                        variant="default"
                        size="sm"
                        onclick={() => onapplyandresolve?.(thread) ?? onapplysuggestion?.(thread)}
                      >
                        Accept suggestion
                      </Button>
                    {/if}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => onapplysuggestion?.(thread)}
                    >
                      Apply only
                    </Button>
                    {#if canResolve}
                      <Button
                        variant="outline"
                        size="sm"
                        onclick={() => onrejectreviewsuggestion?.(thread.id) ?? void updateThreadStatus(thread.id, "resolved")}
                      >
                        Reject suggestion
                      </Button>
                    {/if}
                  {:else if thread.suggested_text && thread.suggestion_applied_at && canResetSuggestion(thread)}
                    {#if canResolve}
                      <Button
                        variant="default"
                        size="sm"
                        onclick={() => onresolvereviewthread?.(thread.id) ?? void updateThreadStatus(thread.id, "resolved")}
                        disabled={updatingThreadId === thread.id}
                      >
                        Resolve applied suggestion
                      </Button>
                    {/if}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => onmarksuggestionpending?.(thread.id) ?? void updateSuggestionApplied(thread.id, false)}
                      disabled={updatingThreadId === thread.id}
                    >
                      {#if updatingThreadId === thread.id}
                        <Loader2 class="mr-2 size-3 animate-spin" />
                      {/if}
                      Mark pending
                    </Button>
                  {:else if thread.suggested_text && thread.suggestion_applied_at}
                    <Badge variant="secondary">Applied</Badge>
                  {/if}
                  {#if thread.anchor && thread.field_name}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => onthreadfocus?.(thread)}
                    >
                      Jump to selection
                    </Button>
                  {/if}
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() =>
                      thread.status === "open"
                        ? (onresolvereviewthread?.(thread.id) ?? void updateThreadStatus(thread.id, "resolved"))
                        : (onreopenreviewthread?.(thread.id) ?? void updateThreadStatus(thread.id, "open"))}
                    disabled={!canResolve || updatingThreadId === thread.id}
                  >
                    {#if updatingThreadId === thread.id}
                      <Loader2 class="mr-2 size-3 animate-spin" />
                    {:else if thread.status === "open"}
                      <CheckCircle2 class="mr-2 size-3" />
                    {:else}
                      <RotateCcw class="mr-2 size-3" />
                    {/if}
                    {thread.status === "open" ? "Resolve" : "Reopen"}
                  </Button>
                </div>
              </div>

              <div class="space-y-3 px-3 py-3">
                {#each thread.messages as message, index}
                  <div class="space-y-1">
                    <div class="flex items-center justify-between gap-3 text-xs text-muted-foreground">
                      <span class="font-medium text-foreground">{message.user_name}</span>
                      <span>{formatDate(message.created_at)}</span>
                    </div>
                    <p class="whitespace-pre-wrap text-sm leading-6">{message.body}</p>
                    {#if index < thread.messages.length - 1}
                      <Separator />
                    {/if}
                  </div>
                {/each}

                {#if thread.status === "open"}
                  <Separator />
                  <div class="space-y-2">
                    {#if canReview}
                      <textarea
                        class="min-h-[72px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                        placeholder="Reply to this review thread..."
                        value={replyDrafts[thread.id] ?? ""}
                        oninput={(event) =>
                          (replyDrafts = { ...replyDrafts, [thread.id]: event.currentTarget.value })}
                      ></textarea>
                      <div class="flex justify-end">
                        <Button
                          size="sm"
                          variant="outline"
                          onclick={() => void submitReply(thread.id)}
                          disabled={replyingThreadId === thread.id}
                        >
                          {#if replyingThreadId === thread.id}
                            <Loader2 class="mr-2 size-3 animate-spin" />
                          {:else}
                            <Send class="mr-2 size-3" />
                          {/if}
                          Reply
                        </Button>
                      </div>
                    {/if}
                  </div>
                {/if}
              </div>
            </section>
          {/each}
        </div>
      {/if}
    {/if}
  </Card.Content>
</Card.Root>
