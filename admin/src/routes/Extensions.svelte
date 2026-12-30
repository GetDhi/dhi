<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { extensionsApi, type Extension } from "$lib/api/extensions";
  import { formatDateTime } from "$lib/regional/index.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Switch from "$lib/components/ui/switch";
  import {
    Puzzle,
    Search,
    Download,
    Trash2,
    Loader2,
    Package,
    Globe,
    BarChart3,
    Image,
    Mail,
    Code,
    FileText,
    Palette,
    Blocks,
    BellRing,
    MessageSquare,
    MousePointerClick,
    X,
  } from "@lucide/svelte";
  import {
    extensionNodeSupportLabel,
    extensionNodeSupportLevel,
    extensionNodeSupportMode,
    extensionNodeSupportModeLabel,
  } from "$lib/editor/extension-nodes";
  import {
    extensionSupportLevelBadgeVariant,
    extensionSupportModeBadgeVariant,
    groupedSupportSurfaces,
  } from "$lib/editor/extension-support-audit";

  let activeTab = $state("available");
  let searchQuery = $state("");
  let filterCategory = $state("");
  let loading = $state(true);
  let loadError = $state("");
  let extensions = $state<Extension[]>([]);
  let busy = $state<Record<string, boolean>>({});
  let rowErrors = $state<Record<string, string>>({});
  let showDetails = $state(false);
  let detailsTarget = $state<Extension | null>(null);
  let settingsDraft = $state<Record<string, unknown>>({});
  let settingsError = $state("");
  let showUninstall = $state(false);
  let uninstallTarget = $state<Extension | null>(null);
  let uninstallError = $state("");
  let loadToken = 0;
  const supportSurfaceGroups = groupedSupportSurfaces();
  const iconMap = {
    palette: Palette,
    blocks: Blocks,
    "bell-ring": BellRing,
    globe: Globe,
    analytics: BarChart3,
    image: Image,
    mail: Mail,
    code: Code,
    file: FileText,
    puzzle: Puzzle,
    "message-square": MessageSquare,
    "mouse-pointer-click": MousePointerClick,
    package: Package,
  } as const;

  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_site));
  const installedExtensions = $derived(extensions.filter((item) => item.installed));
  const categories = $derived(
    [...new Set(extensions.map((item) => item.category).filter(Boolean) as string[])].sort(),
  );
  const filteredExtensions = $derived.by(() => {
    const query = searchQuery.trim().toLowerCase();
    return extensions.filter(
      (item) =>
        (activeTab !== "installed" || item.installed) &&
        (!filterCategory || item.category === filterCategory) &&
        (!query ||
          [item.name, item.description, item.author, item.category, ...(item.tags ?? [])].some(
            (value) => value?.toLowerCase().includes(query),
          )),
    );
  });
  const settingsDirty = $derived(
    detailsTarget !== null &&
      JSON.stringify(settingsDraft) !== JSON.stringify(detailsTarget.settings ?? {}),
  );

  $effect(() => {
    const slug = app.currentSpace?.slug;
    untrack(() => {
      extensions = [];
      busy = {};
      rowErrors = {};
      showDetails = false;
      showUninstall = false;
      detailsTarget = null;
      uninstallTarget = null;
      filterCategory = "";
      if (slug) void loadExtensions(slug);
      else {
        loadToken++;
        loading = false;
        loadError = "";
      }
    });
  });

  function message(error: unknown, fallback: string) {
    return error instanceof Error ? error.message : fallback;
  }

  async function loadExtensions(slug = app.currentSpace?.slug) {
    if (!slug) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    try {
      const res = await extensionsApi.list(slug);
      if (token === loadToken && app.currentSpace?.slug === slug) extensions = res.extensions ?? [];
    } catch (error) {
      if (token === loadToken) loadError = message(error, "Extensions could not be loaded.");
    } finally {
      if (token === loadToken) loading = false;
    }
  }

  function iconFor(extension: Extension) {
    return iconMap[extension.icon?.toLowerCase() as keyof typeof iconMap] || Package;
  }

  function contributionSummary(extension: Extension) {
    return [
      [extension.field_types?.length ?? 0, "field"],
      [extension.node_types?.length ?? 0, "block"],
      [extension.action_types?.length ?? 0, "action"],
    ]
      .filter(([count]) => Number(count) > 0)
      .map(([count, label]) => `${count} ${label}${count === 1 ? "" : "s"}`)
      .join(" · ");
  }

  function openDetails(extension: Extension) {
    detailsTarget = extension;
    settingsDraft = structuredClone($state.snapshot(extension.settings ?? {}));
    settingsError = "";
    showDetails = true;
  }

  function applyUpdate(updated: Extension) {
    extensions = extensions.map((item) => (item.key === updated.key ? updated : item));
    if (detailsTarget?.key === updated.key) detailsTarget = updated;
  }

  async function installExtension(extension: Extension, settings?: Record<string, unknown>) {
    const slug = app.currentSpace?.slug;
    const token = loadToken;
    if (!slug || !canManage || busy[extension.key]) return;
    busy[extension.key] = true;
    rowErrors[extension.key] = "";
    settingsError = "";
    try {
      const res = await extensionsApi.install(slug, extension.key, settings);
      if (token !== loadToken || app.currentSpace?.slug !== slug) return;
      applyUpdate(res.extension);
      if (settings !== undefined) showDetails = false;
      toast.success(`${extension.name} installed`);
    } catch (error) {
      if (token === loadToken && app.currentSpace?.slug === slug) {
        const text = message(error, "Installation failed.");
        if (settings !== undefined) settingsError = text;
        else rowErrors[extension.key] = text;
      }
    } finally {
      if (token === loadToken && app.currentSpace?.slug === slug) busy[extension.key] = false;
    }
  }

  async function updateExtension(
    extension: Extension,
    enabled: boolean,
    settings?: Record<string, unknown>,
  ) {
    const slug = app.currentSpace?.slug;
    const token = loadToken;
    if (!slug || !canManage || busy[extension.key]) return;
    const previousEnabled = extension.enabled;
    if (settings === undefined) extension.enabled = enabled;
    busy[extension.key] = true;
    rowErrors[extension.key] = "";
    settingsError = "";
    try {
      const res = await extensionsApi.update(slug, extension.key, {
        enabled,
        ...(settings === undefined ? {} : { settings }),
      });
      if (token !== loadToken || app.currentSpace?.slug !== slug) return;
      applyUpdate(res.extension);
      if (settings !== undefined) {
        settingsDraft = structuredClone(res.extension.settings ?? {});
        showDetails = false;
      }
      toast.success(
        settings !== undefined
          ? `${extension.name} settings saved`
          : `${extension.name} ${enabled ? "enabled" : "disabled"}`,
      );
    } catch (error) {
      if (token !== loadToken || app.currentSpace?.slug !== slug) return;
      if (settings === undefined) extension.enabled = previousEnabled;
      const text = message(error, "Extension could not be updated.");
      if (settings !== undefined) settingsError = text;
      else rowErrors[extension.key] = text;
    } finally {
      if (token === loadToken && app.currentSpace?.slug === slug) busy[extension.key] = false;
    }
  }

  async function uninstallExtension() {
    const slug = app.currentSpace?.slug;
    const token = loadToken;
    const target = uninstallTarget;
    if (!slug || !target || !canManage || busy[target.key]) return;
    busy[target.key] = true;
    uninstallError = "";
    try {
      await extensionsApi.uninstall(slug, target.key);
      if (token !== loadToken || app.currentSpace?.slug !== slug) return;
      extensions = extensions.map((item) =>
        item.key === target.key
          ? {
              ...item,
              installed: false,
              enabled: false,
              settings: {},
              installed_at: undefined,
              updated_at: undefined,
              installed_version: undefined,
            }
          : item,
      );
      rowErrors[target.key] = "";
      showUninstall = false;
      toast.success(`${target.name} uninstalled`);
      // Restore the deployment's defaults for a later installation.
      busy[target.key] = false;
      await loadExtensions(slug);
    } catch (error) {
      if (token === loadToken && app.currentSpace?.slug === slug)
        uninstallError = message(error, "Extension could not be uninstalled.");
    } finally {
      if (token === loadToken && app.currentSpace?.slug === slug) busy[target.key] = false;
    }
  }
</script>

{#snippet results()}
  <div class="pt-4" aria-busy={loading}>
    {#if loading}
      <div
        class="flex min-h-40 items-center justify-center gap-2 text-sm text-muted-foreground"
        role="status"
      >
        <Loader2 class="size-4 animate-spin" />Loading extensions…
      </div>
    {:else if loadError}
      <div
        class="flex min-h-40 flex-col items-center justify-center gap-3 rounded-lg border p-4 text-center"
      >
        <p role="alert" class="text-sm text-destructive">{loadError}</p>
        <Button variant="outline" size="sm" onclick={() => loadExtensions()}>Retry</Button>
      </div>
    {:else if !filteredExtensions.length}
      <div
        class="flex min-h-48 flex-col items-center justify-center gap-3 rounded-lg border p-6 text-center"
      >
        <Puzzle class="size-8 text-muted-foreground" />
        <h2 class="text-sm font-medium">
          {searchQuery.trim() || filterCategory
            ? "No matching extensions"
            : activeTab === "installed"
              ? "No extensions installed"
              : "No extensions available"}
        </h2>
        {#if searchQuery.trim() || filterCategory}
          <Button
            variant="outline"
            size="sm"
            onclick={() => {
              searchQuery = "";
              filterCategory = "";
            }}
          >
            Clear filters
          </Button>
        {:else if activeTab === "installed"}
          <Button variant="outline" size="sm" onclick={() => (activeTab = "available")}>
            Browse available extensions
          </Button>
        {/if}
      </div>
    {:else}
      <div class="divide-y rounded-lg border">
        {#each filteredExtensions as extension (extension.key)}
          {@const Icon = iconFor(extension)}
          <article class="space-y-3 p-4" aria-label={extension.name}>
            <div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex min-w-0 gap-3">
                <div class="flex size-9 shrink-0 items-center justify-center rounded-md bg-muted">
                  <Icon class="size-4 text-muted-foreground" />
                </div>
                <div class="min-w-0 space-y-1">
                  <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <h2 class="break-words text-sm font-medium">{extension.name}</h2>
                    <span class="text-xs text-muted-foreground">v{extension.version}</span>
                    {#if extension.unavailable}<Badge variant="destructive" class="text-xs">
                        Unavailable
                      </Badge>
                    {:else if extension.installed}<Badge variant="secondary" class="text-xs">
                        {extension.enabled ? "Enabled" : "Disabled"}
                      </Badge>{/if}
                  </div>
                  <p class="break-words text-sm text-muted-foreground">{extension.description}</p>
                  <p class="text-xs text-muted-foreground">
                    {[extension.category, contributionSummary(extension), extension.author]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                  {#if extension.node_types?.some((node) => extensionNodeSupportLevel(node) !== "complete")}
                    <p class="text-xs text-amber-700 dark:text-amber-400">
                      Some blocks have limited editor support. Review details before use.
                    </p>
                  {/if}
                </div>
              </div>
              <div class="flex shrink-0 flex-wrap items-center gap-2 lg:justify-end">
                {#if extension.installed && canManage && !extension.unavailable}
                  <Switch.Root
                    aria-label={`Enable ${extension.name}`}
                    checked={extension.enabled}
                    disabled={busy[extension.key]}
                    onCheckedChange={(enabled) => updateExtension(extension, enabled)}
                  />
                {/if}
                <Button
                  variant="outline"
                  size="sm"
                  disabled={busy[extension.key]}
                  onclick={() => openDetails(extension)}
                >
                  {extension.installed && canManage && extension.settings_fields?.length
                    ? "Settings"
                    : "Details"}
                </Button>
                {#if canManage && !extension.unavailable}
                  {#if extension.installed}
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label={`Uninstall ${extension.name}`}
                      title={`Uninstall ${extension.name}`}
                      disabled={busy[extension.key]}
                      onclick={() => {
                        uninstallTarget = extension;
                        uninstallError = "";
                        showUninstall = true;
                      }}
                    >
                      <Trash2 class="size-4 text-destructive" />
                    </Button>
                  {:else}
                    <Button
                      size="sm"
                      disabled={busy[extension.key]}
                      onclick={() =>
                        extension.settings_fields?.length
                          ? openDetails(extension)
                          : installExtension(extension)}
                    >
                      {#if busy[extension.key]}<Loader2
                          class="size-4 animate-spin"
                        />{:else}<Download class="size-4" />{/if}
                      {busy[extension.key] ? "Installing…" : "Install"}
                    </Button>
                  {/if}
                {/if}
                {#if busy[extension.key] && extension.installed}<span
                    role="status"
                    class="text-xs text-muted-foreground"
                  >
                    Saving…
                  </span>{/if}
              </div>
            </div>
            {#if rowErrors[extension.key]}<p role="alert" class="text-sm text-destructive">
                {rowErrors[extension.key]}
              </p>{/if}
          </article>
        {/each}
      </div>
      <p class="mt-3 text-xs text-muted-foreground" role="status">
        {filteredExtensions.length} extension{filteredExtensions.length === 1 ? "" : "s"}
      </p>
    {/if}
  </div>
{/snippet}

<div class="space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Extensions</h1>
  <Tabs.Root bind:value={activeTab}>
    <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
      <Tabs.List aria-label="Extensions" class="h-auto max-w-full flex-wrap justify-start">
        <Tabs.Trigger value="available">Available</Tabs.Trigger>
        <Tabs.Trigger value="installed">
          Installed
          {#if installedExtensions.length}
            <Badge variant="secondary" class="ml-1.5 text-xs">{installedExtensions.length}</Badge>
          {/if}
        </Tabs.Trigger>
      </Tabs.List>
      <div
        class="flex min-w-0 flex-col gap-2 min-[480px]:flex-row min-[480px]:items-center sm:ml-auto"
      >
        <div class="relative w-full min-w-0 min-[480px]:flex-1 sm:w-60 sm:flex-none">
          <Search
            class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            aria-label="Search extensions"
            placeholder="Search extensions…"
            class="pl-9 pr-9"
            bind:value={searchQuery}
          />
          {#if searchQuery}
            <button
              class="absolute right-1 top-1/2 flex size-8 -translate-y-1/2 items-center justify-center rounded-md hover:bg-muted"
              aria-label="Clear search"
              onclick={() => (searchQuery = "")}
            >
              <X class="size-4" />
            </button>
          {/if}
        </div>
        <select
          aria-label="Extension category"
          bind:value={filterCategory}
          class="h-9 max-w-full rounded-md border border-input bg-background px-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <option value="">All categories</option>
          {#each categories as category}<option value={category}>{category}</option>{/each}
        </select>
      </div>
    </div>

    <Tabs.Content value="available">{@render results()}</Tabs.Content>
    <Tabs.Content value="installed">{@render results()}</Tabs.Content>
  </Tabs.Root>
</div>

<Dialog.Root
  bind:open={showDetails}
  onOpenChange={(open) => {
    if (!open) settingsError = "";
  }}
>
  <Dialog.Content
    class="sm:max-w-xl"
    showCloseButton={!detailsTarget || !busy[detailsTarget.key]}
    onInteractOutside={(event) => {
      if (detailsTarget && busy[detailsTarget.key]) event.preventDefault();
    }}
    onEscapeKeydown={(event) => {
      if (detailsTarget && busy[detailsTarget.key]) event.preventDefault();
    }}
  >
    {#if detailsTarget}
      <Dialog.Header>
        <Dialog.Title>{detailsTarget.name}</Dialog.Title>
        <Dialog.Description>{detailsTarget.description}</Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(event) => {
          event.preventDefault();
          if (!detailsTarget) return;
          if (!detailsTarget.installed) void installExtension(detailsTarget, settingsDraft);
          else if (settingsDirty)
            void updateExtension(detailsTarget, detailsTarget.enabled, settingsDraft);
        }}
      >
        <Dialog.Body>
          <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
            <dt class="text-muted-foreground">Version</dt>
            <dd class="break-words">{detailsTarget.version}</dd>
            <dt class="text-muted-foreground">Author</dt>
            <dd class="break-words">{detailsTarget.author || "—"}</dd>
            {#if detailsTarget.installed}
              <dt class="text-muted-foreground">Status</dt>
              <dd>{detailsTarget.enabled ? "Enabled" : "Disabled"}</dd>
              <dt class="text-muted-foreground">Installed</dt>
              <dd>{formatDateTime(detailsTarget.installed_at)}</dd>
              {#if detailsTarget.installed_version !== detailsTarget.version}
                <dt class="text-muted-foreground">Version at install</dt>
                <dd>{detailsTarget.installed_version}</dd>
              {/if}
            {/if}
          </dl>
          <section class="space-y-3 border-t pt-4" aria-label="Contributions">
            {#each detailsTarget.field_types ?? [] as field (field.key)}
              <div>
                <h3 class="text-sm font-medium">
                  {field.name} <span class="font-normal text-muted-foreground">· Field</span>
                </h3>
                <p class="text-sm text-muted-foreground">{field.description}</p>
              </div>
            {/each}
            {#each detailsTarget.node_types ?? [] as node (node.key)}
              <div class="space-y-2">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="text-sm font-medium">
                    {node.editor_label || node.name}
                    <span class="font-normal text-muted-foreground">· Block</span>
                  </h3>
                  <Badge
                    variant={extensionSupportLevelBadgeVariant(extensionNodeSupportLevel(node))}
                    class="text-xs"
                  >
                    {extensionNodeSupportLabel(extensionNodeSupportLevel(node))}
                  </Badge>
                </div>
                <p class="text-sm text-muted-foreground">{node.description}</p>
                <details class="text-xs">
                  <summary class="cursor-pointer text-muted-foreground">Support details</summary>
                  <div class="mt-3 space-y-3">
                    {#each supportSurfaceGroups as group}
                      <div class="space-y-1.5">
                        <p class="font-medium">{group.label}</p>
                        <div class="flex flex-wrap gap-1.5">
                          {#each group.surfaces as surface}
                            <Badge
                              variant={extensionSupportModeBadgeVariant(
                                extensionNodeSupportMode(node, surface.key),
                              )}
                              class="text-xs"
                            >
                              {surface.label}: {extensionNodeSupportModeLabel(
                                extensionNodeSupportMode(node, surface.key),
                              )}
                            </Badge>
                          {/each}
                        </div>
                      </div>
                    {/each}
                  </div>
                </details>
              </div>
            {/each}
            {#each detailsTarget.action_types ?? [] as action (action.key)}
              <div>
                <h3 class="text-sm font-medium">
                  {action.name}
                  <span class="font-normal text-muted-foreground">· Automation action</span>
                </h3>
                <p class="text-sm text-muted-foreground">{action.description}</p>
              </div>
            {/each}
          </section>
          {#if detailsTarget.settings_fields?.length && (detailsTarget.installed || canManage)}
            <fieldset
              disabled={!canManage || busy[detailsTarget.key]}
              class="min-w-0 space-y-4 border-t pt-4"
            >
              <legend class="sr-only">Extension settings</legend>
              {#each detailsTarget.settings_fields as setting (setting.key)}
                {@const id = `extension-setting-${setting.key}`}
                <div class="space-y-1.5">
                  <label for={id} class="text-sm font-medium">
                    {setting.label}{setting.required ? " *" : ""}
                  </label>
                  {#if setting.type === "boolean"}
                    <Switch.Root
                      {id}
                      checked={settingsDraft[setting.key] === true}
                      disabled={!canManage || busy[detailsTarget.key]}
                      aria-describedby={setting.description ? `${id}-help` : undefined}
                      onCheckedChange={(value) => (settingsDraft[setting.key] = value)}
                    />
                  {:else if setting.type === "select"}
                    <select
                      {id}
                      class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
                      required={setting.required}
                      aria-describedby={setting.description ? `${id}-help` : undefined}
                      value={String(settingsDraft[setting.key] ?? "")}
                      onchange={(event) => (settingsDraft[setting.key] = event.currentTarget.value)}
                    >
                      <option value="">Choose…</option>
                      {#each setting.options ?? [] as option}<option value={option}>
                          {option}
                        </option>{/each}
                    </select>
                  {:else if setting.type === "textarea"}
                    <textarea
                      {id}
                      class="min-h-24 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      rows="4"
                      placeholder={setting.placeholder ?? ""}
                      required={setting.required}
                      aria-describedby={setting.description ? `${id}-help` : undefined}
                      value={String(settingsDraft[setting.key] ?? "")}
                      oninput={(event) => (settingsDraft[setting.key] = event.currentTarget.value)}
                    ></textarea>
                  {:else}
                    <Input
                      {id}
                      type={setting.secret
                        ? "password"
                        : setting.type === "number"
                          ? "number"
                          : "text"}
                      step={setting.type === "number" ? "any" : undefined}
                      placeholder={setting.placeholder ?? ""}
                      required={setting.required}
                      autocomplete={setting.secret ? "new-password" : "off"}
                      aria-describedby={setting.description ? `${id}-help` : undefined}
                      value={String(settingsDraft[setting.key] ?? "")}
                      oninput={(event) =>
                        (settingsDraft[setting.key] =
                          setting.type === "number"
                            ? event.currentTarget.value === ""
                              ? null
                              : Number(event.currentTarget.value)
                            : event.currentTarget.value)}
                    />
                  {/if}
                  {#if setting.description}<p id={`${id}-help`} class="text-xs text-muted-foreground">
                      {setting.description}
                    </p>{/if}
                </div>
              {/each}
            </fieldset>
          {/if}
          {#if settingsError}<p role="alert" class="text-sm text-destructive">{settingsError}</p>{/if}
        </Dialog.Body>
        <Dialog.Footer>
          <Button
            variant="outline"
            type="button"
            disabled={busy[detailsTarget.key]}
            onclick={() => (showDetails = false)}
          >
            Close
          </Button>
          {#if detailsTarget.installed && canManage && detailsTarget.settings_fields?.length}
            <Button type="submit" disabled={!settingsDirty || busy[detailsTarget.key]}>
              {#if busy[detailsTarget.key]}<Loader2 class="size-4 animate-spin" />{/if}Save changes
            </Button>
          {:else if !detailsTarget.installed && canManage && !detailsTarget.unavailable}
            <Button type="submit" disabled={busy[detailsTarget.key]}>
              {#if busy[detailsTarget.key]}<Loader2 class="size-4 animate-spin" />{/if}Install
            </Button>
          {/if}
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showUninstall}>
  <Dialog.Content
    showCloseButton={!uninstallTarget || !busy[uninstallTarget.key]}
    onInteractOutside={(event) => {
      if (uninstallTarget && busy[uninstallTarget.key]) event.preventDefault();
    }}
    onEscapeKeydown={(event) => {
      if (uninstallTarget && busy[uninstallTarget.key]) event.preventDefault();
    }}
  >
    <Dialog.Header>
      <Dialog.Title>Uninstall {uninstallTarget?.name}?</Dialog.Title>
      <Dialog.Description>
        Removes this extension and its settings from this space. Fields, blocks, and automation
        actions must be removed from use first.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if uninstallError}<p role="alert" class="text-sm text-destructive">{uninstallError}</p>{/if}
    </Dialog.Body>
    <Dialog.Footer>
      <Button
        variant="outline"
        disabled={Boolean(uninstallTarget && busy[uninstallTarget.key])}
        onclick={() => (showUninstall = false)}
      >
        Cancel
      </Button>
      <Button
        variant="destructive"
        disabled={!canManage || Boolean(uninstallTarget && busy[uninstallTarget.key])}
        onclick={uninstallExtension}
      >
        {#if uninstallTarget && busy[uninstallTarget.key]}<Loader2
            class="size-4 animate-spin"
          />{/if}Uninstall
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
