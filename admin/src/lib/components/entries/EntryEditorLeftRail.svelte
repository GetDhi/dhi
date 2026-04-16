<script lang="ts">
  import * as Card from "$lib/components/ui/card";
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
    onselectlocale?: (locale: string) => void;
  } = $props();

  let workspaceDescription = $derived(
    availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.description ?? "",
  );
  let workspaceFocus = $derived(
    availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.focus ?? "",
  );
</script>

<div class="flex min-h-0 flex-col gap-4">
  <Card.Root>
    <Card.Header>
      <Card.Title class="text-sm">Workspace</Card.Title>
      <Card.Description>{workspaceDescription}</Card.Description>
    </Card.Header>
    <Card.Content class="flex flex-col gap-3">
      <div class="rounded-lg border bg-muted/30 p-3">
        <p class="text-xs font-medium text-muted-foreground">Document summary</p>
        <p class="mt-2 text-sm leading-6">{editorSummary}</p>
      </div>
      {#if workspaceFocus}
        <div class="rounded-lg border bg-muted/20 p-3">
          <p class="text-xs font-medium text-muted-foreground">Preset focus</p>
          <p class="mt-2 text-sm font-medium">{workspaceFocus}</p>
        </div>
      {/if}
      <div class="rounded-lg border bg-muted/20 p-3">
        <p class="text-xs font-medium text-muted-foreground">Current locale</p>
        <p class="mt-2 text-sm font-medium">{currentLocaleLabel}</p>
        {#if collectionLocalized}
          <p class="mt-1 text-xs text-muted-foreground">
            {localizationActive
              ? "Localized fields follow the active locale."
              : "Localization is configured but not fully active for editing."}
          </p>
        {/if}
      </div>
    </Card.Content>
  </Card.Root>

  {#if editorOutline.length > 0}
    <Card.Root>
      <Card.Header>
        <Card.Title class="text-sm">Outline</Card.Title>
      </Card.Header>
      <Card.Content class="flex flex-col gap-2">
        {#each editorOutline as heading}
          <div
            class="rounded-md px-3 py-2 text-sm text-foreground/90"
            style={`padding-inline-start: ${Math.max(0.75, heading.level * 0.75)}rem;`}
          >
            {heading.text}
          </div>
        {/each}
      </Card.Content>
    </Card.Root>
  {/if}

  {#if localizationActive}
    <Card.Root>
      <Card.Header>
        <Card.Title class="text-sm">Translations</Card.Title>
      </Card.Header>
      <Card.Content class="flex flex-col gap-2">
        {#each availableLocales as locale}
          {@const translation = translations.find((item) => item.locale === locale.code)}
          <button
            class={`flex items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition-colors hover:bg-accent ${locale.code === currentLocale ? "border-primary bg-primary/5" : ""}`}
            onclick={() => onselectlocale?.(locale.code)}
          >
            <span>{locale.label}</span>
            <span class="text-xs text-muted-foreground">
              {locale.code === currentLocale ? "Current" : translation ? translation.status : "Missing"}
            </span>
          </button>
        {/each}
      </Card.Content>
    </Card.Root>
  {/if}
</div>
