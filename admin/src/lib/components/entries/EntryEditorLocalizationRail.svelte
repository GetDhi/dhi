<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Separator } from "$lib/components/ui/separator";
  import { AlertCircle, Check, Columns2, Globe, Languages, Plus, Sparkles } from "@lucide/svelte";
  import type { TranslationInfo } from "$lib/api/content";

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    localizationActive = false,
    currentLocale = "",
    currentStatus = "",
    defaultLocale = "",
    sourceLocale = "",
    getLocaleLabel,
    translationProgressLabel = "",
    missingLocales = [],
    nonLiveTranslationCount = 0,
    translationCompletionPolicy = "optional",
    translationReadyForLive = true,
    translationHealthMessage = "",
    localizedFieldsCount = 0,
    sharedFieldsCount = 0,
    baseLocaleTranslation = null,
    translationStatusLabel,
    loadingSideBySide = false,
    onopentranslationcompare,
    onopenbaselocale,
    availableLocales = [],
    compareableTranslations = [],
    translations = [],
    getTranslationStatus,
    firstMissingTranslationLocale = "",
    firstDraftTranslation = null,
    onpromptcreatetranslation,
    onopendrafttranslation,
    onopencomparepicker,
  }: {
    localizationActive?: boolean;
    currentLocale?: string;
    currentStatus?: string;
    defaultLocale?: string;
    sourceLocale?: string;
    getLocaleLabel?: (code: string) => string;
    translationProgressLabel?: string;
    missingLocales?: LocaleOption[];
    nonLiveTranslationCount?: number;
    translationCompletionPolicy?: "optional" | "require_all_locales_present" | "require_all_locales_live";
    translationReadyForLive?: boolean;
    translationHealthMessage?: string;
    localizedFieldsCount?: number;
    sharedFieldsCount?: number;
    baseLocaleTranslation?: TranslationInfo | null;
    translationStatusLabel?: (statusValue: string) => string;
    loadingSideBySide?: boolean;
    onopentranslationcompare?: () => void;
    onopenbaselocale?: () => void;
    availableLocales?: LocaleOption[];
    compareableTranslations?: TranslationInfo[];
    translations?: TranslationInfo[];
    getTranslationStatus?: (locale: string) => "translated" | "draft" | "missing";
    firstMissingTranslationLocale?: string;
    firstDraftTranslation?: TranslationInfo | null;
    onpromptcreatetranslation?: (locale: string) => void;
    onopendrafttranslation?: (entryId: string) => void;
    onopencomparepicker?: () => void;
  } = $props();

  function localeStatus(locale: LocaleOption): "source" | "live" | "draft" | "missing" {
    if (locale.code === (sourceLocale || defaultLocale)) return "source";
    if (locale.code === currentLocale && currentStatus) {
      if (currentStatus === "published" || currentStatus === "scheduled") return "live";
      return "draft";
    }
    const status = getTranslationStatus?.(locale.code) ?? "missing";
    if (status === "translated") return "live";
    return status;
  }

  function localePercent(locale: LocaleOption): number {
    const status = localeStatus(locale);
    if (status === "source" || status === "live") return 100;
    if (status === "draft") return 62;
    return 0;
  }

  function localeBadgeVariant(status: string): "default" | "secondary" | "outline" {
    if (status === "source" || status === "live") return "default";
    if (status === "draft") return "secondary";
    return "outline";
  }

  let currentLocaleOption = $derived(
    availableLocales.find((locale) => locale.code === currentLocale)
      ?? availableLocales.find((locale) => locale.code === (sourceLocale || defaultLocale))
      ?? null,
  );
  let currentLocaleStatus = $derived(currentLocaleOption ? localeStatus(currentLocaleOption) : "missing");
  let currentLocalePercent = $derived(currentLocaleOption ? localePercent(currentLocaleOption) : 0);
  let currentLocaleTranslation = $derived(translations.find((translation) => translation.locale === currentLocale) ?? null);
  let sourceSelected = $derived(currentLocale === (sourceLocale || defaultLocale));
  let liveLocaleCount = $derived(availableLocales.filter((locale) => {
    const status = localeStatus(locale);
    return status === "source" || status === "live";
  }).length);
  let draftLocaleCount = $derived(availableLocales.filter((locale) => localeStatus(locale) === "draft").length);

  function localeStatusLabel(status: string): string {
    if (status === "source") return "source";
    if (status === "live") return "live";
    if (status === "draft") return "draft";
    return "missing";
  }
</script>

{#if localizationActive}
  <div class="space-y-4">
    <section class="space-y-3 border-b pb-5">
      <div class="flex items-center justify-between gap-3">
        <h3 class="flex items-center gap-2 text-sm font-semibold text-foreground">
          <Languages class="size-4" />
          {sourceSelected ? "Source locale" : "Selected locale"}
        </h3>
        <Badge variant={localeBadgeVariant(currentLocaleStatus)}>{localeStatusLabel(currentLocaleStatus)}</Badge>
      </div>

      <div class="rounded-md border bg-muted/20 p-3 text-xs">
        <div class="flex items-center justify-between gap-3">
          <div class="min-w-0">
            <p class="truncate font-medium text-foreground">{getLocaleLabel?.(currentLocale) ?? currentLocale}</p>
            <p class="mt-0.5 font-mono text-[10px] text-muted-foreground">{currentLocale}</p>
          </div>
          {#if sourceSelected}
            <Badge variant="outline">anchor</Badge>
          {:else if currentLocaleTranslation}
            <Badge variant="outline">{translationStatusLabel?.(currentLocaleTranslation.status) ?? currentLocaleTranslation.status}</Badge>
          {/if}
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-muted">
          <div class="h-full rounded-full bg-primary" style={`width: ${currentLocalePercent}%;`}></div>
        </div>
        <p class="mt-2 font-mono text-[10px] text-muted-foreground">{currentLocalePercent}% ready</p>
      </div>

      <div class="grid grid-cols-2 gap-2 text-xs">
        <div class="rounded-md border px-3 py-2">
          <p class="text-muted-foreground">Localized fields</p>
          <p class="mt-1 font-medium text-foreground">{localizedFieldsCount}</p>
        </div>
        <div class="rounded-md border px-3 py-2">
          <p class="text-muted-foreground">Shared fields</p>
          <p class="mt-1 font-medium text-foreground">{sharedFieldsCount}</p>
        </div>
      </div>
    </section>

    {#if sourceSelected}
      <section class="space-y-3 border-b pb-5">
        <div class="flex items-center justify-between gap-3">
          <h3 class="text-sm font-semibold text-foreground">Translation set</h3>
          <Badge variant={translationReadyForLive ? "default" : "outline"}>{translationProgressLabel}</Badge>
        </div>
        <div class="grid grid-cols-3 gap-2 text-xs">
          <div class="rounded-md border px-3 py-2">
            <p class="text-muted-foreground">Live</p>
            <p class="mt-1 font-medium text-foreground">{liveLocaleCount}</p>
          </div>
          <div class="rounded-md border px-3 py-2">
            <p class="text-muted-foreground">Draft</p>
            <p class="mt-1 font-medium text-foreground">{draftLocaleCount}</p>
          </div>
          <div class="rounded-md border px-3 py-2">
            <p class="text-muted-foreground">Missing</p>
            <p class="mt-1 font-medium text-foreground">{missingLocales.length}</p>
          </div>
        </div>
        <p class="text-xs leading-5 text-muted-foreground">{translationHealthMessage}</p>
      </section>
    {:else}
      <section class="space-y-3 border-b pb-5">
        <h3 class="text-sm font-semibold text-foreground">Source drift</h3>
        <div class="rounded-md border bg-muted/20 p-3 text-xs leading-5 text-muted-foreground">
          <div class="flex items-center justify-between gap-3">
            <span class="font-medium text-foreground">Compared with source</span>
            <Badge variant={currentLocaleStatus === "live" ? "default" : "outline"}>
              {currentLocaleStatus === "live" ? "in sync" : localeStatusLabel(currentLocaleStatus)}
            </Badge>
          </div>
          <p class="mt-2">
            {currentLocaleStatus === "missing"
              ? "Create this translation before comparing source changes."
              : currentLocaleStatus === "draft"
                ? "Draft content exists. Compare against source before publishing."
                : "No source changes are flagged for this locale."}
          </p>
        </div>
        {#if baseLocaleTranslation}
          <div class="rounded-md border bg-muted/20 p-3 text-[11px] leading-5 text-muted-foreground">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-medium text-foreground">Base locale</span>
              <Badge variant="outline">{getLocaleLabel?.(sourceLocale || defaultLocale) ?? (sourceLocale || defaultLocale)}</Badge>
              <Badge variant={baseLocaleTranslation.status === "published" || baseLocaleTranslation.status === "scheduled" ? "default" : "secondary"}>
                {translationStatusLabel?.(baseLocaleTranslation.status) ?? baseLocaleTranslation.status}
              </Badge>
            </div>
            <p class="mt-2">Use source compare before sending this translation live.</p>
          </div>
        {/if}
      </section>
    {/if}

    <section class="space-y-3">
      {#if !sourceSelected && currentLocaleStatus === "missing"}
        <Button
          variant="outline"
          size="sm"
          class="w-full text-xs"
          onclick={() => onpromptcreatetranslation?.(currentLocale)}
        >
          <Plus class="size-3" />
          Create {currentLocale} translation
        </Button>
      {:else if !sourceSelected}
        <Button
          variant="outline"
          size="sm"
          class="w-full text-xs"
          onclick={() => onopentranslationcompare?.()}
          disabled={loadingSideBySide}
        >
          <Columns2 class="size-3" />
          Compare source
        </Button>
        {#if currentLocaleTranslation && currentLocaleStatus === "draft"}
          <Button
            variant="ghost"
            size="sm"
            class="w-full text-xs"
            onclick={() => onopendrafttranslation?.(currentLocaleTranslation.entry_id)}
          >
            <Languages class="size-3" />
            Open draft translation
          </Button>
        {/if}
        <Button
          variant="ghost"
          size="sm"
          class="w-full text-xs"
          onclick={() => onopenbaselocale?.()}
        >
          <Globe class="size-3" />
          Open source locale
        </Button>
      {:else if missingLocales.length > 0}
        <div class="grid gap-2">
          <Button
            variant="outline"
            size="sm"
            class="w-full text-xs"
            onclick={() => onpromptcreatetranslation?.(firstMissingTranslationLocale || missingLocales[0]?.code || "")}
          >
            <Plus class="size-3" />
            {firstMissingTranslationLocale ? `Create ${firstMissingTranslationLocale} translation` : "Create translation"}
          </Button>
          {#if firstDraftTranslation}
            <Button
              variant="ghost"
              size="sm"
              class="w-full text-xs"
              onclick={() => onopendrafttranslation?.(firstDraftTranslation.entry_id)}
            >
              <Languages class="size-3" />
              Open draft translation
            </Button>
          {/if}
        </div>
      {:else if firstDraftTranslation}
        <Button
          variant="outline"
          size="sm"
          class="w-full text-xs"
          onclick={() => onopendrafttranslation?.(firstDraftTranslation.entry_id)}
        >
          <Languages class="size-3" />
          Open draft translation
        </Button>
      {/if}
      {#if sourceSelected && compareableTranslations.length > 0}
        <Separator />
        <Button
          variant="outline"
          size="sm"
          class="w-full text-xs"
          onclick={() => onopencomparepicker?.()}
        >
          <Columns2 class="size-3" />
          Compare with another locale
        </Button>
      {/if}
      {#if sourceSelected && missingLocales.length > 0}
        <Button variant="ghost" size="sm" class="w-full text-xs" onclick={() => onpromptcreatetranslation?.(firstMissingTranslationLocale || missingLocales[0]?.code || "")}>
          <Sparkles class="size-3" />
          Prepare missing locale
        </Button>
      {/if}
    </section>
  </div>
{/if}
