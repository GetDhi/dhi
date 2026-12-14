<script lang="ts">
  import { toDateTimeInput, fromDateTimeInput } from "$lib/regional/index.svelte";
  import RegionalDateInput from "$lib/regional/DateInput.svelte";
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionNodeType, ExtensionSettingField } from "$lib/api/extensions";
  import type { EntryRelationDisplayItem } from "$lib/api/content";
  import { assetSupportsTransforms, assetUrl, type Asset } from "$lib/api/assets";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import DocumentEditor from "$lib/components/editor/DocumentEditor.svelte";
  import { FileText, GripVertical, Image, Plus, Save, X } from "@lucide/svelte";
  import { normalizeDocumentValue } from "$lib/editor/document-schema";
  import { enhanceMermaidHtml } from "$lib/editor/mermaid-preview";
  import {
    fieldDisplayLabel,
    type EntryEditorFieldWidth,
    type EntryEditorFieldZone,
  } from "./entry-editor-layout-utils";
  type BadgeVariant = "default" | "secondary" | "outline";
  type Direction = "ltr" | "rtl";
  let {
    field,
    zone = "main",
    width = "full",
    formData = {},
    extensionNodeTypes = [],
    localizationActive = false,
    collectionLocalized = false,
    currentLocale = "",
    getLocaleLabel,
    compareFocusedField = "",
    highlightedField = "",
    canUseSourceMode = false,
    documentEditingMode = "visual",
    onsetdocumenteditingmode,
    sourceErrors = {},
    fieldReadOnly,
    fieldScopeVariant,
    fieldScopeLabel,
    fieldAccessLabel,
    fieldAccessVariant,
    fieldInputDirection,
    setField,
    isDocumentField,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    sourceDraftDirty,
    commitSourceDraft,
    resetSourceDraftToLive,
    sourceDraftValue,
    updateSourceDraft,
    setDocumentField,
    syncSourceDraft,
    editorAllowedNodes,
    documentFieldHtml,
    fieldJsonValue,
    relationValues,
    relationDisplayItems,
    relationAllowsMultiple,
    assetDisplayItem,
    assetDisplayLoading,
    openRelationPicker,
    openAssetPicker,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
  }: {
    field: CollectionField;
    zone?: EntryEditorFieldZone;
    width?: EntryEditorFieldWidth;
    formData?: Record<string, unknown>;
    extensionNodeTypes?: ExtensionNodeType[];
    localizationActive?: boolean;
    collectionLocalized?: boolean;
    currentLocale?: string;
    getLocaleLabel?: (code: string) => string;
    compareFocusedField?: string;
    highlightedField?: string;
    canUseSourceMode?: boolean;
    documentEditingMode?: "visual" | "source";
    onsetdocumenteditingmode?: (mode: "visual" | "source") => void;
    sourceErrors?: Record<string, string>;
    fieldReadOnly?: (field: CollectionField) => boolean;
    fieldScopeVariant?: (field: CollectionField) => BadgeVariant;
    fieldScopeLabel?: (field: CollectionField) => string;
    fieldAccessLabel?: (field: CollectionField) => string | null;
    fieldAccessVariant?: (field: CollectionField) => "outline" | "secondary";
    fieldInputDirection?: (field: CollectionField) => Direction;
    setField?: (fieldName: string, value: unknown) => void;
    isDocumentField?: (field: CollectionField) => boolean;
    sourceDraftReadyToCommit?: (field: CollectionField) => boolean;
    sourceDraftNeedsRecovery?: (field: CollectionField) => boolean;
    sourceDraftDirty?: (field: CollectionField) => boolean;
    commitSourceDraft?: (field: CollectionField) => void;
    resetSourceDraftToLive?: (field: CollectionField) => void;
    sourceDraftValue?: (field: CollectionField) => string;
    updateSourceDraft?: (field: CollectionField, value: string) => void;
    setDocumentField?: (
      field: CollectionField,
      value: unknown,
      config?: {
        userInitiated?: boolean;
      },
    ) => void;
    syncSourceDraft?: (fieldName: string, value: unknown) => void;
    editorAllowedNodes?: (field: CollectionField) => string[] | undefined;
    documentFieldHtml?: (field: CollectionField) => string;
    fieldJsonValue?: (field: CollectionField) => string;
    relationValues?: (field: CollectionField) => string[];
    relationDisplayItems?: (field: CollectionField) => EntryRelationDisplayItem[];
    relationAllowsMultiple?: (field: CollectionField) => boolean;
    assetDisplayItem?: (field: CollectionField) => Asset | null;
    assetDisplayLoading?: (field: CollectionField) => boolean;
    openRelationPicker?: (field: CollectionField) => void;
    openAssetPicker?: (field: CollectionField) => void;
    customFieldInputKind?: (field: CollectionField) => string | null;
    customFieldPlaceholder?: (field: CollectionField) => string;
    customFieldNumberLimit?: (field: CollectionField) => number;
    customFieldConfigFields?: (field: CollectionField) => ExtensionSettingField[];
  } = $props();
  let readOnly = $derived(fieldReadOnly?.(field) ?? false);
  let highlighted = $derived(compareFocusedField === field.name || highlightedField === field.name);
  let label = $derived(fieldDisplayLabel(field));
  let isRail = $derived(zone === "rail");
  let isAdvanced = $derived(zone === "advanced");
  let fieldShellClass = $derived.by(() => {
    const highlightClass = highlighted ? "border-primary/50 ring-1 ring-primary/20" : "";
    if (isRail) {
      return `min-w-0 scroll-mt-28 space-y-3 py-4 transition-colors ${highlightClass}`;
    }
    if (isAdvanced) {
      return `min-w-0 scroll-mt-28 space-y-4 border-b border-border/70 py-5 transition-colors last:border-b-0 ${highlightClass}`;
    }
    return `min-w-0 scroll-mt-28 space-y-4 border-b border-border/70 pb-6 transition-colors ${width === "half" ? "lg:col-span-1" : "lg:col-span-2"} ${highlightClass}`;
  });
  function fieldTypeLabel(field: CollectionField): string {
    const customKind = customFieldInputKind?.(field);
    if (customKind === "code") return "Code";
    if (customKind === "textarea") return "Long text";
    if (customKind === "color") return "Color";
    if (customKind === "rating") return "Rating";
    switch (field.type) {
      case "document":
        return "Document";
      case "relation":
        return "Relationship";
      case "asset":
        return "Media";
      case "json":
        return "JSON";
      case "datetime":
        return "Date and time";
      case "multiselect":
        return "List";
      default:
        return field.type.charAt(0).toUpperCase() + field.type.slice(1);
    }
  }
  function shortIdentifier(value: string): string {
    const trimmed = value.trim();
    if (trimmed.length <= 14) return trimmed;
    return `${trimmed.slice(0, 10)}…${trimmed.slice(-4)}`;
  }
  function relationItemLabel(
    item: EntryRelationDisplayItem | undefined,
    fallbackId: string,
  ): string {
    return (
      item?.label?.trim() ||
      item?.slug?.trim() ||
      (fallbackId ? "Linked entry" : "Unresolved entry")
    );
  }
  function relationItemMeta(
    item: EntryRelationDisplayItem | undefined,
    fallbackId: string,
  ): string {
    const parts = [
      item?.slug?.trim() && item.slug.trim() !== item.label?.trim() ? item.slug.trim() : "",
      item?.status?.trim() ?? "",
      fallbackId ? shortIdentifier(fallbackId) : "",
    ].filter(Boolean);
    return parts.join(" · ");
  }
  function formatBytes(value: number | undefined): string {
    if (!value || value <= 0) return "";
    if (value < 1024) return `${value} B`;
    if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
    return `${(value / (1024 * 1024)).toFixed(1)} MB`;
  }
  function assetTypeLabel(asset: Asset): string {
    if (asset.content_type.startsWith("image/")) return "Image";
    if (asset.content_type.startsWith("video/")) return "Video";
    if (asset.content_type.startsWith("audio/")) return "Audio";
    return asset.content_type || "File";
  }
</script>

<section id={`field-section-${field.name}`} class={fieldShellClass}>
  <div class={`flex flex-wrap items-start justify-between gap-3 ${isRail ? "" : "pb-1"}`}>
    <div class="min-w-0 space-y-1.5">
      <div class="flex flex-wrap items-center gap-2">
        <label for={`field-${field.name}`} class="text-sm font-medium leading-none text-foreground">
          {label}
        </label>
        {#if field.required}
          <span class="text-sm text-destructive">*</span>
        {/if}
        {#if collectionLocalized}
          <Badge variant={fieldScopeVariant?.(field) ?? "outline"} class="text-[10px]">
            {fieldScopeLabel?.(field) ?? (field.localized ? "Localized" : "Shared")}
          </Badge>
        {/if}
        {#if fieldAccessLabel?.(field)}
          <Badge variant={fieldAccessVariant?.(field) ?? "outline"} class="text-[10px]">
            {fieldAccessLabel?.(field)}
          </Badge>
        {/if}
      </div>
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span class="font-mono text-[11px]">{field.name}</span>
        <span>{fieldTypeLabel(field)}</span>
        {#if readOnly}
          <span>Read only</span>
        {/if}
        {#if collectionLocalized && localizationActive && field.localized}
          <span>{getLocaleLabel?.(currentLocale) ?? currentLocale}</span>
        {/if}
      </div>
    </div>

    {#if isDocumentField?.(field) && canUseSourceMode && !isRail}
      <div class="flex shrink-0 items-center rounded-md border bg-background p-0.5">
        <Button
          variant={documentEditingMode === "visual" ? "secondary" : "ghost"}
          size="sm"
          class="h-7 rounded px-2.5 text-xs"
          onclick={() => onsetdocumenteditingmode?.("visual")}
        >
          Visual
        </Button>
        <Button
          variant={documentEditingMode === "source" ? "secondary" : "ghost"}
          size="sm"
          class="h-7 rounded px-2.5 text-xs"
          onclick={() => onsetdocumenteditingmode?.("source")}
        >
          Source
        </Button>
      </div>
    {/if}
  </div>

  {#if field.type === "text" || field.type === "email" || field.type === "url" || field.type === "slug"}
    <Input
      id={`field-${field.name}`}
      type={field.type === "email" ? "email" : field.type === "url" ? "url" : "text"}
      value={String(formData[field.name] ?? "")}
      oninput={(event) => setField?.(field.name, event.currentTarget.value)}
      placeholder={field.placeholder || label}
      required={field.required}
      disabled={readOnly}
      dir={fieldInputDirection?.(field) ?? "ltr"}
      class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
    />
    {#if field.type === "slug"}
      <p class="text-xs text-muted-foreground">Auto-generated from title. Edit to customize.</p>
    {/if}
  {:else if isDocumentField?.(field)}
    <div dir={fieldInputDirection?.(field) ?? "ltr"}>
      {#if canUseSourceMode && documentEditingMode === "source" && !isRail}
        <div class="space-y-3">
          <div class="rounded-md border px-3 py-3 text-xs">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="space-y-2">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="font-medium text-foreground">Source</p>
                  {#if sourceDraftReadyToCommit?.(field)}
                    <Badge variant="outline">Ready</Badge>
                  {:else if sourceErrors[field.name]}
                    <Badge variant="secondary">Invalid JSON</Badge>
                  {:else if sourceDraftNeedsRecovery?.(field)}
                    <Badge variant="outline">Refresh recommended</Badge>
                  {:else}
                    <Badge variant="outline">In sync</Badge>
                  {/if}
                </div>
                <p class="leading-5 text-muted-foreground">
                  {#if readOnly}
                    Inspect the canonical document JSON for this field.
                  {:else if sourceErrors[field.name]}
                    Invalid JSON stays local until you fix it.
                  {:else if sourceDraftNeedsRecovery?.(field)}
                    The draft changed while you were editing locally.
                  {:else if sourceDraftReadyToCommit?.(field)}
                    Commit when you are ready to replace the current draft.
                  {:else}
                    Edit locally, then commit to update the current draft.
                  {/if}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                {#if !readOnly}
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => commitSourceDraft?.(field)}
                    disabled={!sourceDraftReadyToCommit?.(field)}
                  >
                    <Save class="mr-2 size-3.5" />
                    Commit
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => resetSourceDraftToLive?.(field)}
                    disabled={!(
                      sourceDraftDirty?.(field) ||
                      sourceErrors[field.name] ||
                      sourceDraftNeedsRecovery?.(field)
                    )}
                  >
                    <X class="mr-2 size-3.5" />
                    Reset
                  </Button>
                {/if}
              </div>
            </div>
          </div>
          <textarea
            id={`field-${field.name}`}
            class={`min-h-[420px] w-full rounded-md border bg-background px-3 py-3 font-mono text-sm leading-6 shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring ${sourceErrors[field.name] ? "border-destructive focus-visible:ring-destructive" : "border-input"}`}
            value={sourceDraftValue?.(field) ?? ""}
            oninput={(event) => updateSourceDraft?.(field, event.currentTarget.value)}
            spellcheck="false"
            dir="ltr"
            disabled={readOnly}></textarea>
        </div>
      {:else if readOnly}
        <div
          class={`editor-document min-h-[280px] border bg-background px-5 py-5 ${isRail ? "rounded-md" : "rounded-lg"}`}
          use:enhanceMermaidHtml={documentFieldHtml?.(field) ?? ""}
        >
          {@html documentFieldHtml?.(field) ?? ""}
        </div>
      {:else}
        <div
          class={`relative border bg-background ${isRail ? "rounded-md p-0" : "rounded-lg p-1"}`}
        >
          <DocumentEditor
            value={normalizeDocumentValue(formData[field.name])}
            {readOnly}
            onchange={(value, origin, userInitiated) => {
              const userDocumentChange = origin === "local" && Boolean(userInitiated);
              setDocumentField?.(field, value, { userInitiated: userDocumentChange });
              syncSourceDraft?.(field.name, value);
            }}
            placeholder="Start writing, or type / for commands..."
            customNodes={extensionNodeTypes}
            allowedNodes={editorAllowedNodes?.(field)}
          />
        </div>
      {/if}
    </div>
  {:else if field.type === "number" || customFieldInputKind?.(field) === "number"}
    <Input
      id={`field-${field.name}`}
      type="number"
      value={String(formData[field.name] ?? "")}
      oninput={(event) =>
        setField?.(
          field.name,
          event.currentTarget.value === "" ? "" : Number(event.currentTarget.value),
        )}
      placeholder={field.placeholder || label}
      required={field.required}
      disabled={readOnly}
      dir={fieldInputDirection?.(field) ?? "ltr"}
      class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
    />
  {:else if field.type === "boolean" || customFieldInputKind?.(field) === "boolean"}
    <div class="flex min-h-9 items-center gap-3">
      <Switch
        id={`field-${field.name}`}
        checked={Boolean(formData[field.name])}
        onCheckedChange={(value) => setField?.(field.name, value)}
        disabled={readOnly}
      />
      <span class="text-sm text-muted-foreground">{formData[field.name] ? "Yes" : "No"}</span>
    </div>
  {:else if field.type === "datetime" || field.type === "date"}
    <RegionalDateInput
      id={`field-${field.name}`}
      type={field.type === "date" ? "date" : "datetime-local"}
      value={field.type === "datetime"
        ? toDateTimeInput(String(formData[field.name] ?? "")) || String(formData[field.name] ?? "")
        : String(formData[field.name] ?? "")}
      onValueChange={(value) => {
        let next = value;
        if (field.type === "datetime" && value) {
          try {
            next = fromDateTimeInput(value);
          } catch {}
        }
        setField?.(field.name, next);
      }}
      required={field.required}
      disabled={readOnly}
    />
  {:else if field.type === "select"}
    <Select.Root
      type="single"
      value={String(formData[field.name] ?? "")}
      onValueChange={(value) => setField?.(field.name, value)}
    >
      <Select.Trigger class="w-full" disabled={readOnly}>
        {String(formData[field.name] || `Select ${label}`)}
      </Select.Trigger>
      <Select.Content>
        {#if Array.isArray(field.options)}
          {#each field.options as option}
            <Select.Item value={String(option)}>
              {String(option)}
            </Select.Item>
          {/each}
        {/if}
      </Select.Content>
    </Select.Root>
  {:else if field.type === "json"}
    <textarea
      id={`field-${field.name}`}
      class="flex min-h-[120px] w-full rounded-md border border-input bg-transparent px-3 py-2 font-mono text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
      dir={fieldInputDirection?.(field) ?? "ltr"}
      value={fieldJsonValue?.(field) ?? ""}
      oninput={(event) => {
        try {
          setField?.(field.name, JSON.parse(event.currentTarget.value));
        } catch {
          setField?.(field.name, event.currentTarget.value);
        }
      }}
      placeholder={'{"key": "value"}'}
      disabled={readOnly}></textarea>
  {:else if field.type === "relation"}
    {@const ids = relationValues?.(field) ?? []}
    {@const displays = relationDisplayItems?.(field) ?? []}
    {#if ids.length > 0 && ids[0]}
      <div class="space-y-1.5">
        {#each ids as relId, index}
          {@const display = displays.find((item) => item.entry_id === relId) ?? displays[index]}
          <div class="flex items-center gap-2 rounded-md border bg-muted/20 px-3 py-2">
            <GripVertical
              class={`size-3.5 shrink-0 text-muted-foreground ${readOnly ? "cursor-default opacity-60" : "cursor-grab"}`}
            />
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm font-medium text-foreground">
                {relationItemLabel(display, relId)}
              </span>
              <span class="block truncate text-xs text-muted-foreground">
                {relationItemMeta(display, relId)}
              </span>
            </span>
            {#if display?.missing}
              <Badge variant="secondary" class="text-[10px]">Missing</Badge>
            {/if}
            <Button
              variant="ghost"
              size="sm"
              class="size-6 p-0 text-muted-foreground hover:text-destructive"
              onclick={() => {
                if (relationAllowsMultiple?.(field)) {
                  const next = ids.filter((_, itemIndex) => itemIndex !== index);
                  setField?.(field.name, next);
                } else {
                  setField?.(field.name, "");
                }
              }}
              disabled={readOnly}
            >
              <X class="size-3" />
            </Button>
          </div>
        {/each}
      </div>
    {/if}
    <Button
      variant="outline"
      size="sm"
      type="button"
      class="w-full"
      onclick={() => openRelationPicker?.(field)}
      disabled={readOnly}
    >
      <Plus class="mr-1.5 size-3.5" />
      {ids.length > 0
        ? relationAllowsMultiple?.(field)
          ? "Manage selection"
          : "Change selection"
        : relationAllowsMultiple?.(field)
          ? "Select entries"
          : "Select entry"}
    </Button>
    {#if !field.target}
      <p class="text-xs text-muted-foreground">
        No target collection configured for this relation field.
      </p>
    {:else}
      <p class="text-xs text-muted-foreground">
        {field.cardinality ? field.cardinality.replace(/_/g, " ") : "many to one"} relation
      </p>
    {/if}
  {:else if field.type === "asset"}
    {@const assetId = String(formData[field.name] ?? "").trim()}
    {@const asset = assetDisplayItem?.(field) ?? null}
    <div class="space-y-2">
      {#if assetId}
        <div class="flex items-center gap-3 rounded-md border bg-muted/20 p-2">
          {#if asset && asset.content_type.startsWith("image/")}
            <img
              src={assetSupportsTransforms(asset)
                ? assetUrl(asset, { preset: "thumb" })
                : assetUrl(asset)}
              alt={asset.alt_text || asset.original_name}
              class="size-14 shrink-0 rounded border object-cover"
              loading="lazy"
            />
          {:else}
            <div
              class="flex size-14 shrink-0 items-center justify-center rounded border bg-background text-muted-foreground"
            >
              {#if asset?.content_type.startsWith("image/")}
                <Image class="size-5" />
              {:else}
                <FileText class="size-5" />
              {/if}
            </div>
          {/if}
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-medium text-foreground">
              {asset?.original_name ||
                (assetDisplayLoading?.(field) ? "Loading asset…" : "Selected asset")}
            </p>
            <p class="truncate text-xs text-muted-foreground">
              {#if asset}
                {assetTypeLabel(asset)}{formatBytes(asset.size_bytes)
                  ? ` · ${formatBytes(asset.size_bytes)}`
                  : ""}
              {:else}
                {shortIdentifier(assetId)}
              {/if}
            </p>
            {#if asset?.alt_text}
              <p class="mt-0.5 truncate text-xs text-muted-foreground">Alt: {asset.alt_text}</p>
            {/if}
          </div>
          <Button
            variant="ghost"
            size="sm"
            class="size-7 p-0 text-muted-foreground hover:text-destructive"
            onclick={() => setField?.(field.name, "")}
            disabled={readOnly}
            aria-label={`Clear ${label}`}
          >
            <X class="size-3.5" />
          </Button>
        </div>
      {/if}
      <Button
        variant="outline"
        size="sm"
        type="button"
        class="w-full"
        onclick={() => openAssetPicker?.(field)}
        disabled={readOnly}
      >
        <Plus class="mr-1.5 size-3.5" />
        {assetId ? "Replace media" : "Select media"}
      </Button>
    </div>
  {:else if field.type === "multiselect"}
    <Input
      id={`field-${field.name}`}
      value={Array.isArray(formData[field.name])
        ? (formData[field.name] as string[]).join(", ")
        : String(formData[field.name] ?? "")}
      oninput={(event) =>
        setField?.(
          field.name,
          event.currentTarget.value
            .split(",")
            .map((item) => item.trim())
            .filter(Boolean),
        )}
      placeholder="Comma-separated values"
      disabled={readOnly}
      dir={fieldInputDirection?.(field) ?? "ltr"}
      class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
    />
  {:else if customFieldInputKind?.(field) === "color"}
    <div class="flex items-center gap-3">
      <input
        id={`field-${field.name}`}
        type="color"
        class="size-10 rounded-md border border-input bg-background p-1"
        value={String(formData[field.name] || "#000000")}
        oninput={(event) => setField?.(field.name, event.currentTarget.value)}
        disabled={readOnly}
      />
      <Input
        aria-label={`${label} hex value`}
        value={String(formData[field.name] ?? "")}
        oninput={(event) => setField?.(field.name, event.currentTarget.value)}
        placeholder={customFieldPlaceholder?.(field) ?? label}
        disabled={readOnly}
        class="flex-1 font-mono"
      />
    </div>
  {:else if customFieldInputKind?.(field) === "rating"}
    <Select.Root
      type="single"
      value={String(formData[field.name] ?? "")}
      onValueChange={(value) => setField?.(field.name, value ? Number(value) : "")}
    >
      <Select.Trigger id={`field-${field.name}`} class="w-full" disabled={readOnly}>
        {formData[field.name]
          ? `${formData[field.name]} / ${customFieldNumberLimit?.(field) ?? 5}`
          : `Select ${label}`}
      </Select.Trigger>
      <Select.Content>
        {#each Array.from({ length: customFieldNumberLimit?.(field) ?? 5 }, (_, index) => index + 1) as rating}
          <Select.Item value={String(rating)}>
            {rating} / {customFieldNumberLimit?.(field) ?? 5}
          </Select.Item>
        {/each}
      </Select.Content>
    </Select.Root>
  {:else if customFieldInputKind?.(field) === "code"}
    <textarea
      id={`field-${field.name}`}
      rows="8"
      class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      placeholder={customFieldPlaceholder?.(field) ?? label}
      value={String(formData[field.name] ?? "")}
      oninput={(event) => setField?.(field.name, event.currentTarget.value)}
      disabled={readOnly}></textarea>
    {#if (customFieldConfigFields?.(field) ?? []).find((item) => item.key === "language_hint")}
      <p class="text-xs text-muted-foreground">
        Language hint: {String(field.config?.language_hint || "not set")}
      </p>
    {/if}
  {:else if customFieldInputKind?.(field) === "textarea"}
    <textarea
      id={`field-${field.name}`}
      rows="6"
      class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      placeholder={customFieldPlaceholder?.(field) ?? label}
      value={String(formData[field.name] ?? "")}
      oninput={(event) => setField?.(field.name, event.currentTarget.value)}
      disabled={readOnly}></textarea>
  {:else}
    <Input
      id={`field-${field.name}`}
      value={String(formData[field.name] ?? "")}
      oninput={(event) => setField?.(field.name, event.currentTarget.value)}
      placeholder={field.placeholder || label}
      disabled={readOnly}
      dir={fieldInputDirection?.(field) ?? "ltr"}
      class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
    />
  {/if}
</section>
