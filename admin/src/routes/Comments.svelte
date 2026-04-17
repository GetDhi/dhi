<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type ModerationComment,
  } from "$lib/api/communications";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import {
    Loader2,
    MessageSquare,
    CheckCircle,
    XCircle,
    Trash2,
    Clock,
    Search,
    Mail,
    User,
    ExternalLink,
  } from "@lucide/svelte";
  import { navigate } from "$lib/router";

  let activeTab = $state("pending");
  let loading = $state(true);
  let allComments = $state<ModerationComment[]>([]);
  let search = $state("");

  // Delete / moderate
  let moderateTarget = $state<ModerationComment | null>(null);
  let moderateAction = $state<"approved" | "rejected">("approved");
  let showModerateDialog = $state(false);
  let moderating = $state(false);

  let loadError = $state(false);
  let lastLoadedKey = $state("");
  let loadTimer: ReturnType<typeof setTimeout> | undefined;
  let activeLoadToken = 0;

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug) {
      if (loadTimer) {
        clearTimeout(loadTimer);
        loadTimer = undefined;
      }
      activeLoadToken += 1;
      lastLoadedKey = "";
      allComments = [];
      loadError = false;
      loading = false;
      return;
    }
    const nextKey = `${spaceSlug}:${search}`;
    if (lastLoadedKey === nextKey && !loadError) return;
    if (loadTimer) {
      clearTimeout(loadTimer);
    }
    const requestToken = ++activeLoadToken;
    loading = true;
    loadError = false;
    loadTimer = setTimeout(() => {
      untrack(() => {
        void loadAllComments(nextKey, requestToken, spaceSlug, search);
      });
    }, 200);
    return () => {
      if (loadTimer) {
        clearTimeout(loadTimer);
        loadTimer = undefined;
      }
    };
  });

  async function loadAllComments(
    requestKey: string,
    requestToken: number,
    spaceSlug: string,
    searchValue: string,
  ) {
    if (!spaceSlug) {
      if (activeLoadToken === requestToken) {
        loading = false;
      }
      return;
    }
    try {
      const res = await Promise.race([
        communicationsApi.listModerationComments(spaceSlug, { search: searchValue }),
        new Promise<never>((_, reject) => {
          setTimeout(() => reject(new Error("Comments request timed out")), 10000);
        }),
      ]);
      if (activeLoadToken !== requestToken) return;
      allComments = res.comments ?? [];
      lastLoadedKey = requestKey;
      loadError = false;
    } catch {
      if (activeLoadToken !== requestToken) return;
      loadError = true;
      lastLoadedKey = "";
      allComments = [];
      toast.error("Failed to load comments");
    } finally {
      if (activeLoadToken === requestToken) {
        loading = false;
      }
    }
  }

  function retryLoad() {
    lastLoadedKey = "";
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug) {
      loading = false;
      loadError = true;
      return;
    }
    const requestKey = `${spaceSlug}:${search}`;
    const requestToken = ++activeLoadToken;
    loading = true;
    loadError = false;
    if (loadTimer) {
      clearTimeout(loadTimer);
    }
    loadTimer = setTimeout(() => {
      untrack(() => {
        void loadAllComments(requestKey, requestToken, spaceSlug, search);
      });
    }, 0);
  }

  let pendingComments = $derived(countCommentsByStatus(allComments, "pending"));
  let approvedComments = $derived(countCommentsByStatus(allComments, "approved"));
  let rejectedComments = $derived(countCommentsByStatus(allComments, "rejected"));
  let displayedComments = $derived.by(() => {
    if (activeTab === "all") return allComments;
    return flattenCommentsByStatus(
      allComments,
      activeTab as "pending" | "approved" | "rejected",
    );
  });

  async function handleModerate() {
    if (!app.currentSpace || !moderateTarget) return;
    moderating = true;
    try {
      await communicationsApi.moderateComment(
        app.currentSpace.slug,
        moderateTarget.id,
        moderateAction,
      );
      toast.success(
        moderateAction === "approved"
          ? "Comment approved"
          : "Comment rejected",
      );
      showModerateDialog = false;
      moderateTarget = null;
      retryLoad();
    } catch {
      toast.error("Failed to moderate comment");
    } finally {
      moderating = false;
    }
  }

  function approveComment(comment: ModerationComment) {
    moderateTarget = comment;
    moderateAction = "approved";
    showModerateDialog = true;
  }

  function rejectComment(comment: ModerationComment) {
    moderateTarget = comment;
    moderateAction = "rejected";
    showModerateDialog = true;
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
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

  function statusBadgeVariant(
    status: string,
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "approved":
        return "default";
      case "rejected":
        return "destructive";
      default:
        return "secondary";
    }
  }

  function countCommentsByStatus(
    comments: ModerationComment[],
    status: "pending" | "approved" | "rejected",
  ): number {
    let count = 0;
    const walk = (items: ModerationComment[]) => {
      for (const item of items) {
        if (item.status === status) count += 1;
        if (item.replies?.length) walk(item.replies);
      }
    };
    walk(comments);
    return count;
  }

  function flattenCommentsByStatus(
    comments: ModerationComment[],
    status: "pending" | "approved" | "rejected",
  ): ModerationComment[] {
    const flattened: ModerationComment[] = [];
    const walk = (items: ModerationComment[]) => {
      for (const item of items) {
        if (item.status === status) {
          flattened.push({
            ...item,
            replies: [],
          });
        }
        if (item.replies?.length) walk(item.replies);
      }
    };
    walk(comments);
    return flattened;
  }

  function parentComment(comment: ModerationComment): ModerationComment | null {
    if (!comment.parent_id) return null;
    return findCommentById(allComments, comment.parent_id);
  }

  function findCommentById(
    comments: ModerationComment[],
    id: string,
  ): ModerationComment | null {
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

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Comments</h1>
      <p class="text-sm text-muted-foreground">
        Review and moderate comments across all content
      </p>
    </div>
    {#if pendingComments > 0}
      <Badge variant="secondary" class="text-sm">
        {pendingComments} pending
      </Badge>
    {/if}
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if loadError}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center gap-3 py-16 text-center">
        <p class="text-sm font-medium">Comments could not be loaded</p>
        <p class="max-w-md text-sm text-muted-foreground">
          The moderation feed failed to load for this space. Retry once the API is available.
        </p>
        <Button
          variant="outline"
          onclick={retryLoad}
        >
          Retry
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="space-y-4">
      <div class="admin-sticky-surface flex flex-col gap-3 px-3 py-3 sm:px-4 lg:flex-row lg:items-center lg:gap-4">
        <Tabs.Root
          value={activeTab}
          onValueChange={(v) => (activeTab = v)}
          class="flex-1"
        >
          <Tabs.List>
            <Tabs.Trigger value="pending">
              Pending
              {#if pendingComments > 0}
                <Badge variant="secondary" class="ml-1.5 text-[10px]">
                  {pendingComments}
                </Badge>
              {/if}
            </Tabs.Trigger>
            <Tabs.Trigger value="approved">Approved</Tabs.Trigger>
            <Tabs.Trigger value="rejected">Rejected</Tabs.Trigger>
            <Tabs.Trigger value="all">All</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
        <div class="relative w-full lg:w-64">
          <Search
            class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            placeholder="Search comments..."
            bind:value={search}
            class="pl-9"
          />
        </div>
      </div>

      {#if displayedComments.length === 0}
        <Card.Root>
          <Card.Content
            class="flex flex-col items-center justify-center py-16"
          >
            <MessageSquare class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No comments</h2>
            <p class="text-sm text-muted-foreground">
              {#if activeTab === "pending"}
                No comments awaiting moderation.
              {:else if search}
                No comments match your search.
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
            {@const parent = activeTab === "all" ? null : parentComment(comment)}
            <Card.Root>
              <Card.Content class="pt-6">
                <div class="flex items-start gap-4">
                  <!-- Author avatar -->
                  <div
                    class="flex size-10 shrink-0 items-center justify-center rounded-full bg-muted"
                  >
                    <User class="size-5 text-muted-foreground" />
                  </div>

                  <div class="min-w-0 flex-1">
                    <!-- Header -->
                    <div class="flex items-start justify-between gap-2">
                      <div>
                        <div class="flex items-center gap-2">
                          <span class="font-semibold">
                            {comment.author_name}
                          </span>
                          <Badge variant={statusBadgeVariant(comment.status)}>
                            {comment.status}
                          </Badge>
                        </div>
                        <div
                          class="flex items-center gap-2 text-xs text-muted-foreground"
                        >
                          <Mail class="size-3" />
                          <span>{comment.author_email}</span>
                          <span>·</span>
                          <Clock class="size-3" />
                          <span>{formatDate(comment.created_at)}</span>
                        </div>
                      </div>

                      <!-- Actions -->
                      <div class="flex shrink-0 gap-1">
                        {#if comment.status === "pending"}
                          <Tooltip.Root>
                            <Tooltip.Trigger>
                              {#snippet child({ props })}
                                <Button
                                  {...props}
                                  variant="ghost"
                                  size="sm"
                                  class="size-8 p-0 text-green-600 hover:text-green-700"
                                  onclick={() => approveComment(comment)}
                                >
                                  <CheckCircle class="size-4" />
                                </Button>
                              {/snippet}
                            </Tooltip.Trigger>
                            <Tooltip.Content>Approve</Tooltip.Content>
                          </Tooltip.Root>
                          <Tooltip.Root>
                            <Tooltip.Trigger>
                              {#snippet child({ props })}
                                <Button
                                  {...props}
                                  variant="ghost"
                                  size="sm"
                                  class="size-8 p-0 text-destructive hover:text-destructive"
                                  onclick={() => rejectComment(comment)}
                                >
                                  <XCircle class="size-4" />
                                </Button>
                              {/snippet}
                            </Tooltip.Trigger>
                            <Tooltip.Content>Reject</Tooltip.Content>
                          </Tooltip.Root>
                        {:else if comment.status === "approved"}
                          <Tooltip.Root>
                            <Tooltip.Trigger>
                              {#snippet child({ props })}
                                <Button
                                  {...props}
                                  variant="ghost"
                                  size="sm"
                                  class="size-8 p-0 text-destructive hover:text-destructive"
                                  onclick={() => rejectComment(comment)}
                                >
                                  <XCircle class="size-4" />
                                </Button>
                              {/snippet}
                            </Tooltip.Trigger>
                            <Tooltip.Content>Reject</Tooltip.Content>
                          </Tooltip.Root>
                        {:else}
                          <Tooltip.Root>
                            <Tooltip.Trigger>
                              {#snippet child({ props })}
                                <Button
                                  {...props}
                                  variant="ghost"
                                  size="sm"
                                  class="size-8 p-0 text-green-600 hover:text-green-700"
                                  onclick={() => approveComment(comment)}
                                >
                                  <CheckCircle class="size-4" />
                                </Button>
                              {/snippet}
                            </Tooltip.Trigger>
                            <Tooltip.Content>Approve</Tooltip.Content>
                          </Tooltip.Root>
                        {/if}
                      </div>
                    </div>

                    <!-- Body -->
                    {#if parent}
                      <div class="mt-2 rounded-md border bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
                        Replying to {parent.author_name}: {parent.body}
                      </div>
                    {/if}
                    <p class="mt-2 text-sm leading-relaxed">{comment.body}</p>

                    <!-- Entry link -->
                    {#if meta.collection}
                      <button
                        class="mt-2 flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                        onclick={() =>
                          navigate(
                            `/content/${meta.collection}/${meta.entryId}`,
                          )}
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
    </div>
  {/if}
</div>

<!-- Moderate confirmation -->
<AlertDialog.Root bind:open={showModerateDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
        {moderateAction === "approved" ? "Approve" : "Reject"} comment
      </AlertDialog.Title>
      <AlertDialog.Description>
        {#if moderateAction === "approved"}
          This comment by {moderateTarget?.author_name} will become publicly
          visible.
        {:else}
          This comment by {moderateTarget?.author_name} will be hidden from
          public view.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant={moderateAction === "rejected" ? "destructive" : "default"}
        onclick={handleModerate}
        disabled={moderating}
      >
        {moderating
          ? "Processing..."
          : moderateAction === "approved"
            ? "Approve"
            : "Reject"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

{#snippet renderReplies(replies: ModerationComment[], depth: number)}
  <div class="mt-3 space-y-2 border-l-2 pl-4">
    {#each replies as reply (reply.id)}
      <div class="text-sm">
        <div class="flex items-center gap-2">
          <span class="font-medium">
            {reply.author_name}
          </span>
          <Badge
            variant={statusBadgeVariant(reply.status)}
            class="text-[10px]"
          >
            {reply.status}
          </Badge>
          <span class="text-xs text-muted-foreground">
            {formatDate(reply.created_at)}
          </span>
        </div>
        <p class="mt-1 text-muted-foreground">
          {reply.body}
        </p>
        {#if reply.replies && reply.replies.length > 0}
          {@render renderReplies(reply.replies, depth + 1)}
        {/if}
      </div>
    {/each}
  </div>
{/snippet}
