<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { contentApi, type Entry, type TranslationInfo } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import EntryEditorField from "$lib/components/entries/EntryEditorField.svelte";
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import { enhanceMermaidHtml } from "$lib/editor/mermaid-preview";
  import { AlertCircle, Check, Columns2, Globe2, Loader2, Plus, Sparkles } from "@lucide/svelte";

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    collectionName = "",
    entryId = "",
    entry = null,
    visibleFields = [],
    formData = {},
    currentLocale = "",
    defaultLocale = "",
    availableLocales = [],
    translations = [],
    missingLocales = [],
    getLocaleLabel,
    getTranslationStatus,
    translationProgressLabel = "",
    translationHealthMessage = "",
    baseLocaleTranslation = null,
    loadingSideBySide = false,
    railFieldProps = {},
    customNodes = [],
    onselectlocale,
    onpromptcreatetranslation,
    onopendrafttranslation,
    onopentranslationcompare,
  }: {
    collectionName?: string;
    entryId?: string;
    entry?: Entry | null;
    visibleFields?: CollectionField[];
    formData?: Record<string, unknown>;
    currentLocale?: string;
    defaultLocale?: string;
    availableLocales?: LocaleOption[];
    translations?: TranslationInfo[];
    missingLocales?: LocaleOption[];
    getLocaleLabel?: (code: string) => string;
    getTranslationStatus?: (locale: string) => "translated" | "draft" | "missing";
    translationProgressLabel?: string;
    translationHealthMessage?: string;
    baseLocaleTranslation?: TranslationInfo | null;
    loadingSideBySide?: boolean;
    railFieldProps?: Record<string, unknown>;
    customNodes?: ExtensionNodeType[];
    onselectlocale?: (locale: string) => void;
    onpromptcreatetranslation?: (locale: string) => void;
    onopendrafttranslation?: (entryId: string) => void;
    onopentranslationcompare?: () => void;
  } = $props();

  let sourceEntry = $state<Entry | null>(null);
  let sourceLoading = $state(false);
  let sourceKey = $state("");

  let sourceEntryId = $derived(
    currentLocale !== defaultLocale && baseLocaleTranslation?.entry_id
      ? baseLocaleTranslation.entry_id
      : entryId,
  );
  let sourceData = $derived(sourceEntry?.data ?? entry?.data ?? formData);
  let currentLocaleLabel = $derived(getLocaleLabel?.(currentLocale) ?? currentLocale);
  let sourceLocaleLabel = $derived(getLocaleLabel?.(defaultLocale) ?? defaultLocale);
  let staleCount = $derived(missingLocales.length + translations.filter((item) => item.status !== "published" && item.status !== "scheduled").length);

  $effect(() => {
    const space = app.currentSpace?.slug ?? "";
    const nextKey = `${space}:${collectionName}:${sourceEntryId}`;
    if (!space || !collectionName || !sourceEntryId || sourceKey === nextKey) return;
    sourceKey = nextKey;
    sourceLoading = true;
    contentApi.get(space, collectionName, sourceEntryId)
      .then((response) => {
        sourceEntry = response.entry;
      })
      .catch(() => {
        sourceEntry = null;
      })
      .finally(() => {
        sourceLoading = false;
      });
  });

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

  function formatSourceValue(field: CollectionField): string {
    const value = sourceData?.[field.name];
    if (value === undefined || value === null || value === "") return "(empty)";
    if (field.type === "document") return documentToHtml(normalizeDocumentValue(value), customNodes, "diff");
    if (typeof value === "object") return JSON.stringify(value, null, 2);
    return String(value);
  }
</script>

<div class="min-h-[calc(100vh-13rem)] overflow-hidden rounded-md border bg-background">
  <div class="border-b">
    <div class="flex flex-wrap items-center gap-2 px-5 py-3">
      <span class="text-xs text-muted-foreground">Locale</span>
      {#each availableLocales as locale}
        {@const status = localeStatus(locale)}
        <button
          type="button"
          class={`inline-flex h-8 items-center gap-2 rounded-md border px-3 text-xs ${locale.code === currentLocale ? "bg-muted text-foreground" : "hover:bg-muted/60"}`}
          onclick={() => onselectlocale?.(locale.code)}
        >
          <span class={`size-1.5 rounded-full ${status === "missing" ? "bg-destructive" : status === "draft" ? "bg-muted-foreground" : "bg-primary"}`}></span>
          <span class="font-mono">{locale.code}</span>
          {#if status === "source"}<span class="text-muted-foreground">(src)</span>{/if}
        </button>
      {/each}
      {#if missingLocales.length > 0}
        <Button variant="ghost" size="sm" class="h-8 text-xs" onclick={() => onpromptcreatetranslation?.(missingLocales[0]?.code ?? "")}>
          <Plus class="size-3" />
          add locale
        </Button>
      {/if}
      <span class="ml-auto text-xs text-muted-foreground">source: <strong class="font-mono text-foreground">{defaultLocale}</strong></span>
    </div>
  </div>

  <div class="grid min-h-[calc(100vh-23rem)] lg:grid-cols-2">
    <section class="border-r bg-muted/10">
      <div class="flex items-center gap-2 border-b bg-muted/30 px-5 py-3 text-xs text-muted-foreground">
        <Globe2 class="size-4" />
        <strong class="text-foreground">{defaultLocale}</strong>
        <span>· {sourceLocaleLabel} · read-only</span>
        {#if sourceLoading}<Loader2 class="ml-auto size-4 animate-spin" />{/if}
      </div>
      <div class="divide-y">
        {#each visibleFields as field}
          <div class="px-5 py-4">
            <div class="mb-2 flex items-center gap-2 text-[11px] font-medium text-muted-foreground">
              <span>{field.label || field.name}</span>
              {#if !field.localized}<Badge variant="outline" class="text-[10px]">shared</Badge>{/if}
            </div>
            {#if field.type === "document"}
              <div class="editor-document text-sm leading-6" use:enhanceMermaidHtml={formatSourceValue(field)}>
                {@html formatSourceValue(field)}
              </div>
            {:else}
              <pre class="whitespace-pre-wrap font-sans text-sm leading-6 text-foreground">{formatSourceValue(field)}</pre>
            {/if}
          </div>
        {/each}
      </div>
    </section>

    <section>
      <div class="flex items-center gap-2 border-b px-5 py-3 text-xs text-muted-foreground">
        <Globe2 class="size-4" />
        <strong class="text-foreground">{currentLocale}</strong>
        <span>· {currentLocaleLabel} · editing</span>
        {#if staleCount > 0}<Badge variant="outline" class="ml-auto text-[10px]">{staleCount} stale</Badge>{/if}
      </div>
      <div class="divide-y">
        {#each visibleFields as field}
          <div class={field.localized ? "px-5 py-4" : "bg-muted/20 px-5 py-4"}>
            <EntryEditorField
              field={field}
              zone="main"
              width="full"
              {...railFieldProps}
            />
          </div>
        {/each}
      </div>
    </section>
  </div>

  <div class="border-t">
    <div class="border-b px-5 py-2 text-[11px] font-medium text-muted-foreground">All locales · {entry?.slug ?? entryId}</div>
    <div class="divide-y">
      {#each availableLocales as locale}
        {@const status = localeStatus(locale)}
        {@const percent = localePercent(locale)}
        {@const translation = translations.find((item) => item.locale === locale.code)}
        <div class="grid grid-cols-[5rem_minmax(0,1fr)_7rem_6rem_5rem] items-center gap-3 px-5 py-3 text-xs">
          <span class="font-mono text-muted-foreground">{locale.code}</span>
          <span>
            <span class="block font-medium text-foreground">{locale.label}</span>
            <span class="text-muted-foreground">{status === "source" ? "source locale" : translation ? "translation available" : "no translator"}</span>
          </span>
          <span>
            <span class="block h-1 overflow-hidden rounded-full bg-muted"><span class="block h-full bg-primary" style={`width: ${percent}%;`}></span></span>
            <span class="mt-1 block font-mono text-[10px] text-muted-foreground">{percent}%</span>
          </span>
          <Badge variant={status === "missing" ? "outline" : status === "draft" ? "secondary" : "default"} class="text-[10px]">
            {#if status === "in sync"}<Check class="size-3" />{/if}
            {#if status === "missing"}<AlertCircle class="size-3" />{/if}
            {status}
          </Badge>
          {#if status === "missing"}
            <button class="text-left font-medium" onclick={() => onpromptcreatetranslation?.(locale.code)}>Create</button>
          {:else if translation}
            <button class="text-left font-medium" onclick={() => onopendrafttranslation?.(translation.entry_id)}>Open</button>
          {:else}
            <button class="text-left font-medium" onclick={() => onselectlocale?.(locale.code)}>Open</button>
          {/if}
        </div>
      {/each}
    </div>
  </div>

  <div class="flex flex-wrap items-center justify-between gap-3 border-t px-5 py-3">
    <div class="min-w-0">
      <p class="text-sm font-medium">{translationProgressLabel}</p>
      <p class="mt-0.5 truncate text-xs text-muted-foreground">{translationHealthMessage}</p>
    </div>
    <div class="flex gap-2">
      <Button variant="outline" size="sm" onclick={() => onopentranslationcompare?.()} disabled={loadingSideBySide}>
        {#if loadingSideBySide}<Loader2 class="size-4 animate-spin" />{:else}<Columns2 class="size-4" />{/if}
        Compare with source
      </Button>
      {#if missingLocales.length > 0}
        <Button size="sm" onclick={() => onpromptcreatetranslation?.(missingLocales[0]?.code ?? "")}>
          <Sparkles class="size-4" />
          Auto-prepare missing
        </Button>
      {/if}
    </div>
  </div>
</div>
