<script lang="ts">
  import type { CollectionEditorLayout, CollectionField } from "$lib/api/spaces";
  import type { ExtensionNodeType, ExtensionSettingField } from "$lib/api/extensions";
  import type { EntryRelationDisplayItem } from "$lib/api/content";
  import type { Asset } from "$lib/api/assets";
  import EntryEditorField from "$lib/components/entries/EntryEditorField.svelte";
  import {
    buildEntryEditorLayoutModel,
    type EntryEditorLayoutSection,
  } from "$lib/components/entries/entry-editor-layout-utils";

  type BadgeVariant = "default" | "secondary" | "outline";
  type Direction = "ltr" | "rtl";

  let {
    visibleFields = [],
    totalSchemaFieldCount = 0,
    editorLayout = null,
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
    documentSessionMode = "edit",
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
    touchDocumentPresenceField,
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
    onOpenSchemaBuilder,
  }: {
    visibleFields?: CollectionField[];
    totalSchemaFieldCount?: number;
    editorLayout?: CollectionEditorLayout | null;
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
    documentSessionMode?: "edit" | "view";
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
    touchDocumentPresenceField?: (fieldName: string) => void;
    setDocumentField?: (field: CollectionField, value: unknown) => void;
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
    onOpenSchemaBuilder?: () => void;
  } = $props();

  let layoutModel = $derived(buildEntryEditorLayoutModel({
    fields: visibleFields,
    layout: editorLayout,
  }));

  let mainSections = $derived(layoutModel.mainSections);
  let advancedSections = $derived(layoutModel.advancedSections);
  let hasAdvancedFields = $derived(advancedSections.some((section) => section.fields.length > 0));
  let advancedDetails: HTMLDetailsElement | null = $state(null);
  let advancedNeedsAttention = $derived.by(() => {
    const advancedFieldNames = new Set(
      advancedSections.flatMap((section) => section.fields.map((item) => item.field.name)),
    );
    if (compareFocusedField && advancedFieldNames.has(compareFocusedField)) return true;
    if (highlightedField && advancedFieldNames.has(highlightedField)) return true;
    return Object.keys(sourceErrors).some((fieldName) => advancedFieldNames.has(fieldName));
  });

  const fieldProps = $derived({
    formData,
    extensionNodeTypes,
    localizationActive,
    collectionLocalized,
    currentLocale,
    getLocaleLabel,
    compareFocusedField,
    highlightedField,
    canUseSourceMode,
    documentEditingMode,
    onsetdocumenteditingmode,
    documentSessionMode,
    sourceErrors,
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
    touchDocumentPresenceField,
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
  });

  $effect(() => {
    if (advancedNeedsAttention && advancedDetails) {
      advancedDetails.open = true;
    }
  });
</script>

{#snippet SectionFields(section: EntryEditorLayoutSection, advanced = false)}
  <section id={`editor-section-${section.id}`} class={advanced ? "space-y-1" : "space-y-4"}>
    {#if section.label && (advanced || mainSections.length > 1)}
      <div class="border-b pb-2.5">
        <h2 class="text-sm font-semibold text-foreground">{section.label}</h2>
      </div>
    {/if}

    <div class="grid gap-x-5 gap-y-5 lg:grid-cols-2">
      {#each section.fields as item}
        <EntryEditorField
          field={item.field}
          zone={advanced ? "advanced" : "main"}
          width={item.width}
          {...fieldProps}
        />
      {/each}
    </div>
  </section>
{/snippet}

<div class="min-w-0 space-y-7">
  {#if visibleFields.length === 0}
    <p class="py-8 text-center text-sm text-muted-foreground">
      {#if totalSchemaFieldCount === 0}
        This collection has no fields. Add fields in the
        <button class="text-primary underline" onclick={() => onOpenSchemaBuilder?.()}>
          schema builder
        </button>.
      {:else}
        No editable or readable fields are available for your role in this collection.
      {/if}
    </p>
  {:else}
    <div class="space-y-7">
      {#each mainSections as section}
        {@render SectionFields(section)}
      {/each}
    </div>

    {#if hasAdvancedFields}
      <details bind:this={advancedDetails} class="group border-t pt-4">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3 py-2 text-sm font-medium text-foreground">
          <span>Advanced fields</span>
          <span class="text-xs text-muted-foreground group-open:hidden">Show</span>
          <span class="hidden text-xs text-muted-foreground group-open:inline">Hide</span>
        </summary>
        <div class="mt-3 space-y-6">
          {#each advancedSections as section}
            {@render SectionFields(section, true)}
          {/each}
        </div>
      </details>
    {/if}
  {/if}
</div>
