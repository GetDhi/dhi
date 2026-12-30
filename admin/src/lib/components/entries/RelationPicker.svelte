<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type Entry, type EntryRelationDisplayItem } from "$lib/api/content";
  import { spacesApi, type CollectionStatus } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import { Search, Plus, X, Loader2, Check, GripVertical } from "@lucide/svelte";

  let {
    open = false,
    onopenchange,
    targetCollection,
    selected = [],
    onchange,
    onchangedisplay,
    multiple = false,
  }: {
    open?: boolean;
    onopenchange?: (open: boolean) => void;
    targetCollection: string;
    selected: string[];
    onchange: (ids: string[]) => void;
    onchangedisplay?: (items: EntryRelationDisplayItem[]) => void;
    multiple?: boolean;
  } = $props();

  let entries: Entry[] = $state([]);
  let loading = $state(false);
  let searchQuery = $state("");
  let searchTimeout: ReturnType<typeof setTimeout> | undefined;
  let pickedIds = $state<Set<string>>(new Set());
  let statusFilter = $state("active");
  let targetStatuses = $state<CollectionStatus[]>([]);
  let titleFieldName = $state("title");
  let targetCollectionLocalized = $state(false);
  let targetDefaultLocale = $state("");

  // Inline creation
  let showInlineCreate = $state(false);
  let inlineTitle = $state("");
  let creatingInline = $state(false);

  // Drag reorder
  let draggedIndex = $state<number | null>(null);
  let dragOverIndex = $state<number | null>(null);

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
      const collectionRes = await spacesApi.getCollection(
        app.currentSpace.slug,
        targetCollection,
      );
      targetStatuses = collectionRes.collection.settings?.additional_statuses ?? [];
      targetCollectionLocalized = Boolean(collectionRes.collection.schema?.localized);
      targetDefaultLocale = app.currentSpace.site?.localization?.default_locale || "en";
      titleFieldName =
        collectionRes.collection.schema?.fields?.find(
          (field) => field.name === "title" || field.name === "name",
        )?.name ?? "title";

      const res = await contentApi.list(
        app.currentSpace.slug,
        targetCollection,
        {
          limit: 50,
          search: searchQuery || undefined,
          status: statusFilter !== "active" ? statusFilter : undefined,
          locale: targetCollectionLocalized ? targetDefaultLocale : undefined,
        },
      );
      entries = uniqueLocaleEntries((res.entries ?? []).filter(
        (entry) => statusFilter !== "active" || entry.status !== "archived",
      ));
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

  function uniqueLocaleEntries(items: Entry[]): Entry[] {
    if (!targetCollectionLocalized) return items;
    const byTranslation = new Map<string, Entry>();
    for (const item of items) {
      const key = item.translation_key || item.id;
      const current = byTranslation.get(key);
      if (!current || item.locale === targetDefaultLocale) {
        byTranslation.set(key, item);
      }
    }
    return [...byTranslation.values()];
  }

  function getEntryTitle(entry: Entry): string {
    const title =
      entry.data[titleFieldName] ?? entry.data.title ?? entry.data.name ?? entry.data.label;
    return title ? String(title) : entry.slug || entry.id.slice(0, 12);
  }

  function confirm() {
    const ids = [...pickedIds];
    onchange(ids);
    onchangedisplay?.(ids.map((id) => {
      const entry = entries.find((item) => item.id === id);
      if (!entry) {
        return { entry_id: id, label: id };
      }
      return {
        entry_id: entry.id,
        label: getEntryTitle(entry),
        slug: entry.slug,
        status: entry.status,
      };
    }));
    onopenchange?.(false);
  }

  async function createInlineEntry() {
    if (!app.currentSpace || !inlineTitle.trim()) return;
    creatingInline = true;
    try {
      // Determine the title field name
      const res = await contentApi.create(app.currentSpace.slug, targetCollection, {
        data: { [titleFieldName]: inlineTitle },
        status: "draft",
      });
      toast.success(`Created "${inlineTitle}" in ${targetCollection}`);
      inlineTitle = "";
      showInlineCreate = false;

      // Add to picked and reload
      const next = new Set(pickedIds);
      next.add(res.entry.id);
      pickedIds = next;
      await loadEntries();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create entry");
    } finally {
      creatingInline = false;
    }
  }
</script>

<Dialog.Root open={open} onOpenChange={(nextOpen) => onopenchange?.(nextOpen)}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>
        Select from {targetCollection}
      </Dialog.Title>
      <Dialog.Description>
        {multiple ? "Select one or more entries" : "Select an entry"}
      </Dialog.Description>
    </Dialog.Header>

    <Dialog.Body>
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

      <div class="flex items-center gap-2">
        <span class="text-xs font-medium text-muted-foreground">Status</span>
        <Select.Root
          type="single"
          value={statusFilter}
          onValueChange={(value) => {
            if (value) {
              statusFilter = value;
              loadEntries();
            }
          }}
        >
          <Select.Trigger class="h-8 w-40 text-xs">
            {statusFilter === "active"
              ? "Active only"
              : statusFilter.replace(/_/g, " ")}
          </Select.Trigger>
          <Select.Content>
            <Select.Item value="active">Active only</Select.Item>
            <Select.Item value="draft">Draft</Select.Item>
            <Select.Item value="scheduled">Scheduled</Select.Item>
            <Select.Item value="published">Published</Select.Item>
            <Select.Item value="archived">Archived</Select.Item>
            {#each targetStatuses as status}
              <Select.Item value={status.value}>{status.label}</Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <div >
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

      <!-- Inline create -->
      {#if showInlineCreate}
        <form
          class="flex items-center gap-2 rounded-lg border bg-muted/30 p-2"
          onsubmit={(e) => {
            e.preventDefault();
            createInlineEntry();
          }}
        >
          <Input
            placeholder="Enter title for new entry..."
            bind:value={inlineTitle}
            class="h-8 flex-1 text-sm"
            autofocus
          />
          <Button size="sm" type="submit" disabled={creatingInline || !inlineTitle.trim()}>
            {#if creatingInline}
              <Loader2 class="size-3.5 animate-spin" />
            {:else}
              Create
            {/if}
          </Button>
          <Button size="sm" variant="ghost" type="button" onclick={() => (showInlineCreate = false)}>
            <X class="size-3.5" />
          </Button>
        </form>
      {/if}
    </Dialog.Body>

    <Dialog.Footer>
      <Button
        variant="outline"
        size="sm"
        onclick={() => (showInlineCreate = !showInlineCreate)}
      >
        <Plus class="mr-1.5 size-3.5" />
        Create new
      </Button>
      <div class="flex-1"></div>
      <Button variant="outline" onclick={() => onopenchange?.(false)}>
        Cancel
      </Button>
      <Button onclick={confirm} disabled={pickedIds.size === 0}>
        Select ({pickedIds.size})
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
