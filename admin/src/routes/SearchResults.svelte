<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate, getPath } from "$lib/router";
  import { contentApi, type SearchResult } from "$lib/api/content";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Skeleton } from "$lib/components/ui/skeleton";
  import * as Card from "$lib/components/ui/card";
  import {
    Search,
    FileText,
    ArrowRight,
    X,
    Filter,
  } from "@lucide/svelte";

  let searchQuery = $state("");
  let searching = $state(false);
  let searchedOnce = $state(false);
  let error = $state("");
  let results = $state<SearchResult[]>([]);
  let filterCollection = $state("");

  $effect(() => {
    getPath();
    const params = new URLSearchParams(window.location.search);
    const q = params.get("q")?.trim() ?? "";
    if (!q || q === searchQuery || !app.currentSpace) return;
    searchQuery = q;
    void performSearch(q);
  });

  async function performSearch(query = searchQuery) {
    const trimmed = query.trim();
    if (!trimmed || !app.currentSpace) return;
    searching = true;
    searchedOnce = true;
    error = "";
    try {
      const response = await contentApi.search(app.currentSpace.slug, trimmed, 40);
      results = response.results ?? [];
      filterCollection = "";
      const url = new URL(window.location.href);
      url.searchParams.set("q", trimmed);
      window.history.replaceState({}, "", `${url.pathname}?${url.searchParams.toString()}`);
    } catch (err) {
      results = [];
      error = err instanceof Error ? err.message : "Search failed";
    } finally {
      searching = false;
    }
  }

  let filteredResults = $derived(
    filterCollection
      ? results.filter((result) => result.collection === filterCollection)
      : results,
  );

  let collectionCounts = $derived.by(() => {
    const counts: Record<string, number> = {};
    for (const result of results) {
      counts[result.collection] = (counts[result.collection] ?? 0) + 1;
    }
    return counts;
  });

  function clearSearch() {
    searchQuery = "";
    results = [];
    searchedOnce = false;
    filterCollection = "";
    error = "";
    window.history.replaceState({}, "", "/search");
  }

  function statusVariant(status: string) {
    switch (status) {
      case "published":
        return "default";
      case "archived":
        return "outline";
      default:
        return "secondary" as const;
    }
  }

  function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }
</script>

<div class="space-y-6">
  <div class="space-y-4">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Search</h1>
      <p class="text-sm text-muted-foreground">
        Search across entries in {app.currentSpace?.name ?? "this space"}.
      </p>
    </div>

    <form
      class="flex gap-2"
      onsubmit={(event) => {
        event.preventDefault();
        void performSearch();
      }}
    >
      <div class="relative flex-1">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          bind:value={searchQuery}
          class="pl-10 pr-10"
          placeholder="Search titles, slugs, and content..."
        />
        {#if searchQuery}
          <button
            type="button"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
            onclick={clearSearch}
          >
            <X class="size-4" />
          </button>
        {/if}
      </div>
      <Button type="submit" disabled={searching || !searchQuery.trim()}>
        <Search data-icon="inline-start" />
        Search
      </Button>
    </form>
  </div>

  {#if searchedOnce}
    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-muted-foreground">
        {#if searching}
          Searching…
        {:else if error}
          {error}
        {:else}
          {results.length} result{results.length === 1 ? "" : "s"} for "{searchQuery}"
          {#if filterCollection}
            in <span class="font-medium text-foreground">{filterCollection}</span>
          {/if}
        {/if}
      </p>

      {#if Object.keys(collectionCounts).length > 1}
        <div class="flex flex-wrap items-center gap-1">
          <Filter class="size-3 text-muted-foreground" />
          <button
            class={`rounded-md px-2.5 py-1 text-xs ${!filterCollection ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground hover:bg-muted/80"}`}
            onclick={() => (filterCollection = "")}
          >
            All ({results.length})
          </button>
          {#each Object.entries(collectionCounts) as [collection, count]}
            <button
              class={`rounded-md px-2.5 py-1 text-xs ${filterCollection === collection ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground hover:bg-muted/80"}`}
              onclick={() => (filterCollection = collection)}
            >
              {collection} ({count})
            </button>
          {/each}
        </div>
      {/if}
    </div>

    {#if searching}
      <div class="space-y-2">
        {#each [1, 2, 3] as _}
          <Card.Root>
            <Card.Content class="flex flex-col gap-3 py-4">
              <Skeleton class="h-5 w-56" />
              <Skeleton class="h-4 w-full" />
              <Skeleton class="h-4 w-2/3" />
            </Card.Content>
          </Card.Root>
        {/each}
      </div>
    {:else if error}
      <Card.Root>
        <Card.Content class="py-10">
          <p class="text-sm text-destructive">{error}</p>
        </Card.Content>
      </Card.Root>
    {:else if filteredResults.length === 0}
      <Card.Root>
        <Card.Content class="py-12 text-center">
          <Search class="mx-auto mb-3 size-10 text-muted-foreground/50" />
          <h2 class="text-lg font-semibold">No results found</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Try a different keyword or search term.
          </p>
        </Card.Content>
      </Card.Root>
    {:else}
      <div class="space-y-2">
        {#each filteredResults as result}
          <button
            class="w-full text-left"
            onclick={() => navigate(`/content/${result.collection}/${result.id}`)}
          >
            <Card.Root class="transition-colors hover:bg-muted/40">
              <Card.Content class="py-4">
                <div class="flex items-start justify-between gap-4">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="truncate font-medium">{result.title}</p>
                      <Badge variant={statusVariant(result.status)} class="text-[10px]">
                        {result.status}
                      </Badge>
                      {#if result.locale}
                        <Badge variant="outline" class="text-[10px] uppercase">
                          {result.locale}
                        </Badge>
                      {/if}
                    </div>
                    {#if result.excerpt}
                      <p class="mt-1 text-sm text-muted-foreground line-clamp-2">
                        {@html result.excerpt}
                      </p>
                    {/if}
                    <div class="mt-2 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
                      <Badge variant="outline" class="text-[10px]">
                        <FileText class="mr-1 size-3" />
                        {result.collection_label}
                      </Badge>
                      <span>{formatDate(result.updated_at)}</span>
                    </div>
                  </div>
                  <ArrowRight class="mt-1 size-4 shrink-0 text-muted-foreground" />
                </div>
              </Card.Content>
            </Card.Root>
          </button>
        {/each}
      </div>
    {/if}
  {/if}
</div>
