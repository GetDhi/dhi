<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { AlignLeft, Languages } from "@lucide/svelte";
  import type { TranslationInfo } from "$lib/api/content";

  type OutlineHeading = {
    id: string;
    level: number;
    text: string;
    fieldName?: string;
    fieldLabel?: string;
  };

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  type NavigationItem = {
    id: string;
    label: string;
    kind: "section" | "field";
    fieldName?: string;
  };

  type LeftRailTab = "outline" | "locales";

  let {
    editorSummary = "",
    currentLocaleLabel = "",
    collectionLocalized = false,
    localizationActive = false,
    editorOutline = [],
    navigationItems = [],
    availableLocales = [],
    translations = [],
    currentLocale = "",
    collapsed = false,
    sheetMode = false,
    onrequestexpand,
    onselectlocale,
  }: {
    editorSummary?: string;
    currentLocaleLabel?: string;
    collectionLocalized?: boolean;
    localizationActive?: boolean;
    editorOutline?: OutlineHeading[];
    navigationItems?: NavigationItem[];
    availableLocales?: LocaleOption[];
    translations?: TranslationInfo[];
    currentLocale?: string;
    collapsed?: boolean;
    sheetMode?: boolean;
    onrequestexpand?: () => void;
    onselectlocale?: (locale: string) => void;
  } = $props();

  let activeTab = $state<LeftRailTab>("outline");
  let activeAnchor = $state("");

  let visibleTabs = $derived.by(() => {
    const tabs: Array<{ id: LeftRailTab; label: string; icon: typeof AlignLeft }> = [];
    if (editorOutline.length > 0 || navigationItems.length > 0 || !localizationActive) {
      tabs.push({ id: "outline", label: "Outline", icon: AlignLeft });
    }
    if (localizationActive) {
      tabs.push({ id: "locales", label: "Locales", icon: Languages });
    }
    return tabs;
  });

  let outlineGroups = $derived.by(() => {
    const fieldNames = new Set(editorOutline.map((heading) => heading.fieldName).filter(Boolean));
    if (fieldNames.size < 2) {
      return [{ label: "", headings: editorOutline }];
    }
    const groups: Array<{ label: string; headings: OutlineHeading[] }> = [];
    for (const heading of editorOutline) {
      const label = heading.fieldLabel || heading.fieldName || "Document";
      const current = groups[groups.length - 1];
      if (current?.label === label) {
        current.headings.push(heading);
      } else {
        groups.push({ label, headings: [heading] });
      }
    }
    return groups;
  });

  function selectTab(tab: LeftRailTab) {
    activeTab = tab;
    if (collapsed) {
      onrequestexpand?.();
    }
  }

  function headingKey(heading: OutlineHeading) {
    return `heading:${heading.fieldName ?? ""}:${heading.id}`;
  }

  function navKey(item: NavigationItem) {
    return `nav:${item.id}`;
  }

  function findHeadingElement(heading: OutlineHeading): Element | null {
    const fieldSection = heading.fieldName ? document.getElementById(`field-section-${heading.fieldName}`) : null;
    if (!heading.id) return fieldSection;
    const selector = `#${CSS.escape(heading.id)}`;
    return fieldSection?.querySelector(selector) ?? document.getElementById(heading.id) ?? fieldSection;
  }

  function scrollToHeading(heading: OutlineHeading) {
    const target = findHeadingElement(heading);
    target?.scrollIntoView({ block: "start", behavior: "smooth" });
    activeAnchor = headingKey(heading);
  }

  function scrollToNavItem(item: NavigationItem) {
    const target = document.getElementById(item.id);
    target?.scrollIntoView({ block: "start", behavior: "smooth" });
    activeAnchor = navKey(item);
  }

  $effect(() => {
    if (!visibleTabs.some((tab) => tab.id === activeTab)) {
      activeTab = visibleTabs[0]?.id ?? "outline";
    }
  });

  $effect(() => {
    const targets = [
      ...editorOutline.map((heading) => ({
        key: headingKey(heading),
        element: findHeadingElement(heading),
      })),
      ...navigationItems.map((item) => ({
        key: navKey(item),
        element: document.getElementById(item.id),
      })),
    ].filter((item): item is { key: string; element: Element } => Boolean(item.element));

    if (targets.length === 0 || typeof IntersectionObserver === "undefined") return;

    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((entry) => entry.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
        const match = visible ? targets.find((item) => item.element === visible.target) : null;
        if (match) {
          activeAnchor = match.key;
        }
      },
      {
        rootMargin: "-20% 0px -70% 0px",
        threshold: [0, 1],
      },
    );

    for (const item of targets) {
      observer.observe(item.element);
    }

    return () => observer.disconnect();
  });
</script>

<div class={`flex overflow-hidden bg-background ${sheetMode ? "min-h-0" : "min-h-[calc(100vh-11rem)] border-r"}`}>
  <div class="flex w-12 shrink-0 flex-col items-center gap-2 border-r bg-muted/20 px-1.5 py-3">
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
      {#if activeTab === "outline"}
        <div class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-foreground">Outline</h2>
            <Badge variant="secondary">{editorOutline.length + navigationItems.length}</Badge>
          </div>

          {#if editorOutline.length > 0}
            <div class="space-y-3">
              {#each outlineGroups as group}
                <div class="space-y-1">
                  {#if group.label}
                    <p class="truncate px-2 text-xs font-medium text-muted-foreground">{group.label}</p>
                  {/if}
                  {#each group.headings as heading}
                    <button
                      type="button"
                      class={`block w-full truncate rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted/50 ${activeAnchor === headingKey(heading) ? "bg-muted text-foreground" : "text-foreground/85"}`}
                      style={`padding-inline-start: ${0.75 + Math.max(0, (heading.level - 1) * 0.75)}rem;`}
                      aria-current={activeAnchor === headingKey(heading) ? "location" : undefined}
                      onclick={() => scrollToHeading(heading)}
                    >
                      {heading.text}
                    </button>
                  {/each}
                </div>
              {/each}
            </div>
          {/if}

          {#if navigationItems.length > 0}
            <div class="space-y-1 border-t pt-3">
              {#each navigationItems as item}
                <button
                  type="button"
                  class={`block w-full truncate rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted/50 ${activeAnchor === navKey(item) ? "bg-muted text-foreground" : item.kind === "section" ? "font-medium text-foreground" : "text-foreground/85"}`}
                  style={`padding-inline-start: ${item.kind === "field" ? 1.25 : 0.5}rem;`}
                  aria-current={activeAnchor === navKey(item) ? "location" : undefined}
                  onclick={() => scrollToNavItem(item)}
                >
                  {item.label}
                </button>
              {/each}
            </div>
          {/if}

          {#if editorOutline.length === 0 && navigationItems.length === 0}
            <p class="rounded-md border border-dashed px-3 py-4 text-sm text-muted-foreground">
              No headings or sections available.
            </p>
          {/if}
        </div>
      {:else if activeTab === "locales"}
        <div class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-foreground">Locales</h2>
            <Badge variant="secondary">{availableLocales.length}</Badge>
          </div>
          {#if collectionLocalized}
            <div class="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
              <span class="text-sm text-muted-foreground">Current</span>
              <Badge variant="outline">{currentLocaleLabel}</Badge>
            </div>
          {/if}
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
