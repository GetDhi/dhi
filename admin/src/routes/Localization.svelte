<script lang="ts">
  import { untrack } from "svelte";
  import LanguagePicker from "$lib/localization/LanguagePicker.svelte";
  import { languages, findLanguage } from "$lib/localization/catalog";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { spacesApi, type SiteSettings } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Loader2, Save, Plus, Trash2 } from "@lucide/svelte";

  type Localization = SiteSettings["localization"];
  type Locale = Localization["locales"][number];
  let loading = $state(true);
  let saving = $state(false);
  let loadError = $state("");
  let saveError = $state("");
  let enabled = $state(false);
  let defaultLocale = $state("en");
  let locales = $state<Locale[]>([]);
  let baseline = $state("");
  let showAddLocale = $state(false);
  let newLocaleCode = $state("");
  let newLocaleLabel = $state("");
  const selectedLanguage = $derived(findLanguage(newLocaleCode));
  let dialogError = $state("");
  let loadToken = 0;
  const spaceSlug = $derived(app.currentSpace?.slug ?? "");
  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_site));
  const draft = $derived({ enabled, default_locale: defaultLocale, locales });
  const dirty = $derived(JSON.stringify(draft) !== baseline);
  const localizationActive = $derived(enabled && locales.length > 1);
  const editable = $derived(canManage && !loading && !saving && !loadError && Boolean(spaceSlug));
  const availableToAdd = $derived(
    languages.filter((language) => !locales.some((locale) => locale.code === language.code)),
  );

  $effect(() => {
    const slug = spaceSlug;
    untrack(() => {
      showAddLocale = false;
      saving = false;
      locales = [];
      baseline = "";
      saveError = "";
      if (slug) void loadSettings(slug);
      else {
        ++loadToken;
        loading = false;
        loadError = "";
      }
    });
  });

  function applySettings(settings?: Partial<SiteSettings>) {
    const config = settings?.localization;
    enabled = config?.enabled ?? false;
    defaultLocale = config?.default_locale ?? "en";
    locales = structuredClone(
      config?.locales ?? [{ code: "en", label: "English", direction: "ltr" }],
    ).map((locale) => ({ ...locale, direction: findLanguage(locale.code)?.direction ?? "ltr" }));
    baseline = JSON.stringify({ enabled, default_locale: defaultLocale, locales });
  }

  async function loadSettings(slug = spaceSlug) {
    const token = ++loadToken;
    loading = true;
    loadError = "";
    try {
      const { space } = await spacesApi.get(slug);
      if (token !== loadToken || slug !== spaceSlug) return;
      applySettings(space.site);
    } catch (error) {
      if (token === loadToken && slug === spaceSlug)
        loadError = error instanceof Error ? error.message : "Could not load languages.";
    } finally {
      if (token === loadToken) loading = false;
    }
  }

  async function saveSettings() {
    if (!editable || !dirty) return;
    const slug = spaceSlug;
    const token = loadToken;
    saving = true;
    saveError = "";
    try {
      const { space } = await spacesApi.updateSite(slug, { localization: draft });
      app.updateSpaceSite(space);
      if (token !== loadToken || slug !== spaceSlug) return;
      applySettings(space.site);
      toast.success("Languages saved");
    } catch (error) {
      if (token === loadToken && slug === spaceSlug)
        saveError = error instanceof Error ? error.message : "Could not save languages. Try again.";
    } finally {
      if (token === loadToken && slug === spaceSlug) saving = false;
    }
  }

  function openAddLocale() {
    if (!editable) return;
    newLocaleCode = "";
    newLocaleLabel = "";
    dialogError = "";
    showAddLocale = true;
  }

  function selectLanguage(code: string) {
    const language = findLanguage(code);
    if (!language) return;
    newLocaleCode = language.code;
    newLocaleLabel = language.label;
    dialogError = "";
  }

  function addLocale() {
    if (!editable || !selectedLanguage) return;
    const language = selectedLanguage;
    if (locales.some((locale) => locale.code === language.code)) {
      dialogError = "This language is already configured.";
      return;
    }
    locales = [
      ...locales,
      {
        code: language.code,
        label: newLocaleLabel.trim() || language.label,
        direction: language.direction,
      },
    ];
    if (locales.length === 1) defaultLocale = language.code;
    showAddLocale = false;
    saveError = "";
  }

  function removeLocale(code: string) {
    if (!editable || code === defaultLocale) return;
    locales = locales.filter((l) => l.code !== code);
    saveError = "";
  }
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Languages</h1>
    {#if canManage}
      <div class="flex items-center gap-2">
        <span class="text-xs text-muted-foreground" role="status">
          {!loading && !loadError && dirty ? "Unsaved changes" : ""}
        </span>
        <Button size="sm" onclick={saveSettings} disabled={!editable || !dirty}>
          {#if saving}<Loader2 class="size-4 animate-spin" />{:else}<Save class="size-4" />{/if}
          {saving ? "Saving…" : "Save settings"}
        </Button>
      </div>
    {/if}
  </div>

  <div class="flex flex-wrap items-center justify-between gap-3">
    <div class="flex items-center gap-2">
      <Switch
        id="multilingual"
        checked={enabled}
        disabled={!editable}
        onCheckedChange={(v) => {
          enabled = v;
          saveError = "";
        }}
      />
      <label for="multilingual" class="text-sm font-medium">Multi-language content</label>
    </div>
    {#if canManage}<Button size="sm" variant="outline" onclick={openAddLocale} disabled={!editable}>
        <Plus class="size-4" />Add language
      </Button>{/if}
  </div>

  {#if !spaceSlug}
    <p class="py-10 text-center text-sm text-muted-foreground">
      Select a space to manage languages.
    </p>
  {:else if loadError}
    <div class="rounded-lg border p-6 text-center" role="alert">
      <p class="text-sm font-medium">Languages could not be loaded.</p>
      <p class="mt-1 text-sm text-muted-foreground">{loadError}</p>
      <Button class="mt-3" variant="outline" onclick={() => loadSettings()}>Retry</Button>
    </div>
  {:else if loading}
    <div
      class="flex min-h-40 items-center justify-center gap-2 text-sm text-muted-foreground"
      role="status"
    >
      <Loader2 class="size-4 animate-spin" />Loading languages…
    </div>
  {:else}
    {#if saveError}
      <div
        class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive"
        role="alert"
      >
        {saveError} Your changes are still here. Try saving again.
      </div>
    {/if}
    <p class="text-sm text-muted-foreground">
      {#if !enabled}Translations are preserved while disabled. Only the default language is served.
      {:else if !localizationActive}Add a second language to activate translations and
        language-prefixed URLs.
      {:else}Translations and language-prefixed URLs are enabled.{/if}
    </p>
    {#if !canManage}<p class="text-sm text-muted-foreground">
        You have read-only access to language settings.
      </p>{/if}

    <div class="divide-y rounded-lg border" aria-busy={saving}>
      {#each locales as locale (locale.code)}
        <div class="flex flex-col gap-3 p-3 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
            <span class="break-words font-medium [overflow-wrap:anywhere]">{locale.label}</span>
            <code class="rounded bg-muted px-1.5 py-0.5 text-xs [overflow-wrap:anywhere]">
              {locale.code}
            </code>
            {#if locale.code === defaultLocale}<Badge variant="secondary">Default</Badge>{/if}
            {#if locale.direction === "rtl"}<Badge variant="outline">RTL</Badge>{/if}
          </div>
          {#if canManage && locale.code !== defaultLocale}
            <div class="flex flex-wrap items-center gap-2 sm:justify-end">
              <Button
                variant="ghost"
                size="sm"
                disabled={!editable}
                onclick={() => {
                  defaultLocale = locale.code;
                  saveError = "";
                }}
                aria-label={`Set ${locale.label} as default`}
              >
                Set default
              </Button>
              <Button
                variant="ghost"
                size="icon"
                class="size-8 text-destructive"
                disabled={!editable}
                onclick={() => removeLocale(locale.code)}
                aria-label={`Remove ${locale.label}`}
                title={`Remove ${locale.label}`}
              >
                <Trash2 class="size-4" />
              </Button>
            </div>
          {/if}
        </div>
      {:else}
        <p class="p-8 text-center text-sm text-muted-foreground">
          No languages configured. Add a language to set the default.
        </p>
      {/each}
    </div>
    <p class="text-xs text-muted-foreground">
      {locales.length}
      {locales.length === 1 ? "language" : "languages"}
    </p>
    <p class="text-xs text-muted-foreground">
      Removing a language hides its translations; existing content is kept. Enable localization in
      each collection’s schema to translate its fields.
    </p>
    <details class="group border-t pt-3">
      <summary class="cursor-pointer text-sm font-medium">URL preview</summary>
      <p class="mt-2 text-xs text-muted-foreground">
        Site paths on the shared host. Custom domains omit /{spaceSlug}. Unsaved changes are
        included.
      </p>
      <div class="mt-2 space-y-1 text-xs">
        {#each localizationActive ? locales : locales.filter((l) => l.code === defaultLocale) as locale}
          <div class="flex flex-wrap items-center gap-2 py-1">
            <span>{locale.label}</span><code class="break-all text-muted-foreground">
              /{spaceSlug}/{localizationActive ? `${locale.code}/` : ""}
            </code>
          </div>
        {/each}
      </div>
    </details>
  {/if}
</div>

<Dialog.Root bind:open={showAddLocale}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Add language</Dialog.Title>
      <Dialog.Description class="sr-only">
        Choose a language and its display name.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        addLocale();
      }}
    >
      <Dialog.Body>
        <div class="space-y-2">
          <label for="locale-select" class="text-sm font-medium">Language</label>
          <LanguagePicker
            id="locale-select"
            value={newLocaleCode}
            options={availableToAdd}
            onchange={selectLanguage}
          />
        </div>
        <div class="space-y-2">
          <label for="locale-code" class="text-sm font-medium">Language code</label>
          <output id="locale-code" for="locale-select" class="block min-h-5 font-mono text-sm">
            {newLocaleCode || "—"}
          </output>
        </div>
        <div class="space-y-2">
          <label for="locale-label" class="text-sm font-medium">Display name</label>
          <Input id="locale-label" bind:value={newLocaleLabel} disabled={!selectedLanguage} />
        </div>
        {#if dialogError}<p id="locale-error" class="text-sm text-destructive" role="alert">
            {dialogError}
          </p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showAddLocale = false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={!editable || !selectedLanguage}>Add language</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
