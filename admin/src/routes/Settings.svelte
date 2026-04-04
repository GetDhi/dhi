<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    spacesApi,
    type SiteSettings,
    type NavigationItem,
    type Domain,
  } from "$lib/api/spaces";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    Loader2,
    Save,
    Plus,
    Trash2,
    GripVertical,
    Globe,
    Download,
    Upload,
    Mail,
    CheckCircle,
    Clock,
    ExternalLink,
    X,
    Paintbrush,
    Check,
  } from "@lucide/svelte";

  import { assetsApi } from "$lib/api/assets";
  import * as Select from "$lib/components/ui/select";

  let activeTab = $state("general");
  let loading = $state(true);

  // General settings
  let siteName = $state("");
  let tagline = $state("");
  let logoUrl = $state("");
  let timezone = $state("UTC");
  let dateFormat = $state("MMM D, YYYY");
  let seoTitleSuffix = $state("");
  let seoDescription = $state("");
  let postsPerPage = $state(10);
  let savingGeneral = $state(false);
  let uploadingLogo = $state(false);

  const TIMEZONES = [
    "UTC", "America/New_York", "America/Chicago", "America/Denver",
    "America/Los_Angeles", "Europe/London", "Europe/Paris", "Europe/Berlin",
    "Asia/Tokyo", "Asia/Shanghai", "Asia/Kolkata", "Asia/Dubai",
    "Australia/Sydney", "Pacific/Auckland",
  ];

  const DATE_FORMATS = [
    { value: "MMM D, YYYY", label: "Jan 1, 2025" },
    { value: "DD/MM/YYYY", label: "01/01/2025" },
    { value: "MM/DD/YYYY", label: "01/01/2025 (US)" },
    { value: "YYYY-MM-DD", label: "2025-01-01 (ISO)" },
    { value: "D MMMM YYYY", label: "1 January 2025" },
  ];

  // Appearance
  let themeKey = $state("default");
  let accentColor = $state("#6366f1");
  let navItems = $state<NavigationItem[]>([]);
  let savingAppearance = $state(false);

  const THEME_OPTIONS = [
    { key: "default", label: "Default", description: "Clean, minimal design" },
    { key: "editorial", label: "Editorial", description: "Magazine-style layout" },
    { key: "docs", label: "Documentation", description: "Technical docs layout" },
    { key: "portfolio", label: "Portfolio", description: "Visual showcase" },
    { key: "storefront", label: "Storefront", description: "Product-focused" },
  ];

  const ACCENT_PRESETS = [
    { color: "#6366f1", label: "Indigo" },
    { color: "#3b82f6", label: "Blue" },
    { color: "#10b981", label: "Emerald" },
    { color: "#f59e0b", label: "Amber" },
    { color: "#ef4444", label: "Red" },
    { color: "#ec4899", label: "Pink" },
    { color: "#8b5cf6", label: "Violet" },
    { color: "#06b6d4", label: "Cyan" },
    { color: "#f97316", label: "Orange" },
    { color: "#64748b", label: "Slate" },
  ];

  // Domains
  let domains = $state<Domain[]>([]);
  let domainsLoading = $state(false);
  let showAddDomain = $state(false);
  let newDomain = $state("");
  let newDomainPrimary = $state(false);
  let addingDomain = $state(false);

  // Domain verification
  let verifyingDomain = $state<string | null>(null);

  // Import/Export
  let exporting = $state(false);
  let importFile = $state<File | null>(null);
  let importing = $state(false);
  let showImportConfirm = $state(false);

  // Email (prototype)
  let smtpHost = $state("");
  let smtpPort = $state("587");
  let smtpUser = $state("");
  let smtpPass = $state("");
  let smtpFrom = $state("");
  let savingEmail = $state(false);

  $effect(() => {
    if (app.currentSpace) {
      loadSettings();
    }
  });

  async function loadSettings() {
    loading = true;
    try {
      const { space } = await spacesApi.get(app.currentSpace!.slug);
      const settings = (space.settings ?? {}) as Partial<SiteSettings>;
      siteName = settings.site_name ?? space.name;
      tagline = settings.tagline ?? "";
      seoTitleSuffix = settings.seo?.title_suffix ?? "";
      seoDescription = settings.seo?.description ?? "";
      postsPerPage = settings.posts_per_page ?? 10;
      navItems = settings.navigation ?? [];
      themeKey = settings.theme?.key ?? "default";
      accentColor =
        (settings.theme?.settings?.accent_color as string) ?? "#6366f1";
    } catch {
      toast.error("Failed to load settings");
    } finally {
      loading = false;
    }
  }

  async function handleLogoUpload(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file || !app.currentSpace) return;
    uploadingLogo = true;
    try {
      const res = await assetsApi.upload(app.currentSpace.slug, file);
      logoUrl = res.asset?.url ?? "";
      toast.success("Logo uploaded");
    } catch {
      toast.error("Failed to upload logo");
    } finally {
      uploadingLogo = false;
    }
  }

  function verifyDomain(domain: string) {
    verifyingDomain = domain;
    setTimeout(() => {
      toast.info("DNS verification check — will be functional once backend supports it.");
      verifyingDomain = null;
    }, 1500);
  }

  async function saveGeneral() {
    if (!app.currentSpace) return;
    savingGeneral = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        site_name: siteName,
        tagline,
        posts_per_page: postsPerPage,
        seo: {
          title_suffix: seoTitleSuffix,
          description: seoDescription,
        },
      });
      toast.success("Settings saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save settings",
      );
    } finally {
      savingGeneral = false;
    }
  }

  // Navigation helpers
  function addNavItem() {
    navItems = [...navItems, { label: "", url: "" }];
  }

  function removeNavItem(index: number) {
    navItems = navItems.filter((_, i) => i !== index);
  }

  function updateNavItem(
    index: number,
    field: "label" | "url",
    value: string,
  ) {
    navItems = navItems.map((item, i) =>
      i === index ? { ...item, [field]: value } : item,
    );
  }

  async function saveAppearance() {
    if (!app.currentSpace) return;
    savingAppearance = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        theme: {
          key: themeKey,
          settings: { accent_color: accentColor },
        },
        navigation: navItems.filter((n) => n.label && n.url),
      });
      toast.success("Appearance saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save appearance",
      );
    } finally {
      savingAppearance = false;
    }
  }

  // Domains
  async function loadDomains() {
    if (!app.currentSpace) return;
    domainsLoading = true;
    try {
      const res = await spacesApi.listDomains(app.currentSpace.slug);
      domains = res.domains ?? [];
    } catch {
      toast.error("Failed to load domains");
    } finally {
      domainsLoading = false;
    }
  }

  async function handleAddDomain() {
    if (!app.currentSpace || !newDomain) return;
    addingDomain = true;
    try {
      await spacesApi.createDomain(app.currentSpace.slug, {
        domain: newDomain,
        is_primary: newDomainPrimary,
      });
      toast.success("Domain added");
      showAddDomain = false;
      newDomain = "";
      newDomainPrimary = false;
      await loadDomains();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to add domain",
      );
    } finally {
      addingDomain = false;
    }
  }

  // Export
  async function handleExport() {
    if (!app.currentSpace) return;
    exporting = true;
    try {
      const data = await spacesApi.exportSpace(app.currentSpace.slug);
      const blob = new Blob([JSON.stringify(data, null, 2)], {
        type: "application/json",
      });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${app.currentSpace.slug}-export.json`;
      a.click();
      URL.revokeObjectURL(url);
      toast.success("Space exported");
    } catch {
      toast.error("Failed to export space");
    } finally {
      exporting = false;
    }
  }

  // Import
  function handleFileSelect(e: Event) {
    const input = e.target as HTMLInputElement;
    importFile = input.files?.[0] ?? null;
  }

  async function handleImport() {
    if (!importFile) return;
    importing = true;
    try {
      const text = await importFile.text();
      const data = JSON.parse(text);
      await spacesApi.importSpace(data);
      toast.success("Space imported successfully");
      showImportConfirm = false;
      importFile = null;
      await app.loadSpaces();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to import space",
      );
    } finally {
      importing = false;
    }
  }

  // Email (prototype)
  function saveEmail() {
    savingEmail = true;
    setTimeout(() => {
      savingEmail = false;
      toast.success("Email settings saved (prototype — not persisted)");
    }, 500);
  }

  // Load domains when switching to domains tab
  $effect(() => {
    if (activeTab === "domains" && app.currentSpace && domains.length === 0) {
      loadDomains();
    }
  });
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Settings</h1>
    <p class="text-sm text-muted-foreground">
      Configure {app.currentSpace?.name ?? "your space"}
    </p>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <Tabs.Root value={activeTab} onValueChange={(v) => (activeTab = v)}>
      <Tabs.List>
        <Tabs.Trigger value="general">General</Tabs.Trigger>
        <Tabs.Trigger value="appearance">Appearance</Tabs.Trigger>
        <Tabs.Trigger value="domains">Domains</Tabs.Trigger>
        <Tabs.Trigger value="import-export">Import / Export</Tabs.Trigger>
        <Tabs.Trigger value="email">Email</Tabs.Trigger>
      </Tabs.List>

      <!-- General tab -->
      <Tabs.Content value="general">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            saveGeneral();
          }}
          class="mt-6 space-y-6"
        >
          <Card.Root>
            <Card.Header>
              <Card.Title>Site Identity</Card.Title>
              <Card.Description>
                Basic information about your site
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="site-name" class="text-sm font-medium"
                    >Site Name</label
                  >
                  <Input
                    id="site-name"
                    placeholder="My Site"
                    bind:value={siteName}
                  />
                </div>
                <div class="space-y-2">
                  <label for="tagline" class="text-sm font-medium"
                    >Tagline</label
                  >
                  <Input
                    id="tagline"
                    placeholder="A short description"
                    bind:value={tagline}
                  />
                </div>
              </div>
              <div class="space-y-2">
                <label for="posts-per-page" class="text-sm font-medium"
                  >Posts per page</label
                >
                <Input
                  id="posts-per-page"
                  type="number"
                  min="1"
                  max="100"
                  bind:value={postsPerPage}
                  class="w-24"
                />
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Logo -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Logo</Card.Title>
              <Card.Description>
                Upload your site logo
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if logoUrl}
                <div class="flex items-center gap-4">
                  <img
                    src={logoUrl.startsWith("/") ? logoUrl : `/${logoUrl}`}
                    alt="Site logo"
                    class="h-12 rounded border object-contain"
                  />
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => (logoUrl = "")}
                  >
                    Remove
                  </Button>
                </div>
              {/if}
              <div>
                <input
                  type="file"
                  accept="image/*"
                  onchange={handleLogoUpload}
                  class="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
                  disabled={uploadingLogo}
                />
                {#if uploadingLogo}
                  <p class="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
                    <Loader2 class="size-3 animate-spin" />
                    Uploading...
                  </p>
                {/if}
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Regional -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Regional Settings</Card.Title>
              <Card.Description>
                Timezone and date formatting preferences
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="timezone" class="text-sm font-medium">Timezone</label>
                  <Select.Root
                    type="single"
                    value={timezone}
                    onValueChange={(v) => { if (v) timezone = v; }}
                  >
                    <Select.Trigger class="w-full">
                      {timezone}
                    </Select.Trigger>
                    <Select.Content>
                      {#each TIMEZONES as tz}
                        <Select.Item value={tz}>{tz}</Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
                <div class="space-y-2">
                  <label for="date-format" class="text-sm font-medium">Date format</label>
                  <Select.Root
                    type="single"
                    value={dateFormat}
                    onValueChange={(v) => { if (v) dateFormat = v; }}
                  >
                    <Select.Trigger class="w-full">
                      {DATE_FORMATS.find((f) => f.value === dateFormat)?.label ?? dateFormat}
                    </Select.Trigger>
                    <Select.Content>
                      {#each DATE_FORMATS as fmt}
                        <Select.Item value={fmt.value}>{fmt.label}</Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>SEO</Card.Title>
              <Card.Description>
                Search engine optimization defaults
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="space-y-2">
                <label for="seo-suffix" class="text-sm font-medium"
                  >Title suffix</label
                >
                <Input
                  id="seo-suffix"
                  placeholder="| My Site"
                  bind:value={seoTitleSuffix}
                />
                <p class="text-xs text-muted-foreground">
                  Appended to page titles, e.g. "My Post | My Site"
                </p>
              </div>
              <div class="space-y-2">
                <label for="seo-desc" class="text-sm font-medium"
                  >Meta description</label
                >
                <Input
                  id="seo-desc"
                  placeholder="Default meta description for your site"
                  bind:value={seoDescription}
                />
              </div>
            </Card.Content>
          </Card.Root>

          <div class="flex justify-end">
            <Button type="submit" disabled={savingGeneral}>
              {#if savingGeneral}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save changes
            </Button>
          </div>
        </form>
      </Tabs.Content>

      <!-- Appearance tab -->
      <Tabs.Content value="appearance">
        <div class="mt-6 space-y-6">
          <!-- Theme selection -->
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Paintbrush class="size-5" />
                  Theme
                </div>
              </Card.Title>
              <Card.Description>
                Choose a theme for your public-facing site
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {#each THEME_OPTIONS as theme}
                  <button
                    type="button"
                    class="relative rounded-lg border-2 p-4 text-left transition-colors hover:bg-muted/50 {themeKey === theme.key ? 'border-primary bg-primary/5' : 'border-transparent bg-muted/30'}"
                    onclick={() => (themeKey = theme.key)}
                  >
                    {#if themeKey === theme.key}
                      <div class="absolute right-2 top-2">
                        <Check class="size-4 text-primary" />
                      </div>
                    {/if}
                    <p class="font-medium">{theme.label}</p>
                    <p class="mt-1 text-xs text-muted-foreground">
                      {theme.description}
                    </p>
                  </button>
                {/each}
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Accent color -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Accent Color</Card.Title>
              <Card.Description>
                Primary color used for buttons, links, and highlights
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="flex flex-wrap gap-2">
                {#each ACCENT_PRESETS as preset}
                  <button
                    type="button"
                    class="group relative flex size-10 items-center justify-center rounded-full border-2 transition-transform hover:scale-110 {accentColor === preset.color ? 'border-foreground' : 'border-transparent'}"
                    style="background-color: {preset.color}"
                    onclick={() => (accentColor = preset.color)}
                    title={preset.label}
                  >
                    {#if accentColor === preset.color}
                      <Check class="size-4 text-white" />
                    {/if}
                  </button>
                {/each}
              </div>
              <div class="flex items-center gap-3">
                <label for="custom-color" class="text-sm font-medium"
                  >Custom</label
                >
                <div class="flex items-center gap-2">
                  <input
                    id="custom-color"
                    type="color"
                    bind:value={accentColor}
                    class="size-8 cursor-pointer rounded border-0 bg-transparent p-0"
                  />
                  <Input
                    value={accentColor}
                    oninput={(e) =>
                      (accentColor = (e.target as HTMLInputElement).value)}
                    class="w-28 font-mono text-sm"
                    placeholder="#6366f1"
                  />
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Navigation menu -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Navigation Menu</Card.Title>
              <Card.Description>
                Define the links shown in your site's navigation
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if navItems.length === 0}
                <p class="py-4 text-center text-sm text-muted-foreground">
                  No navigation items. Add one to get started.
                </p>
              {:else}
                {#each navItems as item, i}
                  <div class="flex items-center gap-2">
                    <GripVertical
                      class="size-4 shrink-0 cursor-grab text-muted-foreground"
                    />
                    <Input
                      placeholder="Label"
                      value={item.label}
                      oninput={(e) =>
                        updateNavItem(
                          i,
                          "label",
                          (e.target as HTMLInputElement).value,
                        )}
                      class="flex-1"
                    />
                    <Input
                      placeholder="/path or https://..."
                      value={item.url}
                      oninput={(e) =>
                        updateNavItem(
                          i,
                          "url",
                          (e.target as HTMLInputElement).value,
                        )}
                      class="flex-1"
                    />
                    <Button
                      variant="ghost"
                      size="sm"
                      class="size-8 shrink-0 p-0 text-destructive hover:text-destructive"
                      onclick={() => removeNavItem(i)}
                    >
                      <X class="size-4" />
                    </Button>
                  </div>
                {/each}
              {/if}
              <Button
                variant="outline"
                size="sm"
                onclick={addNavItem}
                class="mt-2"
              >
                <Plus class="mr-2 size-4" />
                Add item
              </Button>
            </Card.Content>
          </Card.Root>

          <div class="flex justify-end">
            <Button onclick={saveAppearance} disabled={savingAppearance}>
              {#if savingAppearance}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save appearance
            </Button>
          </div>
        </div>
      </Tabs.Content>

      <!-- Domains tab -->
      <Tabs.Content value="domains">
        <div class="mt-6 space-y-6">
          <Card.Root>
            <Card.Header>
              <div class="flex items-center justify-between">
                <div>
                  <Card.Title>Custom Domains</Card.Title>
                  <Card.Description>
                    Connect your own domain to this space
                  </Card.Description>
                </div>
                <Button
                  size="sm"
                  onclick={() => (showAddDomain = true)}
                >
                  <Plus class="mr-2 size-4" />
                  Add domain
                </Button>
              </div>
            </Card.Header>
            <Card.Content>
              {#if domainsLoading}
                <div class="flex items-center justify-center py-8">
                  <Loader2
                    class="size-5 animate-spin text-muted-foreground"
                  />
                </div>
              {:else if domains.length === 0}
                <div
                  class="flex flex-col items-center justify-center py-8 text-center"
                >
                  <Globe class="mb-3 size-10 text-muted-foreground/50" />
                  <p class="text-sm text-muted-foreground">
                    No custom domains configured.
                  </p>
                </div>
              {:else}
                <div class="space-y-3">
                  {#each domains as domain}
                    <div
                      class="flex items-center justify-between rounded-lg border p-4"
                    >
                      <div class="flex items-center gap-3">
                        <Globe class="size-5 text-muted-foreground" />
                        <div>
                          <div class="flex items-center gap-2">
                            <p class="font-medium">{domain.domain}</p>
                            {#if domain.is_primary}
                              <Badge variant="default" class="text-[10px]"
                                >Primary</Badge
                              >
                            {/if}
                          </div>
                          <div class="flex items-center gap-2 text-xs text-muted-foreground">
                            {#if domain.verified_at}
                              <span class="flex items-center gap-1 text-green-600">
                                <CheckCircle class="size-3" />
                                Verified
                              </span>
                            {:else}
                              <span class="flex items-center gap-1 text-amber-600">
                                <Clock class="size-3" />
                                Pending verification
                              </span>
                            {/if}
                          </div>
                        </div>
                      </div>
                      <div class="flex items-center gap-1">
                        {#if !domain.verified_at}
                          <Button
                            variant="outline"
                            size="sm"
                            class="h-7 text-xs"
                            onclick={() => verifyDomain(domain.domain)}
                            disabled={verifyingDomain === domain.domain}
                          >
                            {#if verifyingDomain === domain.domain}
                              <Loader2 class="mr-1 size-3 animate-spin" />
                              Checking...
                            {:else}
                              <CheckCircle class="mr-1 size-3" />
                              Verify DNS
                            {/if}
                          </Button>
                        {/if}
                        <Button variant="ghost" size="sm" class="size-8 p-0">
                          <ExternalLink class="size-4" />
                        </Button>
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>DNS Configuration</Card.Title>
            </Card.Header>
            <Card.Content>
              <div class="rounded-lg bg-muted/50 p-4">
                <p class="mb-2 text-sm font-medium">
                  Point your domain to Dhi
                </p>
                <div class="space-y-2 text-sm text-muted-foreground">
                  <p>
                    Add a <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">CNAME</code> record pointing to your Dhi instance:
                  </p>
                  <div
                    class="flex items-center gap-4 rounded border bg-background px-3 py-2 font-mono text-xs"
                  >
                    <span class="text-muted-foreground">CNAME</span>
                    <span>→</span>
                    <span class="font-medium"
                      >{window.location.hostname}</span
                    >
                  </div>
                  <p>
                    Or use an <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">A</code> record if your DNS provider doesn't support CNAME at the apex.
                  </p>
                </div>
              </div>
            </Card.Content>
          </Card.Root>
        </div>
      </Tabs.Content>

      <!-- Import/Export tab -->
      <Tabs.Content value="import-export">
        <div class="mt-6 grid gap-6 sm:grid-cols-2">
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Download class="size-5" />
                  Export Space
                </div>
              </Card.Title>
              <Card.Description>
                Download this space as a JSON file including collections,
                entries, and settings.
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <Button onclick={handleExport} disabled={exporting} class="w-full">
                {#if exporting}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Exporting...
                {:else}
                  <Download class="mr-2 size-4" />
                  Export as JSON
                {/if}
              </Button>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Upload class="size-5" />
                  Import Space
                </div>
              </Card.Title>
              <Card.Description>
                Create a new space from a previously exported JSON file.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <input
                type="file"
                accept=".json,application/json"
                onchange={handleFileSelect}
                class="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
              />
              {#if importFile}
                <div
                  class="flex items-center justify-between rounded-lg border bg-muted/50 px-3 py-2"
                >
                  <span class="text-sm">{importFile.name}</span>
                  <span class="text-xs text-muted-foreground">
                    {(importFile.size / 1024).toFixed(1)} KB
                  </span>
                </div>
                <Button
                  onclick={() => (showImportConfirm = true)}
                  variant="outline"
                  class="w-full"
                >
                  <Upload class="mr-2 size-4" />
                  Import
                </Button>
              {/if}
            </Card.Content>
          </Card.Root>
        </div>
      </Tabs.Content>

      <!-- Email tab -->
      <Tabs.Content value="email">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            saveEmail();
          }}
          class="mt-6 space-y-6"
        >
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Mail class="size-5" />
                  SMTP Configuration
                </div>
              </Card.Title>
              <Card.Description>
                Configure outgoing email for newsletters, notifications, and
                magic links
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="smtp-host" class="text-sm font-medium"
                    >SMTP Host</label
                  >
                  <Input
                    id="smtp-host"
                    placeholder="smtp.example.com"
                    bind:value={smtpHost}
                  />
                </div>
                <div class="space-y-2">
                  <label for="smtp-port" class="text-sm font-medium"
                    >Port</label
                  >
                  <Input
                    id="smtp-port"
                    placeholder="587"
                    bind:value={smtpPort}
                    class="w-24"
                  />
                </div>
              </div>
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="smtp-user" class="text-sm font-medium"
                    >Username</label
                  >
                  <Input
                    id="smtp-user"
                    placeholder="user@example.com"
                    bind:value={smtpUser}
                  />
                </div>
                <div class="space-y-2">
                  <label for="smtp-pass" class="text-sm font-medium"
                    >Password</label
                  >
                  <Input
                    id="smtp-pass"
                    type="password"
                    placeholder="••••••••"
                    bind:value={smtpPass}
                  />
                </div>
              </div>
              <div class="space-y-2">
                <label for="smtp-from" class="text-sm font-medium"
                  >From address</label
                >
                <Input
                  id="smtp-from"
                  type="email"
                  placeholder="noreply@example.com"
                  bind:value={smtpFrom}
                />
                <p class="text-xs text-muted-foreground">
                  The sender address for all outgoing emails
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <p class="text-xs text-muted-foreground">
            Email settings will be persisted once the backend supports SMTP
            configuration.
          </p>

          <div class="flex justify-end">
            <Button type="submit" disabled={savingEmail}>
              {#if savingEmail}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save email settings
            </Button>
          </div>
        </form>
      </Tabs.Content>
    </Tabs.Root>
  {/if}
</div>

<!-- Add domain dialog -->
<Dialog.Root bind:open={showAddDomain}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Add custom domain</Dialog.Title>
      <Dialog.Description>
        Enter your domain name. You'll need to configure DNS afterwards.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleAddDomain();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="domain-name" class="text-sm font-medium">Domain</label>
        <Input
          id="domain-name"
          placeholder="blog.example.com"
          bind:value={newDomain}
          required
        />
      </div>
      <label class="flex items-center gap-2">
        <input
          type="checkbox"
          bind:checked={newDomainPrimary}
          class="size-4 rounded border"
        />
        <span class="text-sm">Set as primary domain</span>
      </label>
      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showAddDomain = false)}>Cancel</Button
        >
        <Button type="submit" disabled={addingDomain || !newDomain}>
          {addingDomain ? "Adding..." : "Add domain"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Import confirmation -->
<AlertDialog.Root bind:open={showImportConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Import space</AlertDialog.Title>
      <AlertDialog.Description>
        This will create a new space from the imported file. Existing spaces are
        not affected.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleImport} disabled={importing}>
        {importing ? "Importing..." : "Import"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
