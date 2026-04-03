<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type Entry } from "$lib/api/content";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Search, Plus, X, Loader2, Check, GripVertical } from "@lucide/svelte";

  let {
    open = $bindable(false),
    targetCollection,
    selected = [],
    onchange,
    multiple = false,
  }: {
    open: boolean;
    targetCollection: string;
    selected: string[];
    onchange: (ids: string[]) => void;
    multiple?: boolean;
  } = $props();

  let entries: Entry[] = $state([]);
  let loading = $state(false);
  let searchQuery = $state("");
  let searchTimeout: ReturnType<typeof setTimeout> | undefined;
  let pickedIds = $state<Set<string>>(new Set());

  $effect(() => {
    if (open && app.currentSpace && targetCollection) {
      pickedIds = new Set(selected);
      loadEntries();
    }
  });

  async function loadEntries() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const res = await contentApi.list(
        app.currentSpace.slug,
        targetCollection,
        { limit: 50, search: searchQuery || undefined },
      );
      entries = res.entries ?? [];
    } catch {
      toast.error("Failed to load entries");
    } finally {
      loading = false;
    }
  }

  function handleSearch(value: string) {
    searchQuery = value;
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(loadEntries, 300);
  }

  function toggleEntry(id: string) {
    const next = new Set(pickedIds);
    if (next.has(id)) {
      next.delete(id);
    } else {
      if (!multiple) next.clear();
      next.add(id);
    }
    pickedIds = next;
  }

  function getEntryTitle(entry: Entry): string {
    const title =
      entry.data.title ?? entry.data.name ?? entry.data.label;
    return title ? String(title) : entry.slug || entry.id.slice(0, 12);
  }

  function confirm() {
    onchange([...pickedIds]);
    open = false;
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>
        Select from {targetCollection}
      </Dialog.Title>
      <Dialog.Description>
        {multiple ? "Select one or more entries" : "Select an entry"}
      </Dialog.Description>
    </Dialog.Header>

    <div class="relative">
      <Search
        class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        placeholder="Search entries..."
        class="pl-9"
        value={searchQuery}
        oninput={(e) => handleSearch(e.currentTarget.value)}
      />
    </div>

    <div class="max-h-72 overflow-y-auto">
      {#if loading}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-5 animate-spin text-muted-foreground" />
        </div>
      {:else if entries.length === 0}
        <div class="py-8 text-center text-sm text-muted-foreground">
          {searchQuery ? "No entries match your search" : "No entries in this collection"}
        </div>
      {:else}
        <div class="space-y-1">
          {#each entries as entry (entry.id)}
            <button
              class="flex w-full items-center gap-3 rounded-md px-3 py-2 text-left text-sm transition-colors {pickedIds.has(entry.id) ? 'bg-primary/10 text-primary' : 'hover:bg-muted'}"
              onclick={() => toggleEntry(entry.id)}
            >
              <div class="flex size-5 shrink-0 items-center justify-center rounded border {pickedIds.has(entry.id) ? 'border-primary bg-primary' : 'border-input'}">
                {#if pickedIds.has(entry.id)}
                  <Check class="size-3 text-primary-foreground" />
                {/if}
              </div>
              <div class="min-w-0 flex-1">
                <p class="font-medium">{getEntryTitle(entry)}</p>
                <p class="truncate text-xs text-muted-foreground">
                  {entry.slug || entry.id.slice(0, 12)} · {entry.status}
                </p>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (open = false)}>
        Cancel
      </Button>
      <Button onclick={confirm} disabled={pickedIds.size === 0}>
        Select ({pickedIds.size})
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
