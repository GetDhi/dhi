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
    defaultLocale = "",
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
    defaultLocale?: string;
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

  function localeStatus(locale: LocaleOption): "source" | "in sync" | "draft" | "missing" {
    if (locale.code === defaultLocale) return "source";
    const status = getTranslationStatus?.(locale.code) ?? "missing";
    if (status === "translated") return "in sync";
    return status;
  }

  function localePercent(locale: LocaleOption): number {
    const status = localeStatus(locale);
    if (status === "source" || status === "in sync") return 100;
    if (status === "draft") return 62;
    return 0;
  }

  function localeBadgeVariant(status: string): "default" | "secondary" | "outline" {
    if (status === "source" || status === "in sync") return "default";
    if (status === "draft") return "secondary";
    return "outline";
  }
</script>

{#if localizationActive}
  <div class="space-y-4">
    <section class="space-y-3 border-b pb-5">
      <div class="flex items-center justify-between gap-3">
        <h3 class="flex items-center gap-2 text-sm font-semibold text-foreground">
          <Languages class="size-4" />
          Localization
        </h3>
        <Badge variant={translationReadyForLive ? "default" : "outline"}>{translationProgressLabel}</Badge>
      </div>

      <div class="rounded-md border bg-muted/20 p-3">
        <div class="flex items-center justify-between gap-3">
          <span class="text-xs text-muted-foreground">Current locale</span>
          <Badge variant="outline">{getLocaleLabel?.(currentLocale) ?? currentLocale}</Badge>
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-muted">
          <div
            class="h-full rounded-full bg-primary"
            style={`width: ${availableLocales.length > 0 ? Math.round(((availableLocales.length - missingLocales.length) / availableLocales.length) * 100) : 0}%;`}
          ></div>
        </div>
        <p class="mt-2 text-[11px] leading-5 text-muted-foreground">
          {translationHealthMessage}
        </p>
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

      {#if currentLocale !== defaultLocale && baseLocaleTranslation}
        <div class="rounded-md border bg-muted/20 p-3 text-[11px] leading-5 text-muted-foreground">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium text-foreground">Base locale</span>
            <Badge variant="outline">{getLocaleLabel?.(defaultLocale) ?? defaultLocale}</Badge>
            <Badge variant={baseLocaleTranslation.status === "published" || baseLocaleTranslation.status === "scheduled" ? "default" : "secondary"}>
              {translationStatusLabel?.(baseLocaleTranslation.status) ?? baseLocaleTranslation.status}
            </Badge>
          </div>
          <p class="mt-2">
            Open or compare against the base locale before sending this translation live.
          </p>
          <div class="mt-3 grid gap-2">
            <Button
              variant="outline"
              size="sm"
              class="w-full text-xs"
              onclick={() => onopentranslationcompare?.()}
              disabled={loadingSideBySide}
            >
              <Columns2 class="size-3" />
              Compare with base locale
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="w-full text-xs"
              onclick={() => onopenbaselocale?.()}
            >
              <Globe class="size-3" />
              Open base locale
            </Button>
          </div>
        </div>
      {/if}
    </section>

    <section class="space-y-3 border-b pb-5">
      <div class="flex items-center justify-between gap-3">
        <h3 class="text-sm font-semibold text-foreground">Locale status</h3>
        {#if nonLiveTranslationCount > 0}
          <Badge variant="secondary">{nonLiveTranslationCount} not live</Badge>
        {/if}
      </div>

      <div class="divide-y rounded-md border">
        {#each availableLocales as locale}
          {@const status = localeStatus(locale)}
          {@const percent = localePercent(locale)}
          {@const translation = translations.find((t) => t.locale === locale.code)}
          <div class="grid grid-cols-[minmax(0,1fr)_4.25rem] gap-3 px-3 py-2.5 text-xs">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="truncate font-medium text-foreground">{locale.label}</span>
                <code class="shrink-0 font-mono text-[10px] text-muted-foreground">{locale.code}</code>
              </div>
              <div class="mt-2 h-1 overflow-hidden rounded-full bg-muted">
                <div class="h-full bg-primary" style={`width: ${percent}%;`}></div>
              </div>
              <p class="mt-1 font-mono text-[10px] text-muted-foreground">{percent}%</p>
            </div>
            <div class="flex items-start justify-end">
              {#if status === "draft" && translation}
                <button onclick={() => onopendrafttranslation?.(translation.entry_id)}>
                  <Badge variant={localeBadgeVariant(status)} class="text-[10px]">{status}</Badge>
                </button>
              {:else if status === "missing"}
                <button onclick={() => onpromptcreatetranslation?.(locale.code)}>
                  <Badge variant="outline" class="text-[10px]">
                    <AlertCircle class="size-3" />
                    {status}
                  </Badge>
                </button>
              {:else}
                <Badge variant={localeBadgeVariant(status)} class="text-[10px]">
                  {#if status === "in sync"}<Check class="size-3" />{/if}
                  {status}
                </Badge>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    </section>

    <section class="space-y-3">
      {#if missingLocales.length > 0}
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
      {#if compareableTranslations.length > 0}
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
      {#if missingLocales.length > 0}
        <Button variant="ghost" size="sm" class="w-full text-xs" onclick={() => onpromptcreatetranslation?.(firstMissingTranslationLocale || missingLocales[0]?.code || "")}>
          <Sparkles class="size-3" />
          Prepare missing locale
        </Button>
      {/if}
    </section>
  </div>
{/if}
