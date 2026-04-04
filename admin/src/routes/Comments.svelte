<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type Comment,
  } from "$lib/api/communications";
  import { contentApi, type Entry } from "$lib/api/content";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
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
  let allComments = $state<Comment[]>([]);
  let search = $state("");

  // Delete / moderate
  let moderateTarget = $state<Comment | null>(null);
  let moderateAction = $state<"approved" | "rejected">("approved");
  let showModerateDialog = $state(false);
  let moderating = $state(false);

  // We need to load comments across all collections and entries
  // The API is scoped per collection/entry, so we gather from all collections
  let loadError = $state(false);

  $effect(() => {
    if (app.currentSpace) loadAllComments();
  });

  async function loadAllComments() {
    loading = true;
    loadError = false;
    try {
      const comments: Comment[] = [];
      // Load comments from all collections — fetch entries per collection then comments per entry
      for (const col of app.collections) {
        try {
          const entriesRes = await contentApi.list(
            app.currentSpace!.slug,
            col.name,
            { limit: 100 },
          );
          for (const entry of entriesRes.entries ?? []) {
            try {
              const res = await communicationsApi.listComments(
                app.currentSpace!.slug,
                col.name,
                entry.slug || entry.id,
              );
              const entryComments = (res.comments ?? []).map((c) => ({
                ...c,
                _collection: col.name,
                _collectionLabel: col.label,
                _entrySlug: entry.slug || entry.id,
                _entryTitle:
                  (entry.data?.title as string) ||
                  (entry.data?.name as string) ||
                  entry.slug,
              }));
              comments.push(...(entryComments as Comment[]));
            } catch {
              // Some entries might not have comments enabled
            }
          }
        } catch {
          // Collection might not have entries
        }
      }
      allComments = comments;
    } catch {
      loadError = true;
      toast.error("Failed to load comments");
    } finally {
      loading = false;
    }
  }

  let pendingComments = $derived(
    allComments.filter((c) => c.status === "pending"),
  );

  let approvedComments = $derived(
    allComments.filter((c) => c.status === "approved"),
  );

  let rejectedComments = $derived(
    allComments.filter((c) => c.status === "rejected"),
  );

  let displayedComments = $derived.by(() => {
    let list: Comment[];
    switch (activeTab) {
      case "pending":
        list = pendingComments;
        break;
      case "approved":
        list = approvedComments;
        break;
      case "rejected":
        list = rejectedComments;
        break;
      default:
        list = allComments;
    }
    if (search) {
      const q = search.toLowerCase();
      list = list.filter(
        (c) =>
          c.author_name.toLowerCase().includes(q) ||
          c.author_email.toLowerCase().includes(q) ||
          c.body.toLowerCase().includes(q),
      );
    }
    return list;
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
      await loadAllComments();
    } catch {
      toast.error("Failed to moderate comment");
    } finally {
      moderating = false;
    }
  }

  function approveComment(comment: Comment) {
    moderateTarget = comment;
    moderateAction = "approved";
    showModerateDialog = true;
  }

  function rejectComment(comment: Comment) {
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

  function getEntryMeta(comment: Comment): {
    collection: string;
    collectionLabel: string;
    entrySlug: string;
    entryTitle: string;
  } {
    const c = comment as Comment & {
      _collection?: string;
      _collectionLabel?: string;
      _entrySlug?: string;
      _entryTitle?: string;
    };
    return {
      collection: c._collection ?? "",
      collectionLabel: c._collectionLabel ?? "",
      entrySlug: c._entrySlug ?? "",
      entryTitle: c._entryTitle ?? "Unknown entry",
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
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Comments</h1>
      <p class="text-sm text-muted-foreground">
        Review and moderate comments across all content
      </p>
    </div>
    {#if pendingComments.length > 0}
      <Badge variant="secondary" class="text-sm">
        {pendingComments.length} pending
      </Badge>
    {/if}
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="space-y-4">
      <div class="flex items-center gap-4">
        <Tabs.Root
          value={activeTab}
          onValueChange={(v) => (activeTab = v)}
          class="flex-1"
        >
          <Tabs.List>
            <Tabs.Trigger value="pending">
              Pending
              {#if pendingComments.length > 0}
                <Badge variant="secondary" class="ml-1.5 text-[10px]">
                  {pendingComments.length}
                </Badge>
              {/if}
            </Tabs.Trigger>
            <Tabs.Trigger value="approved">Approved</Tabs.Trigger>
            <Tabs.Trigger value="rejected">Rejected</Tabs.Trigger>
            <Tabs.Trigger value="all">All</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
        <div class="relative w-64">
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
                          <Button
                            variant="ghost"
                            size="sm"
                            class="size-8 p-0 text-green-600 hover:text-green-700"
                            onclick={() => approveComment(comment)}
                            title="Approve"
                          >
                            <CheckCircle class="size-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            class="size-8 p-0 text-destructive hover:text-destructive"
                            onclick={() => rejectComment(comment)}
                            title="Reject"
                          >
                            <XCircle class="size-4" />
                          </Button>
                        {:else if comment.status === "approved"}
                          <Button
                            variant="ghost"
                            size="sm"
                            class="size-8 p-0 text-destructive hover:text-destructive"
                            onclick={() => rejectComment(comment)}
                            title="Reject"
                          >
                            <XCircle class="size-4" />
                          </Button>
                        {:else}
                          <Button
                            variant="ghost"
                            size="sm"
                            class="size-8 p-0 text-green-600 hover:text-green-700"
                            onclick={() => approveComment(comment)}
                            title="Approve"
                          >
                            <CheckCircle class="size-4" />
                          </Button>
                        {/if}
                      </div>
                    </div>

                    <!-- Body -->
                    <p class="mt-2 text-sm leading-relaxed">{comment.body}</p>

                    <!-- Entry link -->
                    {#if meta.collection}
                      <button
                        class="mt-2 flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                        onclick={() =>
                          navigate(
                            `/content/${meta.collection}/${meta.entrySlug}`,
                          )}
                      >
                        <ExternalLink class="size-3" />
                        <span>
                          {meta.collectionLabel} / {meta.entryTitle}
                        </span>
                      </button>
                    {/if}

                    <!-- Replies -->
                    {#if comment.replies && comment.replies.length > 0}
                      <div class="mt-3 space-y-2 border-l-2 pl-4">
                        {#each comment.replies as reply}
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
                          </div>
                        {/each}
                      </div>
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
        class={moderateAction === "rejected"
          ? "bg-destructive text-destructive-foreground hover:bg-destructive/90"
          : ""}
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
