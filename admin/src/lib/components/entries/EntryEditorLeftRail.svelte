<script lang="ts">
  import { tick } from "svelte";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { AlignLeft, CheckCircle2, Circle, FileText, Hash, Languages } from "@lucide/svelte";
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
    translationProgressLabel = "",
    currentLocale = "",
    defaultLocale = "",
    sourceLocale = "",
    collapsed = false,
    sheetMode = false,
    showInternalToolbar = true,
    activeTab: controlledActiveTab,
    onactivetabchange,
    onrequestexpand,
    onrequestnavigate,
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
    translationProgressLabel?: string;
    currentLocale?: string;
    defaultLocale?: string;
    sourceLocale?: string;
    collapsed?: boolean;
    sheetMode?: boolean;
    showInternalToolbar?: boolean;
    activeTab?: LeftRailTab;
    onactivetabchange?: (tab: LeftRailTab) => void;
    onrequestexpand?: () => void;
    onrequestnavigate?: () => void;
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
  let sectionNavigation = $derived(navigationItems.filter((item) => item.kind === "section"));
  let fieldNavigation = $derived(navigationItems.filter((item) => item.kind === "field"));
  let outlineCompletion = $derived.by(() => {
    const total = Math.max(editorOutline.length + fieldNavigation.length, 1);
    const visited = activeAnchor ? 1 : 0;
    return Math.max(0, Math.min(100, Math.round(((editorOutline.length + visited) / total) * 100)));
  });

  function selectTab(tab: LeftRailTab) {
    activeTab = tab;
    onactivetabchange?.(tab);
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

  function translationStatus(locale: string): "source" | "live" | "draft" | "missing" {
    if (locale === (sourceLocale || defaultLocale)) return "source";
    if (!collectionLocalized) return "source";
    const translation = translations.find((item) => item.locale === locale);
    if (translation?.status === "published" || translation?.status === "scheduled") return "live";
    if (translation) return "draft";
    return "missing";
  }

  function localeStatusVariant(status: string): "default" | "secondary" | "outline" {
    if (status === "source" || status === "live") return "default";
    if (status === "draft") return "secondary";
    return "outline";
  }

  function localeProgress(locale: string): number {
    const status = translationStatus(locale);
    if (status === "source" || status === "live") return 100;
    if (status === "draft") return 62;
    return 0;
  }

  function findHeadingElement(heading: OutlineHeading): Element | null {
    const fieldSection = heading.fieldName ? document.getElementById(`field-section-${heading.fieldName}`) : null;
    if (!heading.id) return fieldSection;
    const selector = `#${CSS.escape(heading.id)}`;
    return fieldSection?.querySelector(selector) ?? document.getElementById(heading.id) ?? fieldSection;
  }

  async function scrollToHeading(heading: OutlineHeading) {
    onrequestnavigate?.();
    await tick();
    const target = findHeadingElement(heading);
    target?.scrollIntoView({ block: "start", behavior: "smooth" });
    activeAnchor = headingKey(heading);
  }

  async function scrollToNavItem(item: NavigationItem) {
    onrequestnavigate?.();
    await tick();
    const target = document.getElementById(item.id);
    target?.scrollIntoView({ block: "start", behavior: "smooth" });
    activeAnchor = navKey(item);
  }

  $effect(() => {
    if (controlledActiveTab && controlledActiveTab !== activeTab) {
      activeTab = controlledActiveTab;
    }
  });

  $effect(() => {
    if (!visibleTabs.some((tab) => tab.id === activeTab)) {
      activeTab = visibleTabs[0]?.id ?? "outline";
      onactivetabchange?.(activeTab);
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

<div class={`flex min-w-0 w-full overflow-hidden bg-background ${sheetMode ? "min-h-0" : "min-h-[calc(100vh-11rem)] border-r"}`}>
  {#if showInternalToolbar}
    <div class="flex w-11 shrink-0 flex-col items-center gap-1.5 border-r bg-muted/20 px-1.5 py-3">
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
  {/if}

  {#if !collapsed}
    <div class="min-w-0 flex-1 overflow-y-auto">
      {#if activeTab === "outline"}
        <div class="flex flex-col">
          <div class="border-b px-3 py-3">
            <div class="flex items-start gap-3">
              <div class="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-semibold text-foreground">
                {outlineCompletion}%
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-3">
                  <h2 class="truncate text-sm font-semibold text-foreground">{editorSummary || "Entry outline"}</h2>
                  <Badge variant="outline" class="shrink-0">{fieldNavigation.length} fields</Badge>
                </div>
                <p class="mt-1 truncate text-xs text-muted-foreground">
                  {collectionLocalized && localizationActive ? currentLocaleLabel : "Structure and fields"}
                </p>
              </div>
            </div>
          </div>

          {#if sectionNavigation.length > 0}
            <div class="border-b px-2 py-2">
              {#each sectionNavigation as item}
                <button
                  type="button"
                  class={`flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs font-medium hover:bg-muted/50 ${activeAnchor === navKey(item) ? "bg-muted text-foreground" : "text-muted-foreground"}`}
                  aria-current={activeAnchor === navKey(item) ? "location" : undefined}
                  onclick={() => scrollToNavItem(item)}
                >
                  <FileText class="size-3.5 shrink-0" />
                  <span class="truncate">{item.label}</span>
                </button>
              {/each}
            </div>
          {/if}

          {#if fieldNavigation.length > 0}
            <div class="border-b px-2 py-2">
              <p class="px-2 pb-1.5 text-[11px] font-medium text-muted-foreground">Fields</p>
              {#each fieldNavigation as item}
                <button
                  type="button"
                  class={`flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs hover:bg-muted/50 ${activeAnchor === navKey(item) ? "bg-muted text-foreground" : "text-foreground/85"}`}
                  aria-current={activeAnchor === navKey(item) ? "location" : undefined}
                  onclick={() => scrollToNavItem(item)}
                >
                  {#if activeAnchor === navKey(item)}
                    <CheckCircle2 class="size-3.5 shrink-0 text-foreground" />
                  {:else}
                    <Circle class="size-3.5 shrink-0 text-muted-foreground" />
                  {/if}
                  <span class="truncate">{item.label}</span>
                </button>
              {/each}
            </div>
          {/if}

          {#if editorOutline.length > 0}
            <div class="px-2 py-2">
              <p class="px-2 pb-1.5 text-[11px] font-medium text-muted-foreground">Document</p>
              {#each outlineGroups as group}
                <div class="mb-2">
                  {#if group.label}
                    <p class="truncate px-2 py-1 text-[11px] text-muted-foreground">{group.label}</p>
                  {/if}
                  {#each group.headings as heading}
                    <button
                      type="button"
                      class={`flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs hover:bg-muted/50 ${activeAnchor === headingKey(heading) ? "bg-muted text-foreground" : "text-foreground/85"}`}
                      style={`padding-inline-start: ${0.5 + Math.max(0, (heading.level - 1) * 0.65)}rem;`}
                      aria-current={activeAnchor === headingKey(heading) ? "location" : undefined}
                      onclick={() => scrollToHeading(heading)}
                    >
                      <Hash class="size-3 shrink-0 text-muted-foreground" />
                      <span class="truncate">{heading.text}</span>
                    </button>
                  {/each}
                </div>
              {/each}
            </div>
          {/if}

          {#if editorOutline.length === 0 && navigationItems.length === 0}
            <p class="m-3 rounded-md border border-dashed px-3 py-4 text-sm text-muted-foreground">
              No headings or sections available.
            </p>
          {/if}
        </div>
      {:else if activeTab === "locales"}
        <div class="flex flex-col">
          <div class="border-b px-3 py-3">
            <div class="flex items-center justify-between gap-3">
              <h2 class="flex items-center gap-2 text-sm font-semibold text-foreground">
                <Languages class="size-4" />
                Locales
              </h2>
              <Badge variant="secondary">{availableLocales.length}</Badge>
            </div>
            {#if translationProgressLabel}
              <p class="mt-1 text-xs text-muted-foreground">{translationProgressLabel}</p>
            {/if}
          </div>
          <div class="px-2 pb-3">
            {#each availableLocales as locale}
              {@const status = translationStatus(locale.code)}
              {@const progress = localeProgress(locale.code)}
              <button
                class={`mb-1 grid w-full grid-cols-[minmax(0,1fr)_auto] items-start gap-x-3 rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-muted/40 ${locale.code === currentLocale ? "bg-muted text-foreground" : "text-foreground/85"}`}
                onclick={() => onselectlocale?.(locale.code)}
              >
                <span class="min-w-0">
                  <span class="block truncate font-medium">{locale.label}</span>
                  <span class="block font-mono text-[10px] text-muted-foreground">{locale.code}</span>
                  <span class="mt-2 block h-1 overflow-hidden rounded-full bg-muted">
                    <span class="block h-full bg-primary" style={`width: ${progress}%;`}></span>
                  </span>
                  <span class="mt-1 block font-mono text-[10px] text-muted-foreground">{progress}%</span>
                </span>
                <Badge variant={localeStatusVariant(status)} class="shrink-0 text-[10px]">
                  {status}
                </Badge>
              </button>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>
