<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { AlignLeft, Languages, PanelLeft } from "@lucide/svelte";
  import type { TranslationInfo } from "$lib/api/content";

  type WorkspacePreset = {
    value: string;
    label: string;
    description?: string;
    focus?: string;
  };

  type OutlineHeading = {
    id: string;
    level: number;
    text: string;
  };

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  type LeftRailTab = "overview" | "outline" | "locales";

  let {
    workspacePreset = "write",
    availableWorkspacePresets = [],
    editorSummary = "",
    currentLocaleLabel = "",
    collectionLocalized = false,
    localizationActive = false,
    editorOutline = [],
    availableLocales = [],
    translations = [],
    currentLocale = "",
    collapsed = false,
    onrequestexpand,
    onselectlocale,
  }: {
    workspacePreset?: string;
    availableWorkspacePresets?: WorkspacePreset[];
    editorSummary?: string;
    currentLocaleLabel?: string;
    collectionLocalized?: boolean;
    localizationActive?: boolean;
    editorOutline?: OutlineHeading[];
    availableLocales?: LocaleOption[];
    translations?: TranslationInfo[];
    currentLocale?: string;
    collapsed?: boolean;
    onrequestexpand?: () => void;
    onselectlocale?: (locale: string) => void;
  } = $props();

  let activeTab = $state<LeftRailTab>("overview");

  let workspaceDescription = $derived(
    availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.description ?? "",
  );
  let workspaceFocus = $derived(
    availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.focus ?? "",
  );
  let visibleTabs = $derived.by(() => {
    const tabs: Array<{ id: LeftRailTab; label: string; icon: typeof PanelLeft }> = [
      { id: "overview", label: "Overview", icon: PanelLeft },
    ];
    if (editorOutline.length > 0) {
      tabs.push({ id: "outline", label: "Outline", icon: AlignLeft });
    }
    if (localizationActive) {
      tabs.push({ id: "locales", label: "Locales", icon: Languages });
    }
    return tabs;
  });

  function selectTab(tab: LeftRailTab) {
    activeTab = tab;
    if (collapsed) {
      onrequestexpand?.();
    }
  }

  $effect(() => {
    if (!visibleTabs.some((tab) => tab.id === activeTab)) {
      activeTab = visibleTabs[0]?.id ?? "overview";
    }
  });
</script>

<div class="flex min-h-[calc(100vh-15rem)] overflow-hidden rounded-xl border bg-card">
  <div class="flex w-14 shrink-0 flex-col items-center gap-2 border-r bg-muted/20 px-2 py-3">
    {#each visibleTabs as tab}
      {@const Icon = tab.icon}
      <Button
        variant={activeTab === tab.id ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label={tab.label}
        title={tab.label}
        onclick={() => selectTab(tab.id)}
      >
        <Icon class="size-4" />
      </Button>
    {/each}
  </div>

  {#if !collapsed}
    <div class="min-w-0 flex-1 overflow-y-auto p-4">
      {#if activeTab === "overview"}
        <div class="space-y-5">
          <section class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-sm font-semibold text-foreground">Workspace</h2>
              <Badge variant="outline">{workspacePreset}</Badge>
            </div>
            <p class="text-sm leading-6 text-muted-foreground">{workspaceDescription}</p>
            {#if workspaceFocus}
              <p class="text-xs text-muted-foreground">Focus: {workspaceFocus}</p>
            {/if}
          </section>

          <section class="space-y-2">
            <h2 class="text-sm font-semibold text-foreground">Document</h2>
            <p class="text-sm leading-6 text-foreground">{editorSummary || "Start drafting to build a live outline and field summary."}</p>
          </section>

          <section class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-sm font-semibold text-foreground">Current locale</h2>
              <Badge variant="outline">{currentLocaleLabel}</Badge>
            </div>
            {#if collectionLocalized}
              <p class="text-xs leading-5 text-muted-foreground">
                {localizationActive
                  ? "Localized fields follow the active locale while shared fields stay aligned with the base entry."
                  : "Localization is configured for this collection, but the editor is not currently in locale-switching mode."}
              </p>
            {/if}
          </section>

          <section class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-sm font-semibold text-foreground">Structure</h2>
              <Badge variant="secondary">{editorOutline.length}</Badge>
            </div>
            <p class="text-xs leading-5 text-muted-foreground">
              Use the outline to move quickly across long documents instead of scanning the full canvas.
            </p>
            {#if editorOutline.length > 0}
              <div class="space-y-1">
                {#each editorOutline.slice(0, 6) as heading}
                  <div
                    class="truncate text-sm text-foreground/90"
                    style={`padding-inline-start: ${Math.max(0, (heading.level - 1) * 0.75)}rem;`}
                  >
                    {heading.text}
                  </div>
                {/each}
              </div>
            {/if}
          </section>
        </div>
      {:else if activeTab === "outline"}
        <div class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-foreground">Outline</h2>
            <Badge variant="secondary">{editorOutline.length}</Badge>
          </div>
          {#if editorOutline.length > 0}
            <div class="space-y-1">
              {#each editorOutline as heading}
                <div
                  class="truncate rounded-md px-2 py-1.5 text-sm text-foreground hover:bg-muted/50"
                  style={`padding-inline-start: ${0.75 + Math.max(0, (heading.level - 1) * 0.75)}rem;`}
                >
                  {heading.text}
                </div>
              {/each}
            </div>
          {:else}
            <div class="rounded-md border border-dashed px-3 py-4 text-sm text-muted-foreground">
              Add headings in document fields to build a navigable outline.
            </div>
          {/if}
        </div>
      {:else if activeTab === "locales"}
        <div class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-foreground">Locales</h2>
            <Badge variant="secondary">{availableLocales.length}</Badge>
          </div>
          <div class="space-y-2">
            {#each availableLocales as locale}
              {@const translation = translations.find((item) => item.locale === locale.code)}
              <button
                class={`flex w-full items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition-colors hover:bg-muted/40 ${locale.code === currentLocale ? "border-primary bg-primary/5" : "border-border"}`}
                onclick={() => onselectlocale?.(locale.code)}
              >
                <span class="truncate">{locale.label}</span>
                <span class="ml-3 text-xs text-muted-foreground">
                  {locale.code === currentLocale ? "Current" : translation ? translation.status : "Missing"}
                </span>
              </button>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>
