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
  } from "@lucide/svelte";
  import OnboardingTour from "$lib/components/layout/OnboardingTour.svelte";

  let collectionCount = $derived(app.collections.length);
</script>

<div class="space-y-8">
  <OnboardingTour />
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
        <Button variant="ghost" size="sm" onclick={() => navigate("/settings/collections")}>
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
  {/if}
</div>
