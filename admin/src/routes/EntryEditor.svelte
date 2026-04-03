<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type Entry } from "$lib/api/content";
  import {
    spacesApi,
    type Collection,
    type CollectionField,
    type CollectionSchema,
  } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import * as Card from "$lib/components/ui/card";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Separator } from "$lib/components/ui/separator";
  import BlockEditor from "$lib/components/editor/BlockEditor.svelte";
  import {
    ArrowLeft,
    Save,
    Trash2,
    MoreHorizontal,
    Loader2,
  } from "@lucide/svelte";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import RelationPicker from "$lib/components/entries/RelationPicker.svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import { Copy, Calendar } from "@lucide/svelte";

  let {
    collectionName = "",
    entryId = "",
  }: { collectionName: string; entryId: string } = $props();

  let isNew = $derived(entryId === "new");

  let collection = $state<Collection | null>(null);
  let entry = $state<Entry | null>(null);
  let formData: Record<string, unknown> = $state({});
  let status: string = $state("draft");
  let loading = $state(true);
  let saving = $state(false);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let assetPickerOpen = $state(false);
  let assetPickerField = $state("");
  let relationPickerOpen = $state(false);
  let relationPickerField = $state("");
  let relationPickerTarget = $state("");
  let scheduledAt = $state("");
  let duplicating = $state(false);

  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);

  $effect(() => {
    if (app.currentSpace && collectionName) {
      load();
    }
  });

  async function load() {
    loading = true;
    try {
      const colRes = await spacesApi.getCollection(
        app.currentSpace!.slug,
        collectionName,
      );
      collection = colRes.collection;

      if (!isNew) {
        const entryRes = await contentApi.get(
          app.currentSpace!.slug,
          collectionName,
          entryId,
        );
        entry = entryRes.entry;
        formData = { ...entryRes.entry.data };
        status = entryRes.entry.status;
      } else {
        // Initialize defaults from schema
        formData = {};
        for (const field of colRes.collection.schema?.fields ?? []) {
          if (field.default !== undefined) {
            formData[field.name] = field.default;
          } else if (field.type === "boolean") {
            formData[field.name] = false;
          } else if (field.type === "blocks") {
            formData[field.name] = [];
          } else {
            formData[field.name] = "";
          }
        }
        status = "draft";
      }
    } catch {
      toast.error("Failed to load");
    } finally {
      loading = false;
    }
  }

  function setField(name: string, value: unknown) {
    formData = { ...formData, [name]: value };
  }

  function blockFieldToHtml(value: unknown): string {
    if (typeof value === "string") return value;
    if (!Array.isArray(value)) return "";

    return value
      .map((rawBlock) => {
        if (!rawBlock || typeof rawBlock !== "object") return "";
        const block = rawBlock as {
          type?: string;
          data?: Record<string, unknown>;
        };
        const data = block.data ?? {};

        switch (block.type) {
          case "heading": {
            const level = Math.min(
              6,
              Math.max(1, Number(data.level) || 2),
            );
            return `<h${level}>${escapeHtml(String(data.text ?? ""))}</h${level}>`;
          }
          case "quote": {
            const text = `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
            const citation = String(data.citation ?? "").trim();
            return `<blockquote>${text}${citation ? `<footer>${escapeHtml(citation)}</footer>` : ""}</blockquote>`;
          }
          case "code":
            return `<pre><code>${escapeHtml(String(data.code ?? ""))}</code></pre>`;
          case "image": {
            const assetId = String(data.asset_id ?? "").trim();
            const caption = String(data.caption ?? "").trim();
            const image = `<img src="/uploads/${escapeHtml(assetId)}" data-asset-id="${escapeHtml(assetId)}" alt="${escapeHtml(String(data.alt ?? ""))}">`;
            return `<figure>${image}${caption ? `<figcaption>${escapeHtml(caption)}</figcaption>` : ""}</figure>`;
          }
          default:
            return `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
        }
      })
      .join("");
  }

  function htmlToBlockField(html: string): Array<Record<string, unknown>> {
    const doc = new DOMParser().parseFromString(html || "", "text/html");
    const blocks: Array<Record<string, unknown>> = [];

    for (const child of doc.body.children) {
      const tag = child.tagName.toLowerCase();

      if (/^h[1-6]$/.test(tag)) {
        blocks.push({
          type: "heading",
          data: {
            text: child.textContent?.trim() ?? "",
            level: Number(tag.slice(1)),
          },
        });
        continue;
      }

      if (tag === "blockquote") {
        blocks.push({
          type: "quote",
          data: {
            text:
              child.querySelector("p")?.textContent?.trim() ??
              child.textContent?.trim() ??
              "",
            citation:
              child.querySelector("footer")?.textContent?.trim() ?? "",
          },
        });
        continue;
      }

      if (tag === "pre") {
        const code = child.querySelector("code");
        blocks.push({
          type: "code",
          data: {
            code: code?.textContent ?? child.textContent ?? "",
            language: "",
          },
        });
        continue;
      }

      if (tag === "figure") {
        const img = child.querySelector("img");
        if (img) {
          blocks.push({
            type: "image",
            data: {
              asset_id:
                img.getAttribute("data-asset-id") ||
                img.getAttribute("src")?.split("/").filter(Boolean).at(-1) ||
                "",
              alt: img.getAttribute("alt") ?? "",
              caption:
                child.querySelector("figcaption")?.textContent?.trim() ??
                "",
            },
          });
        }
        continue;
      }

      const text = child.textContent?.trim() ?? "";
      if (text) {
        blocks.push({ type: "paragraph", data: { text } });
      }
    }

    return blocks;
  }

  function escapeHtml(value: string): string {
    return value
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function generateSlug(source: string): string {
    return source
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  // Auto-fill slug fields when title changes
  $effect(() => {
    for (const field of fields) {
      if (field.type === "slug") {
        const titleField = fields.find(
          (f) => f.name === "title" || f.name === "name",
        );
        if (titleField && formData[titleField.name]) {
          const currentSlug = formData[field.name];
          if (!currentSlug || currentSlug === "") {
            formData[field.name] = generateSlug(
              String(formData[titleField.name]),
            );
          }
        }
      }
    }
  });

  async function handleSave() {
    if (!app.currentSpace) return;
    saving = true;
    try {
      const payload = { data: formData, status };
      if (isNew) {
        const res = await contentApi.create(
          app.currentSpace.slug,
          collectionName,
          payload,
        );
        toast.success("Entry created");
        navigate(`/content/${collectionName}/${res.entry.id}`);
      } else {
        await contentApi.update(
          app.currentSpace.slug,
          collectionName,
          entryId,
          payload,
        );
        toast.success("Entry saved");
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Save failed");
    } finally {
      saving = false;
    }
  }

  async function handleDelete() {
    if (!app.currentSpace || !entry) return;
    deleting = true;
    try {
      await contentApi.delete(
        app.currentSpace.slug,
        collectionName,
        entry.id,
      );
      toast.success("Entry deleted");
      navigate(`/content/${collectionName}`);
    } catch {
      toast.error("Failed to delete");
    } finally {
      deleting = false;
    }
  }

  async function changeStatus(newStatus: string) {
    if (!app.currentSpace || isNew) return;
    try {
      await contentApi.patch(
        app.currentSpace.slug,
        collectionName,
        entryId,
        { status: newStatus },
      );
      status = newStatus;
      toast.success(`Status changed to ${newStatus}`);
    } catch {
      toast.error("Failed to change status");
    }
  }

  async function handleDuplicate() {
    if (!app.currentSpace || !entry) return;
    duplicating = true;
    try {
      const res = await contentApi.create(
        app.currentSpace.slug,
        collectionName,
        { data: { ...formData }, status: "draft" },
      );
      toast.success("Entry duplicated");
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch {
      toast.error("Failed to duplicate entry");
    } finally {
      duplicating = false;
    }
  }

  async function handleSchedule() {
    if (!app.currentSpace || isNew || !scheduledAt) return;
    try {
      await contentApi.schedule(
        app.currentSpace.slug,
        collectionName,
        entryId,
        new Date(scheduledAt).toISOString(),
      );
      status = "scheduled";
      toast.success("Entry scheduled for publishing");
    } catch {
      toast.error("Failed to schedule entry");
    }
  }
</script>

<div class="mx-auto max-w-3xl space-y-6">
  <!-- Header -->
  <div class="flex items-center gap-4">
    <Button
      variant="ghost"
      size="sm"
      onclick={() => navigate(`/content/${collectionName}`)}
    >
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">
        {#if loading}
          Loading...
        {:else if isNew}
          New {collection?.label ?? collectionName} entry
        {:else}
          Edit entry
        {/if}
      </h1>
    </div>
    <div class="flex items-center gap-2">
      {#if !isNew}
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button variant="outline" size="sm">
              <MoreHorizontal class="size-4" />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end">
            <DropdownMenu.Item
              onclick={handleDuplicate}
              disabled={duplicating}
            >
              <Copy class="size-4" />
              <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
            </DropdownMenu.Item>
            <DropdownMenu.Separator />
            <DropdownMenu.Item
              class="text-destructive"
              onclick={() => (showDeleteDialog = true)}
            >
              <Trash2 class="size-4" />
              <span>Delete entry</span>
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      {/if}
      <Button onclick={handleSave} disabled={saving}>
        {#if saving}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Saving...
        {:else}
          <Save class="mr-2 size-4" />
          {isNew ? "Create" : "Save"}
        {/if}
      </Button>
    </div>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="grid gap-6 lg:grid-cols-[1fr_280px]">
      <!-- Main fields -->
      <div class="space-y-6">
        <Card.Root>
          <Card.Content class="space-y-5 pt-6">
            {#each fields as field}
              <div class="space-y-2">
                <label for="field-{field.name}" class="text-sm font-medium">
                  {field.label || field.name}
                  {#if field.required}
                    <span class="text-destructive">*</span>
                  {/if}
                </label>

                {#if field.type === "text" || field.type === "email" || field.type === "url" || field.type === "slug"}
                  <Input
                    id="field-{field.name}"
                    type={field.type === "email"
                      ? "email"
                      : field.type === "url"
                        ? "url"
                        : "text"}
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    placeholder={field.label}
                    required={field.required}
                  />
                  {#if field.type === "slug"}
                    <p class="text-xs text-muted-foreground">
                      Auto-generated from title. Edit to customize.
                    </p>
                  {/if}
                {:else if field.type === "rich_text"}
                  <BlockEditor
                    content={String(formData[field.name] ?? "")}
                    onchange={(html) => setField(field.name, html)}
                    placeholder="Start writing, or type / for commands..."
                  />
                {:else if field.type === "blocks"}
                  <BlockEditor
                    content={blockFieldToHtml(formData[field.name])}
                    onchange={(html) =>
                      setField(field.name, htmlToBlockField(html))}
                    placeholder="Start writing, or type / for commands..."
                  />
                {:else if field.type === "number"}
                  <Input
                    id="field-{field.name}"
                    type="number"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(
                        field.name,
                        e.currentTarget.value === ""
                          ? ""
                          : Number(e.currentTarget.value),
                      )}
                    placeholder={field.label}
                    required={field.required}
                  />
                {:else if field.type === "boolean"}
                  <div class="flex items-center gap-3">
                    <Switch
                      checked={Boolean(formData[field.name])}
                      onCheckedChange={(v) => setField(field.name, v)}
                    />
                    <span class="text-sm text-muted-foreground">
                      {formData[field.name] ? "Yes" : "No"}
                    </span>
                  </div>
                {:else if field.type === "datetime"}
                  <Input
                    id="field-{field.name}"
                    type="datetime-local"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    required={field.required}
                  />
                {:else if field.type === "select"}
                  <Select.Root
                    type="single"
                    value={String(formData[field.name] ?? "")}
                    onValueChange={(v) => setField(field.name, v)}
                  >
                    <Select.Trigger class="w-full">
                      {String(formData[field.name] || `Select ${field.label}`)}
                    </Select.Trigger>
                    <Select.Content>
                      {#if Array.isArray(field.options)}
                        {#each field.options as opt}
                          <Select.Item value={String(opt)}>
                            {String(opt)}
                          </Select.Item>
                        {/each}
                      {/if}
                    </Select.Content>
                  </Select.Root>
                {:else if field.type === "json"}
                  <textarea
                    id="field-{field.name}"
                    class="flex min-h-[120px] w-full rounded-md border border-input bg-transparent px-3 py-2 font-mono text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    value={typeof formData[field.name] === "string"
                      ? (formData[field.name] as string)
                      : JSON.stringify(formData[field.name], null, 2)}
                    oninput={(e) => {
                      try {
                        setField(
                          field.name,
                          JSON.parse(e.currentTarget.value),
                        );
                      } catch {
                        setField(field.name, e.currentTarget.value);
                      }
                    }}
                    placeholder={'{"key": "value"}'}
                  ></textarea>
                {:else if field.type === "relation"}
                  <div class="flex items-center gap-2">
                    <Input
                      id="field-{field.name}"
                      value={String(formData[field.name] ?? "")}
                      oninput={(e) =>
                        setField(field.name, e.currentTarget.value)}
                      placeholder="Entry ID"
                      class="flex-1"
                    />
                    <Button
                      variant="outline"
                      size="sm"
                      type="button"
                      onclick={() => {
                        relationPickerField = field.name;
                        relationPickerTarget = field.target ?? "";
                        relationPickerOpen = true;
                      }}
                    >
                      Browse
                    </Button>
                  </div>
                  {#if !field.target}
                    <p class="text-xs text-muted-foreground">
                      No target collection configured for this relation field.
                    </p>
                  {/if}
                {:else if field.type === "asset"}
                  <div class="flex items-center gap-2">
                    <Input
                      id="field-{field.name}"
                      value={String(formData[field.name] ?? "")}
                      oninput={(e) =>
                        setField(field.name, e.currentTarget.value)}
                      placeholder="Select or enter asset ID"
                      class="flex-1"
                    />
                    <Button
                      variant="outline"
                      size="sm"
                      type="button"
                      onclick={() => {
                        assetPickerField = field.name;
                        assetPickerOpen = true;
                      }}
                    >
                      Browse
                    </Button>
                  </div>
                {:else if field.type === "multiselect"}
                  <Input
                    id="field-{field.name}"
                    value={Array.isArray(formData[field.name])
                      ? (formData[field.name] as string[]).join(", ")
                      : String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(
                        field.name,
                        e.currentTarget.value
                          .split(",")
                          .map((s) => s.trim())
                          .filter(Boolean),
                      )}
                    placeholder="Comma-separated values"
                  />
                {:else}
                  <Input
                    id="field-{field.name}"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    placeholder={field.label}
                  />
                {/if}
              </div>
            {/each}

            {#if fields.length === 0}
              <p class="py-8 text-center text-sm text-muted-foreground">
                This collection has no fields. Add fields in the
                <button
                  class="text-primary underline"
                  onclick={() =>
                    navigate(`/settings/collections/${collectionName}`)}
                >
                  schema builder
                </button>.
              </p>
            {/if}
          </Card.Content>
        </Card.Root>
      </div>

      <!-- Sidebar -->
      <div class="space-y-4">
        <Card.Root>
          <Card.Header>
            <Card.Title class="text-sm">Status</Card.Title>
          </Card.Header>
          <Card.Content class="space-y-3">
            <div class="flex items-center gap-2">
              <Badge variant={status === "published" ? "default" : "secondary"}>
                {status}
              </Badge>
            </div>
            {#if !isNew}
              <Separator />
              <div class="flex flex-col gap-2">
                {#if status !== "published"}
                  <Button
                    size="sm"
                    variant="outline"
                    class="w-full"
                    onclick={() => changeStatus("published")}
                  >
                    Publish
                  </Button>
                {/if}
                {#if status !== "draft"}
                  <Button
                    size="sm"
                    variant="outline"
                    class="w-full"
                    onclick={() => changeStatus("draft")}
                  >
                    Revert to draft
                  </Button>
                {/if}
                {#if status !== "archived"}
                  <Button
                    size="sm"
                    variant="outline"
                    class="w-full"
                    onclick={() => changeStatus("archived")}
                  >
                    Archive
                  </Button>
                {/if}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>

        {#if !isNew && entry}
          <!-- Schedule -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Schedule</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if entry.scheduled_at}
                <p class="text-xs text-muted-foreground">
                  Scheduled for {new Date(entry.scheduled_at).toLocaleString()}
                </p>
              {/if}
              <div class="flex items-center gap-2">
                <Input
                  type="datetime-local"
                  bind:value={scheduledAt}
                  class="flex-1 text-xs"
                />
                <Button
                  variant="outline"
                  size="sm"
                  onclick={handleSchedule}
                  disabled={!scheduledAt}
                >
                  <Calendar class="size-4" />
                </Button>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Info -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Info</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-2 text-xs text-muted-foreground">
              <div class="flex justify-between">
                <span>ID</span>
                <span class="font-mono">{entry.id.slice(0, 12)}</span>
              </div>
              <div class="flex justify-between">
                <span>Slug</span>
                <span>{entry.slug || "—"}</span>
              </div>
              <div class="flex justify-between">
                <span>Version</span>
                <span>{entry.current_version}</span>
              </div>
              <div class="flex justify-between">
                <span>Created</span>
                <span>
                  {new Date(entry.created_at).toLocaleDateString()}
                </span>
              </div>
              <div class="flex justify-between">
                <span>Updated</span>
                <span>
                  {new Date(entry.updated_at).toLocaleDateString()}
                </span>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Version history -->
          <VersionHistory
            {collectionName}
            {entryId}
            currentVersion={entry.current_version}
            onrestored={() => load()}
          />
        {/if}
      </div>
    </div>
  {/if}
</div>

<!-- Delete dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete entry</AlertDialog.Title>
      <AlertDialog.Description>
        This action cannot be undone. The entry will be permanently deleted.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={handleDelete}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<!-- Asset picker -->
<AssetPicker
  bind:open={assetPickerOpen}
  onselect={(asset) => {
    setField(assetPickerField, asset.id);
    assetPickerOpen = false;
  }}
/>

<!-- Relation picker -->
{#if relationPickerTarget}
  <RelationPicker
    bind:open={relationPickerOpen}
    targetCollection={relationPickerTarget}
    selected={formData[relationPickerField]
      ? [String(formData[relationPickerField])]
      : []}
    onchange={(ids) => {
      setField(relationPickerField, ids[0] ?? "");
    }}
  />
{/if}
