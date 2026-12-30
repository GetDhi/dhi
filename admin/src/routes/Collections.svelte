<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { spacesApi, type CreateCollectionInput } from "$lib/api/spaces";
  import * as Card from "$lib/components/ui/card";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { Badge } from "$lib/components/ui/badge";
  import {
    FileText,
    Plus,
    Settings,
    ArrowRight,
    MoreHorizontal,
    Trash2,
    Copy,
  } from "@lucide/svelte";

  let deleteTarget = $state<string | null>(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let duplicating = $state<string | null>(null);

  async function handleDeleteCollection() {
    if (!app.currentSpace || !deleteTarget) return;
    deleting = true;
    try {
      await spacesApi.deleteCollection(app.currentSpace.slug, deleteTarget);
      toast.success(`Collection "${deleteTarget}" deleted`);
      await app.loadCollections();
      await app.refreshWebsiteURL();
      showDeleteDialog = false;
      deleteTarget = null;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to delete collection");
    } finally {
      deleting = false;
    }
  }

  async function handleDuplicateCollection(name: string, label: string) {
    if (!app.currentSpace) return;
    duplicating = name;
    try {
      const col = app.collections.find((c) => c.name === name);
      const input: CreateCollectionInput = {
        name: `${name}_copy`,
        label: `${label} (Copy)`,
        schema: col?.schema ?? { localized: false, fields: [] },
        settings: col?.settings,
      };
      await spacesApi.createCollection(app.currentSpace.slug, input);
      toast.success(`Collection "${label}" duplicated`);
      await app.loadCollections();
      await app.refreshWebsiteURL();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to duplicate");
    } finally {
      duplicating = null;
    }
  }

  let showCreate = $state(false);
  let newName = $state("");
  let newLabel = $state("");
  let creating = $state(false);

  const DEFAULT_COLLECTION_SCHEMA = {
    localized: false,
    fields: [
      {
        name: "title",
        label: "Title",
        type: "text",
        required: true,
      },
    ],
  } as const;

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
        schema: {
          localized: DEFAULT_COLLECTION_SCHEMA.localized,
          fields: DEFAULT_COLLECTION_SCHEMA.fields.map((field) => ({ ...field })),
        },
      };
      await spacesApi.createCollection(app.currentSpace.slug, input);
      toast.success(`Collection "${newLabel}" created`);
      await app.loadCollections();
      await app.refreshWebsiteURL();
      showCreate = false;
      resetForm();
      navigate(`/settings/collections/${name}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create collection");
    } finally {
      creating = false;
    }
  }

  function openCollectionSettings(name: string) {
    navigate(`/settings/collections/${name}`);
  }

  function openCollectionEntries(name: string) {
    navigate(`/content/${name}`);
  }

  function handleCollectionCardKeydown(event: KeyboardEvent, name: string) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      openCollectionSettings(name);
    }
  }
</script>

<div class="space-y-6" data-tour="collections">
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
        <Card.Root
          class="group relative cursor-pointer transition-colors hover:bg-muted/50"
          role="button"
          tabindex={0}
          onclick={() => openCollectionSettings(collection.name)}
          onkeydown={(event) => handleCollectionCardKeydown(event, collection.name)}
        >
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
                  onclick={(event) => {
                    event.stopPropagation();
                    openCollectionSettings(collection.name);
                  }}
                >
                  <Settings class="size-4" />
                </Button>
                <DropdownMenu.Root>
                  <DropdownMenu.Trigger>
                    <Button
                      variant="ghost"
                      size="sm"
                      class="size-8 p-0"
                      onclick={(event) => event.stopPropagation()}
                    >
                      <MoreHorizontal class="size-4" />
                    </Button>
                  </DropdownMenu.Trigger>
                  <DropdownMenu.Content align="end">
                    <DropdownMenu.Item
                      onclick={() => handleDuplicateCollection(collection.name, collection.label || collection.name)}
                      disabled={duplicating === collection.name}
                    >
                      <Copy class="size-4" />
                      <span>{duplicating === collection.name ? "Duplicating..." : "Duplicate"}</span>
                    </DropdownMenu.Item>
                    <DropdownMenu.Separator />
                    <DropdownMenu.Item
                      class="text-destructive"
                      onclick={() => {
                        deleteTarget = collection.name;
                        showDeleteDialog = true;
                      }}
                    >
                      <Trash2 class="size-4" />
                      <span>Delete</span>
                    </DropdownMenu.Item>
                  </DropdownMenu.Content>
                </DropdownMenu.Root>
              </div>
            </div>
            <div class="mt-4 flex items-center justify-between text-sm text-muted-foreground">
              <span>{collection.schema?.fields?.length ?? 0} fields</span>
              <button
                class="flex items-center gap-1 text-primary hover:underline"
                onclick={(event) => {
                  event.stopPropagation();
                  openCollectionEntries(collection.name);
                }}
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

    >
      <Dialog.Body>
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
      </Dialog.Body>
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

<!-- Delete collection dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete collection</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Delete the "{deleteTarget}" collection? Deletion is blocked while the collection still has entries,
          is referenced by relation fields, or is used by site settings.
        </AlertDialog.Description>
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleDeleteCollection}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete collection"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
