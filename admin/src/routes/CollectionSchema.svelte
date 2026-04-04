<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    spacesApi,
    type Collection,
    type CollectionField,
  } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import { Separator } from "$lib/components/ui/separator";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    ArrowLeft,
    Plus,
    GripVertical,
    Pencil,
    Trash2,
    ChevronDown,
    ChevronUp,
    Languages,
    Globe,
    History,
    ListChecks,
  } from "@lucide/svelte";

  let { collectionName = "" }: { collectionName: string } = $props();

  let collection: Collection | null = $state(null);
  let fields: CollectionField[] = $state([]);
  let localizationEnabled = $state(false);
  let versioningEnabled = $state(true);
  let customStatuses = $state("draft, published, archived");
  let loading = $state(true);
  let saving = $state(false);
  let hasChanges = $state(false);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  // Field editor state
  let showFieldEditor = $state(false);
  let editingIndex = $state(-1);
  let fieldDraft: CollectionField = $state(emptyField());
  let draggedFieldIndex = $state<number | null>(null);
  let dragOverFieldIndex = $state<number | null>(null);

  const FIELD_TYPES = [
    { value: "text", label: "Text", description: "Short text, titles, names" },
    {
      value: "rich_text",
      label: "Rich Text",
      description: "Long-form content with formatting",
    },
    { value: "number", label: "Number", description: "Integer or decimal" },
    {
      value: "boolean",
      label: "Boolean",
      description: "True/false toggle",
    },
    {
      value: "datetime",
      label: "Date & Time",
      description: "Date, time, or both",
    },
    {
      value: "select",
      label: "Select",
      description: "Single choice from options",
    },
    {
      value: "multiselect",
      label: "Multi Select",
      description: "Multiple choices from options",
    },
    { value: "email", label: "Email", description: "Email address" },
    { value: "url", label: "URL", description: "Web address" },
    {
      value: "slug",
      label: "Slug",
      description: "URL-safe identifier (auto from title)",
    },
    {
      value: "json",
      label: "JSON",
      description: "Raw JSON data",
    },
    {
      value: "relation",
      label: "Relation",
      description: "Reference to another collection",
    },
    {
      value: "asset",
      label: "Asset",
      description: "Image, file, or media reference",
    },
    {
      value: "blocks",
      label: "Blocks",
      description: "Block editor content (TipTap)",
    },
  ];

  function emptyField(): CollectionField {
    return {
      name: "",
      type: "text",
      label: "",
      required: false,
      unique: false,
    };
  }

  // Load collection data
  $effect(() => {
    if (app.currentSpace && collectionName) {
      loadCollection();
    }
  });

  async function loadCollection() {
    loading = true;
    try {
      const res = await spacesApi.getCollection(
        app.currentSpace!.slug,
        collectionName,
      );
      collection = res.collection;
      fields = [...(res.collection.schema?.fields ?? [])];
      localizationEnabled = res.collection.schema?.localized ?? false;
    } catch (err) {
      toast.error("Failed to load collection");
    } finally {
      loading = false;
    }
  }

  function openAddField() {
    editingIndex = -1;
    fieldDraft = emptyField();
    showFieldEditor = true;
  }

  function openEditField(index: number) {
    editingIndex = index;
    fieldDraft = { ...fields[index] };
    showFieldEditor = true;
  }

  function autoFieldName(label: string): string {
    return label
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/^_|_$/g, "");
  }

  function saveField() {
    if (!fieldDraft.label) return;
    if (!fieldDraft.name) {
      fieldDraft.name = autoFieldName(fieldDraft.label);
    }

    if (editingIndex >= 0) {
      fields[editingIndex] = { ...fieldDraft };
    } else {
      fields.push({ ...fieldDraft });
    }

    hasChanges = true;
    showFieldEditor = false;
  }

  function removeField(index: number) {
    fields.splice(index, 1);
    fields = fields;
    hasChanges = true;
  }

  function moveField(index: number, direction: -1 | 1) {
    const newIndex = index + direction;
    if (newIndex < 0 || newIndex >= fields.length) return;
    const temp = fields[index];
    fields[index] = fields[newIndex];
    fields[newIndex] = temp;
    fields = fields;
    hasChanges = true;
  }

  function reorderField(fromIndex: number, toIndex: number) {
    if (
      fromIndex === toIndex ||
      fromIndex < 0 ||
      toIndex < 0 ||
      fromIndex >= fields.length ||
      toIndex >= fields.length
    ) {
      return;
    }

    const nextFields = [...fields];
    const [movedField] = nextFields.splice(fromIndex, 1);
    nextFields.splice(toIndex, 0, movedField);
    fields = nextFields;
    hasChanges = true;
  }

  function handleFieldDragStart(event: DragEvent, index: number) {
    draggedFieldIndex = index;
    dragOverFieldIndex = index;
    event.dataTransfer?.setData("text/plain", String(index));
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = "move";
    }
  }

  function handleFieldDragOver(event: DragEvent, index: number) {
    event.preventDefault();
    dragOverFieldIndex = index;
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
  }

  function handleFieldDrop(event: DragEvent, index: number) {
    event.preventDefault();
    const fromIndex =
      draggedFieldIndex ?? Number(event.dataTransfer?.getData("text/plain"));

    if (Number.isInteger(fromIndex)) {
      reorderField(fromIndex, index);
    }

    draggedFieldIndex = null;
    dragOverFieldIndex = null;
  }

  function handleFieldDragEnd() {
    draggedFieldIndex = null;
    dragOverFieldIndex = null;
  }

  async function handleSave() {
    if (!app.currentSpace || !collection) return;

    saving = true;
    toast.info(
      "Collection update API not yet available — schema saved locally only.",
    );
    saving = false;
    hasChanges = false;
  }
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center gap-4">
    <Button
      variant="ghost"
      size="sm"
      onclick={() => navigate("/settings/collections")}
    >
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">
        {#if loading}
          Loading...
        {:else}
          {collection?.label ?? collectionName}
        {/if}
      </h1>
      <p class="text-sm text-muted-foreground">
        Configure schema and fields for this collection
      </p>
    </div>
    {#if hasChanges}
      <Button onclick={handleSave} disabled={saving}>
        {saving ? "Saving..." : "Save changes"}
      </Button>
    {/if}
  </div>

  {#if loading}
    <div class="space-y-4">
      {#each [1, 2, 3] as _}
        <div class="h-16 animate-pulse rounded-lg bg-muted"></div>
      {/each}
    </div>
  {:else}
    <!-- Fields list -->
    <Card.Root>
      <Card.Header class="flex flex-row items-center justify-between">
        <div>
          <Card.Title>Fields</Card.Title>
          <Card.Description>
            Define the structure of entries in this collection
          </Card.Description>
        </div>
        <Button size="sm" onclick={openAddField}>
          <Plus class="mr-2 size-4" />
          Add field
        </Button>
      </Card.Header>
      <Card.Content>
        {#if fields.length === 0}
          <div
            class="flex flex-col items-center justify-center rounded-lg border border-dashed py-12"
          >
            <p class="mb-1 font-medium text-muted-foreground">No fields yet</p>
            <p class="mb-4 text-sm text-muted-foreground">
              Add fields to define what data each entry contains
            </p>
            <Button variant="outline" size="sm" onclick={openAddField}>
              <Plus class="mr-2 size-4" />
              Add first field
            </Button>
          </div>
        {:else}
          <div class="space-y-2" role="list" aria-label="Collection fields">
            {#each fields as field, i}
              <div
                role="listitem"
                class={[
                  "flex items-center gap-3 rounded-lg border px-4 py-3 transition-colors",
                  dragOverFieldIndex === i
                    ? "border-primary bg-muted/70"
                    : "hover:bg-muted/50",
                  draggedFieldIndex === i ? "opacity-60" : "",
                ]
                  .filter(Boolean)
                  .join(" ")}
                ondragover={(event) => handleFieldDragOver(event, i)}
                ondrop={(event) => handleFieldDrop(event, i)}
              >
                <button
                  type="button"
                  class="shrink-0 cursor-grab text-muted-foreground active:cursor-grabbing"
                  draggable="true"
                  aria-label={`Drag ${field.label || field.name} to reorder`}
                  ondragstart={(event) => handleFieldDragStart(event, i)}
                  ondragend={handleFieldDragEnd}
                >
                  <GripVertical class="size-4" />
                </button>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="font-medium">{field.label || field.name}</span>
                    {#if field.required}
                      <span
                        class="rounded bg-orange-500/10 px-1.5 py-0.5 text-[10px] font-medium text-orange-600 dark:text-orange-400"
                        >required</span
                      >
                    {/if}
                    {#if field.unique}
                      <span
                        class="rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] font-medium text-blue-600 dark:text-blue-400"
                        >unique</span
                      >
                    {/if}
                    {#if field.localized}
                      <span
                        class="rounded bg-green-500/10 px-1.5 py-0.5 text-[10px] font-medium text-green-600 dark:text-green-400"
                        >localized</span
                      >
                    {/if}
                  </div>
                  <p class="text-xs text-muted-foreground">
                    {field.name}
                    <span class="text-muted-foreground/60">·</span>
                    {FIELD_TYPES.find((t) => t.value === field.type)?.label ??
                      field.type}
                  </p>
                </div>
                <div class="flex items-center gap-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => moveField(i, -1)}
                    disabled={i === 0}
                  >
                    <ChevronUp class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => moveField(i, 1)}
                    disabled={i === fields.length - 1}
                  >
                    <ChevronDown class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => openEditField(i)}
                  >
                    <Pencil class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0 text-destructive hover:text-destructive"
                    onclick={() => removeField(i)}
                  >
                    <Trash2 class="size-4" />
                  </Button>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <!-- Localization -->
    <Card.Root>
      <Card.Header>
        <div class="flex items-center gap-3">
          <div class="flex size-9 items-center justify-center rounded-lg bg-primary/10">
            <Languages class="size-4 text-primary" />
          </div>
          <div>
            <Card.Title>Localization</Card.Title>
            <Card.Description>Enable multi-language content for this collection</Card.Description>
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Enable localization</p>
            <p class="text-xs text-muted-foreground">
              Allow entries to have translations in multiple languages
            </p>
          </div>
          <Switch
            checked={localizationEnabled}
            onCheckedChange={(v) => {
              localizationEnabled = v;
              hasChanges = true;
            }}
          />
        </div>
        {#if localizationEnabled}
          <div class="rounded-lg border border-dashed p-3">
            <p class="text-xs text-muted-foreground">
              <Globe class="mb-0.5 mr-1 inline size-3" />
              Mark individual fields as "Localizable" to allow per-language values.
              Non-localized fields are shared across all translations.
              Configure available languages in
              <button class="text-primary underline" onclick={() => navigate("/settings/localization")}>
                Localization settings
              </button>.
            </p>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <!-- Collection settings -->
    <Card.Root>
      <Card.Header>
        <div class="flex items-center gap-3">
          <div class="flex size-9 items-center justify-center rounded-lg bg-muted">
            <ListChecks class="size-4 text-muted-foreground" />
          </div>
          <div>
            <Card.Title>Collection Settings</Card.Title>
            <Card.Description>Entry statuses and versioning</Card.Description>
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="space-y-2">
          <label for="col-statuses" class="text-sm font-medium">
            Entry Statuses
          </label>
          <Input
            id="col-statuses"
            placeholder="draft, published, archived"
            bind:value={customStatuses}
            oninput={() => (hasChanges = true)}
          />
          <p class="text-xs text-muted-foreground">
            Comma-separated list of statuses available for entries in this collection.
          </p>
        </div>
        <Separator />
        <div class="flex items-center justify-between">
          <div>
            <div class="flex items-center gap-2">
              <History class="size-4 text-muted-foreground" />
              <p class="text-sm font-medium">Versioning</p>
            </div>
            <p class="text-xs text-muted-foreground">
              Keep a history of changes for each entry
            </p>
          </div>
          <Switch
            checked={versioningEnabled}
            onCheckedChange={(v) => {
              versioningEnabled = v;
              hasChanges = true;
            }}
          />
        </div>
      </Card.Content>
    </Card.Root>

    <!-- Collection info card -->
    <Card.Root>
      <Card.Header>
        <Card.Title>Collection info</Card.Title>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <label for="col-info-label" class="text-sm font-medium">Label</label>
            <Input id="col-info-label" value={collection?.label ?? ""} disabled />
          </div>
          <div class="space-y-2">
            <label for="col-info-name" class="text-sm font-medium">API name</label>
            <Input id="col-info-name" value={collection?.name ?? ""} disabled />
          </div>
        </div>
        <p class="text-xs text-muted-foreground">
          Collection update is not yet supported by the backend API.
        </p>
      </Card.Content>
    </Card.Root>

    <!-- Danger zone -->
    <Card.Root class="border-destructive/30">
      <Card.Header>
        <Card.Title class="text-destructive">Danger Zone</Card.Title>
      </Card.Header>
      <Card.Content class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Delete this collection</p>
          <p class="text-xs text-muted-foreground">
            Permanently remove the collection and all its entries.
          </p>
        </div>
        <Button
          variant="destructive"
          size="sm"
          onclick={() => (showDeleteDialog = true)}
        >
          <Trash2 class="mr-2 size-4" />
          Delete collection
        </Button>
      </Card.Content>
    </Card.Root>
  {/if}
</div>

<!-- Field editor dialog -->
<Dialog.Root
  bind:open={showFieldEditor}
  onOpenChange={(open) => {
    if (!open) fieldDraft = emptyField();
  }}
>
  <Dialog.Content
    class="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-lg"
  >
    <Dialog.Header>
      <Dialog.Title>
        {editingIndex >= 0 ? "Edit field" : "Add field"}
      </Dialog.Title>
      <Dialog.Description>
        Configure the field properties
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        saveField();
      }}
      class="space-y-4"
    >
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <label for="field-label" class="text-sm font-medium">Label</label>
          <Input
            id="field-label"
            placeholder="e.g. Title"
            bind:value={fieldDraft.label}
            required
          />
        </div>
        <div class="space-y-2">
          <label for="field-name" class="text-sm font-medium">API name</label>
          <Input
            id="field-name"
            placeholder={autoFieldName(fieldDraft.label) || "auto-generated"}
            bind:value={fieldDraft.name}
          />
        </div>
      </div>

      <div class="space-y-2">
        <label for="field-type" class="text-sm font-medium">Type</label>
        <Select.Root
          type="single"
          value={fieldDraft.type}
          onValueChange={(v) => {
            if (v) fieldDraft.type = v;
          }}
        >
          <Select.Trigger class="w-full">
            {FIELD_TYPES.find((t) => t.value === fieldDraft.type)?.label ??
              "Select type"}
          </Select.Trigger>
          <Select.Content>
            {#each FIELD_TYPES as ft}
              <Select.Item value={ft.value}>
                <div>
                  <div>{ft.label}</div>
                  <div class="text-xs text-muted-foreground">
                    {ft.description}
                  </div>
                </div>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      {#if fieldDraft.type === "relation"}
        <div class="space-y-2">
          <label for="field-target" class="text-sm font-medium">
            Target collection
          </label>
          <Select.Root
            type="single"
            value={fieldDraft.target ?? ""}
            onValueChange={(v) => {
              if (v) fieldDraft.target = v;
            }}
          >
            <Select.Trigger class="w-full">
              {fieldDraft.target || "Select collection"}
            </Select.Trigger>
            <Select.Content>
              {#each app.collections as col}
                <Select.Item value={col.name}>{col.label || col.name}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      {/if}

      <Separator />

      <div class="flex flex-col gap-4">
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Required</p>
            <p class="text-xs text-muted-foreground">
              Entry cannot be saved without this field
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.required ?? false,
            (v) => (fieldDraft.required = v)
          } />
        </label>
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Unique</p>
            <p class="text-xs text-muted-foreground">
              No two entries can have the same value
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.unique ?? false,
            (v) => (fieldDraft.unique = v)
          } />
        </label>
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Localizable</p>
            <p class="text-xs text-muted-foreground">
              Can have different values per language
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.localized ?? false,
            (v) => (fieldDraft.localized = v)
          } />
        </label>
      </div>

      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showFieldEditor = false)}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={!fieldDraft.label}>
          {editingIndex >= 0 ? "Update field" : "Add field"}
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
      <AlertDialog.Description>
        Are you sure you want to delete "{collection?.label ?? collectionName}"?
        This will permanently remove all entries. This action cannot be undone.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={() => {
          toast.info("Collection delete API not yet available.");
          showDeleteDialog = false;
        }}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete collection"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
