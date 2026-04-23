<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import { Separator } from "$lib/components/ui/separator";
  import { AlertCircle, Check, Columns2, Globe, Languages, Plus } from "@lucide/svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import type { EntryVersion, TranslationInfo } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionBlockType } from "$lib/api/extensions";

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
    collectionName = "",
    entryId = "",
    currentVersion = 0,
    currentSnapshot = null,
    versioningMode = "timeline_plus_live",
    fields = [],
    customBlocks = [],
    onrestored,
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
    collectionName?: string;
    entryId?: string;
    currentVersion?: number;
    currentSnapshot?: EntryVersion | null;
    versioningMode?: "none" | "snapshot_latest" | "timeline" | "timeline_plus_live";
    fields?: CollectionField[];
    customBlocks?: ExtensionBlockType[];
    onrestored?: () => void;
  } = $props();
</script>

{#if localizationActive}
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
        <Badge variant="outline">{getLocaleLabel?.(currentLocale) ?? currentLocale}</Badge>
      </div>
      <div class="rounded-md border bg-muted/30 p-3">
        <div class="flex flex-wrap items-center gap-2">
          <Badge variant={missingLocales.length === 0 && nonLiveTranslationCount === 0 ? "default" : "outline"}>
            {translationProgressLabel}
          </Badge>
          {#if missingLocales.length > 0}
            <Badge variant="outline">{missingLocales.length} missing</Badge>
          {/if}
          {#if nonLiveTranslationCount > 0}
            <Badge variant="secondary">{nonLiveTranslationCount} not live</Badge>
          {/if}
          {#if translationCompletionPolicy !== "optional"}
            <Badge variant={translationReadyForLive ? "default" : "outline"}>
              {translationCompletionPolicy === "require_all_locales_live" ? "Live gate" : "Coverage gate"}
            </Badge>
          {/if}
        </div>
        <p class="mt-2 text-[11px] leading-5 text-muted-foreground">
          {translationHealthMessage}
        </p>
      </div>
      <div class="rounded-md border bg-muted/20 p-3 text-[11px] leading-5 text-muted-foreground">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-medium text-foreground">Field scope</span>
          <Badge variant="default">{localizedFieldsCount} localized</Badge>
          <Badge variant="secondary">{sharedFieldsCount} shared</Badge>
        </div>
        <p class="mt-2">
          Shared fields always follow the {getLocaleLabel?.(defaultLocale) ?? defaultLocale} locale. Translation compare focuses on localized fields so editors can spot real language drift quickly.
        </p>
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
              <Columns2 class="mr-1 size-3" />
              Compare with base locale
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="w-full text-xs"
              onclick={() => onopenbaselocale?.()}
            >
              <Globe class="mr-1 size-3" />
              Open base locale
            </Button>
          </div>
        </div>
      {/if}
      <Separator />
      <div class="space-y-1.5">
        {#each availableLocales.filter((l) => l.code !== currentLocale) as locale}
          {@const tStatus = getTranslationStatus?.(locale.code) ?? "missing"}
          {@const translation = translations.find((t) => t.locale === locale.code)}
          <div class="flex items-center justify-between text-xs">
            <span class="flex items-center gap-1.5">
              {locale.label}
              <code class="text-[10px] text-muted-foreground">{locale.code}</code>
            </span>
            {#if tStatus === "translated"}
              <Badge variant="default" class="text-[9px]">
                <Check class="mr-0.5 size-2.5" />
                Live
              </Badge>
            {:else if tStatus === "draft"}
              <button
                class="cursor-pointer"
                onclick={() => translation && onopendrafttranslation?.(translation.entry_id)}
              >
                <Badge variant="secondary" class="text-[9px]">Draft</Badge>
              </button>
            {:else}
              <button
                class="cursor-pointer"
                onclick={() => onpromptcreatetranslation?.(locale.code)}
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
        <div class="grid gap-2">
          <Button
            variant="outline"
            size="sm"
            class="w-full text-xs"
            onclick={() => onpromptcreatetranslation?.(firstMissingTranslationLocale || missingLocales[0]?.code || "")}
          >
            <Plus class="mr-1 size-3" />
            {firstMissingTranslationLocale ? `Create ${firstMissingTranslationLocale} translation` : "Create translation"}
          </Button>
          {#if firstDraftTranslation}
            <Button
              variant="ghost"
              size="sm"
              class="w-full text-xs"
              onclick={() => onopendrafttranslation?.(firstDraftTranslation.entry_id)}
            >
              <Languages class="mr-1 size-3" />
              Open draft translation
            </Button>
          {/if}
        </div>
      {:else if firstDraftTranslation}
        <Separator />
        <Button
          variant="outline"
          size="sm"
          class="w-full text-xs"
          onclick={() => onopendrafttranslation?.(firstDraftTranslation.entry_id)}
        >
          <Languages class="mr-1 size-3" />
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
          <Columns2 class="mr-1 size-3" />
          Compare with another locale
        </Button>
      {/if}
    </Card.Content>
  </Card.Root>
{/if}

<VersionHistory
  {collectionName}
  {entryId}
  {currentVersion}
  {currentSnapshot}
  {versioningMode}
  {fields}
  {customBlocks}
  onrestored={onrestored}
/>
