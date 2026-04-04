<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    contentApi,
    type Entry,
    type ListEntriesParams,
  } from "$lib/api/content";
  import { spacesApi, type Collection, type CollectionField, type SiteSettings } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Select from "$lib/components/ui/select";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    Plus,
    Search,
    LayoutGrid,
    List,
    Table2,
    MoreHorizontal,
    Pencil,
    Trash2,
    ArrowUpDown,
    ChevronLeft,
    ChevronRight,
    FileText,
    Loader2,
    Globe,
    Check,
    AlertCircle,
    Filter,
    X,
  } from "@lucide/svelte";

  let { collectionName = "" }: { collectionName: string } = $props();

  type ViewMode = "table" | "list" | "grid";

  let collection = $state<Collection | null>(null);
  let entries: Entry[] = $state([]);
  let total = $state(0);
  let loading = $state(true);
  let viewMode: ViewMode = $state("table");
  let searchQuery = $state("");
  let searchTimeout: ReturnType<typeof setTimeout> | undefined;
  let currentStatus = $state("all");
  let sortField = $state("");
  let sortOrder: "asc" | "desc" = $state("desc");
  let page = $state(1);
  let limit = $state(20);

  // Delete confirmation
  let deleteTarget: Entry | null = $state(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  // Field filters
  let fieldFilters = $state<Record<string, string>>({});
  let showFieldFilters = $state(false);

  let filterableFields = $derived(
    schemaFields.filter(
      (f) =>
        f.type === "select" ||
        f.type === "boolean" ||
        f.type === "number" ||
        f.type === "datetime",
    ),
  );

  // Bulk selection
  let selectedIds: Set<string> = $state(new Set());
  let bulkDeleting = $state(false);

  // Localization
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string }[]>([]);
  let defaultLocale = $state("en");
  let activeLocale = $state("");
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);

  let totalPages = $derived(Math.ceil(total / limit));

  let schemaFields = $derived<CollectionField[]>(
    collection?.schema?.fields ?? [],
  );

  let titleField = $derived(
    schemaFields.find(
      (f) => f.name === "title" || f.name === "name",
    )?.name ?? schemaFields[0]?.name,
  );

  let visibleFields = $derived(schemaFields.slice(0, 4));

  const STATUS_OPTIONS = [
    { value: "all", label: "All" },
    { value: "draft", label: "Draft" },
    { value: "published", label: "Published" },
    { value: "archived", label: "Archived" },
  ];

  $effect(() => {
    if (app.currentSpace && collectionName) {
      loadCollection();
    }
  });

  // Reload entries when filters change
  $effect(() => {
    if (collection && app.currentSpace) {
      // Access reactive deps
      void currentStatus;
      void sortField;
      void sortOrder;
      void page;
      loadEntries();
    }
  });

  async function loadCollection() {
    try {
      const [colRes, spaceRes] = await Promise.all([
        spacesApi.getCollection(app.currentSpace!.slug, collectionName),
        spacesApi.get(app.currentSpace!.slug),
      ]);
      collection = colRes.collection;

      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      localizationEnabled = settings.localization?.enabled ?? false;
      availableLocales = settings.localization?.locales ?? [];
      defaultLocale = settings.localization?.default_locale ?? "en";
      activeLocale = defaultLocale;
    } catch {
      toast.error("Failed to load collection");
    }
  }

  async function loadEntries() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const params: ListEntriesParams = { page, limit };
      if (currentStatus !== "all") params.status = currentStatus;
      if (sortField) {
        params.sort = sortField;
        params.order = sortOrder;
      }
      if (searchQuery) params.search = searchQuery;
      if (localizationEnabled && collectionLocalized && activeLocale) {
        params.locale = activeLocale;
      }

      const res = await contentApi.list(
        app.currentSpace.slug,
        collectionName,
        params,
      );
      entries = res.entries ?? [];
      total = res.total ?? 0;
    } catch {
      toast.error("Failed to load entries");
    } finally {
      loading = false;
    }
  }

  function handleSearch(value: string) {
    searchQuery = value;
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => {
      page = 1;
      loadEntries();
    }, 300);
  }

  function toggleSort(field: string) {
    if (sortField === field) {
      sortOrder = sortOrder === "asc" ? "desc" : "asc";
    } else {
      sortField = field;
      sortOrder = "asc";
    }
  }

  function toggleSelect(id: string) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }

  function toggleSelectAll() {
    if (selectedIds.size === entries.length) {
      selectedIds = new Set();
    } else {
      selectedIds = new Set(entries.map((e) => e.id));
    }
  }

  function getEntryTitle(entry: Entry): string {
    if (titleField && entry.data[titleField]) {
      return String(entry.data[titleField]);
    }
    return entry.slug || entry.id.slice(0, 8);
  }

  function getFieldValue(entry: Entry, fieldName: string): string {
    const val = entry.data[fieldName];
    if (val === null || val === undefined) return "—";
    if (typeof val === "boolean") return val ? "Yes" : "No";
    if (typeof val === "object") return JSON.stringify(val).slice(0, 50);
    return String(val).slice(0, 80);
  }

  function statusVariant(
    status: string,
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "published":
        return "default";
      case "draft":
        return "secondary";
      case "archived":
        return "outline";
      default:
        return "secondary";
    }
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }

  async function deleteEntry(entry: Entry) {
    if (!app.currentSpace) return;
    deleting = true;
    try {
      await contentApi.delete(app.currentSpace.slug, collectionName, entry.id);
      toast.success("Entry deleted");
      showDeleteDialog = false;
      deleteTarget = null;
      await loadEntries();
    } catch {
      toast.error("Failed to delete entry");
    } finally {
      deleting = false;
    }
  }

  async function bulkDelete() {
    if (!app.currentSpace || selectedIds.size === 0) return;
    bulkDeleting = true;
    try {
      const promises = [...selectedIds].map((id) =>
        contentApi.delete(app.currentSpace!.slug, collectionName, id),
      );
      await Promise.all(promises);
      toast.success(`${selectedIds.size} entries deleted`);
      selectedIds = new Set();
      await loadEntries();
    } catch {
      toast.error("Some entries failed to delete");
    } finally {
      bulkDeleting = false;
    }
  }
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">
        {collection?.label || collectionName}
      </h1>
      <p class="text-sm text-muted-foreground">
        {total} {total === 1 ? "entry" : "entries"}
      </p>
    </div>
    <Button
      onclick={() => navigate(`/content/${collectionName}/new`)}
    >
      <Plus class="mr-2 size-4" />
      New entry
    </Button>
  </div>

  <!-- Toolbar -->
  <div class="flex flex-wrap items-center gap-3">
    <!-- Search -->
    <div class="relative flex-1 sm:max-w-xs">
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

    <!-- Status tabs -->
    <div class="flex rounded-lg border p-1">
      {#each STATUS_OPTIONS as opt}
        <button
          class="rounded-md px-3 py-1 text-sm transition-colors {currentStatus ===
          opt.value
            ? 'bg-primary text-primary-foreground'
            : 'text-muted-foreground hover:text-foreground'}"
          onclick={() => {
            currentStatus = opt.value;
            page = 1;
          }}
        >
          {opt.label}
        </button>
      {/each}
    </div>

    <!-- Field filters toggle -->
    {#if filterableFields.length > 0}
      <Button
        variant={showFieldFilters ? "default" : "outline"}
        size="sm"
        onclick={() => (showFieldFilters = !showFieldFilters)}
      >
        <Filter class="mr-1.5 size-3.5" />
        Filters
        {#if Object.keys(fieldFilters).length > 0}
          <Badge variant="secondary" class="ml-1.5 text-[10px]">
            {Object.keys(fieldFilters).length}
          </Badge>
        {/if}
      </Button>
    {/if}

    <!-- Locale filter -->
    {#if localizationEnabled && collectionLocalized && availableLocales.length > 1}
      <Select.Root
        type="single"
        value={activeLocale}
        onValueChange={(v) => {
          if (v) {
            activeLocale = v;
            page = 1;
            loadEntries();
          }
        }}
      >
        <Select.Trigger class="w-[140px]">
          <Globe class="mr-1.5 size-3.5" />
          {availableLocales.find((l) => l.code === activeLocale)?.label ?? activeLocale}
        </Select.Trigger>
        <Select.Content>
          {#each availableLocales as locale}
            <Select.Item value={locale.code}>
              {locale.label}
              <span class="ml-1 text-muted-foreground">({locale.code})</span>
            </Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
    {/if}

    <!-- View switcher -->
    <div class="flex rounded-lg border p-1">
      <button
        class="rounded-md p-1.5 transition-colors {viewMode === 'table'
          ? 'bg-muted'
          : 'text-muted-foreground hover:text-foreground'}"
        onclick={() => (viewMode = "table")}
        aria-label="Table view"
      >
        <Table2 class="size-4" />
      </button>
      <button
        class="rounded-md p-1.5 transition-colors {viewMode === 'list'
          ? 'bg-muted'
          : 'text-muted-foreground hover:text-foreground'}"
        onclick={() => (viewMode = "list")}
        aria-label="List view"
      >
        <List class="size-4" />
      </button>
      <button
        class="rounded-md p-1.5 transition-colors {viewMode === 'grid'
          ? 'bg-muted'
          : 'text-muted-foreground hover:text-foreground'}"
        onclick={() => (viewMode = "grid")}
        aria-label="Grid view"
      >
        <LayoutGrid class="size-4" />
      </button>
    </div>
  </div>

  <!-- Field filter bar -->
  {#if showFieldFilters && filterableFields.length > 0}
    <div class="flex flex-wrap items-center gap-3 rounded-lg border bg-muted/30 px-4 py-3">
      {#each filterableFields as field}
        {#if field.type === "select" && Array.isArray(field.options)}
          <div class="flex items-center gap-1.5">
            <span class="text-xs font-medium text-muted-foreground">{field.label || field.name}:</span>
            <Select.Root
              type="single"
              value={fieldFilters[field.name] ?? ""}
              onValueChange={(v) => {
                if (v === "__all__") {
                  const next = { ...fieldFilters };
                  delete next[field.name];
                  fieldFilters = next;
                } else if (v) {
                  fieldFilters = { ...fieldFilters, [field.name]: v };
                }
                page = 1;
                loadEntries();
              }}
            >
              <Select.Trigger class="h-7 w-28 text-xs">
                {fieldFilters[field.name] ?? "All"}
              </Select.Trigger>
              <Select.Content>
                <Select.Item value="__all__">All</Select.Item>
                {#each field.options as opt}
                  <Select.Item value={String(opt)}>{String(opt)}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        {:else if field.type === "boolean"}
          <div class="flex items-center gap-1.5">
            <span class="text-xs font-medium text-muted-foreground">{field.label || field.name}:</span>
            <Select.Root
              type="single"
              value={fieldFilters[field.name] ?? ""}
              onValueChange={(v) => {
                if (v === "__all__") {
                  const next = { ...fieldFilters };
                  delete next[field.name];
                  fieldFilters = next;
                } else if (v) {
                  fieldFilters = { ...fieldFilters, [field.name]: v };
                }
                page = 1;
                loadEntries();
              }}
            >
              <Select.Trigger class="h-7 w-20 text-xs">
                {fieldFilters[field.name] === "true" ? "Yes" : fieldFilters[field.name] === "false" ? "No" : "All"}
              </Select.Trigger>
              <Select.Content>
                <Select.Item value="__all__">All</Select.Item>
                <Select.Item value="true">Yes</Select.Item>
                <Select.Item value="false">No</Select.Item>
              </Select.Content>
            </Select.Root>
          </div>
        {/if}
      {/each}
      {#if Object.keys(fieldFilters).length > 0}
        <Button
          variant="ghost"
          size="sm"
          class="h-7 text-xs"
          onclick={() => {
            fieldFilters = {};
            page = 1;
            loadEntries();
          }}
        >
          <X class="mr-1 size-3" />
          Clear filters
        </Button>
      {/if}
    </div>
  {/if}

  <!-- Bulk actions bar -->
  {#if selectedIds.size > 0}
    <div
      class="flex items-center gap-3 rounded-lg border bg-muted/50 px-4 py-2"
    >
      <span class="text-sm font-medium">
        {selectedIds.size} selected
      </span>
      <Button
        variant="destructive"
        size="sm"
        onclick={bulkDelete}
        disabled={bulkDeleting}
      >
        {bulkDeleting ? "Deleting..." : "Delete selected"}
      </Button>
      <Button
        variant="ghost"
        size="sm"
        onclick={() => (selectedIds = new Set())}
      >
        Clear
      </Button>
    </div>
  {/if}

  <!-- Content -->
  {#if loading && entries.length === 0}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if entries.length === 0}
    <div
      class="flex flex-col items-center justify-center rounded-lg border border-dashed py-16"
    >
      <FileText class="mb-4 size-12 text-muted-foreground/50" />
      <h2 class="mb-1 text-lg font-semibold">No entries yet</h2>
      <p class="mb-6 max-w-sm text-center text-sm text-muted-foreground">
        {#if searchQuery || currentStatus !== "all"}
          No entries match your current filters.
        {:else}
          Create your first entry in this collection.
        {/if}
      </p>
      {#if !searchQuery && currentStatus === "all"}
        <Button onclick={() => navigate(`/content/${collectionName}/new`)}>
          <Plus class="mr-2 size-4" />
          Create entry
        </Button>
      {/if}
    </div>
  {:else if viewMode === "table"}
    <!-- Table view -->
    <div class="rounded-lg border">
      <Table.Root>
        <Table.Header>
          <Table.Row>
            <Table.Head class="w-10">
              <input
                type="checkbox"
                checked={selectedIds.size === entries.length &&
                  entries.length > 0}
                onchange={toggleSelectAll}
                class="rounded"
              />
            </Table.Head>
            {#each visibleFields as field}
              <Table.Head>
                <button
                  class="flex items-center gap-1 hover:text-foreground"
                  onclick={() => toggleSort(field.name)}
                >
                  {field.label || field.name}
                  <ArrowUpDown class="size-3" />
                </button>
              </Table.Head>
            {/each}
            <Table.Head>Status</Table.Head>
            {#if localizationEnabled && collectionLocalized}
              <Table.Head>Translations</Table.Head>
            {/if}
            <Table.Head>Updated</Table.Head>
            <Table.Head class="w-10"></Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each entries as entry (entry.id)}
            <Table.Row
              class="cursor-pointer"
              onclick={() =>
                navigate(`/content/${collectionName}/${entry.id}`)}
            >
              <Table.Cell onclick={(e) => e.stopPropagation()}>
                <input
                  type="checkbox"
                  checked={selectedIds.has(entry.id)}
                  onchange={() => toggleSelect(entry.id)}
                  class="rounded"
                />
              </Table.Cell>
              {#each visibleFields as field}
                <Table.Cell class="max-w-[200px] truncate">
                  {getFieldValue(entry, field.name)}
                </Table.Cell>
              {/each}
              <Table.Cell>
                <Badge variant={statusVariant(entry.status)}>
                  {entry.status}
                </Badge>
              </Table.Cell>
              {#if localizationEnabled && collectionLocalized}
                <Table.Cell>
                  {#if entry.translations && entry.translations.length > 0}
                    <div class="flex items-center gap-1">
                      {#each entry.translations.slice(0, 3) as t}
                        <Badge
                          variant={t.status === "published" ? "default" : "secondary"}
                          class="text-[9px]"
                        >
                          {t.locale}
                        </Badge>
                      {/each}
                      {#if entry.translations.length > 3}
                        <span class="text-[10px] text-muted-foreground">
                          +{entry.translations.length - 3}
                        </span>
                      {/if}
                    </div>
                  {:else if entry.missing_locales && entry.missing_locales.length > 0}
                    <span class="flex items-center gap-1 text-[10px] text-orange-500">
                      <AlertCircle class="size-3" />
                      {entry.missing_locales.length} missing
                    </span>
                  {:else}
                    <span class="text-[10px] text-muted-foreground">—</span>
                  {/if}
                </Table.Cell>
              {/if}
              <Table.Cell class="text-muted-foreground">
                {formatDate(entry.updated_at)}
              </Table.Cell>
              <Table.Cell onclick={(e) => e.stopPropagation()}>
                <DropdownMenu.Root>
                  <DropdownMenu.Trigger>
                    <Button variant="ghost" size="sm" class="size-8 p-0">
                      <MoreHorizontal class="size-4" />
                    </Button>
                  </DropdownMenu.Trigger>
                  <DropdownMenu.Content align="end">
                    <DropdownMenu.Item
                      onclick={() =>
                        navigate(
                          `/content/${collectionName}/${entry.id}`,
                        )}
                    >
                      <Pencil class="size-4" />
                      <span>Edit</span>
                    </DropdownMenu.Item>
                    <DropdownMenu.Separator />
                    <DropdownMenu.Item
                      class="text-destructive"
                      onclick={() => {
                        deleteTarget = entry;
                        showDeleteDialog = true;
                      }}
                    >
                      <Trash2 class="size-4" />
                      <span>Delete</span>
                    </DropdownMenu.Item>
                  </DropdownMenu.Content>
                </DropdownMenu.Root>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Root>
    </div>
  {:else if viewMode === "list"}
    <!-- List view -->
    <div class="space-y-2">
      {#each entries as entry (entry.id)}
        <button
          class="flex w-full items-center gap-4 rounded-lg border px-4 py-3 text-left transition-colors hover:bg-muted/50"
          onclick={() =>
            navigate(`/content/${collectionName}/${entry.id}`)}
        >
          <div class="min-w-0 flex-1">
            <p class="font-medium">{getEntryTitle(entry)}</p>
            <p class="truncate text-sm text-muted-foreground">
              {entry.slug} · {formatDate(entry.updated_at)}
            </p>
          </div>
          {#if localizationEnabled && collectionLocalized && entry.translations && entry.translations.length > 0}
            <div class="flex items-center gap-1">
              {#each entry.translations.slice(0, 3) as t}
                <Badge
                  variant={t.status === "published" ? "default" : "secondary"}
                  class="text-[9px]"
                >
                  {t.locale}
                </Badge>
              {/each}
            </div>
          {/if}
          <Badge variant={statusVariant(entry.status)}>
            {entry.status}
          </Badge>
        </button>
      {/each}
    </div>
  {:else}
    <!-- Grid view -->
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each entries as entry (entry.id)}
        <button
          class="rounded-lg border p-4 text-left transition-colors hover:bg-muted/50"
          onclick={() =>
            navigate(`/content/${collectionName}/${entry.id}`)}
        >
          <p class="mb-2 font-medium">{getEntryTitle(entry)}</p>
          <div class="space-y-1">
            {#each visibleFields.slice(0, 2) as field}
              <p class="truncate text-xs text-muted-foreground">
                <span class="font-medium">{field.label}:</span>
                {getFieldValue(entry, field.name)}
              </p>
            {/each}
          </div>
          <div class="mt-3 flex items-center justify-between">
            <Badge variant={statusVariant(entry.status)}>
              {entry.status}
            </Badge>
            <span class="text-xs text-muted-foreground">
              {formatDate(entry.updated_at)}
            </span>
          </div>
        </button>
      {/each}
    </div>
  {/if}

  <!-- Pagination -->
  {#if totalPages > 1}
    <div class="flex items-center justify-between">
      <p class="text-sm text-muted-foreground">
        Page {page} of {totalPages}
      </p>
      <div class="flex gap-2">
        <Button
          variant="outline"
          size="sm"
          disabled={page <= 1}
          onclick={() => page--}
        >
          <ChevronLeft class="mr-1 size-4" />
          Previous
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={page >= totalPages}
          onclick={() => page++}
        >
          Next
          <ChevronRight class="ml-1 size-4" />
        </Button>
      </div>
    </div>
  {/if}
</div>

<!-- Delete confirmation dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete entry</AlertDialog.Title>
      <AlertDialog.Description>
        Are you sure you want to delete "{deleteTarget
          ? getEntryTitle(deleteTarget)
          : ""}"? This action cannot be undone.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={() => deleteTarget && deleteEntry(deleteTarget)}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
