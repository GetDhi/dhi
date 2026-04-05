<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate, getPath } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import {
    Search,
    FileText,
    ArrowRight,
    X,
    Loader2,
    Filter,
  } from "@lucide/svelte";

  // Extract query from URL
  let searchQuery = $state("");
  let searching = $state(false);
  let searchedOnce = $state(false);

  interface SearchResult {
    id: string;
    title: string;
    excerpt: string;
    collection: string;
    collectionLabel: string;
    status: string;
    updatedAt: string;
    matchField: string;
  }

  let results = $state<SearchResult[]>([]);
  let filterCollection = $state("");

  // Parse initial query from URL
  $effect(() => {
    const path = getPath();
    const params = new URLSearchParams(window.location.search);
    const q = params.get("q") ?? "";
    if (q && q !== searchQuery) {
      searchQuery = q;
      performSearch();
    }
  });

  async function performSearch() {
    if (!searchQuery.trim()) return;
    searching = true;
    searchedOnce = true;

    // Prototype: generate mock results based on collections
    await new Promise((r) => setTimeout(r, 400));

    const mockResults: SearchResult[] = [];
    const q = searchQuery.toLowerCase();

    for (const col of app.collections) {
      // Simulate finding entries that match the query
      const entryCount = Math.floor(Math.random() * 5);
      for (let i = 0; i < entryCount; i++) {
        mockResults.push({
          id: `${col.name}-${i}`,
          title: `${col.label || col.name} entry containing "${searchQuery}"`,
          excerpt: `...this is a sample excerpt with <mark>${searchQuery}</mark> highlighted in the content for demonstration...`,
          collection: col.name,
          collectionLabel: col.label || col.name,
          status: ["published", "draft", "archived"][Math.floor(Math.random() * 3)],
          updatedAt: new Date(Date.now() - Math.random() * 86400000 * 30).toISOString(),
          matchField: ["title", "content", "excerpt", "slug"][Math.floor(Math.random() * 4)],
        });
      }
    }

    // If no collections, show placeholder results
    if (mockResults.length === 0) {
      mockResults.push(
        {
          id: "demo-1",
          title: `Search result for "${searchQuery}"`,
          excerpt: `...sample content matching <mark>${searchQuery}</mark> in the entry body...`,
          collection: "posts",
          collectionLabel: "Posts",
          status: "published",
          updatedAt: new Date().toISOString(),
          matchField: "content",
        },
        {
          id: "demo-2",
          title: `Another match for "${searchQuery}"`,
          excerpt: `...the <mark>${searchQuery}</mark> keyword appears in the title and excerpt...`,
          collection: "pages",
          collectionLabel: "Pages",
          status: "draft",
          updatedAt: new Date(Date.now() - 86400000).toISOString(),
          matchField: "title",
        },
      );
    }

    results = mockResults;
    searching = false;
  }

  let filteredResults = $derived(
    filterCollection
      ? results.filter((r) => r.collection === filterCollection)
      : results,
  );

  let collectionCounts = $derived.by(() => {
    const counts: Record<string, number> = {};
    for (const r of results) {
      counts[r.collection] = (counts[r.collection] ?? 0) + 1;
    }
    return counts;
  });

  function statusColor(status: string) {
    switch (status) {
      case "published": return "default";
      case "draft": return "secondary";
      case "archived": return "outline";
      default: return "secondary" as const;
    }
  }

  function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
  }
</script>

<div class="space-y-6">
  <!-- Search header -->
  <div class="space-y-4">
    <h1 class="text-2xl font-semibold tracking-tight">Search</h1>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        performSearch();
      }}
      class="flex gap-2"
    >
      <div class="relative flex-1">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          placeholder="Search across all collections..."
          bind:value={searchQuery}
          class="pl-10"
          autofocus
        />
        {#if searchQuery}
          <button
            type="button"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
            onclick={() => { searchQuery = ""; results = []; searchedOnce = false; }}
          >
            <X class="size-4" />
          </button>
        {/if}
      </div>
      <Button type="submit" disabled={searching || !searchQuery.trim()}>
        {#if searching}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {:else}
          <Search class="mr-2 size-4" />
        {/if}
        Search
      </Button>
    </form>
  </div>

  {#if searchedOnce}
    <!-- Results summary + collection filter -->
    <div class="flex items-center justify-between">
      <p class="text-sm text-muted-foreground">
        {#if searching}
          Searching...
        {:else}
          {results.length} result{results.length === 1 ? "" : "s"} for "{searchQuery}"
          {#if filterCollection}
            in <span class="font-medium text-foreground">{filterCollection}</span>
          {/if}
        {/if}
      </p>
      {#if Object.keys(collectionCounts).length > 1}
        <div class="flex items-center gap-1">
          <Filter class="size-3 text-muted-foreground" />
          <button
            class="rounded-full px-2.5 py-0.5 text-xs transition-colors {!filterCollection ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground hover:bg-muted/80'}"
            onclick={() => (filterCollection = "")}
          >
            All ({results.length})
          </button>
          {#each Object.entries(collectionCounts) as [col, count]}
            <button
              class="rounded-full px-2.5 py-0.5 text-xs transition-colors {filterCollection === col ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground hover:bg-muted/80'}"
              onclick={() => (filterCollection = col)}
            >
              {col} ({count})
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <!-- Results list -->
    {#if searching}
      <div class="space-y-3">
        {#each [1, 2, 3] as _}
          <Card.Root>
            <Card.Content class="py-4">
              <div class="h-5 w-48 animate-pulse rounded bg-muted"></div>
              <div class="mt-2 h-4 w-full animate-pulse rounded bg-muted"></div>
              <div class="mt-2 h-3 w-24 animate-pulse rounded bg-muted"></div>
            </Card.Content>
          </Card.Root>
        {/each}
      </div>
    {:else if filteredResults.length === 0}
      <Card.Root>
        <Card.Content class="flex flex-col items-center justify-center py-16">
          <Search class="mb-4 size-12 text-muted-foreground/50" />
          <h2 class="mb-1 text-lg font-semibold">No results found</h2>
          <p class="text-sm text-muted-foreground">
            Try searching with different keywords or check your spelling.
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
            <Card.Root class="transition-colors hover:bg-muted/50">
              <Card.Content class="py-4">
                <div class="flex items-start justify-between gap-4">
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                      <p class="font-medium truncate">{result.title}</p>
                      <Badge variant={statusColor(result.status)} class="shrink-0 text-[10px]">
                        {result.status}
                      </Badge>
                    </div>
                    <p class="mt-1 text-sm text-muted-foreground line-clamp-1">
                      {@html result.excerpt}
                    </p>
                    <div class="mt-2 flex items-center gap-3 text-xs text-muted-foreground">
                      <Badge variant="outline" class="text-[10px]">
                        <FileText class="mr-1 size-3" />
                        {result.collectionLabel}
                      </Badge>
                      <span>Matched in {result.matchField}</span>
                      <span>{formatDate(result.updatedAt)}</span>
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
  {:else}
    <!-- Initial state -->
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <Search class="mb-4 size-12 text-muted-foreground/30" />
        <h2 class="mb-1 text-lg font-semibold">Search your content</h2>
        <p class="max-w-sm text-center text-sm text-muted-foreground">
          Search across all collections in {app.currentSpace?.name ?? "your space"}.
          Results include entries from every content type.
        </p>
      </Card.Content>
    </Card.Root>
  {/if}
</div>
