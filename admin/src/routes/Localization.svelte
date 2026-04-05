<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { spacesApi, type SiteSettings } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import {
    Loader2,
    Save,
    Plus,
    Trash2,
    GripVertical,
    Globe,
    Star,
    Languages,
    ArrowRight,
    Type,
  } from "@lucide/svelte";

  let loading = $state(true);
  let saving = $state(false);
  let spaceSlug = $derived(app.currentSpace?.slug ?? "");

  // Locale settings
  let enabled = $state(false);
  let defaultLocale = $state("en");
  let locales = $state<{ code: string; label: string; direction?: "ltr" | "rtl" }[]>([]);

  // Add locale dialog
  let showAddLocale = $state(false);
  let newLocaleCode = $state("");
  let newLocaleLabel = $state("");

  // Common locales for quick-add
  const COMMON_LOCALES = [
    { code: "en", label: "English" },
    { code: "es", label: "Spanish" },
    { code: "fr", label: "French" },
    { code: "de", label: "German" },
    { code: "it", label: "Italian" },
    { code: "pt", label: "Portuguese" },
    { code: "nl", label: "Dutch" },
    { code: "ja", label: "Japanese" },
    { code: "ko", label: "Korean" },
    { code: "zh", label: "Chinese" },
    { code: "ar", label: "Arabic" },
    { code: "hi", label: "Hindi" },
    { code: "ru", label: "Russian" },
    { code: "tr", label: "Turkish" },
    { code: "pl", label: "Polish" },
    { code: "sv", label: "Swedish" },
    { code: "da", label: "Danish" },
    { code: "fi", label: "Finnish" },
    { code: "nb", label: "Norwegian" },
    { code: "he", label: "Hebrew" },
    { code: "th", label: "Thai" },
    { code: "vi", label: "Vietnamese" },
    { code: "id", label: "Indonesian" },
    { code: "uk", label: "Ukrainian" },
  ];

  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);

  let availableToAdd = $derived(
    COMMON_LOCALES.filter((l) => !locales.some((e) => e.code === l.code)),
  );
  let localizationActive = $derived(enabled && locales.length > 1);
  let publicBasePath = $derived(spaceSlug ? `/${spaceSlug}` : "");

  $effect(() => {
    if (app.currentSpace) loadSettings();
  });

  async function loadSettings() {
    loading = true;
    try {
      const { space } = await spacesApi.get(app.currentSpace!.slug);
      const settings = (space.site ?? {}) as Partial<SiteSettings>;
      enabled = settings.localization?.enabled ?? false;
      defaultLocale = settings.localization?.default_locale ?? "en";
      locales = settings.localization?.locales ?? [
        { code: "en", label: "English", direction: "ltr" },
      ];
    } catch {
      toast.error("Failed to load localization settings");
    } finally {
      loading = false;
    }
  }

  async function saveSettings() {
    if (!app.currentSpace) return;
    saving = true;
    try {
      const res = await spacesApi.updateSite(app.currentSpace.slug, {
        localization: {
          enabled,
          default_locale: defaultLocale,
          locales: locales.map((locale) => ({
            code: locale.code,
            label: locale.label,
            direction: locale.direction ?? (isRtl(locale.code) ? "rtl" : "ltr"),
          })),
        },
      });
      const saved = (res.space.site ?? {}) as Partial<SiteSettings>;
      enabled = saved.localization?.enabled ?? enabled;
      defaultLocale = saved.localization?.default_locale ?? defaultLocale;
      locales = saved.localization?.locales ?? locales;
      toast.success("Localization settings saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save settings",
      );
    } finally {
      saving = false;
    }
  }

  function addLocale() {
    if (!newLocaleCode) return;
    const label =
      newLocaleLabel ||
      COMMON_LOCALES.find((l) => l.code === newLocaleCode)?.label ||
      newLocaleCode;
    if (locales.some((l) => l.code === newLocaleCode)) {
      toast.error("Locale already exists");
      return;
    }
    locales = [...locales, { code: newLocaleCode, label, direction: isRtl(newLocaleCode) ? "rtl" : "ltr" }];
    showAddLocale = false;
    newLocaleCode = "";
    newLocaleLabel = "";
  }

  function quickAddLocale(locale: { code: string; label: string }) {
    if (locales.some((l) => l.code === locale.code)) return;
    locales = [...locales, { ...locale, direction: isRtl(locale.code) ? "rtl" : "ltr" }];
  }

  function removeLocale(code: string) {
    if (code === defaultLocale) {
      toast.error("Cannot remove the default locale");
      return;
    }
    locales = locales.filter((l) => l.code !== code);
  }

  function setDefault(code: string) {
    defaultLocale = code;
  }

  function isRtl(code: string): boolean {
    return RTL_LOCALES.has(code);
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Localization</h1>
      <p class="text-sm text-muted-foreground">
        Manage languages and translation settings
      </p>
    </div>
    <Button onclick={saveSettings} disabled={saving}>
      {#if saving}
        <Loader2 class="mr-2 size-4 animate-spin" />
      {:else}
        <Save class="mr-2 size-4" />
      {/if}
      Save settings
    </Button>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <!-- Enable/disable -->
    <Card.Root>
      <Card.Content class="pt-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div
              class="flex size-10 items-center justify-center rounded-lg bg-primary/10"
            >
              <Languages class="size-5 text-primary" />
            </div>
            <div>
              <p class="font-semibold">Multi-language content</p>
              <p class="text-sm text-muted-foreground">
                Turn on multi-language publishing for this space
              </p>
            </div>
          </div>
          <Switch
            checked={enabled}
            onCheckedChange={(v) => (enabled = v)}
          />
        </div>
      </Card.Content>
    </Card.Root>

    {#if enabled}
      <Card.Root class={!localizationActive ? "border-amber-500/30" : ""}>
        <Card.Header>
          <Card.Title class="text-base">Operational mode</Card.Title>
          <Card.Description>
            Decide whether localization is actively exposed across the admin and public site.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          {#if localizationActive}
            <div class="rounded-lg border border-green-500/20 bg-green-500/5 p-3 text-sm text-muted-foreground">
              Localization is active. Collection-level localization settings, entry translations, locale-aware URLs, and alternate-language metadata are available across the product.
            </div>
          {:else}
            <div class="rounded-lg border border-amber-500/20 bg-amber-500/5 p-3 text-sm text-muted-foreground">
              Localization is stored but inactive. Existing translations remain in the database, but the admin and public site operate as single-language until you re-enable localization.
            </div>
          {/if}
        </Card.Content>
      </Card.Root>

      <!-- Locales list -->
      <Card.Root>
        <Card.Header>
          <div class="flex items-center justify-between">
            <div>
              <Card.Title>Languages</Card.Title>
              <Card.Description>
                Configure the locales available when localization is active. The default locale remains the canonical content source.
              </Card.Description>
            </div>
            <Button
              size="sm"
              onclick={() => (showAddLocale = true)}
            >
              <Plus class="mr-2 size-4" />
              Add language
            </Button>
          </div>
        </Card.Header>
        <Card.Content>
          {#if locales.length === 0}
            <p class="py-8 text-center text-sm text-muted-foreground">
              No locales configured. Add at least one language.
            </p>
          {:else}
            <div class="space-y-2">
              {#each locales as locale, i}
                <div
                  class="flex items-center gap-3 rounded-lg border p-3 {locale.code === defaultLocale ? 'border-primary/30 bg-primary/5' : ''}"
                >
                  <GripVertical
                    class="size-4 shrink-0 cursor-grab text-muted-foreground"
                  />
                  <Globe class="size-4 shrink-0 text-muted-foreground" />
                  <div class="flex-1">
                    <div class="flex items-center gap-2">
                      <span class="font-medium">{locale.label}</span>
                      <code class="rounded bg-muted px-1.5 py-0.5 text-xs">
                        {locale.code}
                      </code>
                      {#if locale.code === defaultLocale}
                        <Badge variant="default" class="text-[10px]">
                          Default
                        </Badge>
                      {/if}
                      {#if isRtl(locale.code)}
                        <Badge variant="outline" class="text-[10px]">
                          RTL
                        </Badge>
                      {/if}
                    </div>
                  </div>
                  <div class="flex shrink-0 gap-1">
                    {#if locale.code !== defaultLocale}
                      <Button
                        variant="ghost"
                        size="sm"
                        class="h-7 px-2 text-xs"
                        onclick={() => setDefault(locale.code)}
                        title="Set as default"
                      >
                        <Star class="mr-1 size-3" />
                        Set default
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        class="size-7 p-0 text-destructive hover:text-destructive"
                        onclick={() => removeLocale(locale.code)}
                      >
                        <Trash2 class="size-3" />
                      </Button>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>

      <!-- Quick add common locales -->
      {#if availableToAdd.length > 0}
        <Card.Root>
          <Card.Header>
            <Card.Title class="text-base">Quick add</Card.Title>
            <Card.Description>
              Click to add a common language
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <div class="flex flex-wrap gap-2">
              {#each availableToAdd.slice(0, 12) as locale}
                <Button
                  variant="outline"
                  size="sm"
                  class="h-7 text-xs"
                  onclick={() => quickAddLocale(locale)}
                >
                  <Plus class="mr-1 size-3" />
                  {locale.label}
                  <code class="ml-1 text-[10px] text-muted-foreground">
                    {locale.code}
                  </code>
                </Button>
              {/each}
            </div>
          </Card.Content>
        </Card.Root>
      {/if}

      <!-- Info cards -->
      <div class="grid gap-4 sm:grid-cols-2">
        <Card.Root>
          <Card.Content class="pt-6">
            <div class="flex items-start gap-3">
              <Type class="mt-0.5 size-5 text-muted-foreground" />
              <div>
                <p class="text-sm font-medium">Field-level localization</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  Mark individual fields as "localizable" in the collection
                  schema builder. Non-localized fields are shared across all
                  translations.
                </p>
              </div>
            </div>
          </Card.Content>
        </Card.Root>
        <Card.Root>
          <Card.Content class="pt-6">
            <div class="flex items-start gap-3">
              <ArrowRight class="mt-0.5 size-5 text-muted-foreground" />
              <div>
                <p class="text-sm font-medium">Fallback chain</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  When localization is disabled, the platform behaves as single-language and serves the default locale without locale-prefixed routes. Re-enable localization to surface translated entries again.
                </p>
              </div>
            </div>
          </Card.Content>
        </Card.Root>
      </div>

      <!-- Locale URL behavior -->
      <Card.Root>
        <Card.Header>
          <Card.Title class="text-base">URL Preview</Card.Title>
          <Card.Description>
            How public URLs behave with the current space setting
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <div class="space-y-1 font-mono text-xs">
            {#each locales as locale}
              <div class="flex items-center gap-2 rounded px-2 py-1.5 {locale.code === defaultLocale ? 'bg-primary/5' : 'bg-muted/50'}">
                <code class="w-8 text-muted-foreground">{locale.code}</code>
                <span class="text-muted-foreground">→</span>
                {#if !localizationActive}
                  <span>{publicBasePath}/blog/my-post</span>
                {:else if locale.code === defaultLocale}
                  <span>{publicBasePath}/{locale.code}/blog/my-post</span>
                {:else}
                  <span>{publicBasePath}/{locale.code}/blog/my-post</span>
                {/if}
                {#if !localizationActive}
                  <Badge variant="secondary" class="ml-auto text-[9px]">
                    hidden until enabled
                  </Badge>
                {:else if locale.code === defaultLocale}
                  <Badge variant="secondary" class="ml-auto text-[9px]">
                    canonical
                  </Badge>
                {/if}
              </div>
            {/each}
          </div>
        </Card.Content>
      </Card.Root>
    {/if}
  {/if}
</div>

<!-- Add locale dialog -->
<Dialog.Root bind:open={showAddLocale}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Add language</Dialog.Title>
      <Dialog.Description>
        Choose from common locales or enter a custom code
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        addLocale();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="locale-select" class="text-sm font-medium">
          Common languages
        </label>
        <Select.Root
          type="single"
          value={newLocaleCode}
          onValueChange={(v) => {
            if (v) {
              newLocaleCode = v;
              newLocaleLabel =
                COMMON_LOCALES.find((l) => l.code === v)?.label ?? "";
            }
          }}
        >
          <Select.Trigger class="w-full">
            {newLocaleCode
              ? `${COMMON_LOCALES.find((l) => l.code === newLocaleCode)?.label ?? newLocaleCode} (${newLocaleCode})`
              : "Select language"}
          </Select.Trigger>
          <Select.Content>
            {#each availableToAdd as locale}
              <Select.Item value={locale.code}>
                {locale.label}
                <span class="ml-1 text-muted-foreground">({locale.code})</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <Separator />

      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <label for="locale-code" class="text-sm font-medium">
            Locale code
          </label>
          <Input
            id="locale-code"
            placeholder="e.g. pt-BR"
            bind:value={newLocaleCode}
            class="font-mono"
          />
        </div>
        <div class="space-y-2">
          <label for="locale-label" class="text-sm font-medium">Label</label>
          <Input
            id="locale-label"
            placeholder="e.g. Brazilian Portuguese"
            bind:value={newLocaleLabel}
          />
        </div>
      </div>

      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showAddLocale = false)}>Cancel</Button
        >
        <Button type="submit" disabled={!newLocaleCode}>Add language</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
