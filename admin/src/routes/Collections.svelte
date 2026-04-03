<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { spacesApi, type CreateCollectionInput } from "$lib/api/spaces";
  import * as Card from "$lib/components/ui/card";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import { FileText, Plus, Settings, ArrowRight } from "@lucide/svelte";

  let showCreate = $state(false);
  let newName = $state("");
  let newLabel = $state("");
  let creating = $state(false);

  // Auto-generate name from label
  let autoName = $derived(
    newLabel
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/^_|_$/g, ""),
  );

  function resetForm() {
    newName = "";
    newLabel = "";
    creating = false;
  }

  async function handleCreate() {
    const name = newName || autoName;
    if (!name || !newLabel) return;

    if (!app.currentSpace) return;

    creating = true;
    try {
      const input: CreateCollectionInput = {
        name,
        label: newLabel,
        schema: { localized: false, fields: [] },
      };
      await spacesApi.createCollection(app.currentSpace.slug, input);
      toast.success(`Collection "${newLabel}" created`);
      await app.loadCollections();
      showCreate = false;
      resetForm();
      navigate(`/settings/collections/${name}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create collection");
    } finally {
      creating = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Collections</h1>
      <p class="text-sm text-muted-foreground">
        Define content types for {app.currentSpace?.name ?? "your space"}
      </p>
    </div>
    <Button onclick={() => (showCreate = true)}>
      <Plus class="mr-2 size-4" />
      New collection
    </Button>
  </div>

  {#if app.collectionsLoading}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each [1, 2, 3] as _}
        <Card.Root>
          <Card.Content class="py-6">
            <div class="h-5 w-32 animate-pulse rounded bg-muted"></div>
            <div class="mt-2 h-4 w-20 animate-pulse rounded bg-muted"></div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {:else if app.collections.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <FileText class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No collections yet</h2>
        <p class="mb-6 max-w-sm text-center text-sm text-muted-foreground">
          Collections define your content types — like blog posts, products,
          pages, or anything else you need.
        </p>
        <Button onclick={() => (showCreate = true)}>
          <Plus class="mr-2 size-4" />
          Create your first collection
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each app.collections as collection}
        <Card.Root class="group relative transition-colors hover:bg-muted/50">
          <Card.Content class="py-6">
            <div class="flex items-start justify-between">
              <div class="flex items-center gap-3">
                <div
                  class="flex size-10 items-center justify-center rounded-lg bg-primary/10"
                >
                  <FileText class="size-5 text-primary" />
                </div>
                <div>
                  <p class="font-semibold">
                    {collection.label || collection.name}
                  </p>
                  <p class="text-xs text-muted-foreground">{collection.name}</p>
                </div>
              </div>
              <div class="flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                <Button
                  variant="ghost"
                  size="sm"
                  onclick={() =>
                    navigate(`/settings/collections/${collection.name}`)}
                >
                  <Settings class="size-4" />
                </Button>
              </div>
            </div>
            <div class="mt-4 flex items-center justify-between text-sm text-muted-foreground">
              <span>{collection.schema?.fields?.length ?? 0} fields</span>
              <button
                class="flex items-center gap-1 text-primary hover:underline"
                onclick={() => navigate(`/content/${collection.name}`)}
              >
                View entries
                <ArrowRight class="size-3" />
              </button>
            </div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<!-- Create collection dialog -->
<Dialog.Root bind:open={showCreate} onOpenChange={(open) => { if (!open) resetForm(); }}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>New collection</Dialog.Title>
      <Dialog.Description>
        Create a content type. You'll add fields next.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleCreate();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="col-label" class="text-sm font-medium">Label</label>
        <Input
          id="col-label"
          placeholder="e.g. Blog Posts"
          bind:value={newLabel}
          required
        />
      </div>
      <div class="space-y-2">
        <label for="col-name" class="text-sm font-medium">API name</label>
        <Input
          id="col-name"
          placeholder={autoName || "auto-generated from label"}
          bind:value={newName}
        />
        <p class="text-xs text-muted-foreground">
          Used in API URLs. Leave blank to auto-generate from label.
        </p>
      </div>
      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showCreate = false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={creating || !newLabel}>
          {creating ? "Creating..." : "Create collection"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
