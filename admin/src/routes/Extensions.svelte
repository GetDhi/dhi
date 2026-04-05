<script lang="ts">
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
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
    Star,
    ExternalLink,
    Check,
    Loader2,
    Package,
    Shield,
    Globe,
    Zap,
    BarChart3,
    Image,
    Mail,
    Code,
    FileText,
  } from "@lucide/svelte";

  let activeTab = $state("marketplace");
  let searchQuery = $state("");

  // --- Marketplace ---
  interface MarketplaceExtension {
    id: string;
    name: string;
    description: string;
    author: string;
    version: string;
    category: string;
    icon: typeof Puzzle;
    installs: number;
    rating: number;
    installed: boolean;
  }

  let marketplaceExtensions = $state<MarketplaceExtension[]>([
    {
      id: "seo-toolkit",
      name: "SEO Toolkit",
      description: "Add meta tags, Open Graph, sitemap generation, and structured data to your content.",
      author: "Dhi Team",
      version: "1.2.0",
      category: "Content",
      icon: Globe,
      installs: 12480,
      rating: 4.8,
      installed: true,
    },
    {
      id: "analytics-tracker",
      name: "Analytics Tracker",
      description: "Built-in page view tracking and content analytics without third-party scripts.",
      author: "Dhi Team",
      version: "2.0.1",
      category: "Analytics",
      icon: BarChart3,
      installs: 8930,
      rating: 4.6,
      installed: true,
    },
    {
      id: "image-optimizer",
      name: "Image Optimizer",
      description: "Automatic image compression, WebP conversion, and responsive image generation on upload.",
      author: "MediaPro",
      version: "1.5.3",
      category: "Media",
      icon: Image,
      installs: 15200,
      rating: 4.9,
      installed: false,
    },
    {
      id: "email-designer",
      name: "Email Designer",
      description: "Visual drag-and-drop email template builder for newsletters and notifications.",
      author: "MailCraft",
      version: "0.9.0",
      category: "Communication",
      icon: Mail,
      installs: 3400,
      rating: 4.3,
      installed: false,
    },
    {
      id: "code-blocks",
      name: "Code Blocks Pro",
      description: "Enhanced code blocks with 50+ language themes, line numbers, copy button, and diff view.",
      author: "DevTools Inc.",
      version: "2.1.0",
      category: "Editor",
      icon: Code,
      installs: 7600,
      rating: 4.7,
      installed: false,
    },
    {
      id: "content-backup",
      name: "Content Backup",
      description: "Scheduled backups to S3, Google Cloud Storage, or local filesystem with restore support.",
      author: "Dhi Team",
      version: "1.0.0",
      category: "System",
      icon: Shield,
      installs: 5100,
      rating: 4.5,
      installed: false,
    },
    {
      id: "workflow-engine",
      name: "Workflow Engine",
      description: "Advanced content workflows with multi-stage approval chains and conditional routing.",
      author: "FlowForge",
      version: "1.3.2",
      category: "Automation",
      icon: Zap,
      installs: 4200,
      rating: 4.4,
      installed: false,
    },
    {
      id: "markdown-import",
      name: "Markdown Import",
      description: "Bulk import content from Markdown files, Git repos, or other CMS platforms.",
      author: "MigrateTool",
      version: "1.1.0",
      category: "Content",
      icon: FileText,
      installs: 2800,
      rating: 4.2,
      installed: false,
    },
  ]);

  let installing = $state<string | null>(null);

  async function installExtension(ext: MarketplaceExtension) {
    installing = ext.id;
    await new Promise((r) => setTimeout(r, 1200));
    const idx = marketplaceExtensions.findIndex((e) => e.id === ext.id);
    if (idx >= 0) marketplaceExtensions[idx].installed = true;
    installing = null;
    toast.success(`${ext.name} installed successfully`);
  }

  let filteredExtensions = $derived.by(() => {
    let filtered = marketplaceExtensions;
    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      filtered = filtered.filter(
        (e) =>
          e.name.toLowerCase().includes(q) ||
          e.description.toLowerCase().includes(q) ||
          e.category.toLowerCase().includes(q),
      );
    }
    if (filterCategory) {
      filtered = filtered.filter((e) => e.category === filterCategory);
    }
    return filtered;
  });

  let filterCategory = $state("");
  let categories = $derived(
    [...new Set(marketplaceExtensions.map((e) => e.category))].sort(),
  );

  // --- Installed Extensions ---
  let installedExtensions = $derived(
    marketplaceExtensions.filter((e) => e.installed),
  );

  let extensionSettings = $state<Record<string, boolean>>({
    "seo-toolkit": true,
    "analytics-tracker": true,
  });

  // Extension settings dialog
  let showSettingsDialog = $state(false);
  let settingsTarget = $state<MarketplaceExtension | null>(null);

  // Extension settings mock
  interface ExtensionSetting {
    key: string;
    label: string;
    type: "text" | "boolean" | "select";
    value: string | boolean;
    description?: string;
    options?: string[];
  }

  let extensionSettingsConfig = $state<Record<string, ExtensionSetting[]>>({
    "seo-toolkit": [
      { key: "default_title_suffix", label: "Default Title Suffix", type: "text", value: " | My Site", description: "Appended to all page titles" },
      { key: "generate_sitemap", label: "Generate Sitemap", type: "boolean", value: true, description: "Auto-generate sitemap.xml on content changes" },
      { key: "og_default_image", label: "Default OG Image", type: "text", value: "", description: "Fallback Open Graph image URL" },
    ],
    "analytics-tracker": [
      { key: "track_logged_in", label: "Track Logged-in Users", type: "boolean", value: false, description: "Include authenticated users in analytics" },
      { key: "exclude_paths", label: "Exclude Paths", type: "text", value: "/admin,/api", description: "Comma-separated paths to exclude" },
      { key: "retention_days", label: "Data Retention", type: "select", value: "90", description: "How long to keep analytics data", options: ["30", "60", "90", "180", "365"] },
    ],
  });

  function openExtensionSettings(ext: MarketplaceExtension) {
    settingsTarget = ext;
    showSettingsDialog = true;
  }

  let savingExtSettings = $state(false);

  async function saveExtSettings() {
    savingExtSettings = true;
    await new Promise((r) => setTimeout(r, 500));
    savingExtSettings = false;
    showSettingsDialog = false;
    toast.success(`${settingsTarget?.name} settings saved`);
  }

  // Uninstall
  let showUninstallDialog = $state(false);
  let uninstallTarget = $state<MarketplaceExtension | null>(null);

  async function uninstallExtension() {
    if (!uninstallTarget) return;
    const idx = marketplaceExtensions.findIndex((e) => e.id === uninstallTarget!.id);
    if (idx >= 0) marketplaceExtensions[idx].installed = false;
    delete extensionSettings[uninstallTarget.id];
    showUninstallDialog = false;
    toast.success(`${uninstallTarget.name} uninstalled`);
    uninstallTarget = null;
  }

  function formatInstalls(n: number): string {
    if (n >= 1000) return `${(n / 1000).toFixed(1)}k`;
    return String(n);
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Extensions</h1>
    <p class="text-sm text-muted-foreground">
      Browse and manage extensions to add new capabilities
    </p>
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

    <!-- Marketplace -->
    <Tabs.Content value="marketplace" class="space-y-4 pt-4">
      <!-- Search + category filter -->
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
          {#each categories as cat}
            <button
              class="rounded-full px-3 py-1.5 text-xs transition-colors {filterCategory === cat ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}"
              onclick={() => (filterCategory = cat)}
            >
              {cat}
            </button>
          {/each}
        </div>
      </div>

      <!-- Extension cards -->
      {#if filteredExtensions.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-12">
            <Search class="mb-3 size-10 text-muted-foreground/50" />
            <p class="text-sm text-muted-foreground">No extensions found</p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each filteredExtensions as ext}
            <Card.Root class="flex flex-col">
              <Card.Content class="flex-1 pt-6">
                <div class="flex items-start gap-3">
                  <div class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                    <ext.icon class="size-5 text-primary" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                      <p class="font-semibold">{ext.name}</p>
                      {#if ext.installed}
                        <Badge variant="default" class="text-[10px]">Installed</Badge>
                      {/if}
                    </div>
                    <p class="text-xs text-muted-foreground">by {ext.author}</p>
                  </div>
                </div>
                <p class="mt-3 text-sm text-muted-foreground line-clamp-2">
                  {ext.description}
                </p>
                <div class="mt-3 flex items-center gap-3 text-xs text-muted-foreground">
                  <span class="flex items-center gap-1">
                    <Star class="size-3 fill-amber-400 text-amber-400" />
                    {ext.rating}
                  </span>
                  <span class="flex items-center gap-1">
                    <Download class="size-3" />
                    {formatInstalls(ext.installs)}
                  </span>
                  <Badge variant="outline" class="text-[10px]">{ext.category}</Badge>
                  <span class="ml-auto font-mono">v{ext.version}</span>
                </div>
              </Card.Content>
              <div class="border-t px-6 py-3">
                {#if ext.installed}
                  <Button variant="outline" size="sm" class="w-full" onclick={() => openExtensionSettings(ext)}>
                    <Settings class="mr-2 size-3" />
                    Configure
                  </Button>
                {:else}
                  <Button
                    size="sm"
                    class="w-full"
                    disabled={installing === ext.id}
                    onclick={() => installExtension(ext)}
                  >
                    {#if installing === ext.id}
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

    <!-- Installed -->
    <Tabs.Content value="installed" class="space-y-4 pt-4">
      {#if installedExtensions.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-16">
            <Puzzle class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No extensions installed</h2>
            <p class="mb-4 text-sm text-muted-foreground">
              Browse the marketplace to find extensions for your space.
            </p>
            <Button onclick={() => (activeTab = "marketplace")}>
              Browse marketplace
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each installedExtensions as ext}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-4">
                <div class="flex items-center gap-4">
                  <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
                    <ext.icon class="size-5 text-primary" />
                  </div>
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="font-medium">{ext.name}</p>
                      <span class="font-mono text-xs text-muted-foreground">v{ext.version}</span>
                    </div>
                    <p class="text-xs text-muted-foreground">by {ext.author}</p>
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <div class="flex items-center gap-2">
                    <span class="text-xs text-muted-foreground">
                      {extensionSettings[ext.id] ? "Enabled" : "Disabled"}
                    </span>
                    <Switch.Root
                      checked={extensionSettings[ext.id] ?? false}
                      onCheckedChange={(checked) => {
                        extensionSettings[ext.id] = checked;
                        toast.info(`${ext.name} ${checked ? "enabled" : "disabled"}`);
                      }}
                    />
                  </div>
                  <Button variant="outline" size="sm" onclick={() => openExtensionSettings(ext)}>
                    <Settings class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onclick={() => {
                      uninstallTarget = ext;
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

<!-- Extension Settings Dialog -->
<Dialog.Root bind:open={showSettingsDialog} onOpenChange={(open) => { if (!open) settingsTarget = null; }}>
  <Dialog.Content class="sm:max-w-lg">
    {#if settingsTarget}
      <Dialog.Header>
        <Dialog.Title>
          <div class="flex items-center gap-2">
            <settingsTarget.icon class="size-5 text-primary" />
            {settingsTarget.name} Settings
          </div>
        </Dialog.Title>
        <Dialog.Description>
          Configure extension behavior and options.
        </Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(e) => { e.preventDefault(); saveExtSettings(); }}
        class="space-y-4"
      >
        {#if extensionSettingsConfig[settingsTarget.id]}
          {#each extensionSettingsConfig[settingsTarget.id] as setting}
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
                    checked={setting.value === true}
                    onCheckedChange={(v) => { setting.value = v; }}
                  />
                </div>
              {:else if setting.type === "select" && setting.options}
                <span class="text-sm font-medium">{setting.label}</span>
                <select
                  class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                  value={String(setting.value)}
                  onchange={(e) => { setting.value = e.currentTarget.value; }}
                >
                  {#each setting.options as opt}
                    <option value={opt}>{opt} days</option>
                  {/each}
                </select>
                {#if setting.description}
                  <p class="text-xs text-muted-foreground">{setting.description}</p>
                {/if}
              {:else}
                <span class="text-sm font-medium">{setting.label}</span>
                <Input
                  value={String(setting.value)}
                  oninput={(e) => { setting.value = e.currentTarget.value; }}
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
        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (showSettingsDialog = false)}>Cancel</Button>
          <Button type="submit" disabled={savingExtSettings}>
            {#if savingExtSettings}
              <Loader2 class="mr-2 size-4 animate-spin" />
            {/if}
            Save
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Uninstall dialog -->
<AlertDialog.Root bind:open={showUninstallDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Uninstall {uninstallTarget?.name}?</AlertDialog.Title>
      <AlertDialog.Description>
        This will remove the extension and all its configuration. Any features provided by this extension
        will stop working. This action cannot be undone.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={uninstallExtension}
      >
        Uninstall
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
