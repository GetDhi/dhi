<script lang="ts">
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { communicationsApi, type ModerationComment } from "$lib/api/communications";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Select from "$lib/components/ui/select";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import {
    Loader2,
    MessageSquare,
    CheckCircle,
    XCircle,
    Clock,
    Search,
    Mail,
    User,
    ExternalLink,
    ChevronLeft,
    ChevronRight,
  } from "@lucide/svelte";
  import { navigate } from "$lib/router";

  let activeTab = $state("pending");
  let loading = $state(true);
  let allComments = $state<ModerationComment[]>([]);
  let search = $state("");
  let page = $state(1);
  let limit = $state(20);
  let total = $state(0);
  let counts = $state({ all: 0, pending: 0, approved: 0, rejected: 0 });
  let selectedIds = $state(new Set<string>());
  let bulkTargets = $state<ModerationComment[]>([]);
  const pageComments = $derived(flattenComments(allComments));
  const selectedComments = $derived(pageComments.filter((comment) => selectedIds.has(comment.id)));
  const totalPages = $derived(Math.max(1, Math.ceil(total / limit)));
  const allSelected = $derived(
    pageComments.length > 0 && pageComments.every((comment) => selectedIds.has(comment.id)),
  );
  const selectedApprovals = $derived(
    selectedComments.filter((comment) => comment.status !== "approved"),
  );
  const selectedRejections = $derived(
    selectedComments.filter((comment) => comment.status !== "rejected"),
  );

  const canModerate = $derived(Boolean(app.currentSpace?.capabilities?.moderate_comments));

  // Moderate
  let moderateTarget = $state<ModerationComment | null>(null);
  let moderateAction = $state<"approved" | "rejected">("approved");
  let showModerateDialog = $state(false);
  let moderating = $state(false);
  let moderationError = $state("");

  let loadError = $state(false);
  let loadTimer: ReturnType<typeof setTimeout> | undefined;
  let activeLoadToken = 0;
  let loadedSpace = "";

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    const searchValue = search;
    const statusValue = activeTab;
    const requestedPage = page;
    const requestedLimit = limit;
    selectedIds = new Set();
    const requestToken = ++activeLoadToken;
    if (spaceSlug !== loadedSpace) {
      allComments = [];
      loadedSpace = spaceSlug;
      showModerateDialog = false;
      moderateTarget = null;
    }
    loadError = false;
    loading = Boolean(spaceSlug);
    if (!spaceSlug) return;
    loadTimer = setTimeout(() => {
      void loadAllComments(
        requestToken,
        spaceSlug,
        searchValue,
        statusValue,
        requestedPage,
        requestedLimit,
      );
    }, 200);
    return () => {
      clearTimeout(loadTimer);
      activeLoadToken += 1;
    };
  });

  async function loadAllComments(
    requestToken: number,
    spaceSlug: string,
    searchValue: string,
    statusValue: string,
    requestedPage: number,
    requestedLimit: number,
  ) {
    let timeout: ReturnType<typeof setTimeout> | undefined;
    try {
      const res = await Promise.race([
        communicationsApi.listModerationComments(spaceSlug, {
          search: searchValue,
          status: statusValue,
          page: requestedPage,
          limit: requestedLimit,
        }),
        new Promise<never>((_, reject) => {
          timeout = setTimeout(() => reject(new Error("Comments request timed out")), 10000);
        }),
      ]);
      if (activeLoadToken !== requestToken) return;
      total = res.total;
      counts = res.counts;
      if (res.page !== requestedPage) {
        page = res.page;
        return;
      }
      allComments = res.comments ?? [];
      selectedIds = new Set();
    } catch {
      if (activeLoadToken !== requestToken) return;
      loadError = true;
    } finally {
      clearTimeout(timeout);
      if (activeLoadToken === requestToken) loading = false;
    }
  }

  function retryLoad() {
    const spaceSlug = app.currentSpace?.slug;
    if (!spaceSlug) return;
    clearTimeout(loadTimer);
    const requestToken = ++activeLoadToken;
    loading = true;
    loadError = false;
    void loadAllComments(requestToken, spaceSlug, search, activeTab, page, limit);
  }

  const displayedComments = $derived(activeTab === "all" ? allComments : pageComments);

  function flattenComments(comments: ModerationComment[]): ModerationComment[] {
    return comments.flatMap((comment) => [comment, ...flattenComments(comment.replies ?? [])]);
  }
  function toggleSelection(id: string) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }
  function openBulkModeration(action: "approved" | "rejected") {
    bulkTargets = (action === "approved" ? selectedApprovals : selectedRejections).slice();
    if (!bulkTargets.length) return;
    moderateTarget = null;
    moderateAction = action;
    moderationError = "";
    showModerateDialog = true;
  }
  async function handleModerate() {
    if (!app.currentSpace || (!moderateTarget && !bulkTargets.length) || !canModerate || moderating)
      return;
    moderationError = "";
    moderating = true;
    try {
      if (bulkTargets.length) {
        const res = await communicationsApi.bulkModerateComments(
          app.currentSpace.slug,
          bulkTargets.map((comment) => comment.id),
          moderateAction,
        );
        toast.success(
          `${res.updated} ${res.updated === 1 ? "comment" : "comments"} ${moderateAction}`,
        );
      } else if (moderateTarget) {
        await communicationsApi.moderateComment(
          app.currentSpace.slug,
          moderateTarget.id,
          moderateAction,
        );
        toast.success(moderateAction === "approved" ? "Comment approved" : "Comment rejected");
      }
      showModerateDialog = false;
      moderateTarget = null;
      bulkTargets = [];
      selectedIds = new Set();
      retryLoad();
    } catch {
      moderationError = bulkTargets.length
        ? "Could not update the selected comments. Try again."
        : "Could not update this comment. Try again.";
    } finally {
      moderating = false;
    }
  }

  function approveComment(comment: ModerationComment) {
    moderationError = "";
    bulkTargets = [];
    moderateTarget = comment;
    moderateAction = "approved";
    showModerateDialog = true;
  }

  function rejectComment(comment: ModerationComment) {
    moderationError = "";
    bulkTargets = [];
    moderateTarget = comment;
    moderateAction = "rejected";
    showModerateDialog = true;
  }

  function formatDate(dateStr: string): string {
    return regionalFormatDateTime(dateStr);
  }

  function getEntryMeta(comment: ModerationComment): {
    entryId: string;
    collection: string;
    collectionLabel: string;
    entrySlug: string;
    entryTitle: string;
  } {
    return {
      entryId: comment.entry_id ?? "",
      collection: comment.collection ?? "",
      collectionLabel: comment.collection_label ?? "",
      entrySlug: comment.entry_slug ?? "",
      entryTitle: comment.entry_title ?? "Unknown entry",
    };
  }

  function statusBadgeVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "approved":
        return "default";
      case "rejected":
        return "destructive";
      default:
        return "secondary";
    }
  }

  function parentComment(comment: ModerationComment): { author_name: string; body: string } | null {
    if (!comment.parent_id) return null;
    return (
      findCommentById(allComments, comment.parent_id) ??
      (comment.parent_author_name
        ? {
            author_name: comment.parent_author_name,
            body: comment.parent_body ?? "",
          }
        : null)
    );
  }

  function findCommentById(comments: ModerationComment[], id: string): ModerationComment | null {
    for (const comment of comments) {
      if (comment.id === id) return comment;
      if (comment.replies?.length) {
        const match = findCommentById(comment.replies, id);
        if (match) return match;
      }
    }
    return null;
  }
</script>

<div class="space-y-4">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Comments</h1>
    </div>
  </div>

  <div class="space-y-4">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex min-w-0 items-center gap-3">
        {#if canModerate}
          <input
            type="checkbox"
            aria-label="Select all comments on this page"
            title="Select all comments on this page"
            checked={allSelected}
            indeterminate={selectedIds.size > 0 && !allSelected}
            disabled={loading || moderating || pageComments.length === 0}
            onchange={() => {
              selectedIds = allSelected
                ? new Set()
                : new Set(pageComments.map((comment) => comment.id));
            }}
          />
        {/if}
        <Tabs.Root
          value={activeTab}
          onValueChange={(v) => {
            activeTab = v;
            page = 1;
          }}
          class="min-w-0 overflow-x-auto"
        >
          <Tabs.List>
            <Tabs.Trigger value="pending">
              Pending
              {#if counts.pending > 0}
                <Badge variant="secondary" class="ml-1.5 text-[10px]">
                  {counts.pending}
                </Badge>
              {/if}
            </Tabs.Trigger>
            <Tabs.Trigger value="approved">Approved</Tabs.Trigger>
            <Tabs.Trigger value="rejected">Rejected</Tabs.Trigger>
            <Tabs.Trigger value="all">All</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
      </div>
      <div class="relative w-full sm:w-64">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          aria-label="Search comments"
          placeholder="Search comments..."
          value={search}
          oninput={(event) => {
            search = event.currentTarget.value;
            page = 1;
          }}
          class="pl-9 pr-9"
        />
        {#if loading}
          <Loader2
            class="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-muted-foreground"
          />
        {/if}
      </div>
    </div>

    <div class="sr-only" role="status" aria-live="polite">
      {#if loading}Updating comments…{/if}
    </div>
    {#if canModerate && selectedIds.size > 0 && !loadError}
      <div
        class="flex flex-wrap items-center gap-3 text-sm"
        role="group"
        aria-label="Selected comments"
      >
        <span>{selectedIds.size} selected</span>
        {#if selectedApprovals.length > 0}<Button
            size="sm"
            variant="outline"
            disabled={loading || moderating}
            onclick={() => openBulkModeration("approved")}
          >
            Approve selected ({selectedApprovals.length})
          </Button>{/if}
        {#if selectedRejections.length > 0}<Button
            size="sm"
            variant="outline"
            disabled={loading || moderating}
            onclick={() => openBulkModeration("rejected")}
          >
            Reject selected ({selectedRejections.length})
          </Button>{/if}
        <Button
          size="sm"
          variant="ghost"
          disabled={moderating}
          onclick={() => {
            selectedIds = new Set();
          }}
        >
          Clear selection
        </Button>
      </div>
    {/if}
    {#if loadError}
      <Card.Root>
        <Card.Content class="flex flex-col items-center justify-center gap-3 py-12 text-center">
          <p class="text-sm font-medium" role="alert">Comments could not be loaded.</p>
          <Button variant="outline" onclick={retryLoad}>Retry</Button>
        </Card.Content>
      </Card.Root>
    {:else if loading && allComments.length === 0}
      <div class="flex items-center justify-center py-16" aria-label="Loading comments">
        <Loader2 class="size-6 animate-spin text-muted-foreground" />
      </div>
    {:else}
      {#if displayedComments.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-16">
            <MessageSquare class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No comments</h2>
            <p class="text-sm text-muted-foreground">
              {#if search.trim()}
                No comments match your search.
              {:else if activeTab === "pending"}
                No comments awaiting moderation.
              {:else if activeTab === "approved"}
                No approved comments.
              {:else if activeTab === "rejected"}
                No rejected comments.
              {:else}
                Comments will appear here when visitors leave them.
              {/if}
            </p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each displayedComments as comment (comment.id)}
            {@const meta = getEntryMeta(comment)}
            {@const parent = parentComment(comment)}
            <Card.Root size="sm">
              <Card.Content>
                <div class="flex items-start gap-3 sm:gap-4">
                  {#if canModerate}
                    <input
                      type="checkbox"
                      class="mt-1 shrink-0"
                      aria-label={`Select comment by ${comment.author_name}`}
                      checked={selectedIds.has(comment.id)}
                      disabled={loading || moderating}
                      onchange={() => toggleSelection(comment.id)}
                    />
                  {/if}
                  <!-- Author avatar -->
                  <div
                    class="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted"
                  >
                    <User class="size-5 text-muted-foreground" />
                  </div>

                  <div class="min-w-0 flex-1">
                    <!-- Header -->
                    <div class="flex items-start justify-between gap-2">
                      <div class="min-w-0">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="min-w-0 break-words font-semibold">
                            {comment.author_name}
                          </span>
                          <Badge variant={statusBadgeVariant(comment.status)}>
                            {comment.status}
                          </Badge>
                        </div>
                        <div
                          class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground"
                        >
                          <span class="inline-flex min-w-0 max-w-full items-center gap-1.5">
                            <Mail class="size-3 shrink-0" />
                            <span class="min-w-0 break-all">{comment.author_email}</span>
                          </span>
                          <span class="inline-flex items-center gap-1.5">
                            <Clock class="size-3 shrink-0" />
                            <span>{formatDate(comment.created_at)}</span>
                          </span>
                        </div>
                      </div>

                      {@render moderationActions(comment)}
                    </div>

                    <!-- Body -->
                    {#if parent}
                      <div
                        class="mt-2 break-words rounded-md border bg-muted/30 px-3 py-2 text-xs text-muted-foreground"
                      >
                        Replying to {parent.author_name}: {parent.body}
                      </div>
                    {/if}
                    <p class="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed">
                      {comment.body}
                    </p>

                    <!-- Entry link -->
                    {#if meta.collection}
                      <button
                        class="mt-2 flex max-w-full items-center gap-1 text-left text-xs text-muted-foreground hover:text-foreground"
                        onclick={() => navigate(`/content/${meta.collection}/${meta.entryId}`)}
                      >
                        <ExternalLink class="size-3" />
                        <span>
                          {meta.collectionLabel} / {meta.entryTitle}
                        </span>
                      </button>
                    {/if}

                    <!-- Replies -->
                    {#if activeTab === "all" && comment.replies && comment.replies.length > 0}
                      {@render renderReplies(comment.replies, 1)}
                    {/if}
                  </div>
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    {/if}
    {#if !loadError && (!loading || pageComments.length > 0)}
      <div
        class="flex flex-wrap items-center justify-between gap-3 text-sm"
        role="group"
        aria-label="Comment pagination"
      >
        <p class="text-muted-foreground" role="status" aria-live="polite">
          {#if total > limit}{(page - 1) * limit + 1}–{Math.min(page * limit, total)} of {total} comments{:else}{total}
            {total === 1 ? "comment" : "comments"}{/if}
        </p>
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex items-center gap-2">
            <label for="comments-per-page" class="text-xs text-muted-foreground">Per page</label>
            <Select.Root
              type="single"
              value={String(limit)}
              onValueChange={(value) => {
                if (value) {
                  limit = Number(value);
                  page = 1;
                }
              }}
            >
              <Select.Trigger
                id="comments-per-page"
                aria-label="Comments per page"
                class="h-8 w-20 text-xs"
              >
                {limit}
              </Select.Trigger>
              <Select.Content>
                {#each [20, 40, 80] as size}<Select.Item value={String(size)}>
                    {size}
                  </Select.Item>{/each}
              </Select.Content>
            </Select.Root>
          </div>
          {#if totalPages > 1}
            <div class="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={page <= 1 || loading || moderating}
                onclick={() => page--}
              >
                <ChevronLeft class="size-4" />Previous
              </Button>
              <span class="text-xs text-muted-foreground">{page} / {totalPages}</span>
              <Button
                variant="outline"
                size="sm"
                disabled={page >= totalPages || loading || moderating}
                onclick={() => page++}
              >
                Next<ChevronRight class="size-4" />
              </Button>
            </div>
          {/if}
        </div>
      </div>
    {/if}
  </div>
</div>

<!-- Moderate confirmation -->
<AlertDialog.Root
  open={showModerateDialog}
  onOpenChange={(open) => {
    if (!moderating) showModerateDialog = open;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
      {moderateAction === "approved" ? "Approve" : "Reject"}
      {bulkTargets.length
      ? `${bulkTargets.length} selected ${bulkTargets.length === 1 ? "comment" : "comments"}`
      : "comment"}
      </AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          {#if bulkTargets.length}
            {bulkTargets.length} selected {bulkTargets.length === 1
              ? "comment will"
              : "comments will"}
            {moderateAction === "approved"
              ? "become publicly visible"
              : "be hidden from public view"}.
          {:else if moderateAction === "approved"}
            This comment by {moderateTarget?.author_name} will become publicly visible.
          {:else}
            This comment by {moderateTarget?.author_name} will be hidden from public view.
          {/if}
        </AlertDialog.Description>
      {#if moderationError}<p class="text-sm text-destructive" role="alert">{moderationError}</p>{/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={moderating}>Cancel</AlertDialog.Cancel>
      <Button
        variant={moderateAction === "rejected" ? "destructive" : "default"}
        onclick={handleModerate}
        disabled={moderating}
      >
        {moderating ? "Processing..." : moderateAction === "approved" ? "Approve" : "Reject"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

{#snippet renderReplies(replies: ModerationComment[], depth: number)}
  <div class="mt-3 space-y-3 border-l-2 pl-3">
    {#each replies as reply (reply.id)}
      <div class="min-w-0 text-sm">
        <div class="flex items-start justify-between gap-2">
          <div class="flex min-w-0 items-start gap-2">
            {#if canModerate}<input
                type="checkbox"
                class="mt-1 shrink-0"
                aria-label={`Select comment by ${reply.author_name}`}
                checked={selectedIds.has(reply.id)}
                disabled={loading || moderating}
                onchange={() => toggleSelection(reply.id)}
              />{/if}
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <span class="min-w-0 break-words font-medium">{reply.author_name}</span>
                <Badge variant={statusBadgeVariant(reply.status)} class="text-[10px]">
                  {reply.status}
                </Badge>
                <span class="text-xs text-muted-foreground">{formatDate(reply.created_at)}</span>
              </div>
            </div>
          </div>
          {@render moderationActions(reply)}
        </div>
        <p class="mt-1 whitespace-pre-wrap break-words text-muted-foreground">{reply.body}</p>
        {#if reply.replies?.length}{@render renderReplies(reply.replies, depth + 1)}{/if}
      </div>
    {/each}
  </div>
{/snippet}

{#snippet moderationActions(comment: ModerationComment)}
  {#if canModerate}
    <div class="flex shrink-0 gap-1">
      {#if comment.status !== "approved"}
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props })}
              <Button
                {...props}
                variant="ghost"
                size="icon-sm"
                aria-label={`Approve comment by ${comment.author_name}`}
                onclick={() => approveComment(comment)}
                disabled={loading || moderating}
              >
                <CheckCircle class="size-4" />
              </Button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content>Approve</Tooltip.Content>
        </Tooltip.Root>
      {/if}
      {#if comment.status !== "rejected"}
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props })}
              <Button
                {...props}
                variant="ghost"
                size="icon-sm"
                aria-label={`Reject comment by ${comment.author_name}`}
                onclick={() => rejectComment(comment)}
                disabled={loading || moderating}
              >
                <XCircle class="size-4" />
              </Button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content>Reject</Tooltip.Content>
        </Tooltip.Root>
      {/if}
    </div>
  {/if}
{/snippet}
