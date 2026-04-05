<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import * as Card from "$lib/components/ui/card";
  import { Button } from "$lib/components/ui/button";
  import {
    FileText,
    Image,
    Users,
    Plus,
    ArrowRight,
    Activity,
    Pencil,
    Trash2,
    Globe,
    Upload,
    LogIn,
  } from "@lucide/svelte";
  import { Badge } from "$lib/components/ui/badge";
  let collectionCount = $derived(app.collections.length);

  // --- Live activity feed (prototype) ---
  interface ActivityEvent {
    id: string;
    action: "created" | "updated" | "deleted" | "published" | "uploaded" | "login";
    user: string;
    target: string;
    targetType: string;
    timestamp: string;
  }

  const activityFeed: ActivityEvent[] = [
    { id: "a1", action: "published", user: "John D.", target: "Getting Started Guide", targetType: "posts", timestamp: new Date(Date.now() - 300000).toISOString() },
    { id: "a2", action: "uploaded", user: "John D.", target: "hero-image.jpg", targetType: "assets", timestamp: new Date(Date.now() - 600000).toISOString() },
    { id: "a3", action: "created", user: "Jane C.", target: "Summer Menu Update", targetType: "posts", timestamp: new Date(Date.now() - 1200000).toISOString() },
    { id: "a4", action: "updated", user: "John D.", target: "About Page", targetType: "pages", timestamp: new Date(Date.now() - 1800000).toISOString() },
    { id: "a5", action: "login", user: "Jane C.", target: "", targetType: "", timestamp: new Date(Date.now() - 2400000).toISOString() },
    { id: "a6", action: "deleted", user: "John D.", target: "Old Draft", targetType: "posts", timestamp: new Date(Date.now() - 3600000).toISOString() },
    { id: "a7", action: "created", user: "John D.", target: "Newsletter #5", targetType: "newsletters", timestamp: new Date(Date.now() - 7200000).toISOString() },
    { id: "a8", action: "updated", user: "Jane C.", target: "Contact Form Settings", targetType: "settings", timestamp: new Date(Date.now() - 10800000).toISOString() },
  ];

  function activityIcon(action: string) {
    switch (action) {
      case "created": return Plus;
      case "updated": return Pencil;
      case "deleted": return Trash2;
      case "published": return Globe;
      case "uploaded": return Upload;
      case "login": return LogIn;
      default: return Activity;
    }
  }

  function activityColor(action: string): string {
    switch (action) {
      case "created": return "text-green-600";
      case "updated": return "text-blue-600";
      case "deleted": return "text-red-500";
      case "published": return "text-purple-600";
      case "uploaded": return "text-amber-600";
      case "login": return "text-muted-foreground";
      default: return "text-muted-foreground";
    }
  }

  function timeAgo(iso: string): string {
    const diff = Date.now() - new Date(iso).getTime();
    const minutes = Math.floor(diff / 60000);
    if (minutes < 1) return "just now";
    if (minutes < 60) return `${minutes}m ago`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.floor(hours / 24)}d ago`;
  }
</script>

<div class="space-y-8">
  <!-- Page header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Dashboard</h1>
      <p class="text-sm text-muted-foreground">
        {#if app.currentSpace}
          {app.currentSpace.name}
        {:else}
          Select a space to get started
        {/if}
      </p>
    </div>
    {#if app.currentSpace}
      <Button onclick={() => navigate(`/settings`)}>
        Space settings
      </Button>
    {/if}
  </div>

  {#if !app.currentSpace}
    <!-- No space selected -->
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-12">
        <p class="mb-4 text-muted-foreground">
          No space selected. Create one to start managing content.
        </p>
        <Button onclick={() => navigate("/spaces/new")}>
          <Plus class="mr-2 size-4" />
          Create space
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <!-- Stats cards -->
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <Card.Root>
        <Card.Header class="flex flex-row items-center justify-between pb-2">
          <Card.Title class="text-sm font-medium">Collections</Card.Title>
          <FileText class="size-4 text-muted-foreground" />
        </Card.Header>
        <Card.Content>
          <div class="text-2xl font-bold">{collectionCount}</div>
          <p class="text-xs text-muted-foreground">Content types defined</p>
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header class="flex flex-row items-center justify-between pb-2">
          <Card.Title class="text-sm font-medium">Media</Card.Title>
          <Image class="size-4 text-muted-foreground" />
        </Card.Header>
        <Card.Content>
          <div class="text-2xl font-bold">—</div>
          <p class="text-xs text-muted-foreground">Files uploaded</p>
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header class="flex flex-row items-center justify-between pb-2">
          <Card.Title class="text-sm font-medium">Members</Card.Title>
          <Users class="size-4 text-muted-foreground" />
        </Card.Header>
        <Card.Content>
          <div class="text-2xl font-bold">—</div>
          <p class="text-xs text-muted-foreground">Team members</p>
        </Card.Content>
      </Card.Root>
    </div>

    <!-- Collections quick access -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold">Collections</h2>
        <Button
          variant="ghost"
          size="sm"
          data-tour="collections"
          onclick={() => navigate("/settings/collections")}
        >
          Manage
          <ArrowRight class="ml-1 size-4" />
        </Button>
      </div>

      {#if app.collectionsLoading}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each [1, 2, 3] as _}
            <Card.Root>
              <Card.Content class="py-6">
                <div class="h-5 w-24 animate-pulse rounded bg-muted"></div>
                <div class="mt-2 h-4 w-16 animate-pulse rounded bg-muted"></div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {:else if app.collections.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-8">
            <FileText class="mb-3 size-8 text-muted-foreground" />
            <p class="mb-1 font-medium">No collections yet</p>
            <p class="mb-4 text-sm text-muted-foreground">
              Create your first collection to start adding content.
            </p>
            <Button variant="outline" onclick={() => navigate("/settings/collections/new")}>
              <Plus class="mr-2 size-4" />
              New collection
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each app.collections as collection}
            <button
              class="text-left"
              onclick={() => navigate(`/content/${collection.name}`)}
            >
              <Card.Root class="transition-colors hover:bg-muted/50">
                <Card.Content class="py-6">
                  <div class="flex items-center gap-3">
                    <div
                      class="flex size-8 items-center justify-center rounded-md bg-primary/10"
                    >
                      <FileText class="size-4 text-primary" />
                    </div>
                    <div>
                      <p class="font-medium">
                        {collection.label || collection.name}
                      </p>
                      <p class="text-xs text-muted-foreground">
                        {collection.name}
                      </p>
                    </div>
                  </div>
                </Card.Content>
              </Card.Root>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <!-- Live activity feed -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold">Recent Activity</h2>
        <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <div class="size-2 animate-pulse rounded-full bg-green-500"></div>
          Live
        </div>
      </div>

      <Card.Root>
        <Card.Content class="p-0">
          <div class="divide-y">
            {#each activityFeed as event (event.id)}
              {@const Icon = activityIcon(event.action)}
              <div class="flex items-center gap-3 px-4 py-3">
                <div class="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted">
                  <Icon class="size-3.5 {activityColor(event.action)}" />
                </div>
                <div class="min-w-0 flex-1">
                  <p class="text-sm">
                    <span class="font-medium">{event.user}</span>
                    {" "}
                    <span class="text-muted-foreground">{event.action}</span>
                    {#if event.target}
                      {" "}
                      <span class="font-medium">{event.target}</span>
                    {/if}
                  </p>
                  {#if event.targetType && event.action !== "login"}
                    <p class="text-xs text-muted-foreground">{event.targetType}</p>
                  {/if}
                </div>
                <span class="shrink-0 text-xs text-muted-foreground">
                  {timeAgo(event.timestamp)}
                </span>
              </div>
            {/each}
          </div>
        </Card.Content>
      </Card.Root>
    </div>
  {/if}
</div>
