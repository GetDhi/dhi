<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    extensionsApi,
    type Extension,
    type ExtensionBlockType,
    type ExtensionSettingField,
  } from "$lib/api/extensions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Switch from "$lib/components/ui/switch";
  import {
    Puzzle,
    Search,
    Download,
    Settings,
    Trash2,
    Loader2,
    Package,
    Globe,
    Zap,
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
    ShieldCheck,
    TriangleAlert,
    CircleOff,
  } from "@lucide/svelte";
  import {
    extensionBlockSupportLabel,
    extensionBlockSupportLevel,
    extensionBlockSupportMode,
    extensionBlockSupportModeLabel,
  } from "$lib/editor/extension-blocks";

  let activeTab = $state("marketplace");
  let searchQuery = $state("");
  let filterCategory = $state("");
  let loading = $state(true);
  let extensions = $state<Extension[]>([]);
  let installing = $state<string | null>(null);
  let savingKey = $state<string | null>(null);
  let uninstallingKey = $state<string | null>(null);
  let showSettingsDialog = $state(false);
  let settingsTarget = $state<Extension | null>(null);
  let settingsDraft = $state<Record<string, unknown>>({});
  let showUninstallDialog = $state(false);
  let uninstallTarget = $state<Extension | null>(null);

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

  let categories = $derived(
    [...new Set(extensions.map((item) => item.category).filter(Boolean) as string[])].sort(),
  );

  let filteredExtensions = $derived.by(() => {
    let items = extensions;
    if (searchQuery.trim()) {
      const query = searchQuery.toLowerCase();
      items = items.filter((item) =>
        item.name.toLowerCase().includes(query) ||
        item.description.toLowerCase().includes(query) ||
        (item.author ?? "").toLowerCase().includes(query) ||
        (item.category ?? "").toLowerCase().includes(query),
      );
    }
    if (filterCategory) {
      items = items.filter((item) => item.category === filterCategory);
    }
    return items;
  });

  let installedExtensions = $derived(extensions.filter((item) => item.installed));
  let canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_site));
  let editorCompatibleBlockCount = $derived(
    extensions.flatMap((item) => item.block_types ?? []).filter((block) => extensionBlockSupportLevel(block) === "complete").length,
  );
  let partiallyCompatibleBlockCount = $derived(
    extensions.flatMap((item) => item.block_types ?? []).filter((block) => extensionBlockSupportLevel(block) === "partial").length,
  );
  let unsupportedBlockCount = $derived(
    extensions.flatMap((item) => item.block_types ?? []).filter((block) => extensionBlockSupportLevel(block) === "unsupported").length,
  );

  $effect(() => {
    if (app.currentSpace?.slug) {
      loadExtensions();
    }
  });

  async function loadExtensions() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const res = await extensionsApi.list(app.currentSpace.slug);
      extensions = res.extensions ?? [];
    } catch (err) {
      toast.error("Failed to load extensions");
    } finally {
      loading = false;
    }
  }

  function iconFor(extension: Extension) {
    const key = extension.icon?.toLowerCase() as keyof typeof iconMap | undefined;
    return (key && iconMap[key]) || Package;
  }

  function contributionSummary(extension: Extension): string[] {
    const parts: string[] = [];
    if (extension.field_types?.length) {
      parts.push(`${extension.field_types.length} field${extension.field_types.length === 1 ? "" : "s"}`);
    }
    if (extension.block_types?.length) {
      parts.push(`${extension.block_types.length} block${extension.block_types.length === 1 ? "" : "s"}`);
    }
    if (extension.action_types?.length) {
      parts.push(`${extension.action_types.length} action${extension.action_types.length === 1 ? "" : "s"}`);
    }
    return parts;
  }

  function editorCompatibilitySummary(extension: Extension): string | null {
    const blocks = extension.block_types ?? [];
    if (!blocks.length) return null;
    const complete = blocks.filter((block) => extensionBlockSupportLevel(block) === "complete").length;
    const partial = blocks.filter((block) => extensionBlockSupportLevel(block) === "partial").length;
    const unsupported = blocks.filter((block) => extensionBlockSupportLevel(block) === "unsupported").length;
    const parts: string[] = [];
    if (complete) parts.push(`${complete} complete`);
    if (partial) parts.push(`${partial} partial`);
    if (unsupported) parts.push(`${unsupported} unsupported`);
    return parts.length ? `Editor compatibility: ${parts.join(" • ")}` : null;
  }

  function supportBadgeVariant(block: ExtensionBlockType): "default" | "secondary" | "destructive" | "outline" {
    switch (extensionBlockSupportLevel(block)) {
      case "complete":
        return "default";
      case "partial":
        return "secondary";
      default:
        return "destructive";
    }
  }

  const SUPPORT_SURFACES = [
    { key: "editor_node_view", label: "Editor node" },
    { key: "inspector_config", label: "Inspector" },
    { key: "read_only", label: "Read-only" },
    { key: "public_render", label: "Public render" },
    { key: "diff", label: "Diff" },
    { key: "review", label: "Review" },
    { key: "restore", label: "Restore" },
    { key: "export", label: "Export" },
    { key: "localization", label: "Localization" },
    { key: "plain_text", label: "Plain text" },
    { key: "source_mode", label: "Source mode" },
  ] as const;

  function supportModeBadgeVariant(mode: ReturnType<typeof extensionBlockSupportMode>): "default" | "secondary" | "destructive" | "outline" {
    switch (mode) {
      case "native":
        return "default";
      case "fallback":
      case "summary":
      case "raw_json":
        return "secondary";
      default:
        return "outline";
    }
  }

  function extensionBlockAuditSummary(extension: Extension): string | null {
    const blocks = extension.block_types ?? [];
    if (!blocks.length) return null;
    let needsFallback = 0;
    let missing = 0;
    for (const block of blocks) {
      for (const surface of SUPPORT_SURFACES) {
        const mode = extensionBlockSupportMode(block, surface.key);
        if (mode === "native") continue;
        if (mode === "none") {
          missing += 1;
        } else {
          needsFallback += 1;
        }
      }
    }
    const parts: string[] = [];
    if (needsFallback) parts.push(`${needsFallback} fallback surface${needsFallback === 1 ? "" : "s"}`);
    if (missing) parts.push(`${missing} missing surface${missing === 1 ? "" : "s"}`);
    return parts.length ? `Support audit: ${parts.join(" • ")}` : "Support audit: all declared surfaces are native";
  }

  function openExtensionSettings(extension: Extension) {
    settingsTarget = extension;
    settingsDraft = { ...(extension.settings ?? {}) };
    showSettingsDialog = true;
  }

  async function installExtension(extension: Extension) {
    if (!app.currentSpace || !canManage) return;
    installing = extension.key;
    try {
      const res = await extensionsApi.install(app.currentSpace.slug, extension.key);
      applyExtensionUpdate(res.extension);
      toast.success(`${extension.name} installed`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to install extension");
    } finally {
      installing = null;
    }
  }

  async function setEnabled(extension: Extension, enabled: boolean) {
    if (!app.currentSpace || !canManage) return;
    savingKey = extension.key;
    try {
      const res = await extensionsApi.update(app.currentSpace.slug, extension.key, {
        enabled,
        settings: extension.settings ?? {},
      });
      applyExtensionUpdate(res.extension);
      toast.success(`${extension.name} ${enabled ? "enabled" : "disabled"}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update extension");
    } finally {
      savingKey = null;
    }
  }

  async function saveExtSettings() {
    if (!app.currentSpace || !settingsTarget) return;
    savingKey = settingsTarget.key;
    try {
      const res = await extensionsApi.update(app.currentSpace.slug, settingsTarget.key, {
        enabled: settingsTarget.enabled,
        settings: settingsDraft,
      });
      applyExtensionUpdate(res.extension);
      toast.success(`${settingsTarget.name} settings saved`);
      showSettingsDialog = false;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save settings");
    } finally {
      savingKey = null;
    }
  }

  async function uninstallExtension() {
    if (!app.currentSpace || !uninstallTarget || !canManage) return;
    const target = uninstallTarget;
    uninstallingKey = target.key;
    try {
      await extensionsApi.uninstall(app.currentSpace.slug, target.key);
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
      showUninstallDialog = false;
      toast.success(`${target.name} uninstalled`);
      uninstallTarget = null;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to uninstall extension");
    } finally {
      uninstallingKey = null;
    }
  }

  function applyExtensionUpdate(updated: Extension) {
    extensions = extensions.map((item) => (item.key === updated.key ? updated : item));
    settingsTarget = updated;
  }

  function updateSettingValue(key: string, value: unknown) {
    settingsDraft = { ...settingsDraft, [key]: value };
  }

  function stringValue(value: unknown): string {
    return typeof value === "string" ? value : value == null ? "" : String(value);
  }

  function booleanValue(value: unknown): boolean {
    return value === true;
  }

  function numberValue(value: unknown): number | "" {
    return typeof value === "number" ? value : value == null || value === "" ? "" : Number(value);
  }

  function hasConfigurableSettings(extension: Extension): boolean {
    return Boolean(extension.settings_fields?.length);
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Extensions</h1>
    <p class="text-sm text-muted-foreground">
      Browse and manage installed extension packages for this space.
    </p>
  </div>

  <div class="grid gap-4 sm:grid-cols-3">
    <Card.Root>
      <Card.Content class="flex items-center gap-3 pt-6">
        <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
          <ShieldCheck class="size-5 text-primary" />
        </div>
        <div>
          <p class="text-sm font-medium">Editor-complete blocks</p>
          <p class="text-xs text-muted-foreground">
            {editorCompatibleBlockCount} block{editorCompatibleBlockCount === 1 ? "" : "s"} fully supported across editor surfaces
          </p>
        </div>
      </Card.Content>
    </Card.Root>
    <Card.Root>
      <Card.Content class="flex items-center gap-3 pt-6">
        <div class="flex size-10 items-center justify-center rounded-lg bg-amber-500/10">
          <TriangleAlert class="size-5 text-amber-600" />
        </div>
        <div>
          <p class="text-sm font-medium">Partial support</p>
          <p class="text-xs text-muted-foreground">
            {partiallyCompatibleBlockCount} block{partiallyCompatibleBlockCount === 1 ? "" : "s"} need stronger editor adapters
          </p>
        </div>
      </Card.Content>
    </Card.Root>
    <Card.Root>
      <Card.Content class="flex items-center gap-3 pt-6">
        <div class="flex size-10 items-center justify-center rounded-lg bg-destructive/10">
          <CircleOff class="size-5 text-destructive" />
        </div>
        <div>
          <p class="text-sm font-medium">Unsupported</p>
          <p class="text-xs text-muted-foreground">
            {unsupportedBlockCount} block{unsupportedBlockCount === 1 ? "" : "s"} are visible in manifests but not editor-safe yet
          </p>
        </div>
      </Card.Content>
    </Card.Root>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List>
      <Tabs.Trigger value="marketplace">
        <Package class="mr-1.5 size-4" />
        Marketplace
      </Tabs.Trigger>
      <Tabs.Trigger value="installed">
        <Puzzle class="mr-1.5 size-4" />
        Installed
        {#if installedExtensions.length > 0}
          <Badge variant="secondary" class="ml-1.5 text-[10px]">{installedExtensions.length}</Badge>
        {/if}
      </Tabs.Trigger>
    </Tabs.List>

    <Tabs.Content value="marketplace" class="space-y-4 pt-4">
      <div class="flex gap-3">
        <div class="relative flex-1">
          <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search extensions..."
            class="pl-10"
            bind:value={searchQuery}
          />
        </div>
        <div class="flex items-center gap-1">
          <button
            class="rounded-full px-3 py-1.5 text-xs transition-colors {!filterCategory ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}"
            onclick={() => (filterCategory = "")}
          >
            All
          </button>
          {#each categories as category}
            <button
              class="rounded-full px-3 py-1.5 text-xs transition-colors {filterCategory === category ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}"
              onclick={() => (filterCategory = category)}
            >
              {category}
            </button>
          {/each}
        </div>
      </div>

      {#if loading}
        <Card.Root>
          <Card.Content class="flex items-center justify-center py-12">
            <Loader2 class="size-5 animate-spin text-muted-foreground" />
          </Card.Content>
        </Card.Root>
      {:else if filteredExtensions.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-12">
            <Search class="mb-3 size-10 text-muted-foreground/50" />
            <p class="text-sm text-muted-foreground">No extensions found</p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each filteredExtensions as extension (extension.key)}
            {@const Icon = iconFor(extension)}
            <Card.Root class="flex flex-col">
              <Card.Content class="flex-1 pt-6">
                <div class="flex items-start gap-3">
                  <div class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                    <Icon class="size-5 text-primary" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                      <p class="font-semibold">{extension.name}</p>
                      {#if extension.installed}
                        <Badge variant="default" class="text-[10px]">Installed</Badge>
                      {/if}
                    </div>
                    <p class="text-xs text-muted-foreground">by {extension.author}</p>
                  </div>
                </div>
                <p class="mt-3 text-sm text-muted-foreground line-clamp-2">
                  {extension.description}
                </p>
                <div class="mt-3 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  {#if extension.category}
                    <Badge variant="outline" class="text-[10px]">{extension.category}</Badge>
                  {/if}
                  {#each contributionSummary(extension) as item}
                    <span>{item}</span>
                  {/each}
                  <span class="ml-auto font-mono">v{extension.version}</span>
                </div>
                {#if editorCompatibilitySummary(extension)}
                  <p class="mt-3 text-xs text-muted-foreground">
                    {editorCompatibilitySummary(extension)}
                  </p>
                {/if}
                {#if extensionBlockAuditSummary(extension)}
                  <p class="mt-1 text-xs text-muted-foreground">
                    {extensionBlockAuditSummary(extension)}
                  </p>
                {/if}
                {#if extension.block_types?.length}
                  <div class="mt-3 flex flex-wrap gap-2">
                    {#each extension.block_types as block (block.key)}
                      <Badge variant={supportBadgeVariant(block)} class="text-[10px]">
                        {block.editor_label || block.name}: {extensionBlockSupportLabel(extensionBlockSupportLevel(block))}
                      </Badge>
                    {/each}
                  </div>
                {/if}
              </Card.Content>
              <div class="border-t px-6 py-3">
                {#if extension.installed}
                  <Button variant="outline" size="sm" class="w-full" onclick={() => openExtensionSettings(extension)}>
                    <Settings class="mr-2 size-3" />
                    Configure
                  </Button>
                {:else}
                  <Button
                    size="sm"
                    class="w-full"
                    disabled={!canManage || installing === extension.key}
                    onclick={() => installExtension(extension)}
                  >
                    {#if installing === extension.key}
                      <Loader2 class="mr-2 size-3 animate-spin" />
                      Installing...
                    {:else}
                      <Download class="mr-2 size-3" />
                      Install
                    {/if}
                  </Button>
                {/if}
              </div>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>

    <Tabs.Content value="installed" class="space-y-4 pt-4">
      {#if loading}
        <Card.Root>
          <Card.Content class="flex items-center justify-center py-12">
            <Loader2 class="size-5 animate-spin text-muted-foreground" />
          </Card.Content>
        </Card.Root>
      {:else if installedExtensions.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-16">
            <Puzzle class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No extensions installed</h2>
            <p class="mb-4 text-sm text-muted-foreground">
              Browse the marketplace to add field kits, editor blocks, and automation integrations.
            </p>
            <Button onclick={() => (activeTab = "marketplace")}>
              Browse marketplace
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each installedExtensions as extension (extension.key)}
            {@const Icon = iconFor(extension)}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-4">
                <div class="flex items-center gap-4">
                  <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
                    <Icon class="size-5 text-primary" />
                  </div>
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="font-medium">{extension.name}</p>
                      <span class="font-mono text-xs text-muted-foreground">v{extension.installed_version ?? extension.version}</span>
                    </div>
                    <p class="text-xs text-muted-foreground">
                      {contributionSummary(extension).join(" • ")}
                    </p>
                    {#if editorCompatibilitySummary(extension)}
                      <p class="mt-1 text-xs text-muted-foreground">
                        {editorCompatibilitySummary(extension)}
                      </p>
                    {/if}
                    {#if extensionBlockAuditSummary(extension)}
                      <p class="mt-1 text-xs text-muted-foreground">
                        {extensionBlockAuditSummary(extension)}
                      </p>
                    {/if}
                    {#if extension.block_types?.length}
                      <div class="mt-2 flex flex-wrap gap-2">
                        {#each extension.block_types as block (block.key)}
                          <Badge variant={supportBadgeVariant(block)} class="text-[10px]">
                            {block.editor_label || block.name}: {extensionBlockSupportLabel(extensionBlockSupportLevel(block))}
                          </Badge>
                        {/each}
                      </div>
                    {/if}
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <div class="flex items-center gap-2">
                    <span class="text-xs text-muted-foreground">
                      {extension.enabled ? "Enabled" : "Disabled"}
                    </span>
                    <Switch.Root
                      checked={extension.enabled}
                      disabled={!canManage || savingKey === extension.key}
                      onCheckedChange={(checked) => setEnabled(extension, checked)}
                    />
                  </div>
                  <Button variant="outline" size="sm" onclick={() => openExtensionSettings(extension)}>
                    <Settings class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={!canManage}
                    onclick={() => {
                      uninstallTarget = extension;
                      showUninstallDialog = true;
                    }}
                  >
                    <Trash2 class="size-4 text-destructive" />
                  </Button>
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>
  </Tabs.Root>
</div>

<Dialog.Root bind:open={showSettingsDialog} onOpenChange={(open) => { if (!open) settingsTarget = null; }}>
  <Dialog.Content class="sm:max-w-lg">
    {#if settingsTarget}
      {@const Icon = iconFor(settingsTarget)}
      <Dialog.Header>
        <Dialog.Title>
          <div class="flex items-center gap-2">
            <Icon class="size-5 text-primary" />
            {settingsTarget.name} Settings
          </div>
        </Dialog.Title>
        <Dialog.Description>
          Manage how this extension behaves inside the current space.
        </Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(e) => {
          e.preventDefault();
          saveExtSettings();
        }}
        class="space-y-4"
      >
        {#if hasConfigurableSettings(settingsTarget)}
          {#each settingsTarget.settings_fields ?? [] as setting (setting.key)}
            <div class="space-y-2">
              {#if setting.type === "boolean"}
                <div class="flex items-center justify-between">
                  <div>
                    <span class="text-sm font-medium">{setting.label}</span>
                    {#if setting.description}
                      <p class="text-xs text-muted-foreground">{setting.description}</p>
                    {/if}
                  </div>
                  <Switch.Root
                    checked={booleanValue(settingsDraft[setting.key])}
                    onCheckedChange={(value) => updateSettingValue(setting.key, value)}
                  />
                </div>
              {:else if setting.type === "select"}
                <span class="text-sm font-medium">{setting.label}</span>
                <select
                  class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                  value={stringValue(settingsDraft[setting.key])}
                  onchange={(e) => updateSettingValue(setting.key, e.currentTarget.value)}
                >
                  {#each setting.options ?? [] as option}
                    <option value={option}>{option}</option>
                  {/each}
                </select>
                {#if setting.description}
                  <p class="text-xs text-muted-foreground">{setting.description}</p>
                {/if}
              {:else if setting.type === "textarea"}
                <span class="text-sm font-medium">{setting.label}</span>
                <textarea
                  rows="4"
                  class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  placeholder={setting.placeholder ?? ""}
                  value={stringValue(settingsDraft[setting.key])}
                  oninput={(e) => updateSettingValue(setting.key, e.currentTarget.value)}
                ></textarea>
                {#if setting.description}
                  <p class="text-xs text-muted-foreground">{setting.description}</p>
                {/if}
              {:else}
                <span class="text-sm font-medium">{setting.label}</span>
                <Input
                  type={setting.type === "number" ? "number" : setting.secret ? "password" : "text"}
                  placeholder={setting.placeholder ?? ""}
                  value={setting.type === "number" ? numberValue(settingsDraft[setting.key]) : stringValue(settingsDraft[setting.key])}
                  oninput={(e) => updateSettingValue(setting.key, setting.type === "number" ? Number(e.currentTarget.value) : e.currentTarget.value)}
                />
                {#if setting.description}
                  <p class="text-xs text-muted-foreground">{setting.description}</p>
                {/if}
              {/if}
            </div>
          {/each}
        {:else}
          <p class="py-4 text-center text-sm text-muted-foreground">
            No configurable settings for this extension.
          </p>
        {/if}

        <Card.Root>
          <Card.Content class="pt-4">
            <p class="text-sm font-medium">This package provides</p>
            <div class="mt-2 flex flex-wrap gap-2 text-xs text-muted-foreground">
              {#each contributionSummary(settingsTarget) as item}
                <Badge variant="outline" class="text-[10px]">{item}</Badge>
              {/each}
              {#if contributionSummary(settingsTarget).length === 0}
                <span>Metadata and install-time settings</span>
              {/if}
            </div>
          </Card.Content>
        </Card.Root>

        {#if settingsTarget.block_types?.length}
          <Card.Root>
            <Card.Content class="space-y-4 pt-4">
              <div>
                <p class="text-sm font-medium">Extension block audit</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  {extensionBlockAuditSummary(settingsTarget)}
                </p>
              </div>
              <div class="space-y-3">
                {#each settingsTarget.block_types as block (block.key)}
                  <div class="rounded-lg border p-3">
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="text-sm font-medium">{block.editor_label || block.name}</p>
                      <Badge variant={supportBadgeVariant(block)} class="text-[10px]">
                        {extensionBlockSupportLabel(extensionBlockSupportLevel(block))}
                      </Badge>
                    </div>
                    <div class="mt-3 flex flex-wrap gap-2">
                      {#each SUPPORT_SURFACES as surface}
                        <Badge variant={supportModeBadgeVariant(extensionBlockSupportMode(block, surface.key))} class="text-[10px]">
                          {surface.label}: {extensionBlockSupportModeLabel(extensionBlockSupportMode(block, surface.key))}
                        </Badge>
                      {/each}
                    </div>
                  </div>
                {/each}
              </div>
            </Card.Content>
          </Card.Root>
        {/if}

        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (showSettingsDialog = false)}>Cancel</Button>
          <Button type="submit" disabled={savingKey === settingsTarget.key}>
            {#if savingKey === settingsTarget.key}
              <Loader2 class="mr-2 size-4 animate-spin" />
            {/if}
            Save
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={showUninstallDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Uninstall {uninstallTarget?.name}?</AlertDialog.Title>
      <AlertDialog.Description>
        This removes the extension package from the current space. If any field types, blocks, or flow actions from it are still in use, the uninstall will be blocked.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        disabled={uninstallingKey === uninstallTarget?.key}
        onclick={uninstallExtension}
      >
        {#if uninstallingKey === uninstallTarget?.key}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Uninstall
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
