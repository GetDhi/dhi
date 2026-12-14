<script lang="ts">
  import { tick } from "svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import {
    Activity,
    AlignLeft,
    Check,
    FileDiff,
    FileText,
    GitBranch,
    GitMerge,
    GitPullRequest,
    History,
    Languages,
    Loader2,
    MessageSquare,
    RotateCcw,
    Send,
    Settings2,
    ShieldAlert,
    XCircle,
  } from "@lucide/svelte";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Sheet from "$lib/components/ui/sheet";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import EntryEditorAlerts from "$lib/components/entries/EntryEditorAlerts.svelte";
  import EntryEditorCanvas from "$lib/components/entries/EntryEditorCanvas.svelte";
  import EntryEditorField from "$lib/components/entries/EntryEditorField.svelte";
  import EntryEditorGovernanceRail from "$lib/components/entries/EntryEditorGovernanceRail.svelte";
  import EntryEditorLeftRail from "$lib/components/entries/EntryEditorLeftRail.svelte";
  import EntryEditorLocalizationRail from "$lib/components/entries/EntryEditorLocalizationRail.svelte";
  import EntryEditorLocalizationScreen from "$lib/components/entries/EntryEditorLocalizationScreen.svelte";
  import EntryEditorShellHeader from "$lib/components/entries/EntryEditorShellHeader.svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import { buildEntryEditorLayoutModel } from "$lib/components/entries/entry-editor-layout-utils";
  type RightPanelId = "workflow" | "details" | "comments" | "versions" | "localization";
  type WorkspaceSurface = "entry" | "localization";
  type LeftPanelId = "outline" | "locales";
  const RIGHT_PANELS: Array<{
    id: RightPanelId;
    label: string;
    description: string;
    ariaLabel: string;
  }> = [
    {
      id: "workflow",
      label: "Workflow",
      description: "Publishing lifecycle, readiness, and schedule.",
      ariaLabel: "Workflow",
    },
    {
      id: "details",
      label: "Details",
      description: "Entry identity, metadata, and schema-side fields.",
      ariaLabel: "Entry details",
    },
    {
      id: "comments",
      label: "Comments",
      description: "Public comment policy for this entry.",
      ariaLabel: "Comment settings",
    },
    {
      id: "versions",
      label: "History",
      description: "Timeline, compare, and restore.",
      ariaLabel: "Version history",
    },
    {
      id: "localization",
      label: "Localization",
      description: "Translate, compare, and track locale readiness.",
      ariaLabel: "Localization workspace",
    },
  ];
  const COMMENT_MODE_OPTIONS = [
    { value: "inherit", label: "Use site default" },
    { value: "open", label: "Open" },
    { value: "closed", label: "Closed" },
    { value: "disabled", label: "Disabled" },
  ];
  const CANVAS_RULER_MIN_CONTENT_REM = 16;
  const RULER_MARKS = Array.from({ length: 8 }, (_, index) => index + 1);
  const RULER_SUBDIVISIONS_PER_MARK = 4;
  let props = $props();
  let shellWidth = $state(0);
  $effect(() => props.onwidthchange?.(shellWidth));
  let activeLeftPanel = $state<LeftPanelId>("outline");
  let leftRailIntent = $state<"auto" | "manual">("auto");
  let headerChrome: HTMLElement | null = $state(null);
  let headerHeight = $state(76);
  let canvasRulerElement: HTMLDivElement | null = $state(null);
  let canvasLeftInsetRem = $state(0);
  let canvasRightInsetRem = $state(0);
  let canvasWidthClass = $derived(props.canvasWidthClass ?? "w-full max-w-none");
  let workspaceSurface = $derived.by((): WorkspaceSurface => {
    const surface = props.workspaceSurface as WorkspaceSurface | undefined;
    if (surface === "localization") return surface;
    return "entry";
  });
  let fullWorkspacePanel = $derived(workspaceSurface === "localization");
  $effect(() => {
    if (fullWorkspacePanel) void tick().then(() => window.scrollTo(0, 0));
  });
  let visibleRightPanels = $derived.by(() =>
    RIGHT_PANELS.filter((panel) => {
      if (panel.id === "versions") return !props.isNew && Boolean(props.entry?.id ?? props.entryId);
      if (panel.id === "localization") return props.localizationActive;
      return true;
    }),
  );
  let activeRightPanel = $derived.by((): RightPanelId => {
    const panel = props.activeRightPanel as RightPanelId | undefined;
    return visibleRightPanels.some((item) => item.id === panel)
      ? panel!
      : (visibleRightPanels[0]?.id ?? "details");
  });
  let rightPanel = $derived(
    RIGHT_PANELS.find((item) => item.id === activeRightPanel) ?? RIGHT_PANELS[1],
  );
  let visibleLeftPanels = $derived.by(
    (): Array<{
      id: LeftPanelId;
      label: string;
      ariaLabel: string;
    }> => {
      if (workspaceSurface === "localization") {
        return [{ id: "locales", label: "Locales", ariaLabel: "Locale list" }];
      }
      const panels: Array<{
        id: LeftPanelId;
        label: string;
        ariaLabel: string;
      }> = [{ id: "outline", label: "Outline", ariaLabel: "Entry outline" }];
      if (props.localizationActive) {
        panels.push({ id: "locales", label: "Locales", ariaLabel: "Locale list" });
      }
      return panels;
    },
  );
  let rightRailWidth = $derived.by(() => {
    if (activeRightPanel === "versions" || activeRightPanel === "localization") return "24rem";
    return "22rem";
  });
  let desktopGridStyle = $derived.by(() => {
    if (props.compactMode) {
      return "";
    }
    const columns: string[] = [];
    columns.push("3rem");
    if (props.leftRailOpen) {
      columns.push("18rem");
    }
    columns.push("minmax(0,1fr)");
    if (props.rightRailOpen) {
      columns.push(rightRailWidth);
    }
    columns.push("3rem");
    return `grid-template-columns: ${columns.join(" ")};`;
  });
  let rightPanelTitle = $derived(rightPanel.label);
  let rightPanelDescription = $derived(rightPanel.description);
  let layoutModel = $derived(
    buildEntryEditorLayoutModel({
      fields: props.visibleFields ?? [],
      layout: props.editorLayout ?? null,
    }),
  );
  let navigationItems = $derived.by(() => {
    const showSectionRows = layoutModel.mainSections.length > 1;
    return layoutModel.mainSections.flatMap((section) => {
      const items: Array<{
        id: string;
        label: string;
        kind: "section" | "field";
        fieldName?: string;
      }> = [];
      if (showSectionRows) {
        items.push({
          id: `editor-section-${section.id}`,
          label: section.label || "Content",
          kind: "section",
        });
      }
      for (const item of section.fields) {
        items.push({
          id: `field-section-${item.field.name}`,
          label: item.field.label || item.field.name,
          kind: "field",
          fieldName: item.field.name,
        });
      }
      return items;
    });
  });
  let railFieldProps = $derived({
    formData: props.formData,
    extensionNodeTypes: props.extensionNodeTypes,
    localizationActive: props.localizationActive,
    collectionLocalized: props.collectionLocalized,
    currentLocale: props.currentLocale,
    getLocaleLabel: props.getLocaleLabel,
    compareFocusedField: props.compareFocusedField,
    highlightedField: props.highlightedField,
    canUseSourceMode: props.canUseSourceMode,
    documentEditingMode: props.documentEditingMode,
    onsetdocumenteditingmode: props.onsetdocumenteditingmode,
    sourceErrors: props.sourceErrors,
    fieldReadOnly: props.fieldReadOnly,
    fieldScopeVariant: props.fieldScopeVariant,
    fieldScopeLabel: props.fieldScopeLabel,
    fieldAccessLabel: props.fieldAccessLabel,
    fieldAccessVariant: props.fieldAccessVariant,
    fieldInputDirection: props.fieldInputDirection,
    setField: props.setField,
    isDocumentField: props.isDocumentField,
    sourceDraftReadyToCommit: props.sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery: props.sourceDraftNeedsRecovery,
    sourceDraftDirty: props.sourceDraftDirty,
    commitSourceDraft: props.commitSourceDraft,
    resetSourceDraftToLive: props.resetSourceDraftToLive,
    sourceDraftValue: props.sourceDraftValue,
    updateSourceDraft: props.updateSourceDraft,
    setDocumentField: props.setDocumentField,
    syncSourceDraft: props.syncSourceDraft,
    editorAllowedNodes: props.editorAllowedNodes,
    documentFieldHtml: props.documentFieldHtml,
    fieldJsonValue: props.fieldJsonValue,
    relationValues: props.relationValues,
    relationDisplayItems: props.relationDisplayItems,
    relationAllowsMultiple: props.relationAllowsMultiple,
    assetDisplayItem: props.assetDisplayItem,
    assetDisplayLoading: props.assetDisplayLoading,
    openRelationPicker: props.openRelationPicker,
    openAssetPicker: props.openAssetPicker,
    customFieldInputKind: props.customFieldInputKind,
    customFieldPlaceholder: props.customFieldPlaceholder,
    customFieldNumberLimit: props.customFieldNumberLimit,
    customFieldConfigFields: props.customFieldConfigFields,
  });
  $effect(() => {
    if (!visibleLeftPanels.some((panel) => panel.id === activeLeftPanel)) {
      activeLeftPanel = visibleLeftPanels[0]?.id ?? "outline";
    }
  });
  $effect(() => {
    if (props.workspacePreset === "fullscreen" && !props.leftRailOpen && !props.rightRailOpen) {
      leftRailIntent = "auto";
    }
  });
  $effect(() => {
    const element = headerChrome;
    if (!element || typeof ResizeObserver === "undefined") return;
    const updateHeaderHeight = () => {
      headerHeight = Math.ceil(element.getBoundingClientRect().height);
    };
    updateHeaderHeight();
    const observer = new ResizeObserver(updateHeaderHeight);
    observer.observe(element);
    return () => observer.disconnect();
  });
  let currentCommentModeLabel = $derived(
    COMMENT_MODE_OPTIONS.find((option) => option.value === (props.commentMode ?? "inherit"))
      ?.label ?? "Use site default",
  );
  let collectionDisplayLabel = $derived(
    props.collectionLabel ?? props.collectionName ?? "Collection",
  );
  let entryIdentifier = $derived(props.entry?.id ?? props.entryId ?? "");
  let entrySlug = $derived(
    String(props.entry?.slug ?? props.previewSlug ?? props.formData?.slug ?? ""),
  );
  let entryLocaleLabel = $derived(
    props.currentLocaleLabel ?? props.currentLocale ?? props.defaultLocale ?? "Not set",
  );

  function selectRightPanel(panel: RightPanelId) {
    if (props.rightRailOpen && activeRightPanel === panel) {
      props.onsetrightrailopen?.(false);
      if (leftRailIntent === "auto") {
        props.onsetleftrailopen?.(false);
      }
      return;
    }
    props.onselectrightpanel?.(panel);
    if (panel === "localization") {
      props.onsetworkspacesurface?.("localization");
      activeLeftPanel = "locales";
      if (leftRailIntent === "auto") props.onsetleftrailopen?.(true);
    } else {
      props.onsetworkspacesurface?.("entry");
      if (leftRailIntent === "auto") props.onsetleftrailopen?.(false);
    }
    props.onsetrightrailopen?.(true);
  }
  function selectLeftPanel(panel: LeftPanelId) {
    leftRailIntent = "manual";
    if (props.leftRailOpen && activeLeftPanel === panel) {
      props.onsetleftrailopen?.(false);
      return;
    }
    activeLeftPanel = panel;
    props.onsetleftrailopen?.(true);
  }
  function rootFontSizePx(): number {
    if (typeof window === "undefined") return 16;
    const parsed = Number.parseFloat(window.getComputedStyle(document.documentElement).fontSize);
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 16;
  }
  function canvasRulerWidthRem(): number {
    if (!canvasRulerElement) return CANVAS_RULER_MIN_CONTENT_REM;
    return canvasRulerElement.getBoundingClientRect().width / rootFontSizePx();
  }
  function canvasRulerSnapStepRem(): number {
    return canvasRulerWidthRem() / (RULER_MARKS.length * RULER_SUBDIVISIONS_PER_MARK);
  }
  function maxCanvasInset(kind: "left" | "right"): number {
    const otherInset = kind === "left" ? canvasRightInsetRem : canvasLeftInsetRem;
    return Math.max(0, canvasRulerWidthRem() - otherInset - CANVAS_RULER_MIN_CONTENT_REM);
  }
  function clampCanvasInset(kind: "left" | "right", value: number): number {
    return Math.min(maxCanvasInset(kind), Math.max(0, value));
  }
  function quantizeCanvasInset(kind: "left" | "right", value: number): number {
    const step = canvasRulerSnapStepRem();
    if (step <= 0) return clampCanvasInset(kind, value);
    return clampCanvasInset(kind, Math.round(clampCanvasInset(kind, value) / step) * step);
  }
  function setCanvasInsetFromPointer(kind: "left" | "right", clientX: number) {
    if (!canvasRulerElement) return;
    const rect = canvasRulerElement.getBoundingClientRect();
    if (rect.width <= 0) return;
    const distanceFromLeft = Math.min(rect.width, Math.max(0, clientX - rect.left));
    const distanceFromRight = Math.min(rect.width, Math.max(0, rect.right - clientX));
    const fontSize = rootFontSizePx();
    if (kind === "left") {
      canvasLeftInsetRem = quantizeCanvasInset("left", distanceFromLeft / fontSize);
    } else {
      canvasRightInsetRem = quantizeCanvasInset("right", distanceFromRight / fontSize);
    }
  }
  function startCanvasInsetDrag(kind: "left" | "right", event: PointerEvent) {
    event.preventDefault();
    setCanvasInsetFromPointer(kind, event.clientX);
    const pointerId = event.pointerId;
    const target = event.currentTarget as HTMLElement;
    target.setPointerCapture?.(pointerId);
    const move = (moveEvent: PointerEvent) => {
      setCanvasInsetFromPointer(kind, moveEvent.clientX);
    };
    const stop = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", stop);
      window.removeEventListener("pointercancel", stop);
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", stop);
    window.addEventListener("pointercancel", stop);
  }
  function nudgeCanvasInset(kind: "left" | "right", delta: number) {
    if (kind === "left") {
      canvasLeftInsetRem = quantizeCanvasInset("left", canvasLeftInsetRem + delta);
    } else {
      canvasRightInsetRem = quantizeCanvasInset("right", canvasRightInsetRem + delta);
    }
  }
  function handleCanvasMarkerKeydown(kind: "left" | "right", event: KeyboardEvent) {
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      nudgeCanvasInset(
        kind,
        kind === "left" ? -canvasRulerSnapStepRem() : canvasRulerSnapStepRem(),
      );
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      nudgeCanvasInset(
        kind,
        kind === "left" ? canvasRulerSnapStepRem() : -canvasRulerSnapStepRem(),
      );
    } else if (event.key === "Home") {
      event.preventDefault();
      if (kind === "left") canvasLeftInsetRem = 0;
      else canvasRightInsetRem = 0;
    } else if (event.key === "End") {
      event.preventDefault();
      if (kind === "left") canvasLeftInsetRem = maxCanvasInset("left");
      else canvasRightInsetRem = maxCanvasInset("right");
    }
  }
  function formatDateTime(value: string | null | undefined): string {
    return regionalFormatDateTime(value);
  }
  function dateSortValue(value: string | null | undefined): number {
    if (!value) return 0;
    const parsed = new Date(value).getTime();
    return Number.isFinite(parsed) ? parsed : 0;
  }
  function dockBadge(panel: RightPanelId): string {
    if (panel === "workflow") {
      if (!props.publishReadyForLive && props.publishGateMessage) return "!";
      if (props.entry?.scheduled_at || props.scheduledAt) return "S";
      return "";
    }
    if (panel === "comments") {
      const mode = props.commentMode ?? "inherit";
      if (mode === "inherit") return "";
      if (mode === "disabled") return "Off";
      return mode === "open" ? "On" : "Closed";
    }

    if (panel === "versions") {
      const version = props.entry?.current_version ?? 0;
      return version > 0 ? `v${version}` : "";
    }
    if (panel === "localization") {
      if (!props.localizationActive) return "";
      const missing = props.localizationRailProps?.missingLocales;
      return Array.isArray(missing) && missing.length > 0 ? String(missing.length) : "";
    }

    return "";
  }
  function dockTooltip(panel: (typeof RIGHT_PANELS)[number]): string {
    const badge = dockBadge(panel.id);
    if (!badge) return panel.label;
    if (panel.id === "workflow" && badge === "!") return "Workflow needs attention";

    return `${panel.label}: ${badge}`;
  }
</script>

{#snippet LeftDock(compact = false)}
  <aside
    aria-label="Editor navigation dock"
    class={compact ? "bg-background" : "sticky border-r bg-background"}
    style={compact
      ? undefined
      : "top: var(--entry-editor-rail-top); max-height: var(--entry-editor-rail-max);"}
  >
    <div
      class={compact
        ? "flex items-center gap-1 overflow-x-auto px-3 py-2"
        : "flex flex-col items-center gap-1 px-1 py-2"}
    >
      {#each visibleLeftPanels as item}
        <Tooltip.Root disabled={compact}>
          <Tooltip.Trigger>
            {#snippet child({ props: triggerProps })}
              <Button
                {...triggerProps}
                variant={props.leftRailOpen && activeLeftPanel === item.id ? "secondary" : "ghost"}
                size="icon-sm"
                class={`relative ${compact ? "shrink-0" : "w-full"}`}
                aria-label={item.ariaLabel}
                title={item.label}
                onclick={() => selectLeftPanel(item.id)}
              >
                {#if item.id === "outline"}
                  <AlignLeft class="size-4" />
                {:else if item.id === "locales"}
                  <Languages class="size-4" />
                {:else}
                  <GitPullRequest class="size-4" />
                {/if}
              </Button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side={compact ? "bottom" : "right"}>{item.label}</Tooltip.Content>
        </Tooltip.Root>
      {/each}
    </div>
  </aside>
{/snippet}

{#snippet LeftRailContent(compact = false)}
  <aside
    id="entry-editor-left-rail"
    aria-label="Entry navigation rail"
    class={compact ? "min-w-0 w-full" : "sticky min-w-0 overflow-y-auto"}
    style={compact
      ? undefined
      : "top: var(--entry-editor-rail-top); max-height: var(--entry-editor-rail-max);"}
  >
    {#if activeLeftPanel === "locales"}
      <EntryEditorLeftRail
        editorSummary={props.editorSummary}
        currentLocaleLabel={props.currentLocaleLabel}
        collectionLocalized={props.collectionLocalized}
        localizationActive={props.localizationActive}
        editorOutline={props.editorOutline}
        {navigationItems}
        availableLocales={props.availableLocales}
        translations={props.translations}
        translationProgressLabel={props.localizationRailProps?.translationProgressLabel ?? ""}
        currentLocale={props.currentLocale}
        defaultLocale={props.defaultLocale}
        sourceLocale={props.sourceLocale}
        collapsed={false}
        sheetMode={compact}
        showInternalToolbar={compact}
        activeTab="locales"
        onactivetabchange={(tab) => (activeLeftPanel = tab === "locales" ? "locales" : "outline")}
        onrequestexpand={props.onshowleftrail}
        onrequestnavigate={compact ? () => props.onsetleftrailopen?.(false) : undefined}
        onselectlocale={props.onselectleftlocale}
      />
    {:else}
      <EntryEditorLeftRail
        editorSummary={props.editorSummary}
        currentLocaleLabel={props.currentLocaleLabel}
        collectionLocalized={props.collectionLocalized}
        localizationActive={props.localizationActive}
        editorOutline={props.editorOutline}
        {navigationItems}
        availableLocales={props.availableLocales}
        translations={props.translations}
        translationProgressLabel={props.localizationRailProps?.translationProgressLabel ?? ""}
        currentLocale={props.currentLocale}
        defaultLocale={props.defaultLocale}
        sourceLocale={props.sourceLocale}
        collapsed={false}
        sheetMode={compact}
        showInternalToolbar={compact}
        activeTab="outline"
        onactivetabchange={(tab) => (activeLeftPanel = tab === "locales" ? "locales" : "outline")}
        onrequestexpand={props.onshowleftrail}
        onrequestnavigate={compact ? () => props.onsetleftrailopen?.(false) : undefined}
        onselectlocale={props.onselectleftlocale}
      />
    {/if}
  </aside>
{/snippet}

{#snippet RightDock(compact = false)}
  <aside
    aria-label="Editor utility dock"
    class={compact ? "bg-background" : "sticky border-l bg-background"}
    style={compact
      ? undefined
      : "top: var(--entry-editor-rail-top); max-height: var(--entry-editor-rail-max);"}
  >
    <div
      class={compact
        ? "flex items-center gap-1 overflow-x-auto px-3 py-2"
        : "flex flex-col items-center gap-1 px-1 py-2"}
    >
      {#each visibleRightPanels as item}
        <Tooltip.Root disabled={compact}>
          <Tooltip.Trigger>
            {#snippet child({ props: triggerProps })}
              <Button
                {...triggerProps}
                variant={props.rightRailOpen && activeRightPanel === item.id
                  ? "secondary"
                  : "ghost"}
                size="icon-sm"
                class={`relative ${compact ? "shrink-0" : "w-full"}`}
                aria-label={item.ariaLabel}
                title={dockTooltip(item)}
                onclick={() => selectRightPanel(item.id)}
              >
                {#if item.id === "workflow"}
                  <Settings2 class="size-4" />
                {:else if item.id === "details"}
                  <FileText class="size-4" />
                {:else if item.id === "comments"}
                  <MessageSquare class="size-4" />
                {:else if item.id === "versions"}
                  <History class="size-4" />
                {:else if item.id === "localization"}
                  <Languages class="size-4" />
                {:else}
                  <Activity class="size-4" />
                {/if}
                {#if dockBadge(item.id)}
                  <span
                    class="absolute -right-0.5 -top-0.5 min-w-3.5 rounded-sm border bg-background px-0.5 text-[9px] font-medium leading-3 text-foreground"
                  >
                    {dockBadge(item.id)}
                  </span>
                {/if}
              </Button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side={compact ? "bottom" : "left"}>{dockTooltip(item)}</Tooltip.Content>
        </Tooltip.Root>
      {/each}
    </div>
  </aside>
{/snippet}

{#snippet DetailsPanel()}
  <div class="space-y-5">
    <section class="space-y-3 border-b pb-5">
      <div>
        <h3 class="text-sm font-semibold text-foreground">Entry</h3>
        <p class="mt-1 text-xs leading-5 text-muted-foreground">
          Identity and source metadata for this entry.
        </p>
      </div>
      <div class="divide-y rounded-md border text-xs">
        <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Collection</span>
          <span class="truncate text-right font-medium text-foreground">
            {collectionDisplayLabel}
          </span>
        </div>
        {#if entryIdentifier}
          <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
            <span class="text-muted-foreground">Entry ID</span>
            <code class="truncate text-right font-mono text-[11px] text-foreground">
              {entryIdentifier}
            </code>
          </div>
        {/if}
        <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Slug</span>
          <code class="truncate text-right font-mono text-[11px] text-foreground">
            {entrySlug || "Not set"}
          </code>
        </div>
        <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Locale</span>
          <span class="truncate text-right font-medium text-foreground">{entryLocaleLabel}</span>
        </div>
      </div>
    </section>

    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Record</h3>
      <div class="divide-y rounded-md border text-xs">
        <div class="flex items-center justify-between gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Current version</span>
          <span class="font-medium text-foreground">v{props.entry?.current_version ?? 0}</span>
        </div>
        <div class="grid grid-cols-[5rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Created</span>
          <span class="text-right text-foreground">{formatDateTime(props.entry?.created_at)}</span>
        </div>
        <div class="grid grid-cols-[5rem_minmax(0,1fr)] gap-3 px-3 py-2.5">
          <span class="text-muted-foreground">Updated</span>
          <span class="text-right text-foreground">{formatDateTime(props.entry?.updated_at)}</span>
        </div>
      </div>
    </section>

    {#if layoutModel.railSections.length > 0}
      {#each layoutModel.railSections as section}
        <section class="space-y-3 border-b pb-5 last:border-b-0 last:pb-0">
          <div>
            <h3 class="text-sm font-semibold text-foreground">{section.label || "Metadata"}</h3>
            <p class="mt-1 text-xs leading-5 text-muted-foreground">
              Fields assigned to the entry details rail.
            </p>
          </div>
          <div class="space-y-4">
            {#each section.fields as item}
              <EntryEditorField field={item.field} zone="rail" width="full" {...railFieldProps} />
            {/each}
          </div>
        </section>
      {/each}
    {:else}
      <section
        class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground"
      >
        No schema fields are assigned to the details rail for this collection.
      </section>
    {/if}
  </div>
{/snippet}

{#snippet CommentsPanel()}
  <div class="space-y-5">
    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Public comments</h3>
      <div class="grid grid-cols-[7rem_minmax(0,1fr)] gap-2 border-b pb-3 text-xs">
        <span class="text-muted-foreground">Current policy</span>
        <span class="font-medium text-foreground">{currentCommentModeLabel}</span>
        <span class="text-muted-foreground">Applies to</span>
        <span class="text-foreground">Public entry comments</span>
      </div>
      <Select.Root
        type="single"
        value={props.commentMode ?? "inherit"}
        onValueChange={(value) => {
          if (value) props.onsetcommentmode?.(value);
        }}
      >
        <Select.Trigger class="w-full" disabled={!props.canEditCurrentEntry}>
          {currentCommentModeLabel}
        </Select.Trigger>
        <Select.Content>
          {#each COMMENT_MODE_OPTIONS as option}
            <Select.Item value={option.value}>{option.label}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      {#if !props.canEditCurrentEntry}
        <p class="text-xs leading-5 text-muted-foreground">
          Your role can view this setting but cannot change it.
        </p>
      {/if}
    </section>
  </div>
{/snippet}

{#snippet VersionsPanel()}
  {#if props.isNew || !(props.entry?.id ?? props.entryId)}
    <div
      class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground"
    >
      Version history starts after the entry is saved.
    </div>
  {:else}
    <VersionHistory
      collectionName={props.collectionName}
      entryId={props.entry?.id ?? props.entryId}
      currentVersion={props.entry?.current_version ?? 0}
      currentSnapshot={props.currentSnapshot}
      versioningMode={props.versioningMode}
      fields={props.versionFields ?? []}
      customNodes={props.extensionNodeTypes ?? []}
      embedded
      defaultOpen
      onrestored={props.onrestored}
    />
  {/if}
{/snippet}

{#snippet RightPanelBody()}
  {#if activeRightPanel === "workflow"}
    <EntryEditorGovernanceRail
      status={props.status}
      liveState={props.liveState}
      entry={props.entry}
      isNew={props.isNew}
      availableStatuses={props.availableStatuses}
      canEditCurrentEntry={props.canEditCurrentEntry}
      publishReadyForLive={props.publishReadyForLive}
      publishGateMessage={props.publishGateMessage}
      onchangestatus={props.onchangestatus}
      schedulerStatusLoading={props.schedulerStatusLoading}
      runtimeStatus={props.runtimeStatus}
      scheduledAt={props.scheduledAt}
      onupdatescheduledat={props.onupdatescheduledat}
      onhandleschedule={props.onhandleschedule}
      localizationRailProps={props.localizationRailProps}
    />
  {:else if activeRightPanel === "details"}
    {@render DetailsPanel()}
  {:else if activeRightPanel === "comments"}
    {@render CommentsPanel()}
  {:else if activeRightPanel === "versions"}
    {@render VersionsPanel()}
  {:else if activeRightPanel === "localization"}
    <EntryEditorLocalizationRail
      {...props.localizationRailProps ?? {}}
      sourceLocale={props.sourceLocale}
      currentStatus={props.status}
    />
  {/if}
{/snippet}

{#snippet CanvasRuler()}
  <div class="mb-3 hidden min-w-0 border-b bg-background/95 pb-2 md:block">
    <div
      bind:this={canvasRulerElement}
      class="relative h-7 min-w-0 overflow-visible border-x bg-muted/20"
    >
      <div class="absolute inset-x-0 top-0 flex h-full">
        {#each RULER_MARKS as mark}
          <div class="relative flex-1 border-l border-border/70 first:border-l-0">
            <span class="absolute left-1 top-0.5 font-mono text-[10px] text-muted-foreground">
              {mark}
            </span>
            <span class="absolute bottom-0 left-1/2 h-2 border-l border-border"></span>
            <span class="absolute bottom-0 left-1/4 h-1.5 border-l border-border/80"></span>
            <span class="absolute bottom-0 left-3/4 h-1.5 border-l border-border/80"></span>
          </div>
        {/each}
      </div>
      <Tooltip.Root>
        <Tooltip.Trigger>
          {#snippet child({ props: triggerProps })}
            <button
              {...triggerProps}
              type="button"
              class="absolute top-0 z-10 h-5 w-5 -translate-x-1/2 cursor-ew-resize rounded-sm outline-none transition-[left] focus-visible:ring-2 focus-visible:ring-ring"
              style={`left: ${canvasLeftInsetRem}rem;`}
              aria-label="Left indent"
              aria-valuemin="0"
              aria-valuemax={maxCanvasInset("left")}
              aria-valuenow={canvasLeftInsetRem}
              role="slider"
              onpointerdown={(event) => startCanvasInsetDrag("left", event)}
              onkeydown={(event) => handleCanvasMarkerKeydown("left", event)}
            >
              <span
                class="absolute left-1/2 top-0 h-0 w-0 -translate-x-1/2 border-x-[5px] border-t-[9px] border-x-transparent border-t-primary"
              ></span>
              <span class="absolute left-1/2 top-[8px] h-3.5 border-l-2 border-primary"></span>
            </button>
          {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Content>Left indent</Tooltip.Content>
      </Tooltip.Root>
      <Tooltip.Root>
        <Tooltip.Trigger>
          {#snippet child({ props: triggerProps })}
            <button
              {...triggerProps}
              type="button"
              class="absolute top-0 z-10 h-5 w-5 translate-x-1/2 cursor-ew-resize rounded-sm outline-none transition-[right] focus-visible:ring-2 focus-visible:ring-ring"
              style={`right: ${canvasRightInsetRem}rem;`}
              aria-label="Right margin"
              aria-valuemin="0"
              aria-valuemax={maxCanvasInset("right")}
              aria-valuenow={canvasRightInsetRem}
              role="slider"
              onpointerdown={(event) => startCanvasInsetDrag("right", event)}
              onkeydown={(event) => handleCanvasMarkerKeydown("right", event)}
            >
              <span
                class="absolute left-1/2 top-0 h-0 w-0 -translate-x-1/2 border-x-[5px] border-t-[9px] border-x-transparent border-t-primary"
              ></span>
              <span class="absolute left-1/2 top-[8px] h-3.5 border-l-2 border-primary"></span>
            </button>
          {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Content>Right margin</Tooltip.Content>
      </Tooltip.Root>
    </div>
  </div>
{/snippet}

{#snippet MainWorkspace()}
  {#if workspaceSurface === "localization" && props.localizationActive}
    <EntryEditorLocalizationScreen
      collectionName={props.collectionName}
      entryId={props.entry?.id ?? props.entryId}
      entry={props.entry}
      visibleFields={props.visibleFields}
      formData={props.formData}
      currentLocale={props.currentLocale}
      defaultLocale={props.defaultLocale}
      sourceLocale={props.sourceLocale}
      compareLocale={props.comparisonLocale}
      availableLocales={props.availableLocales}
      translations={props.translations}
      missingLocales={props.localizationRailProps?.missingLocales ?? []}
      getLocaleLabel={props.getLocaleLabel}
      getTranslationStatus={props.getTranslationStatus}
      translationProgressLabel={props.localizationRailProps?.translationProgressLabel ?? ""}
      translationHealthMessage={props.localizationRailProps?.translationHealthMessage ?? ""}
      baseLocaleTranslation={props.localizationRailProps?.baseLocaleTranslation ?? null}
      loadingSideBySide={props.localizationRailProps?.loadingSideBySide ?? false}
      {railFieldProps}
      customNodes={props.extensionNodeTypes ?? []}
      onback={() => {
        props.onsetworkspacesurface?.("entry");
        if (props.compactMode) props.onsetrightrailopen?.(false);
      }}
      onselectlocale={props.onselectlocalizationlocale ?? props.onselectlocale}
      onpromptcreatetranslation={props.localizationRailProps?.onpromptcreatetranslation}
      onopendrafttranslation={props.localizationRailProps?.onopendrafttranslation}
      onopentranslationcompare={props.localizationRailProps?.onopentranslationcompare}
    />
  {:else}
    <EntryEditorCanvas
      visibleFields={props.visibleFields}
      totalSchemaFieldCount={props.totalSchemaFieldCount}
      editorLayout={props.editorLayout}
      formData={props.formData}
      extensionNodeTypes={props.extensionNodeTypes}
      localizationActive={props.localizationActive}
      collectionLocalized={props.collectionLocalized}
      currentLocale={props.currentLocale}
      getLocaleLabel={props.getLocaleLabel}
      compareFocusedField={props.compareFocusedField}
      highlightedField={props.highlightedField}
      canUseSourceMode={props.canUseSourceMode}
      documentEditingMode={props.documentEditingMode}
      onsetdocumenteditingmode={props.onsetdocumenteditingmode}
      sourceErrors={props.sourceErrors}
      fieldReadOnly={props.fieldReadOnly}
      fieldScopeVariant={props.fieldScopeVariant}
      fieldScopeLabel={props.fieldScopeLabel}
      fieldAccessLabel={props.fieldAccessLabel}
      fieldAccessVariant={props.fieldAccessVariant}
      fieldInputDirection={props.fieldInputDirection}
      setField={props.setField}
      isDocumentField={props.isDocumentField}
      sourceDraftReadyToCommit={props.sourceDraftReadyToCommit}
      sourceDraftNeedsRecovery={props.sourceDraftNeedsRecovery}
      sourceDraftDirty={props.sourceDraftDirty}
      commitSourceDraft={props.commitSourceDraft}
      resetSourceDraftToLive={props.resetSourceDraftToLive}
      sourceDraftValue={props.sourceDraftValue}
      updateSourceDraft={props.updateSourceDraft}
      setDocumentField={props.setDocumentField}
      syncSourceDraft={props.syncSourceDraft}
      editorAllowedNodes={props.editorAllowedNodes}
      documentFieldHtml={props.documentFieldHtml}
      fieldJsonValue={props.fieldJsonValue}
      relationValues={props.relationValues}
      relationDisplayItems={props.relationDisplayItems}
      relationAllowsMultiple={props.relationAllowsMultiple}
      assetDisplayItem={props.assetDisplayItem}
      assetDisplayLoading={props.assetDisplayLoading}
      openRelationPicker={props.openRelationPicker}
      openAssetPicker={props.openAssetPicker}
      customFieldInputKind={props.customFieldInputKind}
      customFieldPlaceholder={props.customFieldPlaceholder}
      customFieldNumberLimit={props.customFieldNumberLimit}
      customFieldConfigFields={props.customFieldConfigFields}
      onOpenSchemaBuilder={props.onOpenSchemaBuilder}
    />
  {/if}
{/snippet}

<div
  bind:clientWidth={shellWidth}
  class={`mx-auto flex min-w-0 w-full flex-col gap-3 px-0 pb-10 pt-0 ${props.shellContainerClass}`}
  style={`--admin-sticky-offset: var(--admin-shell-offset, 0px); --entry-editor-header-height: ${headerHeight}px; --entry-editor-after-header-gap: 0.75rem; --entry-editor-rail-top: calc(var(--admin-sticky-offset, 0.75rem) + var(--entry-editor-header-height) + var(--entry-editor-after-header-gap)); --entry-editor-rail-max: calc(100vh - var(--entry-editor-rail-top) - 0.75rem);`}
>
  {#if props.staleConflict}
    <section aria-label="Entry editor alerts">
      <EntryEditorAlerts staleConflict={props.staleConflict} onreload={props.onreload} />
    </section>
  {/if}

  <section
    bind:this={headerChrome}
    aria-label="Entry editor header"
    class="admin-shell-offset sticky z-30 bg-background"
  >
    <EntryEditorShellHeader
      collectionLabel={props.collectionLabel}
      collectionName={props.collectionName}
      liveState={props.liveState}
      status={props.status}
      loading={props.loading}
      isNew={props.isNew}
      entryTitle={props.entryTitle}
      currentLocaleLabel={props.currentLocaleLabel}
      localizationActive={props.localizationActive}
      availableLocales={props.availableLocales}
      currentLocale={props.currentLocale}
      defaultLocale={props.defaultLocale}
      sourceLocale={props.sourceLocale}
      getTranslationStatus={props.getTranslationStatus}
      onselectlocale={props.onselectlocale}
      hasDocumentFields={props.hasDocumentFields}
      workspacePreset={props.workspacePreset}
      onback={props.onback}
      ontogglefullscreen={props.ontogglefullscreen}
      readySourceCount={props.readySourceCount}
      invalidSourceCount={props.invalidSourceCount}
      driftedSourceCount={props.driftedSourceCount}
      oncommitreadysource={props.oncommitreadysource}
      onresetsource={props.onresetsource}
      canEditWorkspace={props.canEditWorkspace}
      hasUnsavedChanges={props.hasUnsavedChanges}
      showEntryActions={props.showEntryActions}
      duplicating={props.duplicating}
      canCreateEntries={props.canCreateEntries}
      canDeleteCurrentEntry={props.canDeleteCurrentEntry}
      onduplicate={props.onduplicate}
      onshowdelete={props.onshowdelete}
      saving={props.saving}
      saveDisabled={props.saveDisabled}
      saveLabel={props.saveLabel}
      onsave={props.onsave}
      showSaveAction={props.showSaveAction}
      showLocalizationCompare={props.localizationActive && !props.isNew}
      localizationCompareLoading={props.localizationRailProps?.loadingSideBySide}
      localizationCompareLabel={props.currentLocale === props.sourceLocale ? "Compare locale" : "Compare source"}
      oncomparelocalization={() => props.localizationRailProps?.onopentranslationcompare?.()}
      showLocalizationAdd={!props.isNew &&
        (props.localizationRailProps?.missingLocales?.length ?? 0) > 0}
      onaddlocalization={() =>
        props.localizationRailProps?.onpromptcreatetranslation?.(
          props.localizationRailProps?.missingLocales?.[0]?.code ?? "",
        )}
      {workspaceSurface}
      availableStatuses={props.availableStatuses}
      publishReadyForLive={props.publishReadyForLive}
      onchangestatus={props.onchangestatus}
      onopenschedule={async () => {
        props.onselectrightpanel?.("workflow");
        props.onsetrightrailopen?.(true);
        props.onsetworkspacesurface?.("entry");
        await tick();
        document.getElementById("publication-schedule")?.focus();
      }}
    />
  </section>

  {#if props.compactMode && !props.loading}
    <section
      aria-label="Editor rail docks"
      class="sticky z-20 flex items-center justify-between border-b bg-background"
      style="top: calc(var(--admin-shell-offset, 0px) + var(--entry-editor-header-height));"
    >
      {@render LeftDock(true)}
      {@render RightDock(true)}
    </section>
  {/if}

  {#if props.loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="grid items-start gap-0" style={desktopGridStyle}>
      {#if !props.compactMode}
        {@render LeftDock()}
        {#if props.leftRailOpen}
          {@render LeftRailContent()}
        {/if}
      {/if}

      <section
        id="entry-editor-main"
        aria-label="Entry editor canvas"
        class={`min-w-0 px-6 ${fullWorkspacePanel ? "w-full max-w-none" : canvasWidthClass}`}
        style={`--entry-editor-canvas-left-inset: ${canvasLeftInsetRem}rem; --entry-editor-canvas-right-inset: ${canvasRightInsetRem}rem;`}
      >
        {#if !fullWorkspacePanel}
          {@render CanvasRuler()}
        {/if}
        <div
          class="min-w-0 transition-[padding] duration-150"
          style="padding-left: var(--entry-editor-canvas-left-inset); padding-right: var(--entry-editor-canvas-right-inset);"
        >
          {@render MainWorkspace()}
        </div>
      </section>

      {#if !props.compactMode}
        {#if props.rightRailOpen}
          <aside
            id="entry-editor-right-rail"
            aria-label={rightPanelTitle}
            class="sticky min-w-0 overflow-y-auto overflow-x-hidden"
            style="top: var(--entry-editor-rail-top); max-height: var(--entry-editor-rail-max);"
          >
            <div class="min-h-full min-w-0 border-l bg-background px-4">
              <div class="mb-4 border-b pb-3">
                <h2 class="text-sm font-semibold text-foreground">{rightPanelTitle}</h2>
                <p class="mt-1 text-xs leading-5 text-muted-foreground">{rightPanelDescription}</p>
              </div>
              {@render RightPanelBody()}
            </div>
          </aside>
        {/if}
        {@render RightDock()}
      {/if}
    </div>

    {#if props.compactMode && props.leftRailOpen}
      <Sheet.Root
        open={props.leftRailOpen}
        onOpenChange={(open) => props.onsetleftrailopen?.(open)}
      >
        <Sheet.Content side="left" class="gap-0 overflow-hidden p-0 sm:max-w-md">
          <Sheet.Header class="shrink-0 border-b px-5 py-4 pr-14 text-left">
            <Sheet.Title>Navigation</Sheet.Title>
            <Sheet.Description>Outline, locales, and entry context.</Sheet.Description>
          </Sheet.Header>
          <div class="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain">
            {@render LeftRailContent(true)}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}

    {#if props.compactMode && props.rightRailOpen}
      <Sheet.Root
        open={props.rightRailOpen}
        onOpenChange={(open) => props.onsetrightrailopen?.(open)}
      >
        <Sheet.Content side="right" class="gap-0 overflow-hidden p-0 sm:max-w-lg">
          <Sheet.Header class="shrink-0 border-b px-5 py-4 pr-14 text-left">
            <Sheet.Title>{rightPanelTitle}</Sheet.Title>
            <Sheet.Description class="sr-only">{rightPanelDescription}</Sheet.Description>
          </Sheet.Header>
          <div class="shrink-0 border-b bg-background">
            {@render RightDock(true)}
          </div>
          <div class="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4">
            {@render RightPanelBody()}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}
  {/if}
</div>
