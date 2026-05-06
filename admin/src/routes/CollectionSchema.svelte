<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    extensionsApi,
    type ExtensionFieldType,
    type ExtensionSettingField,
  } from "$lib/api/extensions";
  import {
    spacesApi,
    type Collection,
    type CollectionField,
    type CollectionStatus,
    type SiteSettings,
    type UpdateCollectionInput,
    type CollectionCommentSettings,
    type CollectionEditorSettings,
    type CollectionEditorLayout,
    type CollectionEditorLayoutSection,
    type CollectionEditorLayoutZone,
    type CollectionEditorLayoutWidth,
    type CollectionSettings,
  } from "$lib/api/spaces";
  import {
    buildEntryEditorLayoutModel,
    defaultFieldWidth,
  } from "$lib/components/entries/entry-editor-layout-utils";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import { Separator } from "$lib/components/ui/separator";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    BUILTIN_DOCUMENT_NODE_DEFINITIONS,
    builtinDocumentNodeSurfaceSummary,
    builtinDocumentNodeLabel,
    isBuiltinDocumentNodeType,
    nonBuiltinAllowedNodeKeys,
  } from "$lib/editor/document-node-support";
  import {
    ArrowLeft,
    Plus,
    GripVertical,
    Pencil,
    Trash2,
    ChevronDown,
    ChevronUp,
    Languages,
    Globe,
    ListChecks,
  } from "@lucide/svelte";

  let { collectionName = "" }: { collectionName: string } = $props();

  let collection: Collection | null = $state(null);
  let fields: CollectionField[] = $state([]);
  let spaceLocalizationEnabled = $state(false);
  let spaceLocaleCount = $state(1);
  let localizationEnabled = $state(false);
  let loading = $state(true);
  let saving = $state(false);
  let hasChanges = $state(false);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let additionalStatuses = $state<CollectionStatus[]>([]);
  let versioningMode = $state<CollectionSettings["versioning"]["mode"]>("timeline_plus_live");
  let newStatusValue = $state("");
  let newStatusLabel = $state("");
  let extensionFieldTypes = $state<ExtensionFieldType[]>([]);
  let commentSettings = $state<CollectionCommentSettings>({
    mode: "inherit",
    policy: {
      enabled: true,
      moderation_mode: "premoderated",
      replies_enabled: true,
      max_nesting_depth: 3,
      anonymous_allowed: true,
      email_required: true,
      rate_limit: "standard",
      max_links: 2,
      spam_check_enabled: true,
      close_after_days: 0,
      require_login: false,
      published_only: true,
      emit_automation_events: true,
      notification_email_enabled: false,
    },
  });
  let editorSettings = $state<CollectionEditorSettings>({
    source_modes: ["visual"],
    locking_policy: "soft_warning",
    proposal_mode: "trusted_only",
    proposal_base_snapshot_retention_days: null,
    translation_completion_policy: "optional",
    node_whitelist: [],
  });
  let editorLayout = $state<CollectionEditorLayout>({ sections: [] });

  // Field editor state
  let showFieldEditor = $state(false);
  let editingIndex = $state(-1);
  let fieldDraft: CollectionField = $state(emptyField());
  let draggedFieldIndex = $state<number | null>(null);
  let dragOverFieldIndex = $state<number | null>(null);

  const CORE_FIELD_TYPES = [
    { value: "text", label: "Text", description: "Short text, titles, names" },
    { value: "number", label: "Number", description: "Integer or decimal" },
    {
      value: "boolean",
      label: "Boolean",
      description: "True/false toggle",
    },
    {
      value: "date",
      label: "Date",
      description: "Calendar date value",
    },
    {
      value: "json",
      label: "JSON",
      description: "Raw JSON data",
    },
    {
      value: "relation",
      label: "Relation",
      description: "Reference to another collection",
    },
    {
      value: "asset",
      label: "Asset",
      description: "Image, file, or media reference",
    },
    {
      value: "document",
      label: "Document",
      description: "Canonical rich document content with editor shell support",
    },
  ];

  let FIELD_TYPES = $derived([
    ...CORE_FIELD_TYPES,
    ...extensionFieldTypes.map((fieldType) => ({
      value: fieldType.key,
      label: fieldType.name,
      description: fieldType.description,
    })),
  ]);

  const RELATION_CARDINALITIES = [
    {
      value: "one_to_one",
      label: "One to one",
      description: "Each entry links to a single target, and each target can be used once.",
    },
    {
      value: "one_to_many",
      label: "One to many",
      description: "Each entry links to multiple targets, and each target can be used once.",
    },
    {
      value: "many_to_one",
      label: "Many to one",
      description: "Each entry links to a single target, and many entries can share it.",
    },
    {
      value: "many_to_many",
      label: "Many to many",
      description: "Each entry links to multiple targets, and targets can be shared.",
    },
  ] as const;
  const VERSIONING_OPTIONS = [
    {
      value: "timeline_plus_live",
      label: "Full History + Published Snapshot",
      description: "Keep the full saved timeline and the latest published snapshot for compare and rollback.",
    },
    {
      value: "timeline",
      label: "Full History",
      description: "Keep every saved revision. Published compare still uses the latest published save.",
    },
    {
      value: "snapshot_latest",
      label: "Latest Save + Published Snapshot",
      description: "Keep the current save plus the latest published snapshot without a long timeline.",
    },
    {
      value: "none",
      label: "Published Snapshot Only",
      description: "Keep only the latest published snapshot. Draft vs published compare still works, but older restores do not.",
    },
  ] as const;
  const EDITOR_LAYOUT_PLACEMENTS: Array<{
    value: CollectionEditorLayoutZone;
    label: string;
  }> = [
    { value: "main", label: "Main canvas" },
    { value: "rail", label: "Details rail" },
    { value: "advanced", label: "Advanced" },
  ];
  const EDITOR_LAYOUT_WIDTHS: Array<{
    value: CollectionEditorLayoutWidth;
    label: string;
  }> = [
    { value: "full", label: "Full" },
    { value: "half", label: "Half" },
  ];

  function emptyField(): CollectionField {
    return {
      name: "",
      type: "text",
      label: "",
      required: false,
      unique: false,
      cardinality: "many_to_one",
      config: {},
    };
  }

  function fieldDisplayName(field: CollectionField): string {
    return field.label || field.name;
  }

  function fieldTypeLabel(field: CollectionField): string {
    return FIELD_TYPES.find((item) => item.value === field.type)?.label ?? field.type;
  }

  function defaultEditorLayoutForFields(sourceFields: CollectionField[]): CollectionEditorLayout {
    return normalizeEditorLayout(null, sourceFields);
  }

  function defaultLayoutSectionLabel(zone: CollectionEditorLayoutZone): string {
    switch (zone) {
      case "rail":
        return "Details";
      case "advanced":
        return "Advanced";
      default:
        return "Content";
    }
  }

  function normalizeLayoutSectionLabel(
    value: string | null | undefined,
    zone: CollectionEditorLayoutZone,
  ): string {
    return value?.trim() || defaultLayoutSectionLabel(zone);
  }

  function normalizeEditorLayout(
    layout: CollectionEditorLayout | null | undefined,
    sourceFields: CollectionField[],
  ): CollectionEditorLayout {
    if (sourceFields.length === 0) return { sections: [] };

    const model = buildEntryEditorLayoutModel({
      fields: sourceFields,
      layout,
    });
    const assignment = new Map<string, {
      zone: CollectionEditorLayoutZone;
      width: CollectionEditorLayoutWidth;
      sectionLabel: string;
    }>();

    for (const section of [
      ...model.mainSections,
      ...model.railSections,
      ...model.advancedSections,
    ]) {
      for (const item of section.fields) {
        assignment.set(item.field.name, {
          zone: section.zone,
          width: item.width,
          sectionLabel: normalizeLayoutSectionLabel(section.label, section.zone),
        });
      }
    }

    return layoutFromAssignments(sourceFields.map((field) => {
      const current = assignment.get(field.name);
      return {
        field,
        zone: current?.zone ?? "main",
        width: current?.width ?? defaultFieldWidth(field),
        sectionLabel: current?.sectionLabel ?? defaultLayoutSectionLabel(current?.zone ?? "main"),
      };
    }));
  }

  function layoutFromAssignments(assignments: Array<{
    field: CollectionField;
    zone: CollectionEditorLayoutZone;
    width: CollectionEditorLayoutWidth;
    sectionLabel: string;
  }>): CollectionEditorLayout {
    const sections: CollectionEditorLayoutSection[] = [];
    const groups = new Map<string, CollectionEditorLayoutSection>();

    for (const item of assignments) {
      const label = normalizeLayoutSectionLabel(item.sectionLabel, item.zone);
      const key = `${item.zone}:${label.toLowerCase()}`;
      let section = groups.get(key);
      if (!section) {
        section = {
          label,
          zone: item.zone,
          fields: [],
        };
        groups.set(key, section);
        sections.push(section);
      }
      section.fields.push({
        name: item.field.name,
        width: item.zone === "main" ? item.width : undefined,
      });
    }

    return {
      sections,
    };
  }

  function editorLayoutAssignment(fieldName: string): {
    zone: CollectionEditorLayoutZone;
    width: CollectionEditorLayoutWidth;
    sectionLabel: string;
  } {
    for (const section of editorLayout.sections ?? []) {
      const found = section.fields.find((item) => item.name === fieldName);
      if (!found) continue;
      const zone = section.zone === "rail" || section.zone === "advanced" ? section.zone : "main";
      return {
        zone,
        width: zone === "main" && found.width === "half" ? "half" : "full",
        sectionLabel: normalizeLayoutSectionLabel(section.label, zone),
      };
    }
    const field = fields.find((item) => item.name === fieldName);
    return {
      zone: "main",
      width: field ? defaultFieldWidth(field) : "full",
      sectionLabel: "Content",
    };
  }

  function updateEditorLayoutField(
    fieldName: string,
    patch: Partial<{
      zone: CollectionEditorLayoutZone;
      width: CollectionEditorLayoutWidth;
      sectionLabel: string;
    }>,
  ) {
    const nextAssignments = fields.map((field) => {
      const current = editorLayoutAssignment(field.name);
      const nextZone = field.name === fieldName ? patch.zone ?? current.zone : current.zone;
      const nextWidth = field.name === fieldName
        ? patch.width ?? current.width
        : current.width;
      const nextSectionLabel = field.name === fieldName
        ? patch.sectionLabel ?? (patch.zone && patch.zone !== current.zone ? defaultLayoutSectionLabel(nextZone) : current.sectionLabel)
        : current.sectionLabel;
      return {
        field,
        zone: nextZone,
        width: nextZone === "main" ? nextWidth : "full",
        sectionLabel: normalizeLayoutSectionLabel(nextSectionLabel, nextZone),
      };
    });
    editorLayout = layoutFromAssignments(nextAssignments);
    hasChanges = true;
  }

  function renameEditorLayoutField(oldName: string, newName: string) {
    if (!oldName || !newName || oldName === newName) return;
    editorLayout = {
      sections: (editorLayout.sections ?? []).map((section) => ({
        ...section,
        fields: section.fields.map((field) => field.name === oldName ? { ...field, name: newName } : field),
      })),
    };
  }

  function syncEditorLayoutToFields(nextFields = fields) {
    editorLayout = normalizeEditorLayout(editorLayout, nextFields);
  }

  let editorLayoutGroups = $derived.by(() => {
    const groups: Record<CollectionEditorLayoutZone, Array<{
      label: string;
      fields: CollectionField[];
    }>> = {
      main: [],
      rail: [],
      advanced: [],
    };
    const sectionLookup: Record<CollectionEditorLayoutZone, Map<string, {
      label: string;
      fields: CollectionField[];
    }>> = {
      main: new Map(),
      rail: new Map(),
      advanced: new Map(),
    };
    for (const field of fields) {
      const assignment = editorLayoutAssignment(field.name);
      const label = normalizeLayoutSectionLabel(assignment.sectionLabel, assignment.zone);
      const key = label.toLowerCase();
      let section = sectionLookup[assignment.zone].get(key);
      if (!section) {
        section = { label, fields: [] };
        sectionLookup[assignment.zone].set(key, section);
        groups[assignment.zone].push(section);
      }
      section.fields.push(field);
    }
    return EDITOR_LAYOUT_PLACEMENTS.map((placement) => ({
      ...placement,
      sections: groups[placement.value],
      count: groups[placement.value].reduce((total, section) => total + section.fields.length, 0),
    }));
  });

  // Load collection data
  $effect(() => {
    if (app.currentSpace && collectionName) {
      loadCollection();
    }
  });

  async function loadCollection() {
    loading = true;
    try {
      const [res, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(
          app.currentSpace!.slug,
          collectionName,
        ),
        spacesApi.get(app.currentSpace!.slug),
        extensionsApi.list(app.currentSpace!.slug),
      ]);
      collection = res.collection;
      fields = [...(res.collection.schema?.fields ?? [])];
      localizationEnabled = res.collection.schema?.localized ?? false;
      additionalStatuses = [
        ...(res.collection.settings?.additional_statuses ?? []),
      ];
      versioningMode = res.collection.settings?.versioning?.mode ?? "timeline_plus_live";
      editorSettings = normalizeEditorSettings(res.collection.settings?.editor);
      editorLayout = normalizeEditorLayout(res.collection.settings?.editor_layout, fields);
      commentSettings = res.collection.settings?.comments ?? commentSettings;
      const site = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      spaceLocalizationEnabled = site.localization?.enabled ?? false;
      spaceLocaleCount = site.localization?.locales?.length ?? 1;
      extensionFieldTypes = (extRes.extensions ?? [])
        .filter((item) => item.installed && item.enabled)
        .flatMap((item) => item.field_types ?? []);
      hasChanges = false;
    } catch (err) {
      toast.error("Failed to load collection");
    } finally {
      loading = false;
    }
  }

  function openAddField() {
    editingIndex = -1;
    fieldDraft = emptyField();
    showFieldEditor = true;
  }

  function openEditField(index: number) {
    editingIndex = index;
    fieldDraft = { ...fields[index], config: { ...(fields[index].config ?? {}) } };
    showFieldEditor = true;
  }

  function autoFieldName(label: string): string {
    return label
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/^_|_$/g, "");
  }

  function normalizeStatusValue(value: string): string {
    return value
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/^_|_$/g, "");
  }

  function extensionDefinitionFor(fieldType: string): ExtensionFieldType | undefined {
    return extensionFieldTypes.find((item) => item.key === fieldType);
  }

  function extensionConfigFields(): ExtensionSettingField[] {
    return extensionDefinitionFor(fieldDraft.type)?.config_fields ?? [];
  }

  function defaultExtensionConfig(fieldType: string): Record<string, unknown> {
    const definition = extensionDefinitionFor(fieldType);
    if (!definition?.config_fields?.length) return {};
    const config: Record<string, unknown> = {};
    for (const field of definition.config_fields) {
      if (field.default !== undefined) {
        config[field.key] = field.default;
      }
    }
    return config;
  }

  function updateFieldConfig(key: string, value: unknown) {
    fieldDraft.config = { ...(fieldDraft.config ?? {}), [key]: value };
  }

  function stringValue(value: unknown): string {
    return typeof value === "string" ? value : value == null ? "" : String(value);
  }

  function numberValue(value: unknown): number | "" {
    return typeof value === "number" ? value : value == null || value === "" ? "" : Number(value);
  }

  function saveField() {
    if (!fieldDraft.label) return;
    if (!fieldDraft.name) {
      fieldDraft.name = autoFieldName(fieldDraft.label);
    }

    if (editingIndex >= 0) {
      const previousName = fields[editingIndex]?.name ?? "";
      fields[editingIndex] = { ...fieldDraft };
      renameEditorLayoutField(previousName, fieldDraft.name);
    } else {
      fields.push({ ...fieldDraft });
    }
    syncEditorLayoutToFields(fields);

    hasChanges = true;
    showFieldEditor = false;
  }

  function removeField(index: number) {
    fields.splice(index, 1);
    fields = fields;
    syncEditorLayoutToFields(fields);
    hasChanges = true;
  }

  function moveField(index: number, direction: -1 | 1) {
    const newIndex = index + direction;
    if (newIndex < 0 || newIndex >= fields.length) return;
    const temp = fields[index];
    fields[index] = fields[newIndex];
    fields[newIndex] = temp;
    fields = fields;
    syncEditorLayoutToFields(fields);
    hasChanges = true;
  }

  function reorderField(fromIndex: number, toIndex: number) {
    if (
      fromIndex === toIndex ||
      fromIndex < 0 ||
      toIndex < 0 ||
      fromIndex >= fields.length ||
      toIndex >= fields.length
    ) {
      return;
    }

    const nextFields = [...fields];
    const [movedField] = nextFields.splice(fromIndex, 1);
    nextFields.splice(toIndex, 0, movedField);
    fields = nextFields;
    syncEditorLayoutToFields(fields);
    hasChanges = true;
  }

  function handleFieldDragStart(event: DragEvent, index: number) {
    draggedFieldIndex = index;
    dragOverFieldIndex = index;
    event.dataTransfer?.setData("text/plain", String(index));
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = "move";
    }
  }

  function handleFieldDragOver(event: DragEvent, index: number) {
    event.preventDefault();
    dragOverFieldIndex = index;
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
  }

  function handleFieldDrop(event: DragEvent, index: number) {
    event.preventDefault();
    const fromIndex =
      draggedFieldIndex ?? Number(event.dataTransfer?.getData("text/plain"));

    if (Number.isInteger(fromIndex)) {
      reorderField(fromIndex, index);
    }

    draggedFieldIndex = null;
    dragOverFieldIndex = null;
  }

  function handleFieldDragEnd() {
    draggedFieldIndex = null;
    dragOverFieldIndex = null;
  }

  async function handleSave() {
    if (!app.currentSpace || !collection) return;

    saving = true;
    try {
      const input: UpdateCollectionInput = {
        label: collection.label,
        schema: {
          localized: localizationEnabled,
          fields,
        },
        settings: {
          additional_statuses: additionalStatuses,
          versioning: {
            mode: versioningMode,
          },
          editor: editorSettings,
          editor_layout: normalizeEditorLayout(editorLayout, fields),
          list_view: collection.settings?.list_view ?? {
            general: {
              primary_field: "",
              default_view: "table",
              enabled_views: ["table", "list", "grid", "kanban", "calendar"],
            },
            table: {
              visible_columns: [],
            },
            list: {
              secondary_field: "",
              visible_fields: ["status", "updated"],
            },
            grid: {
              secondary_field: "",
              visible_fields: ["status", "updated"],
            },
            kanban: {
              secondary_field: "",
              visible_fields: ["status", "activity"],
              group_by: "status",
              date_field: "updated",
            },
            calendar: {
              date_field: "created",
            },
          },
          comments: commentSettings,
          form: collection.settings?.form ?? {
            managed: false,
            enabled: false,
            success_message: "",
            redirect_url: "",
            email_notifications: false,
            notify_emails: [],
            captcha: {
              enabled: false,
              provider: "turnstile",
              site_key: "",
              secret_key: "",
            },
          },
        },
      };
      const res = await spacesApi.updateCollection(
        app.currentSpace.slug,
        collection.name,
        input,
      );
      collection = res.collection;
      fields = [...(res.collection.schema?.fields ?? [])];
      localizationEnabled = res.collection.schema?.localized ?? false;
      additionalStatuses = [
        ...(res.collection.settings?.additional_statuses ?? []),
      ];
      versioningMode = res.collection.settings?.versioning?.mode ?? "timeline_plus_live";
      editorSettings = normalizeEditorSettings(res.collection.settings?.editor);
      editorLayout = normalizeEditorLayout(res.collection.settings?.editor_layout, fields);
      await app.loadCollections();
      hasChanges = false;
      toast.success("Collection schema saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save collection schema",
      );
    } finally {
      saving = false;
    }
  }

  async function handleDeleteCollection() {
    if (!app.currentSpace || !collection) return;

    deleting = true;
    try {
      await spacesApi.deleteCollection(app.currentSpace.slug, collection.name);
      toast.success(`Collection "${collection.label}" deleted`);
      await app.loadCollections();
      showDeleteDialog = false;
      navigate("/settings/collections");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to delete collection");
    } finally {
      deleting = false;
    }
  }

  function addStatus() {
    const value = normalizeStatusValue(newStatusValue || newStatusLabel);
    const label = newStatusLabel.trim() || value.replace(/_/g, " ");
    if (!value) return;
    if (["draft", "scheduled", "published", "archived"].includes(value)) {
      toast.error(`"${value}" is reserved by the system`);
      return;
    }
    if (additionalStatuses.some((status) => status.value === value)) {
      toast.error(`Status "${value}" already exists`);
      return;
    }

    additionalStatuses = [
      ...additionalStatuses,
      { value, label },
    ];
    newStatusValue = "";
    newStatusLabel = "";
    hasChanges = true;
  }

  function removeStatus(value: string) {
    additionalStatuses = additionalStatuses.filter((status) => status.value !== value);
    hasChanges = true;
  }

  function canMarkFieldLocalized(): boolean {
    return localizationEnabled;
  }

  function updateCommentPolicy<K extends keyof CollectionCommentSettings["policy"]>(
    key: K,
    value: CollectionCommentSettings["policy"][K],
  ) {
    commentSettings = {
      ...commentSettings,
      policy: {
        ...commentSettings.policy,
        [key]: value,
      },
    };
    hasChanges = true;
  }

  function updateEditorSetting<K extends keyof CollectionEditorSettings>(
    key: K,
    value: CollectionEditorSettings[K],
  ) {
    editorSettings = {
      ...editorSettings,
      [key]: value,
    };
    hasChanges = true;
  }

  function toggleSourceMode(
    mode: CollectionEditorSettings["source_modes"][number],
    checked: boolean,
  ) {
    const current = new Set(editorSettings.source_modes);
    if (checked) {
      current.add(mode);
    } else {
      current.delete(mode);
    }
    editorSettings = {
      ...editorSettings,
      source_modes: (["visual", "source"] as const).filter((item) => current.has(item)),
    };
    hasChanges = true;
  }

  function normalizeEditorSettings(settings?: Partial<CollectionEditorSettings> | null): CollectionEditorSettings {
    const defaults: CollectionEditorSettings = {
      source_modes: ["visual"],
      locking_policy: "soft_warning",
      proposal_mode: "trusted_only",
      proposal_base_snapshot_retention_days: null,
      translation_completion_policy: "optional",
      node_whitelist: [],
    };
    return {
      ...defaults,
      ...settings,
      proposal_mode: settings?.proposal_mode ?? defaults.proposal_mode,
      proposal_base_snapshot_retention_days: settings?.proposal_base_snapshot_retention_days ?? null,
      source_modes: [...(settings?.source_modes ?? defaults.source_modes)],
      node_whitelist: [...(settings?.node_whitelist ?? defaults.node_whitelist ?? [])],
    };
  }

  function updateProposalRetentionOverride(value: string) {
    const trimmed = value.trim();
    updateEditorSetting(
      "proposal_base_snapshot_retention_days",
      trimmed === "" ? null : Math.max(0, Number(trimmed) || 0),
    );
  }

  function parseWhitelist(value: string): string[] {
    return value
      .split(",")
      .map((item) => item.trim().toLowerCase())
      .filter(Boolean)
      .filter((item, index, list) => list.indexOf(item) === index);
  }

  let selectedBuiltinWhitelist = $derived(
    BUILTIN_DOCUMENT_NODE_DEFINITIONS.filter((node) => (editorSettings.node_whitelist ?? []).includes(node.key)),
  );
  let customWhitelistEntries = $derived(
    nonBuiltinAllowedNodeKeys(editorSettings.node_whitelist ?? []),
  );

  function toggleBuiltinWhitelistNode(nodeKey: string) {
    const current = editorSettings.node_whitelist ?? [];
    const next = current.includes(nodeKey)
      ? current.filter((value) => value !== nodeKey)
      : [...current, nodeKey];
    updateEditorSetting("node_whitelist", next);
  }

  function clearBuiltinWhitelist() {
    const next = (editorSettings.node_whitelist ?? []).filter((value) => !isBuiltinDocumentNodeType(value));
    updateEditorSetting("node_whitelist", next);
  }
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center gap-4">
    <Button
      variant="ghost"
      size="sm"
      onclick={() => navigate("/settings/collections")}
    >
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">
        {#if loading}
          Loading...
        {:else}
          {collection?.label ?? collectionName}
        {/if}
      </h1>
      <p class="text-sm text-muted-foreground">
        Configure schema and fields for this collection
      </p>
    </div>
    {#if hasChanges}
      <Button onclick={handleSave} disabled={saving}>
        {saving ? "Saving..." : "Save changes"}
      </Button>
    {/if}
  </div>

  {#if loading}
    <div class="space-y-4">
      {#each [1, 2, 3] as _}
        <div class="h-16 animate-pulse rounded-lg bg-muted"></div>
      {/each}
    </div>
  {:else}
    <!-- Fields list -->
    <Card.Root>
      <Card.Header class="flex flex-row items-center justify-between">
        <div>
          <Card.Title>Fields</Card.Title>
          <Card.Description>
            Define the structure of entries in this collection
          </Card.Description>
        </div>
        <Button size="sm" onclick={openAddField}>
          <Plus class="mr-2 size-4" />
          Add field
        </Button>
      </Card.Header>
      <Card.Content>
        <div class="mb-4 rounded-lg border border-dashed p-3">
          <p class="text-xs text-muted-foreground">
            This builder currently shows only field types that are supported by the live backend API.
          </p>
        </div>
        {#if fields.length === 0}
          <div
            class="flex flex-col items-center justify-center rounded-lg border border-dashed py-12"
          >
            <p class="mb-1 font-medium text-muted-foreground">No fields yet</p>
            <p class="mb-4 text-sm text-muted-foreground">
              Add fields to define what data each entry contains
            </p>
            <Button variant="outline" size="sm" onclick={openAddField}>
              <Plus class="mr-2 size-4" />
              Add first field
            </Button>
          </div>
        {:else}
          <div class="space-y-2" role="list" aria-label="Collection fields">
            {#each fields as field, i}
              <div
                role="listitem"
                class={[
                  "flex items-center gap-3 rounded-lg border px-4 py-3 transition-colors",
                  dragOverFieldIndex === i
                    ? "border-primary bg-muted/70"
                    : "hover:bg-muted/50",
                  draggedFieldIndex === i ? "opacity-60" : "",
                ]
                  .filter(Boolean)
                  .join(" ")}
                ondragover={(event) => handleFieldDragOver(event, i)}
                ondrop={(event) => handleFieldDrop(event, i)}
              >
                <button
                  type="button"
                  class="shrink-0 cursor-grab text-muted-foreground active:cursor-grabbing"
                  draggable="true"
                  aria-label={`Drag ${field.label || field.name} to reorder`}
                  ondragstart={(event) => handleFieldDragStart(event, i)}
                  ondragend={handleFieldDragEnd}
                >
                  <GripVertical class="size-4" />
                </button>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="font-medium">{field.label || field.name}</span>
                    {#if field.required}
                      <span
                        class="rounded bg-orange-500/10 px-1.5 py-0.5 text-[10px] font-medium text-orange-600 dark:text-orange-400"
                        >required</span
                      >
                    {/if}
                    {#if field.unique}
                      <span
                        class="rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] font-medium text-blue-600 dark:text-blue-400"
                        >unique</span
                      >
                    {/if}
                    {#if field.localized}
                      <span
                        class="rounded bg-green-500/10 px-1.5 py-0.5 text-[10px] font-medium text-green-600 dark:text-green-400"
                        >localized</span
                      >
                    {/if}
                  </div>
                  <p class="text-xs text-muted-foreground">
                    {field.name}
                    <span class="text-muted-foreground/60">·</span>
                    {FIELD_TYPES.find((t) => t.value === field.type)?.label ??
                      field.type}
                    {#if field.type === "relation" && field.cardinality}
                      <span class="text-muted-foreground/60">·</span>
                      {field.cardinality.replace(/_/g, " ")}
                    {/if}
                  </p>
                </div>
                <div class="flex items-center gap-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => moveField(i, -1)}
                    disabled={i === 0}
                  >
                    <ChevronUp class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => moveField(i, 1)}
                    disabled={i === fields.length - 1}
                  >
                    <ChevronDown class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0"
                    onclick={() => openEditField(i)}
                  >
                    <Pencil class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0 text-destructive hover:text-destructive"
                    onclick={() => removeField(i)}
                  >
                    <Trash2 class="size-4" />
                  </Button>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <!-- Localization -->
    <Card.Root>
      <Card.Header>
        <div class="flex items-center gap-3">
          <div class="flex size-9 items-center justify-center rounded-lg bg-primary/10">
            <Languages class="size-4 text-primary" />
          </div>
          <div>
            <Card.Title>Localization</Card.Title>
            <Card.Description>Enable multi-language content for this collection</Card.Description>
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-4">
        {#if !spaceLocalizationEnabled}
          <div class="rounded-lg border border-amber-500/20 bg-amber-500/5 p-3 text-xs text-muted-foreground">
            Space-level localization is currently disabled. This collection setting is preserved, but translation workflows stay hidden until localization is re-enabled in the space settings.
          </div>
        {:else if spaceLocaleCount < 2}
          <div class="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
            Add at least one more locale in space settings before this collection can have visible translation workflows.
          </div>
        {/if}
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Enable localization</p>
            <p class="text-xs text-muted-foreground">
              Preserve translation support for this collection when space-level localization is active
            </p>
          </div>
          <Switch
            checked={localizationEnabled}
            onCheckedChange={(v) => {
              localizationEnabled = v;
              hasChanges = true;
            }}
          />
        </div>
        {#if localizationEnabled}
          <div class="rounded-lg border border-dashed p-3">
            <p class="text-xs text-muted-foreground">
              <Globe class="mb-0.5 mr-1 inline size-3" />
              Mark individual fields as "Localizable" to allow per-language values.
              Non-localized fields are shared across all translations.
              Configure available languages in
              <button class="text-primary underline" onclick={() => navigate("/settings/localization")}>
                Localization settings
              </button>.
            </p>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <!-- Collection settings -->
    <Card.Root>
      <Card.Header>
        <div class="flex items-center gap-3">
          <div class="flex size-9 items-center justify-center rounded-lg bg-muted">
            <ListChecks class="size-4 text-muted-foreground" />
          </div>
          <div>
            <Card.Title>Collection Settings</Card.Title>
            <Card.Description>Entry statuses and versioning</Card.Description>
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="space-y-3 rounded-lg border p-4">
          <div class="space-y-2">
            <p class="text-sm font-medium">Version history</p>
            <p class="text-xs text-muted-foreground">
              Choose how much saved history this collection keeps around the main draft and published snapshot.
            </p>
          </div>
          <Select.Root
            type="single"
            value={versioningMode}
            onValueChange={(value) => {
              if (value) {
                versioningMode = value as CollectionSettings["versioning"]["mode"];
                hasChanges = true;
              }
            }}
          >
            <Select.Trigger class="w-full">
              {VERSIONING_OPTIONS.find((option) => option.value === versioningMode)?.label ?? "Select versioning mode"}
            </Select.Trigger>
            <Select.Content>
              {#each VERSIONING_OPTIONS as option}
                <Select.Item value={option.value}>{option.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
          <div class="rounded-lg border bg-muted/20 p-3">
            <p class="text-sm font-medium">
              {VERSIONING_OPTIONS.find((option) => option.value === versioningMode)?.label}
            </p>
            <p class="mt-1 text-xs text-muted-foreground">
              {VERSIONING_OPTIONS.find((option) => option.value === versioningMode)?.description}
            </p>
          </div>
        </div>

        <div class="space-y-4 rounded-lg border p-4">
          <div>
            <p class="text-sm font-medium">Editor experience</p>
            <p class="mt-1 text-xs text-muted-foreground">
              Define authoring, locking, proposal, and source capabilities for this collection.
            </p>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Source modes</p>
              <div class="space-y-3">
                <div class="flex items-start justify-between gap-4">
                  <div>
                    <p class="text-sm">Visual editor</p>
                    <p class="text-xs text-muted-foreground">Primary WYSIWYG editing experience.</p>
                  </div>
                  <Switch
                    checked={editorSettings.source_modes.includes("visual")}
                    onCheckedChange={(checked) => toggleSourceMode("visual", checked)}
                  />
                </div>
                <div class="flex items-start justify-between gap-4">
                  <div>
                    <p class="text-sm">Source mode</p>
                    <p class="text-xs text-muted-foreground">Allow expert users to switch to source-oriented editing later.</p>
                  </div>
                  <Switch
                    checked={editorSettings.source_modes.includes("source")}
                    onCheckedChange={(checked) => toggleSourceMode("source", checked)}
                  />
                </div>
              </div>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Locking policy</p>
              <Select.Root
                type="single"
                value={editorSettings.locking_policy}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("locking_policy", value as CollectionEditorSettings["locking_policy"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.locking_policy === "inherit"
                    ? "Inherit space default"
                    : editorSettings.locking_policy === "soft_warning"
                        ? "Soft warning"
                        : editorSettings.locking_policy === "lease_takeover"
                          ? "Takeover lock"
                        : "Hard lock"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="inherit">Inherit space default</Select.Item>
                  <Select.Item value="soft_warning">Soft warning</Select.Item>
                  <Select.Item value="lease_takeover">Takeover lock</Select.Item>
                  <Select.Item value="hard_lock">Hard lock</Select.Item>
                </Select.Content>
              </Select.Root>
              <p class="text-xs text-muted-foreground">
                Soft warning matches the default collaborative flow. Use takeover or hard lock only for collections that genuinely need exclusive editing.
              </p>
            </div>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Proposal mode</p>
              <Select.Root
                type="single"
                value={editorSettings.proposal_mode}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("proposal_mode", value as CollectionEditorSettings["proposal_mode"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.proposal_mode === "open"
                    ? "Open proposals"
                    : editorSettings.proposal_mode === "trusted_only"
                      ? "Trusted contributors"
                      : "Disabled"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="disabled">Disabled</Select.Item>
                  <Select.Item value="trusted_only">Trusted contributors</Select.Item>
                  <Select.Item value="open">Open proposals</Select.Item>
                </Select.Content>
              </Select.Root>
              <p class="text-xs text-muted-foreground">
                Disabled keeps direct editing only. Trusted limits proposals to trusted signed-in roles. Open allows any signed-in member with proposal permissions to contribute without direct entry editing.
              </p>
              {#if editorSettings.proposal_mode !== "disabled"}
                <div class="mt-4 space-y-2 border-t pt-4">
                  <p class="text-sm font-medium">Base snapshot retention</p>
                  <div class="flex items-center gap-3">
                    <Input
                      type="number"
                      min="0"
                      value={editorSettings.proposal_base_snapshot_retention_days ?? ""}
                      placeholder="Inherit"
                      class="w-28"
                      oninput={(event) => updateProposalRetentionOverride((event.currentTarget as HTMLInputElement).value)}
                    />
                    <span class="text-xs text-muted-foreground">days after merge or rejection</span>
                  </div>
                  <p class="text-xs leading-5 text-muted-foreground">
                    Leave blank to inherit the space default. Use 0 only when this collection should keep decided proposal bases forever.
                  </p>
                </div>
              {/if}
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Translation completion</p>
              <Select.Root
                type="single"
                value={editorSettings.translation_completion_policy}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting(
                      "translation_completion_policy",
                      value as CollectionEditorSettings["translation_completion_policy"],
                    );
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.translation_completion_policy === "require_all_locales_live"
                    ? "All locales live"
                    : editorSettings.translation_completion_policy === "require_all_locales_present"
                      ? "All locales present"
                      : "Optional"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="optional">Optional</Select.Item>
                  <Select.Item value="require_all_locales_present">Require all locales present</Select.Item>
                  <Select.Item value="require_all_locales_live">Require all locales live</Select.Item>
                </Select.Content>
              </Select.Root>
              <p class="text-xs text-muted-foreground">
                Applies only to localized collections. Use it to keep publish and schedule actions blocked until the required locale coverage exists.
              </p>
            </div>
          </div>

          <div class="space-y-2 rounded-lg border p-4">
            <p class="text-sm font-medium">Collection node whitelist</p>
            <p class="text-xs text-muted-foreground">
              Optional comma-separated default allowed nodes for document fields in this collection. Field-level allowed nodes still take precedence.
            </p>
            <Input
              value={(editorSettings.node_whitelist ?? []).join(", ")}
              oninput={(event) =>
                updateEditorSetting(
                  "node_whitelist",
                  parseWhitelist((event.currentTarget as HTMLInputElement).value),
                )}
              placeholder="heading, paragraph, quote, code, image"
            />
            <p class="text-xs text-muted-foreground">
              Built-in canonical nodes are {builtinDocumentNodeSurfaceSummary().toLowerCase()}. Use the chips below for the supported set, and keep custom extension node keys in the input when needed.
            </p>
            <div class="flex flex-wrap gap-2">
              {#each BUILTIN_DOCUMENT_NODE_DEFINITIONS as node}
                <button
                  type="button"
                  class={`rounded-full border px-3 py-1.5 text-xs transition-colors ${selectedBuiltinWhitelist.some((item) => item.key === node.key) ? "border-primary bg-primary text-primary-foreground" : "bg-muted text-muted-foreground hover:bg-muted/80"}`}
                  onclick={() => toggleBuiltinWhitelistNode(node.key)}
                >
                  {node.label}
                </button>
              {/each}
            </div>
            {#if selectedBuiltinWhitelist.length > 0 || customWhitelistEntries.length > 0}
              <div class="space-y-2 rounded-md border bg-muted/20 px-3 py-3">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="text-xs font-medium text-foreground">Current whitelist</p>
                  {#if selectedBuiltinWhitelist.length > 0}
                    <Button type="button" variant="ghost" size="sm" class="h-6 px-2 text-[11px]" onclick={clearBuiltinWhitelist}>
                      Clear built-ins
                    </Button>
                  {/if}
                </div>
                <div class="flex flex-wrap gap-2">
                  {#each selectedBuiltinWhitelist as node}
                    <Badge variant="default" class="text-[10px]">
                      {node.label}
                    </Badge>
                  {/each}
                  {#each customWhitelistEntries as nodeKey}
                    <Badge variant="outline" class="text-[10px]">
                      {builtinDocumentNodeLabel(nodeKey)}
                    </Badge>
                  {/each}
                </div>
              </div>
            {/if}
          </div>

          <div class="space-y-3 rounded-lg border p-4">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Editor layout</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  Choose where each field appears in the entry editor. Main canvas supports full or half width only.
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => {
                  editorLayout = defaultEditorLayoutForFields(fields);
                  hasChanges = true;
                }}
                disabled={fields.length === 0}
              >
                Reset defaults
              </Button>
            </div>

            {#if fields.length === 0}
              <p class="rounded-md border border-dashed px-3 py-4 text-sm text-muted-foreground">
                Add fields before configuring editor layout.
              </p>
            {:else}
              <div class="space-y-4">
                {#each editorLayoutGroups as group}
                  <section class="rounded-md border">
                    <div class="flex items-center justify-between gap-3 border-b px-3 py-2.5">
                      <div>
                        <h4 class="text-sm font-medium text-foreground">{group.label}</h4>
                        <p class="text-xs text-muted-foreground">
                          {group.value === "main"
                            ? "Primary authoring fields. Full and half width are available here."
                            : group.value === "rail"
                              ? "Supporting fields shown beside the editor on desktop."
                              : "Lower-priority fields collapsed below the canvas."}
                        </p>
                      </div>
                      <Badge variant="secondary" class="text-[10px]">{group.count}</Badge>
                    </div>

                    {#if group.count === 0}
                      <p class="px-3 py-4 text-sm text-muted-foreground">
                        No fields assigned.
                      </p>
                    {:else}
                      <div class="divide-y">
                        {#each group.sections as section}
                          <div>
                            <div class="bg-muted/30 px-3 py-2 text-xs font-medium text-muted-foreground">
                              {section.label}
                            </div>
                            <div class="overflow-x-auto">
                              <table class="w-full min-w-[760px] text-left text-sm">
                                <thead class="border-b text-xs text-muted-foreground">
                                  <tr>
                                    <th class="py-2 pl-3 pr-4 font-medium">Field</th>
                                    <th class="px-4 py-2 font-medium">Placement</th>
                                    <th class="px-4 py-2 font-medium">Section</th>
                                    <th class="px-4 py-2 font-medium">Width</th>
                                    <th class="py-2 pl-4 pr-3 font-medium">Type</th>
                                  </tr>
                                </thead>
                                <tbody class="divide-y">
                                  {#each section.fields as field}
                                    {@const assignment = editorLayoutAssignment(field.name)}
                                    <tr>
                                      <td class="py-3 pl-3 pr-4">
                                        <div class="min-w-0">
                                          <p class="truncate font-medium text-foreground">{fieldDisplayName(field)}</p>
                                          <p class="truncate font-mono text-xs text-muted-foreground">{field.name}</p>
                                        </div>
                                      </td>
                                      <td class="px-4 py-3">
                                        <Select.Root
                                          type="single"
                                          value={assignment.zone}
                                          onValueChange={(value) => {
                                            if (value) {
                                              updateEditorLayoutField(field.name, {
                                                zone: value as CollectionEditorLayoutZone,
                                              });
                                            }
                                          }}
                                        >
                                          <Select.Trigger class="w-44">
                                            {EDITOR_LAYOUT_PLACEMENTS.find((item) => item.value === assignment.zone)?.label ?? "Main canvas"}
                                          </Select.Trigger>
                                          <Select.Content>
                                            {#each EDITOR_LAYOUT_PLACEMENTS as placement}
                                              <Select.Item value={placement.value}>{placement.label}</Select.Item>
                                            {/each}
                                          </Select.Content>
                                        </Select.Root>
                                      </td>
                                      <td class="px-4 py-3">
                                        <Input
                                          class="w-48"
                                          value={assignment.sectionLabel}
                                          onchange={(event) => {
                                            updateEditorLayoutField(field.name, {
                                              sectionLabel: event.currentTarget.value,
                                            });
                                          }}
                                          placeholder={defaultLayoutSectionLabel(assignment.zone)}
                                        />
                                      </td>
                                      <td class="px-4 py-3">
                                        <Select.Root
                                          type="single"
                                          value={assignment.width}
                                          onValueChange={(value) => {
                                            if (value) {
                                              updateEditorLayoutField(field.name, {
                                                width: value as CollectionEditorLayoutWidth,
                                              });
                                            }
                                          }}
                                        >
                                          <Select.Trigger class="w-32" disabled={assignment.zone !== "main"}>
                                            {assignment.zone === "main"
                                              ? EDITOR_LAYOUT_WIDTHS.find((item) => item.value === assignment.width)?.label ?? "Full"
                                              : "-"}
                                          </Select.Trigger>
                                          <Select.Content>
                                            {#each EDITOR_LAYOUT_WIDTHS as widthOption}
                                              <Select.Item value={widthOption.value}>{widthOption.label}</Select.Item>
                                            {/each}
                                          </Select.Content>
                                        </Select.Root>
                                      </td>
                                      <td class="py-3 pl-4 pr-3 text-xs text-muted-foreground">
                                        {fieldTypeLabel(field)}
                                      </td>
                                    </tr>
                                  {/each}
                                </tbody>
                              </table>
                            </div>
                          </div>
                        {/each}
                      </div>
                    {/if}
                  </section>
                {/each}
              </div>
            {/if}
          </div>
        </div>

        <div class="space-y-3 rounded-lg border p-4">
          <div>
            <p class="text-sm font-medium">Additional statuses</p>
            <p class="mt-1 text-xs text-muted-foreground">
              Add collection-specific workflow statuses alongside the system defaults: draft, scheduled, published, and archived.
            </p>
          </div>

          <div class="grid gap-3 sm:grid-cols-[1fr_1fr_auto]">
            <Input
              placeholder="Status label"
              bind:value={newStatusLabel}
            />
            <Input
              placeholder={normalizeStatusValue(newStatusLabel) || "status_value"}
              bind:value={newStatusValue}
            />
            <Button type="button" variant="outline" onclick={addStatus}>
              Add status
            </Button>
          </div>

          <div class="flex flex-wrap gap-2">
            {#each [
              { value: "draft", label: "Draft" },
              { value: "scheduled", label: "Scheduled" },
              { value: "published", label: "Published" },
              { value: "archived", label: "Archived" },
            ] as status}
              <span class="rounded-full border bg-muted px-3 py-1 text-xs text-muted-foreground">
                {status.label}
              </span>
            {/each}
            {#each additionalStatuses as status}
              <span class="inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/5 px-3 py-1 text-xs">
                <span>{status.label}</span>
                <span class="text-muted-foreground">({status.value})</span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-foreground"
                  onclick={() => removeStatus(status.value)}
                  aria-label={`Remove ${status.label}`}
                >
                  <Trash2 class="size-3" />
                </button>
              </span>
            {/each}
          </div>

          {#if additionalStatuses.length === 0}
            <p class="text-xs text-muted-foreground">
              No extra statuses yet. Add custom workflow steps like <code>needs_assets</code> or <code>legal_hold</code>.
            </p>
          {/if}
        </div>

        <div class="space-y-3 rounded-lg border p-4">
          <div>
            <p class="text-sm font-medium">Comment policy override</p>
            <p class="mt-1 text-xs text-muted-foreground">
              Inherit the space-level defaults, or customize comment behavior just for this collection.
            </p>
          </div>

          <Select.Root
            type="single"
            value={commentSettings.mode}
            onValueChange={(value) => {
              if (value) {
                commentSettings = {
                  ...commentSettings,
                  mode: value as "inherit" | "custom",
                };
                hasChanges = true;
              }
            }}
          >
            <Select.Trigger class="w-full sm:w-72">
              {commentSettings.mode === "custom"
                ? "Custom override"
                : "Inherit space defaults"}
            </Select.Trigger>
            <Select.Content>
              <Select.Item value="inherit">Inherit space defaults</Select.Item>
              <Select.Item value="custom">Custom override</Select.Item>
            </Select.Content>
          </Select.Root>

          {#if commentSettings.mode === "custom"}
            <div class="grid gap-4 md:grid-cols-2">
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Enable comments</p><p class="text-xs text-muted-foreground">Show comments for this collection.</p></div><Switch checked={commentSettings.policy.enabled} onCheckedChange={(checked) => updateCommentPolicy("enabled", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Replies</p><p class="text-xs text-muted-foreground">Allow threaded replies on collection entries.</p></div><Switch checked={commentSettings.policy.replies_enabled} onCheckedChange={(checked) => updateCommentPolicy("replies_enabled", checked)} /></div></div>

              <div class="space-y-2 rounded-lg border p-4">
                <p class="text-sm font-medium">Moderation mode</p>
                <Select.Root
                  type="single"
                  value={commentSettings.policy.moderation_mode}
                  onValueChange={(value) => {
                    if (value) {
                      updateCommentPolicy(
                        "moderation_mode",
                        value as "premoderated" | "auto_approve",
                      );
                    }
                  }}
                >
                  <Select.Trigger class="w-full">
                    {commentSettings.policy.moderation_mode === "auto_approve"
                      ? "Auto approve"
                      : "Pre-moderated"}
                  </Select.Trigger>
                  <Select.Content>
                    <Select.Item value="premoderated">Pre-moderated</Select.Item>
                    <Select.Item value="auto_approve">Auto approve</Select.Item>
                  </Select.Content>
                </Select.Root>
              </div>

              <div class="space-y-2 rounded-lg border p-4">
                <p class="text-sm font-medium">Rate limit</p>
                <Select.Root
                  type="single"
                  value={commentSettings.policy.rate_limit}
                  onValueChange={(value) => {
                    if (value) {
                      updateCommentPolicy(
                        "rate_limit",
                        value as "relaxed" | "standard" | "strict",
                      );
                    }
                  }}
                >
                  <Select.Trigger class="w-full">
                    {commentSettings.policy.rate_limit[0].toUpperCase() +
                      commentSettings.policy.rate_limit.slice(1)}
                  </Select.Trigger>
                  <Select.Content>
                    <Select.Item value="relaxed">Relaxed</Select.Item>
                    <Select.Item value="standard">Standard</Select.Item>
                    <Select.Item value="strict">Strict</Select.Item>
                  </Select.Content>
                </Select.Root>
              </div>

              <label class="space-y-2 rounded-lg border p-4">
                <span class="text-sm font-medium">Max nesting depth</span>
                <Input type="number" min="1" max="8" value={commentSettings.policy.max_nesting_depth} oninput={(event) => updateCommentPolicy("max_nesting_depth", Number((event.currentTarget as HTMLInputElement).value || 1))} disabled={!commentSettings.policy.replies_enabled} />
              </label>
              <label class="space-y-2 rounded-lg border p-4">
                <span class="text-sm font-medium">Max links per comment</span>
                <Input type="number" min="0" max="20" value={commentSettings.policy.max_links} oninput={(event) => updateCommentPolicy("max_links", Number((event.currentTarget as HTMLInputElement).value || 0))} />
              </label>
              <label class="space-y-2 rounded-lg border p-4">
                <span class="text-sm font-medium">Close after days</span>
                <Input type="number" min="0" value={commentSettings.policy.close_after_days} oninput={(event) => updateCommentPolicy("close_after_days", Number((event.currentTarget as HTMLInputElement).value || 0))} />
              </label>

              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Allow anonymous comments</p><p class="text-xs text-muted-foreground">Visitors can comment without a CMS login.</p></div><Switch checked={commentSettings.policy.anonymous_allowed} disabled={commentSettings.policy.require_login} onCheckedChange={(checked) => updateCommentPolicy("anonymous_allowed", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Require email</p><p class="text-xs text-muted-foreground">Collect emails on public comments.</p></div><Switch checked={commentSettings.policy.email_required} onCheckedChange={(checked) => updateCommentPolicy("email_required", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Spam heuristics</p><p class="text-xs text-muted-foreground">Reject duplicate or suspicious repeated submissions.</p></div><Switch checked={commentSettings.policy.spam_check_enabled} onCheckedChange={(checked) => updateCommentPolicy("spam_check_enabled", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Require login</p><p class="text-xs text-muted-foreground">Only authenticated CMS users can comment.</p></div><Switch checked={commentSettings.policy.require_login} onCheckedChange={(checked) => updateCommentPolicy("require_login", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Published entries only</p><p class="text-xs text-muted-foreground">Restrict comments to published entries.</p></div><Switch checked={commentSettings.policy.published_only} onCheckedChange={(checked) => updateCommentPolicy("published_only", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Automation events</p><p class="text-xs text-muted-foreground">Emit new-comment events to flows and webhooks.</p></div><Switch checked={commentSettings.policy.emit_automation_events} onCheckedChange={(checked) => updateCommentPolicy("emit_automation_events", checked)} /></div></div>
              <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Notification email</p><p class="text-xs text-muted-foreground">Send a new-comment email using the space email settings.</p></div><Switch checked={commentSettings.policy.notification_email_enabled} onCheckedChange={(checked) => updateCommentPolicy("notification_email_enabled", checked)} /></div></div>
            </div>
          {/if}
        </div>
      </Card.Content>
    </Card.Root>

    <!-- Collection info card -->
    <Card.Root>
      <Card.Header>
        <Card.Title>Collection info</Card.Title>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <label for="col-info-label" class="text-sm font-medium">Label</label>
            <Input id="col-info-label" value={collection?.label ?? ""} disabled />
          </div>
          <div class="space-y-2">
            <label for="col-info-name" class="text-sm font-medium">API name</label>
            <Input id="col-info-name" value={collection?.name ?? ""} disabled />
          </div>
        </div>
        <p class="text-xs text-muted-foreground">
          Label and API name are fixed here for now. Schema, localization, statuses, and versioning changes can be saved.
        </p>
      </Card.Content>
    </Card.Root>

    <!-- Danger zone -->
    <Card.Root class="border-destructive/30">
      <Card.Header>
        <Card.Title class="text-destructive">Danger Zone</Card.Title>
      </Card.Header>
      <Card.Content class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Delete this collection</p>
          <p class="text-xs text-muted-foreground">
            Delete the collection once it is no longer referenced or in use.
          </p>
        </div>
        <Button
          variant="destructive"
          size="sm"
          onclick={() => (showDeleteDialog = true)}
        >
          <Trash2 class="mr-2 size-4" />
          Delete collection
        </Button>
      </Card.Content>
    </Card.Root>
  {/if}
</div>

<!-- Field editor dialog -->
<Dialog.Root
  bind:open={showFieldEditor}
  onOpenChange={(open) => {
    if (!open) fieldDraft = emptyField();
  }}
>
  <Dialog.Content
    class="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-lg"
  >
    <Dialog.Header>
      <Dialog.Title>
        {editingIndex >= 0 ? "Edit field" : "Add field"}
      </Dialog.Title>
      <Dialog.Description>
        Configure the field properties
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        saveField();
      }}
      class="space-y-4"
    >
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <label for="field-label" class="text-sm font-medium">Label</label>
          <Input
            id="field-label"
            placeholder="e.g. Title"
            bind:value={fieldDraft.label}
            required
          />
        </div>
        <div class="space-y-2">
          <label for="field-name" class="text-sm font-medium">API name</label>
          <Input
            id="field-name"
            placeholder={autoFieldName(fieldDraft.label) || "auto-generated"}
            bind:value={fieldDraft.name}
          />
        </div>
      </div>

      <div class="space-y-2">
        <label for="field-type" class="text-sm font-medium">Type</label>
        <Select.Root
          type="single"
          value={fieldDraft.type}
          onValueChange={(v) => {
            if (v) {
              fieldDraft.type = v;
              fieldDraft.config = defaultExtensionConfig(v);
            }
          }}
        >
          <Select.Trigger class="w-full">
            {FIELD_TYPES.find((t) => t.value === fieldDraft.type)?.label ??
              "Select type"}
          </Select.Trigger>
          <Select.Content>
            {#each FIELD_TYPES as ft}
              <Select.Item value={ft.value}>
                <div>
                  <div>{ft.label}</div>
                  <div class="text-xs text-muted-foreground">
                    {ft.description}
                  </div>
                </div>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      {#if fieldDraft.type === "relation"}
        <div class="space-y-2">
          <label for="field-target" class="text-sm font-medium">
            Target collection
          </label>
          <Select.Root
            type="single"
            value={fieldDraft.target ?? ""}
            onValueChange={(v) => {
              if (v) fieldDraft.target = v;
            }}
          >
            <Select.Trigger class="w-full">
              {fieldDraft.target || "Select collection"}
            </Select.Trigger>
            <Select.Content>
              {#each app.collections as col}
                <Select.Item value={col.name}>{col.label || col.name}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>

        <div class="space-y-2">
          <label for="field-cardinality" class="text-sm font-medium">
            Relation cardinality
          </label>
          <Select.Root
            type="single"
            value={fieldDraft.cardinality ?? "many_to_one"}
            onValueChange={(v) => {
              if (v) fieldDraft.cardinality = v as CollectionField["cardinality"];
            }}
          >
            <Select.Trigger class="w-full">
              {RELATION_CARDINALITIES.find((option) => option.value === (fieldDraft.cardinality ?? "many_to_one"))?.label ?? "Select cardinality"}
            </Select.Trigger>
            <Select.Content>
              {#each RELATION_CARDINALITIES as option}
                <Select.Item value={option.value}>
                  <div>
                    <div>{option.label}</div>
                    <div class="text-xs text-muted-foreground">
                      {option.description}
                    </div>
                  </div>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      {/if}

      {#if extensionConfigFields().length > 0}
        <div class="space-y-3 rounded-lg border p-3">
          <div>
            <p class="text-sm font-medium">Extension settings</p>
            <p class="text-xs text-muted-foreground">
              Configure how this custom field behaves in the editor.
            </p>
          </div>
          {#each extensionConfigFields() as setting (setting.key)}
            <div class="space-y-2">
              {#if setting.type === "boolean"}
                <label class="flex items-center justify-between">
                  <div>
                    <p class="text-sm font-medium">{setting.label}</p>
                    {#if setting.description}
                      <p class="text-xs text-muted-foreground">{setting.description}</p>
                    {/if}
                  </div>
                  <Switch
                    bind:checked={
                      () => fieldDraft.config?.[setting.key] === true,
                      (value) => updateFieldConfig(setting.key, value)
                    }
                  />
                </label>
              {:else if setting.type === "select"}
                <label class="space-y-2">
                  <span class="text-sm font-medium">{setting.label}</span>
                  <select
                    class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    value={stringValue(fieldDraft.config?.[setting.key] ?? setting.default)}
                    onchange={(e) => updateFieldConfig(setting.key, e.currentTarget.value)}
                  >
                    {#each setting.options ?? [] as option}
                      <option value={option}>{option}</option>
                    {/each}
                  </select>
                  {#if setting.description}
                    <p class="text-xs text-muted-foreground">{setting.description}</p>
                  {/if}
                </label>
              {:else if setting.type === "textarea"}
                <label class="space-y-2">
                  <span class="text-sm font-medium">{setting.label}</span>
                  <textarea
                    rows="4"
                    class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    placeholder={setting.placeholder ?? ""}
                    value={stringValue(fieldDraft.config?.[setting.key] ?? setting.default)}
                    oninput={(e) => updateFieldConfig(setting.key, e.currentTarget.value)}
                  ></textarea>
                  {#if setting.description}
                    <p class="text-xs text-muted-foreground">{setting.description}</p>
                  {/if}
                </label>
              {:else}
                <label class="space-y-2">
                  <span class="text-sm font-medium">{setting.label}</span>
                  <Input
                    type={setting.type === "number" ? "number" : setting.secret ? "password" : "text"}
                    placeholder={setting.placeholder ?? ""}
                    value={setting.type === "number"
                      ? numberValue(fieldDraft.config?.[setting.key] ?? setting.default)
                      : stringValue(fieldDraft.config?.[setting.key] ?? setting.default)}
                    oninput={(e) => updateFieldConfig(
                      setting.key,
                      setting.type === "number" ? Number(e.currentTarget.value) : e.currentTarget.value,
                    )}
                  />
                  {#if setting.description}
                    <p class="text-xs text-muted-foreground">{setting.description}</p>
                  {/if}
                </label>
              {/if}
            </div>
          {/each}
        </div>
      {/if}

      <Separator />

      <div class="flex flex-col gap-4">
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Required</p>
            <p class="text-xs text-muted-foreground">
              Entry cannot be saved without this field
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.required ?? false,
            (v) => (fieldDraft.required = v)
          } />
        </label>
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Unique</p>
            <p class="text-xs text-muted-foreground">
              No two entries can have the same value
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.unique ?? false,
            (v) => (fieldDraft.unique = v)
          } />
        </label>
        <label class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium">Localizable</p>
            <p class="text-xs text-muted-foreground">
              Can have different values per language when collection localization is enabled
            </p>
          </div>
          <Switch bind:checked={
            () => fieldDraft.localized ?? false,
            (v) => (fieldDraft.localized = v)
          } disabled={!canMarkFieldLocalized()} />
        </label>
        {#if !canMarkFieldLocalized()}
          <p class="text-xs text-muted-foreground">
            Enable localization for the collection before marking individual fields as localizable.
          </p>
        {/if}
      </div>

      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showFieldEditor = false)}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={!fieldDraft.label}>
          {editingIndex >= 0 ? "Update field" : "Add field"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Delete collection dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete collection</AlertDialog.Title>
      <AlertDialog.Description>
        Delete "{collection?.label ?? collectionName}"? Deletion is blocked while the collection still has entries,
        is referenced by relation fields, or is used by site settings.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleDeleteCollection}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete collection"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
