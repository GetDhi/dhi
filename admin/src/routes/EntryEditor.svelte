<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type Entry, type TranslationInfo } from "$lib/api/content";
  import {
    spacesApi,
    type Collection,
    type CollectionField,
    type CollectionSchema,
    type SiteSettings,
  } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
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
    Globe,
    Languages,
    Plus,
    Check,
    AlertCircle,
    Columns2,
    GripVertical,
    X,
  } from "@lucide/svelte";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import RelationPicker from "$lib/components/entries/RelationPicker.svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import { Copy, Calendar, Users, Lock } from "@lucide/svelte";
  import * as Avatar from "$lib/components/ui/avatar";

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
  let autosaveTimer: ReturnType<typeof setTimeout> | undefined;
  let lastSavedData = $state("");
  let autosaving = $state(false);

  // Localization state
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string }[]>([]);
  let defaultLocale = $state("en");
  let translations = $state<TranslationInfo[]>([]);
  let currentLocale = $state("");
  let showTranslateDialog = $state(false);
  let translateTargetLocale = $state("");
  let translateCopySource = $state(true);
  let creatingTranslation = $state(false);
  // Editing conflict / lock state (prototype)
  interface EditingUser {
    id: string;
    name: string;
    avatar?: string;
    since: string;
  }
  let otherEditor = $state<EditingUser | null>(null);
  let showTakeoverConfirm = $state(false);

  // Prototype: simulate another user editing after a delay
  $effect(() => {
    if (!isNew && entryId) {
      const timer = setTimeout(() => {
        // Simulate ~30% chance another user is editing
        if (Math.random() < 0.3) {
          otherEditor = {
            id: "u2",
            name: "Jane Cooper",
            avatar: undefined,
            since: new Date(Date.now() - 180000).toISOString(),
          };
        }
      }, 2000);
      return () => clearTimeout(timer);
    }
  });

  function takeoverEditing() {
    otherEditor = null;
    showTakeoverConfirm = false;
    toast.success("You now have the editing lock");
  }

  let showSideBySide = $state(false);
  let sideBySideLocale = $state("");
  let sideBySideData = $state<Record<string, unknown>>({});
  let loadingSideBySide = $state(false);

  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);

  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);
  let localizedFields = $derived(fields.filter((f) => f.localized));
  let sharedFields = $derived(fields.filter((f) => !f.localized));
  let missingLocales = $derived(
    availableLocales
      .filter((l) => l.code !== defaultLocale)
      .filter((l) => !translations.some((t) => t.locale === l.code)),
  );

  $effect(() => {
    if (app.currentSpace && collectionName) {
      load();
    }
  });

  async function load() {
    loading = true;
    try {
      const [colRes, spaceRes] = await Promise.all([
        spacesApi.getCollection(app.currentSpace!.slug, collectionName),
        spacesApi.get(app.currentSpace!.slug),
      ]);
      collection = colRes.collection;

      // Load localization settings
      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      localizationEnabled = settings.localization?.enabled ?? false;
      availableLocales = settings.localization?.locales ?? [];
      defaultLocale = settings.localization?.default_locale ?? "en";

      if (!isNew) {
        const entryRes = await contentApi.get(
          app.currentSpace!.slug,
          collectionName,
          entryId,
        );
        entry = entryRes.entry;
        formData = { ...entryRes.entry.data };
        status = entryRes.entry.status;
        currentLocale = entryRes.entry.locale || defaultLocale;
        lastSavedData = JSON.stringify(formData);

        // Load translations for this entry
        if (localizationEnabled && collectionLocalized) {
          try {
            const transRes = await contentApi.listTranslations(
              app.currentSpace!.slug,
              collectionName,
              entryId,
            );
            translations = transRes.translations ?? [];
          } catch {
            translations = entry.translations ?? [];
          }
        }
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
        currentLocale = defaultLocale;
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

  // Autosave: debounced draft save after 3 seconds of inactivity
  $effect(() => {
    if (isNew || !entry || saving || loading) return;
    const currentData = JSON.stringify(formData);
    if (currentData === lastSavedData) return;

    clearTimeout(autosaveTimer);
    autosaveTimer = setTimeout(() => {
      autoSave(currentData);
    }, 3000);

    return () => clearTimeout(autosaveTimer);
  });

  async function autoSave(dataSnapshot: string) {
    if (!app.currentSpace || isNew || saving || autosaving) return;
    autosaving = true;
    try {
      await contentApi.patch(
        app.currentSpace.slug,
        collectionName,
        entryId,
        { data: JSON.parse(dataSnapshot) },
      );
      lastSavedData = dataSnapshot;
    } catch {
      // Silently fail autosave — user can still manual save
    } finally {
      autosaving = false;
    }
  }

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
      lastSavedData = JSON.stringify(formData);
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

  async function createTranslation() {
    if (!app.currentSpace || !entry || !translateTargetLocale) return;
    creatingTranslation = true;
    try {
      const res = await contentApi.createTranslation(
        app.currentSpace.slug,
        collectionName,
        {
          source_entry_id: entry.id,
          locale: translateTargetLocale,
          status: "draft",
        },
      );
      toast.success(`Translation created for ${translateTargetLocale}`);
      showTranslateDialog = false;
      translateTargetLocale = "";
      // Navigate to the new translation entry
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create translation");
    } finally {
      creatingTranslation = false;
    }
  }

  function getLocaleLabel(code: string): string {
    return availableLocales.find((l) => l.code === code)?.label ?? code;
  }

  function getTranslationStatus(locale: string): "translated" | "draft" | "missing" {
    const t = translations.find((t) => t.locale === locale);
    if (!t) return "missing";
    return t.status === "published" ? "translated" : "draft";
  }

  async function loadSideBySideEntry(locale: string) {
    if (!app.currentSpace || !entry) return;
    loadingSideBySide = true;
    sideBySideLocale = locale;
    try {
      const t = translations.find((t) => t.locale === locale);
      if (t) {
        const res = await contentApi.get(
          app.currentSpace.slug,
          collectionName,
          t.entry_id,
        );
        sideBySideData = { ...res.entry.data };
      }
    } catch {
      toast.error("Failed to load translation for comparison");
      sideBySideData = {};
    } finally {
      loadingSideBySide = false;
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
  <!-- Editing conflict banner -->
  {#if otherEditor}
    <div class="flex items-center gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 dark:border-amber-700 dark:bg-amber-950/30">
      <Avatar.Root class="size-7">
        <Avatar.Fallback class="text-xs">{otherEditor.name.split(" ").map((n) => n[0]).join("")}</Avatar.Fallback>
      </Avatar.Root>
      <div class="flex-1">
        <p class="text-sm font-medium text-amber-800 dark:text-amber-300">
          {otherEditor.name} is currently editing this entry
        </p>
        <p class="text-xs text-amber-600 dark:text-amber-400">
          Started editing {new Date(otherEditor.since).toLocaleTimeString()}. Your changes may conflict.
        </p>
      </div>
      <Button
        variant="outline"
        size="sm"
        class="border-amber-400 text-amber-700 hover:bg-amber-100 dark:text-amber-300"
        onclick={() => (showTakeoverConfirm = true)}
      >
        <Lock class="mr-1.5 size-3" />
        Take over
      </Button>
    </div>
  {/if}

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
      {#if otherEditor}
        <Badge variant="outline" class="gap-1.5 border-amber-300 bg-amber-50 text-amber-700 dark:bg-amber-950/30 dark:text-amber-400">
          <Lock class="size-3" />
          {otherEditor.name} is editing
        </Badge>
      {/if}
      {#if autosaving}
        <span class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Loader2 class="size-3 animate-spin" />
          Saving...
        </span>
      {:else if !isNew && lastSavedData && lastSavedData !== JSON.stringify(formData)}
        <span class="text-xs text-muted-foreground">Unsaved changes</span>
      {/if}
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

  <!-- Locale switcher tab bar -->
  {#if !loading && !isNew && localizationEnabled && collectionLocalized}
    <div class="flex items-center gap-2 overflow-x-auto rounded-lg border bg-muted/30 p-1">
      <Globe class="ml-2 size-4 shrink-0 text-muted-foreground" />
      {#each availableLocales as locale}
        {#if locale.code === currentLocale}
          <div class="flex items-center gap-1.5 rounded-md bg-background px-3 py-1.5 text-sm font-medium shadow-sm">
            <span>{locale.label}</span>
            <code class="text-[10px] text-muted-foreground">{locale.code}</code>
            {#if locale.code === defaultLocale}
              <Badge variant="default" class="ml-1 text-[9px]">Default</Badge>
            {/if}
            {#if RTL_LOCALES.has(locale.code)}
              <Badge variant="outline" class="text-[9px]">RTL</Badge>
            {/if}
          </div>
        {:else}
          {@const tStatus = getTranslationStatus(locale.code)}
          {@const translation = translations.find((t) => t.locale === locale.code)}
          <button
            class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-background hover:text-foreground"
            onclick={() => {
              if (translation) {
                navigate(`/content/${collectionName}/${translation.entry_id}`);
              } else {
                translateTargetLocale = locale.code;
                showTranslateDialog = true;
              }
            }}
          >
            <span>{locale.label}</span>
            <code class="text-[10px]">{locale.code}</code>
            {#if tStatus === "translated"}
              <Check class="size-3 text-green-500" />
            {:else if tStatus === "draft"}
              <Badge variant="secondary" class="text-[9px]">draft</Badge>
            {:else}
              <AlertCircle class="size-3 text-orange-400" />
            {/if}
          </button>
        {/if}
      {/each}
      <div class="ml-auto flex shrink-0 items-center gap-1">
        {#if translations.length > 0}
          <Button
            variant="ghost"
            size="sm"
            class="h-7 text-xs"
            onclick={() => {
              const translated = translations.filter((t) => t.locale !== currentLocale);
              if (translated.length > 0) {
                showSideBySide = true;
                loadSideBySideEntry(translated[0].locale);
              }
            }}
          >
            <Columns2 class="mr-1 size-3" />
            Compare
          </Button>
        {/if}
        {#if missingLocales.length > 0}
          <Button
            variant="ghost"
            size="sm"
            class="h-7 text-xs"
            onclick={() => (showTranslateDialog = true)}
          >
            <Plus class="mr-1 size-3" />
            Translate
          </Button>
        {/if}
      </div>
    </div>
  {/if}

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
                  <!-- Linked entry cards -->
                  {#if formData[field.name]}
                    {@const ids = Array.isArray(formData[field.name]) ? formData[field.name] as string[] : [String(formData[field.name])]}
                    {#if ids.length > 0 && ids[0]}
                      <div class="space-y-1.5">
                        {#each ids as relId, ri}
                          <div class="flex items-center gap-2 rounded-md border bg-muted/30 px-3 py-1.5">
                            <GripVertical class="size-3.5 shrink-0 cursor-grab text-muted-foreground" />
                            <span class="flex-1 truncate font-mono text-xs">{relId}</span>
                            <Button
                              variant="ghost"
                              size="sm"
                              class="size-6 p-0 text-muted-foreground hover:text-destructive"
                              onclick={() => {
                                if (Array.isArray(formData[field.name])) {
                                  const next = (formData[field.name] as string[]).filter((_, i) => i !== ri);
                                  setField(field.name, next.length > 0 ? next : "");
                                } else {
                                  setField(field.name, "");
                                }
                              }}
                            >
                              <X class="size-3" />
                            </Button>
                          </div>
                        {/each}
                      </div>
                    {/if}
                  {/if}
                  <Button
                    variant="outline"
                    size="sm"
                    type="button"
                    class="w-full"
                    onclick={() => {
                      relationPickerField = field.name;
                      relationPickerTarget = field.target ?? "";
                      relationPickerOpen = true;
                    }}
                  >
                    <Plus class="mr-1.5 size-3.5" />
                    {formData[field.name] ? "Change selection" : "Select entry"}
                  </Button>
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

          <!-- Translation status -->
          {#if localizationEnabled && collectionLocalized}
            <Card.Root>
              <Card.Header>
                <Card.Title class="flex items-center gap-2 text-sm">
                  <Languages class="size-4" />
                  Translations
                </Card.Title>
              </Card.Header>
              <Card.Content class="space-y-2">
                <div class="flex items-center gap-2 text-xs text-muted-foreground">
                  <span>Current:</span>
                  <Badge variant="outline">{getLocaleLabel(currentLocale)}</Badge>
                </div>
                <Separator />
                <div class="space-y-1.5">
                  {#each availableLocales.filter((l) => l.code !== currentLocale) as locale}
                    {@const tStatus = getTranslationStatus(locale.code)}
                    {@const translation = translations.find((t) => t.locale === locale.code)}
                    <div class="flex items-center justify-between text-xs">
                      <span class="flex items-center gap-1.5">
                        {locale.label}
                        <code class="text-[10px] text-muted-foreground">{locale.code}</code>
                      </span>
                      {#if tStatus === "translated"}
                        <Badge variant="default" class="text-[9px]">
                          <Check class="mr-0.5 size-2.5" />
                          Published
                        </Badge>
                      {:else if tStatus === "draft"}
                        <button
                          class="cursor-pointer"
                          onclick={() => {
                            if (translation) navigate(`/content/${collectionName}/${translation.entry_id}`);
                          }}
                        >
                          <Badge variant="secondary" class="text-[9px]">Draft</Badge>
                        </button>
                      {:else}
                        <button
                          class="cursor-pointer"
                          onclick={() => {
                            translateTargetLocale = locale.code;
                            showTranslateDialog = true;
                          }}
                        >
                          <Badge variant="outline" class="text-[9px] text-orange-500">
                            <AlertCircle class="mr-0.5 size-2.5" />
                            Missing
                          </Badge>
                        </button>
                      {/if}
                    </div>
                  {/each}
                </div>
                {#if missingLocales.length > 0}
                  <Separator />
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full text-xs"
                    onclick={() => (showTranslateDialog = true)}
                  >
                    <Plus class="mr-1 size-3" />
                    Create translation
                  </Button>
                {/if}
              </Card.Content>
            </Card.Root>
          {/if}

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

<!-- Create Translation dialog -->
<Dialog.Root bind:open={showTranslateDialog}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Create translation</Dialog.Title>
      <Dialog.Description>
        Create a new translation for this entry
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <div class="space-y-2">
        <label for="translate-locale" class="text-sm font-medium">
          Target language
        </label>
        <Select.Root
          type="single"
          value={translateTargetLocale}
          onValueChange={(v) => {
            if (v) translateTargetLocale = v;
          }}
        >
          <Select.Trigger class="w-full">
            {translateTargetLocale
              ? getLocaleLabel(translateTargetLocale)
              : "Select language"}
          </Select.Trigger>
          <Select.Content>
            {#each missingLocales as locale}
              <Select.Item value={locale.code}>
                {locale.label}
                <span class="ml-1 text-muted-foreground">({locale.code})</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <label class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Copy source content</p>
          <p class="text-xs text-muted-foreground">
            Pre-fill the translation with the current entry's content
          </p>
        </div>
        <Switch
          checked={translateCopySource}
          onCheckedChange={(v) => (translateCopySource = v)}
        />
      </label>

      {#if translateTargetLocale && RTL_LOCALES.has(translateTargetLocale)}
        <div class="rounded-lg border border-orange-200 bg-orange-50 p-3 dark:border-orange-900 dark:bg-orange-950/30">
          <p class="text-xs text-orange-700 dark:text-orange-300">
            <Languages class="mb-0.5 mr-1 inline size-3" />
            {getLocaleLabel(translateTargetLocale)} uses right-to-left (RTL) text direction.
            The editor will adapt accordingly.
          </p>
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => (showTranslateDialog = false)}
      >
        Cancel
      </Button>
      <Button
        onclick={createTranslation}
        disabled={!translateTargetLocale || creatingTranslation}
      >
        {#if creatingTranslation}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Creating...
        {:else}
          <Globe class="mr-2 size-4" />
          Create translation
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Side-by-side translation comparison (prototype) -->
<Dialog.Root bind:open={showSideBySide}>
  <Dialog.Content class="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-4xl">
    <Dialog.Header>
      <Dialog.Title>Compare translations</Dialog.Title>
      <Dialog.Description>
        Side-by-side view of localizable fields
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <!-- Locale selector for right side -->
      <div class="flex items-center gap-3">
        <div class="flex-1 rounded-lg bg-muted/50 px-3 py-2 text-center text-sm font-medium">
          {getLocaleLabel(currentLocale)}
          <Badge variant="default" class="ml-2 text-[9px]">Current</Badge>
        </div>
        <span class="text-muted-foreground">vs</span>
        <div class="flex-1">
          <Select.Root
            type="single"
            value={sideBySideLocale}
            onValueChange={(v) => {
              if (v) loadSideBySideEntry(v);
            }}
          >
            <Select.Trigger class="w-full">
              {sideBySideLocale ? getLocaleLabel(sideBySideLocale) : "Select locale"}
            </Select.Trigger>
            <Select.Content>
              {#each translations.filter((t) => t.locale !== currentLocale) as t}
                <Select.Item value={t.locale}>
                  {getLocaleLabel(t.locale)}
                  <span class="ml-1 text-muted-foreground">({t.locale})</span>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>

      {#if loadingSideBySide}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-5 animate-spin text-muted-foreground" />
        </div>
      {:else if localizedFields.length === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          No localizable fields defined. Mark fields as "Localizable" in the schema builder.
        </p>
      {:else}
        <div class="space-y-3">
          {#each localizedFields as field}
            <div class="rounded-lg border">
              <div class="border-b bg-muted/30 px-3 py-1.5">
                <span class="text-xs font-medium">{field.label || field.name}</span>
                <span class="ml-1 text-[10px] text-muted-foreground">({field.type})</span>
              </div>
              <div class="grid grid-cols-2 divide-x">
                <div class="p-3">
                  <p class="mb-1 text-[10px] font-medium text-muted-foreground">
                    {getLocaleLabel(currentLocale)}
                  </p>
                  <p class="text-sm {RTL_LOCALES.has(currentLocale) ? 'text-right' : ''}">
                    {String(formData[field.name] ?? "—").slice(0, 200)}
                  </p>
                </div>
                <div class="p-3">
                  <p class="mb-1 text-[10px] font-medium text-muted-foreground">
                    {getLocaleLabel(sideBySideLocale)}
                  </p>
                  <p class="text-sm {RTL_LOCALES.has(sideBySideLocale) ? 'text-right' : ''}">
                    {String(sideBySideData[field.name] ?? "—").slice(0, 200)}
                  </p>
                </div>
              </div>
            </div>
          {/each}
        </div>
      {/if}

      <p class="text-center text-xs text-muted-foreground">
        Side-by-side editing will be available in a future update.
      </p>
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showSideBySide = false)}>
        Close
      </Button>
      {#if sideBySideLocale}
        {@const translation = translations.find((t) => t.locale === sideBySideLocale)}
        {#if translation}
          <Button
            onclick={() => {
              showSideBySide = false;
              navigate(`/content/${collectionName}/${translation.entry_id}`);
            }}
          >
            Edit {getLocaleLabel(sideBySideLocale)} version
          </Button>
        {/if}
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Takeover Confirmation Dialog -->
<AlertDialog.Root bind:open={showTakeoverConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over editing?</AlertDialog.Title>
      <AlertDialog.Description>
        {otherEditor?.name ?? "Another user"} is currently editing this entry. Taking over will lock them out and they may lose unsaved changes.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={takeoverEditing}>
        Take over
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
