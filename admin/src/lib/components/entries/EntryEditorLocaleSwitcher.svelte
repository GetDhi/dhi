<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { AlertCircle, Check, Columns2, Globe, Plus } from "@lucide/svelte";

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    availableLocales = [],
    currentLocale = "",
    defaultLocale = "",
    sourceLocale = "",
    rtlLocales = new Set<string>(),
    getTranslationStatus,
    onselectlocale,
    showCompareAction = false,
    oncompare,
    showTranslateAction = false,
    ontranslate,
  }: {
    availableLocales?: LocaleOption[];
    currentLocale?: string;
    defaultLocale?: string;
    sourceLocale?: string;
    rtlLocales?: Set<string>;
    getTranslationStatus?: (locale: string) => "translated" | "draft" | "missing";
    onselectlocale?: (locale: string) => void;
    showCompareAction?: boolean;
    oncompare?: () => void;
    showTranslateAction?: boolean;
    ontranslate?: () => void;
  } = $props();
</script>

<div class="flex items-center gap-2 overflow-x-auto rounded-lg border bg-muted/30 p-1">
  <Globe class="ml-2 size-4 shrink-0 text-muted-foreground" />
  {#each availableLocales as locale}
    {#if locale.code === currentLocale}
      <div class="flex items-center gap-1.5 rounded-md bg-background px-3 py-1.5 text-sm font-medium shadow-sm">
        <span>{locale.label}</span>
        <code class="text-[10px] text-muted-foreground">{locale.code}</code>
        {#if locale.code === (sourceLocale || defaultLocale)}
          <Badge variant="default" class="ml-1 text-[9px]">Source</Badge>
        {/if}
        {#if rtlLocales.has(locale.code)}
          <Badge variant="outline" class="text-[9px]">RTL</Badge>
        {/if}
      </div>
    {:else}
      {@const translationStatus = getTranslationStatus?.(locale.code) ?? "missing"}
      <button
        class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-background hover:text-foreground"
        onclick={() => onselectlocale?.(locale.code)}
      >
        <span>{locale.label}</span>
        <code class="text-[10px]">{locale.code}</code>
        {#if translationStatus === "translated"}
          <Check class="size-3 text-green-500" />
        {:else if translationStatus === "draft"}
          <Badge variant="secondary" class="text-[9px]">draft</Badge>
        {:else}
          <AlertCircle class="size-3 text-orange-400" />
        {/if}
      </button>
    {/if}
  {/each}
  <div class="ml-auto flex shrink-0 items-center gap-1">
    {#if showCompareAction}
      <Button
        variant="ghost"
        size="sm"
        class="h-7 text-xs"
        onclick={() => oncompare?.()}
      >
        <Columns2 class="mr-1 size-3" />
        Compare
      </Button>
    {/if}
    {#if showTranslateAction}
      <Button
        variant="ghost"
        size="sm"
        class="h-7 text-xs"
        onclick={() => ontranslate?.()}
      >
        <Plus class="mr-1 size-3" />
        Translate
      </Button>
    {/if}
  </div>
</div>
