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
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import * as Tabs from "$lib/components/ui/tabs";
  import { onMount, untrack } from "svelte";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import { Separator } from "$lib/components/ui/separator";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { BUILTIN_DOCUMENT_NODE_DEFINITIONS } from "$lib/editor/document-node-support";
  import {
    ArrowLeft,
    Plus,
    GripVertical,
    Pencil,
    Trash2,
    ChevronDown,
    ChevronUp,
  } from "@lucide/svelte";
  let {
    collectionName = "",
  }: {
    collectionName: string;
  } = $props();
  let collection: Collection | null = $state(null);
  let activeTab = $state("fields");
  let loadError = $state("");
  let saveError = $state("");
  let deleteError = $state("");
  let fieldError = $state("");
  let label = $state("");
  let loadToken = 0;
  let removeFieldIndex = $state<number | null>(null);
  let canManage = $derived(app.currentSpace?.capabilities?.manage_collections ?? false);
  const commentToggles = [
    { key: "enabled", label: "Enable comments" },
    { key: "replies_enabled", label: "Allow replies" },
    { key: "require_login", label: "Require login", hint: "Only signed-in CMS users can comment." },
    { key: "anonymous_allowed", label: "Allow anonymous comments" },
    { key: "email_required", label: "Require email" },
    {
      key: "spam_check_enabled",
      label: "Spam checks",
      hint: "Reject duplicate or suspicious repeated submissions.",
    },
    { key: "published_only", label: "Published entries only" },
    {
      key: "emit_automation_events",
      label: "Automation events",
      hint: "Send new-comment events to flows and webhooks.",
    },
    {
      key: "notification_email_enabled",
      label: "Email notifications",
      hint: "Use the space email settings.",
    },
  ] as const;
  onMount(() => {
    const warn = (event: BeforeUnloadEvent) => {
      if (hasChanges) event.preventDefault();
    };
    window.addEventListener("beforeunload", warn);
    return () => {
      loadToken++;
      window.removeEventListener("beforeunload", warn);
    };
  });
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
      description:
        "Keep the full saved timeline and the latest published snapshot for compare and rollback.",
    },
    {
      value: "timeline",
      label: "Full History",
      description:
        "Keep every saved revision. Published compare still uses the latest published save.",
    },
    {
      value: "snapshot_latest",
      label: "Latest Save + Published Snapshot",
      description:
        "Keep the current save plus the latest published snapshot without a long timeline.",
    },
    {
      value: "none",
      label: "Published Snapshot Only",
      description:
        "Keep only the latest published snapshot. Draft vs published compare still works, but older restores do not.",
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
    const assignment = new Map<
      string,
      {
        zone: CollectionEditorLayoutZone;
        width: CollectionEditorLayoutWidth;
        sectionLabel: string;
      }
    >();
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
    return layoutFromAssignments(
      sourceFields.map((field) => {
        const current = assignment.get(field.name);
        return {
          field,
          zone: current?.zone ?? "main",
          width: current?.width ?? defaultFieldWidth(field),
          sectionLabel: current?.sectionLabel ?? defaultLayoutSectionLabel(current?.zone ?? "main"),
        };
      }),
    );
  }
  function layoutFromAssignments(
    assignments: Array<{
      field: CollectionField;
      zone: CollectionEditorLayoutZone;
      width: CollectionEditorLayoutWidth;
      sectionLabel: string;
    }>,
  ): CollectionEditorLayout {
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
      const nextZone = field.name === fieldName ? (patch.zone ?? current.zone) : current.zone;
      const nextWidth = field.name === fieldName ? (patch.width ?? current.width) : current.width;
      const nextSectionLabel =
        field.name === fieldName
          ? (patch.sectionLabel ??
            (patch.zone && patch.zone !== current.zone
              ? defaultLayoutSectionLabel(nextZone)
              : current.sectionLabel))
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
        fields: section.fields.map((field) =>
          field.name === oldName ? { ...field, name: newName } : field,
        ),
      })),
    };
  }
  function syncEditorLayoutToFields(nextFields = fields) {
    editorLayout = normalizeEditorLayout(editorLayout, nextFields);
  }
  // Track only the route and space; editing the draft must not reload it.
  $effect(() => {
    const slug = app.currentSpace?.slug;
    const name = collectionName;
    if (slug && name) untrack(() => loadCollection(slug, name));
  });
  async function loadCollection(slug = app.currentSpace?.slug, name = collectionName) {
    if (!slug) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    saveError = "";
    collection = null;
    hasChanges = false;
    showFieldEditor = false;
    showDeleteDialog = false;
    activeTab = "fields";
    removeFieldIndex = null;
    newStatusLabel = "";
    newStatusValue = "";
    try {
      const [res, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(slug, name),
        spacesApi.get(slug),
        extensionsApi.list(slug),
      ]);
      if (token !== loadToken) return;
      label = res.collection.label;
      collection = res.collection;
      fields = [...(res.collection.schema?.fields ?? [])];
      localizationEnabled = res.collection.schema?.localized ?? false;
      additionalStatuses = [...(res.collection.settings?.additional_statuses ?? [])];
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
      if (token === loadToken)
        loadError = err instanceof Error ? err.message : "Could not load collection.";
    } finally {
      if (token === loadToken) loading = false;
    }
  }
  function openAddField() {
    fieldError = "";
    editingIndex = -1;
    fieldDraft = emptyField();
    showFieldEditor = true;
  }
  function openEditField(index: number) {
    fieldError = "";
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
    fieldError = "";
    fieldDraft.label = fieldDraft.label.trim();
    fieldDraft.name = (fieldDraft.name || autoFieldName(fieldDraft.label)).trim().toLowerCase();
    if (!fieldDraft.label) {
      fieldError = "Enter a field label.";
      return;
    }
    if (!/^[a-z][a-z0-9_]*$/.test(fieldDraft.name)) {
      fieldError =
        "API names must start with a letter and use lowercase letters, numbers, or underscores.";
      return;
    }
    if (fields.some((field, index) => index !== editingIndex && field.name === fieldDraft.name)) {
      fieldError = `A field named "${fieldDraft.name}" already exists.`;
      return;
    }
    if (fieldDraft.type === "relation" && !fieldDraft.target) {
      fieldError = "Choose a target collection.";
      return;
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
    const fromIndex = draggedFieldIndex ?? Number(event.dataTransfer?.getData("text/plain"));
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
    if (!app.currentSpace || !collection || !canManage || saving || deleting) return;
    if (!fields.length) {
      activeTab = "fields";
      saveError = "Add at least one field before saving.";
      return;
    }
    if (!label.trim()) {
      activeTab = "general";
      saveError = "Enter a collection label in General.";
      return;
    }
    if (commentSettings.mode === "custom") {
      const policy = commentSettings.policy;
      if (
        !Number.isInteger(policy.max_nesting_depth) ||
        policy.max_nesting_depth < 1 ||
        policy.max_nesting_depth > 8 ||
        !Number.isInteger(policy.max_links) ||
        policy.max_links < 0 ||
        policy.max_links > 20 ||
        !Number.isInteger(policy.close_after_days) ||
        policy.close_after_days < 0
      ) {
        activeTab = "comments";
        saveError =
          "Use whole numbers: nesting depth 1–8, links 0–20, and close-after days 0 or more.";
        return;
      }
    }
    const slug = app.currentSpace.slug;
    const token = loadToken;
    saving = true;
    saveError = "";
    try {
      const input: UpdateCollectionInput = {
        label: label.trim(),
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
      const res = await spacesApi.updateCollection(slug, collection.name, input);
      if (token !== loadToken) return;
      label = res.collection.label;
      commentSettings = res.collection.settings.comments;
      collection = res.collection;
      fields = [...(res.collection.schema?.fields ?? [])];
      localizationEnabled = res.collection.schema?.localized ?? false;
      additionalStatuses = [...(res.collection.settings?.additional_statuses ?? [])];
      versioningMode = res.collection.settings?.versioning?.mode ?? "timeline_plus_live";
      editorSettings = normalizeEditorSettings(res.collection.settings?.editor);
      editorLayout = normalizeEditorLayout(res.collection.settings?.editor_layout, fields);
      hasChanges = false;
      toast.success("Collection settings saved");
      await app.loadCollections().catch(() => {});
    } catch (err) {
      if (token === loadToken)
        saveError = err instanceof Error ? err.message : "Could not save collection settings.";
    } finally {
      saving = false;
    }
  }
  async function handleDeleteCollection() {
    if (!app.currentSpace || !collection || !canManage || saving || deleting) return;
    deleting = true;
    deleteError = "";
    try {
      await spacesApi.deleteCollection(app.currentSpace.slug, collection.name);
      toast.success(`Collection "${collection.label}" deleted`);
      await app.loadCollections().catch(() => {});
      showDeleteDialog = false;
      navigate("/settings/collections");
    } catch (err) {
      deleteError = err instanceof Error ? err.message : "Could not delete collection.";
    } finally {
      deleting = false;
    }
  }
  function addStatus() {
    const value = normalizeStatusValue(newStatusValue || newStatusLabel);
    const label = newStatusLabel.trim() || value.replace(/_/g, " ");
    if (!value) return;
    if (!/^[a-z][a-z0-9_]*$/.test(value)) {
      toast.error("Status values must start with a letter.");
      return;
    }
    if (["draft", "scheduled", "published", "archived"].includes(value)) {
      toast.error(`"${value}" is reserved by the system`);
      return;
    }
    if (additionalStatuses.some((status) => status.value === value)) {
      toast.error(`Status "${value}" already exists`);
      return;
    }
    additionalStatuses = [...additionalStatuses, { value, label }];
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
    if (key === "require_login" && value === true) {
      commentSettings.policy.anonymous_allowed = false;
      commentSettings.policy.email_required = true;
    }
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
  function normalizeEditorSettings(
    settings?: Partial<CollectionEditorSettings> | null,
  ): CollectionEditorSettings {
    const defaults: CollectionEditorSettings = {
      source_modes: ["visual"],
      translation_completion_policy: "optional",
      node_whitelist: [],
    };
    return {
      ...defaults,
      ...settings,
      source_modes: [...(settings?.source_modes ?? defaults.source_modes)],
      node_whitelist: [...(settings?.node_whitelist ?? defaults.node_whitelist ?? [])],
    };
  }
  function parseWhitelist(value: string): string[] {
    return value
      .split(",")
      .map((item) => item.trim().toLowerCase())
      .filter(Boolean)
      .filter((item, index, list) => list.indexOf(item) === index);
  }
  function toggleBuiltinWhitelistNode(nodeKey: string) {
    nodeKey = nodeKey.toLowerCase();
    const current = editorSettings.node_whitelist ?? [];
    const next = current.includes(nodeKey)
      ? current.filter((value) => value !== nodeKey)
      : [...current, nodeKey];
    updateEditorSetting("node_whitelist", next);
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center gap-3">
    <Button
      variant="ghost"
      size="icon"
      aria-label="Back to collections"
      onclick={() => navigate("/settings/collections")}
    >
      <ArrowLeft class="size-4" />
    </Button>
    <div class="min-w-0 flex-1">
      <h1 class="break-words text-2xl font-semibold tracking-tight">
        {collection?.label ?? collectionName}
      </h1>
      <p class="text-xs text-muted-foreground">
        Collection settings{#if collection}
          · <code>{collection.name}</code>{/if}
      </p>
    </div>
    {#if collection && canManage}
      <Button onclick={handleSave} disabled={saving || !hasChanges}>
        {saving ? "Saving…" : "Save changes"}
      </Button>
    {/if}
  </div>
  {#if loadError}
    <div role="alert" class="space-y-3 py-8">
      <p class="text-sm text-destructive">{loadError}</p>
      <Button variant="outline" onclick={() => loadCollection()}>Try again</Button>
    </div>
  {:else if loading}
    <div role="status" aria-label="Loading collection settings" class="space-y-3 py-4">
      {#each [1, 2, 3] as _}<div class="h-12 animate-pulse rounded-md bg-muted"></div>{/each}
    </div>
  {:else if collection && canManage}
    {#if saveError}<p role="alert" class="text-sm text-destructive">{saveError}</p>{/if}
    <Tabs.Root bind:value={activeTab}>
      <Tabs.List
        class="admin-sticky-bar max-w-full overflow-x-auto justify-start"
        aria-label="Collection settings"
      >
        <Tabs.Trigger value="fields">Fields</Tabs.Trigger>
        <Tabs.Trigger value="editor">Editor</Tabs.Trigger>
        <Tabs.Trigger value="workflow">Workflow</Tabs.Trigger>
        <Tabs.Trigger value="comments">Comments</Tabs.Trigger>
        <Tabs.Trigger value="general">General</Tabs.Trigger>
      </Tabs.List>
      <fieldset disabled={saving || deleting} class="min-w-0">
        <Tabs.Content value="fields" class="space-y-4 pt-4">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-base font-semibold">
              Fields <span class="ml-1 text-sm font-normal text-muted-foreground">
                {fields.length}
              </span>
            </h2>
            <Button size="sm" onclick={openAddField}><Plus class="size-4" />Add field</Button>
          </div>
          {#if fields.length === 0}
            <div class="py-10 text-center">
              <p class="font-medium">No fields yet</p>
              <p class="mt-1 text-sm text-muted-foreground">
                Add a field to start defining entries.
              </p>
            </div>
          {:else}
            <div role="list" aria-label="Collection fields" class="divide-y rounded-lg border">
              {#each fields as field, i}
                <div
                  role="listitem"
                  class={`flex flex-wrap items-center gap-2 px-3 py-3 ${dragOverFieldIndex === i ? "bg-muted" : ""} ${draggedFieldIndex === i ? "opacity-60" : ""}`}
                  ondragover={(event) => handleFieldDragOver(event, i)}
                  ondrop={(event) => handleFieldDrop(event, i)}
                >
                  <button
                    type="button"
                    class="hidden cursor-grab text-muted-foreground sm:block"
                    draggable="true"
                    aria-label={`Drag ${fieldDisplayName(field)} to reorder`}
                    ondragstart={(event) => handleFieldDragStart(event, i)}
                    ondragend={handleFieldDragEnd}
                  >
                    <GripVertical class="size-4" />
                  </button>
                  <div class="min-w-0 flex-1 basis-24">
                    <p class="break-words text-sm font-medium">{fieldDisplayName(field)}</p>
                    <p class="break-words text-xs text-muted-foreground">
                      <code class="break-all">{field.name}</code> · {fieldTypeLabel(
                        field,
                      )}{#if field.required}
                        · Required{/if}{#if field.unique}
                        · Unique{/if}{#if field.localized}
                        · Localized{/if}{#if field.type === "relation"}
                        · {field.target}{#if field.cardinality}
                          ({field.cardinality.replaceAll("_", " ")}){/if}{/if}
                    </p>
                  </div>
                  <div class="ml-auto flex items-center">
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-8"
                      aria-label={`Move ${fieldDisplayName(field)} up`}
                      onclick={() => moveField(i, -1)}
                      disabled={i === 0}
                    >
                      <ChevronUp class="size-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-8"
                      aria-label={`Move ${fieldDisplayName(field)} down`}
                      onclick={() => moveField(i, 1)}
                      disabled={i === fields.length - 1}
                    >
                      <ChevronDown class="size-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-8"
                      aria-label={`Edit ${fieldDisplayName(field)}`}
                      onclick={() => openEditField(i)}
                    >
                      <Pencil class="size-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-8 text-destructive"
                      aria-label={`Remove ${fieldDisplayName(field)}`}
                      onclick={() => (removeFieldIndex = i)}
                    >
                      <Trash2 class="size-4" />
                    </Button>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Tabs.Content>
        <Tabs.Content value="editor" class="space-y-6 pt-4">
          <section class="space-y-3">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-base font-semibold">Editor layout</h2>
              <Button
                variant="outline"
                size="sm"
                disabled={!fields.length}
                onclick={() => {
                  editorLayout = defaultEditorLayoutForFields(fields);
                  hasChanges = true;
                }}
              >
                Reset defaults
              </Button>
            </div>
            <p class="text-xs text-muted-foreground">
              Group fields by section. The details rail sits beside the canvas on desktop; advanced
              sections start collapsed.
            </p>
            {#each fields as field (field.name)}
              {@const assignment = editorLayoutAssignment(field.name)}
              <div
                class="grid items-end gap-3 border-b pb-4 md:grid-cols-[minmax(100px,1fr)_1fr_1fr_90px]"
              >
                <div class="min-w-0">
                  <p class="break-words text-sm font-medium">{fieldDisplayName(field)}</p>
                  <p class="text-xs text-muted-foreground">{fieldTypeLabel(field)}</p>
                </div>
                <label class="space-y-1">
                  <span class="text-xs text-muted-foreground">Placement</span><select
                    class="setting-select"
                    aria-label={`${fieldDisplayName(field)} placement`}
                    value={assignment.zone}
                    onchange={(event) =>
                      updateEditorLayoutField(field.name, {
                        zone: event.currentTarget.value as CollectionEditorLayoutZone,
                      })}
                  >
                    {#each EDITOR_LAYOUT_PLACEMENTS as option}<option value={option.value}>
                        {option.label}
                      </option>{/each}
                  </select>
                </label>
                <label class="space-y-1">
                  <span class="text-xs text-muted-foreground">Section</span><Input
                    aria-label={`${fieldDisplayName(field)} section`}
                    value={assignment.sectionLabel}
                    onchange={(event) =>
                      updateEditorLayoutField(field.name, {
                        sectionLabel: event.currentTarget.value,
                      })}
                  />
                </label>
                <label class="space-y-1">
                  <span class="text-xs text-muted-foreground">Width</span><select
                    class="setting-select"
                    aria-label={`${fieldDisplayName(field)} width`}
                    disabled={assignment.zone !== "main"}
                    value={assignment.width}
                    onchange={(event) =>
                      updateEditorLayoutField(field.name, {
                        width: event.currentTarget.value as CollectionEditorLayoutWidth,
                      })}
                  >
                    {#each EDITOR_LAYOUT_WIDTHS as option}<option value={option.value}>
                        {option.label}
                      </option>{/each}
                  </select>
                </label>
              </div>
            {:else}<p class="py-6 text-sm text-muted-foreground">
                Add fields to configure the editor layout.
              </p>{/each}
          </section>
          <section class="space-y-3 border-t pt-5">
            <h2 class="text-base font-semibold">Allowed document blocks</h2>
            <p class="text-xs text-muted-foreground">
              Leave empty to allow all supported blocks. Field-level restrictions take precedence.
            </p>
            <div class="flex flex-wrap gap-2">
              {#each BUILTIN_DOCUMENT_NODE_DEFINITIONS as node}<button
                  type="button"
                  aria-pressed={(editorSettings.node_whitelist ?? []).includes(
                    node.key.toLowerCase(),
                  )}
                  class={`rounded-md border px-3 py-2 text-xs ${(editorSettings.node_whitelist ?? []).includes(node.key.toLowerCase()) ? "border-primary bg-primary text-primary-foreground" : "hover:bg-muted"}`}
                  onclick={() => toggleBuiltinWhitelistNode(node.key)}
                >
                  {node.label}
                </button>{/each}
            </div>
            <label class="block space-y-1">
              <span class="text-sm font-medium">Block keys</span><Input
                aria-label="Allowed block keys"
                value={(editorSettings.node_whitelist ?? []).join(", ")}
                onchange={(event) =>
                  updateEditorSetting("node_whitelist", parseWhitelist(event.currentTarget.value))}
                placeholder="paragraph, heading, image"
              />
            </label>
            <p class="text-xs text-muted-foreground">
              Separate keys with commas. Include installed extension blocks here.
            </p>
            {#if editorSettings.node_whitelist?.length}<Button
                variant="outline"
                size="sm"
                onclick={() => updateEditorSetting("node_whitelist", [])}
              >
                Allow all blocks
              </Button>{/if}
          </section>
        </Tabs.Content>
        <Tabs.Content value="workflow" class="space-y-6 pt-4">
          <section class="max-w-2xl space-y-3">
            <h2 class="text-base font-semibold">Version history</h2>
            <select
              class="setting-select"
              aria-label="Version history"
              bind:value={versioningMode}
              onchange={() => (hasChanges = true)}
            >
              {#each VERSIONING_OPTIONS as option}<option value={option.value}>
                  {option.label}
                </option>{/each}
            </select>
            <p class="text-xs text-muted-foreground">
              {VERSIONING_OPTIONS.find((option) => option.value === versioningMode)?.description}
            </p>
          </section>
          <section class="space-y-3 border-t pt-5">
            <h2 class="text-base font-semibold">Additional statuses</h2>
            <p class="text-xs text-muted-foreground">
              Draft, Scheduled, Published, and Archived are always available.
            </p>
            <form
              class="grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]"
              onsubmit={(event) => {
                event.preventDefault();
                addStatus();
              }}
            >
              <label class="space-y-1">
                <span class="text-sm font-medium">Label</span><Input
                  bind:value={newStatusLabel}
                  placeholder="Needs review"
                />
              </label>
              <label class="space-y-1">
                <span class="text-sm font-medium">API value</span><Input
                  bind:value={newStatusValue}
                  placeholder={normalizeStatusValue(newStatusLabel) || "needs_review"}
                />
              </label>
              <Button
                variant="outline"
                type="submit"
                disabled={!newStatusLabel.trim() && !newStatusValue.trim()}
              >
                Add status
              </Button>
            </form>
            <div class="flex flex-wrap gap-2">
              {#each additionalStatuses as status}<span
                  class="inline-flex items-center gap-2 rounded-md bg-muted px-3 py-2 text-sm"
                >
                  {status.label}<code class="text-xs text-muted-foreground">
                    {status.value}
                  </code><button
                    type="button"
                    aria-label={`Remove ${status.label}`}
                    onclick={() => removeStatus(status.value)}
                    class="p-1 text-muted-foreground hover:text-destructive"
                  >
                    <Trash2 class="size-3" />
                  </button>
                </span>{:else}<p class="text-sm text-muted-foreground">
                  No additional statuses.
                </p>{/each}
            </div>
          </section>
        </Tabs.Content>
        <Tabs.Content value="comments" class="space-y-5 pt-4">
          <label class="block max-w-sm space-y-2">
            <span class="text-base font-semibold">Comment policy</span><select
              class="setting-select"
              bind:value={commentSettings.mode}
              onchange={() => (hasChanges = true)}
            >
              <option value="inherit">Inherit space defaults</option><option value="custom">
                Custom policy
              </option>
            </select>
          </label>
          {#if commentSettings.mode === "inherit"}<p class="text-sm text-muted-foreground">
              This collection uses the space comment policy.
            </p>{:else}
            <div class="grid gap-x-8 md:grid-cols-2">
              {#each commentToggles as option}
                <div class="flex items-center justify-between gap-4 border-b py-3">
                  <div>
                    <p class="text-sm font-medium">{option.label}</p>
                    {#if "hint" in option}<p class="text-xs text-muted-foreground">
                        {option.hint}
                      </p>{/if}
                  </div>
                  <Switch
                    aria-label={option.label}
                    checked={commentSettings.policy[option.key]}
                    disabled={option.key === "anonymous_allowed" &&
                      commentSettings.policy.require_login}
                    onCheckedChange={(checked) => updateCommentPolicy(option.key, checked)}
                  />
                </div>
              {/each}
            </div>
            <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <label class="space-y-2">
                <span class="text-sm font-medium">Moderation</span><select
                  class="setting-select"
                  bind:value={commentSettings.policy.moderation_mode}
                  onchange={() => (hasChanges = true)}
                >
                  <option value="premoderated">Review before publishing</option><option
                    value="auto_approve"
                  >
                    Auto approve
                  </option>
                </select>
              </label>
              <label class="space-y-2">
                <span class="text-sm font-medium">Rate limit</span><select
                  class="setting-select"
                  bind:value={commentSettings.policy.rate_limit}
                  onchange={() => (hasChanges = true)}
                >
                  <option value="relaxed">Relaxed</option><option value="standard">
                    Standard
                  </option><option value="strict">Strict</option>
                </select>
              </label>
              <label class="space-y-2">
                <span class="text-sm font-medium">Reply nesting depth</span><Input
                  type="number"
                  min="1"
                  max="8"
                  step="1"
                  disabled={!commentSettings.policy.replies_enabled}
                  bind:value={commentSettings.policy.max_nesting_depth}
                  oninput={() => (hasChanges = true)}
                />
              </label>
              <label class="space-y-2">
                <span class="text-sm font-medium">Links per comment</span><Input
                  type="number"
                  min="0"
                  max="20"
                  step="1"
                  bind:value={commentSettings.policy.max_links}
                  oninput={() => (hasChanges = true)}
                />
              </label>
              <label class="space-y-2">
                <span class="text-sm font-medium">Close after days</span><Input
                  type="number"
                  min="0"
                  step="1"
                  bind:value={commentSettings.policy.close_after_days}
                  oninput={() => (hasChanges = true)}
                /><span class="text-xs text-muted-foreground">0 keeps comments open.</span>
              </label>
            </div>
          {/if}
        </Tabs.Content>
        <Tabs.Content value="general" class="space-y-6 pt-4">
          <div class="grid max-w-2xl gap-4 sm:grid-cols-2">
            <label class="space-y-2">
              <span class="text-sm font-medium">Collection label</span><Input
                bind:value={label}
                oninput={() => (hasChanges = true)}
              />
            </label>
            <div class="space-y-2">
              <p class="text-sm font-medium">API name</p>
              <p class="py-2 font-mono text-sm">{collection.name}</p>
            </div>
          </div>
          <section class="space-y-3 border-t pt-5">
            <div class="flex max-w-2xl items-center justify-between gap-4">
              <h2 class="text-base font-semibold">Localization</h2>
              <Switch
                aria-label="Enable localization"
                checked={localizationEnabled}
                onCheckedChange={(checked) => {
                  localizationEnabled = checked;
                  hasChanges = true;
                }}
              />
            </div>
            {#if !spaceLocalizationEnabled}<p class="text-sm text-muted-foreground">
                Enable localization in space settings to use translations. This collection
                preference is preserved.
              </p>{:else if spaceLocaleCount < 2}<p class="text-sm text-muted-foreground">
                Add another locale in space settings to use translations.
              </p>{/if}
            {#if localizationEnabled}<p class="text-xs text-muted-foreground">
                Mark fields as Localizable to store per-language values. Other fields are shared.
              </p>{/if}
            {#if app.currentSpace?.capabilities?.manage_site}<Button
                variant="link"
                class="h-auto p-0"
                onclick={() => navigate("/settings/localization")}
              >
                Localization settings
              </Button>{/if}
          </section>
          <section class="flex flex-wrap items-center justify-between gap-4 border-t pt-5">
            <div>
              <h2 class="text-sm font-semibold">Delete collection</h2>
              <p class="mt-1 text-xs text-muted-foreground">
                The collection must be empty and no longer referenced.
              </p>
            </div>
            <Button
              variant="destructive"
              size="sm"
              onclick={() => {
                deleteError = "";
                showDeleteDialog = true;
              }}
            >
              Delete collection
            </Button>
          </section>
        </Tabs.Content>
      </fieldset>
    </Tabs.Root>
  {:else}
    <p role="status" class="py-8 text-sm text-muted-foreground">
      You don’t have permission to manage this collection.
    </p>
  {/if}
</div>

<AlertDialog.Root
  open={removeFieldIndex !== null}
  onOpenChange={(open) => {
    if (!open) removeFieldIndex = null;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Remove field?</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Remove “{removeFieldIndex !== null ? fieldDisplayName(fields[removeFieldIndex]) : ""}” from
          the schema? Existing entry values will no longer appear in the editor. Save changes to
          apply.
        </AlertDialog.Description>
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel><AlertDialog.Action
        variant="destructive"
        onclick={() => {
          if (removeFieldIndex !== null) removeField(removeFieldIndex);
          removeFieldIndex = null;
        }}
      >
        Remove field
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<!-- Field editor dialog -->
<Dialog.Root
  bind:open={showFieldEditor}
  onOpenChange={(open) => {
    if (!open) fieldDraft = emptyField();
  }}
>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>
        {editingIndex >= 0 ? "Edit field" : "Add field"}
      </Dialog.Title>
      <Dialog.Description>Field changes apply when you save the collection.</Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        saveField();
      }}

    >
      <Dialog.Body>
        {#if fieldError}<p role="alert" class="text-sm text-destructive">{fieldError}</p>{/if}
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <label for="field-label" class="text-sm font-medium">Label</label>
            <Input id="field-label" placeholder="e.g. Title" bind:value={fieldDraft.label} required />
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

        {#if editingIndex >= 0 && fieldDraft.name !== fields[editingIndex]?.name}
          <p class="text-sm text-muted-foreground">
            Changing the API name creates a new entry key. Existing values are not migrated.
          </p>
        {/if}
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
            <Select.Trigger id="field-type" class="w-full">
              {FIELD_TYPES.find((t) => t.value === fieldDraft.type)?.label ?? "Select type"}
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
            <label for="field-target" class="text-sm font-medium"> Target collection </label>
            <Select.Root
              type="single"
              value={fieldDraft.target ?? ""}
              onValueChange={(v) => {
                if (v) fieldDraft.target = v;
              }}
            >
              <Select.Trigger id="field-target" class="w-full">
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
            <label for="field-cardinality" class="text-sm font-medium"> Relation cardinality </label>
            <Select.Root
              type="single"
              value={fieldDraft.cardinality ?? "many_to_one"}
              onValueChange={(v) => {
                if (v) fieldDraft.cardinality = v as CollectionField["cardinality"];
              }}
            >
              <Select.Trigger id="field-cardinality" class="w-full">
                {RELATION_CARDINALITIES.find(
                  (option) => option.value === (fieldDraft.cardinality ?? "many_to_one"),
                )?.label ?? "Select cardinality"}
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
                      type={setting.type === "number"
                        ? "number"
                        : setting.secret
                          ? "password"
                          : "text"}
                      placeholder={setting.placeholder ?? ""}
                      value={setting.type === "number"
                        ? numberValue(fieldDraft.config?.[setting.key] ?? setting.default)
                        : stringValue(fieldDraft.config?.[setting.key] ?? setting.default)}
                      oninput={(e) =>
                        updateFieldConfig(
                          setting.key,
                          setting.type === "number"
                            ? Number(e.currentTarget.value)
                            : e.currentTarget.value,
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

        <label class="block space-y-2">
          <span class="text-sm font-medium">Placeholder</span><Input
            bind:value={fieldDraft.placeholder}
            placeholder="Optional input hint"
          />
        </label>
        <Separator />

        <div class="flex flex-col gap-4">
          <label class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium">Required</p>
              <p class="text-xs text-muted-foreground">Entry cannot be saved without this field</p>
            </div>
            <Switch
              bind:checked={() => fieldDraft.required ?? false, (v) => (fieldDraft.required = v)}
            />
          </label>
          <div class="flex items-center justify-between gap-4">
            <div>
              <p class="text-sm font-medium">Unique</p>
              <p class="text-xs text-muted-foreground">
                {localizationEnabled && fieldDraft.localized
                  ? "Non-empty values must be distinct within each language."
                  : "Non-empty values must be distinct."}
                {#if localizationEnabled && !fieldDraft.localized}Translations can share this value.{/if}
                {#if fieldDraft.type === "text"}Text matching is case-sensitive.{/if}
              </p>
            </div>
            <Switch
              aria-label="Unique"
              bind:checked={() => fieldDraft.unique ?? false, (value) => (fieldDraft.unique = value)}
            />
          </div>
          <label class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium">Localizable</p>
              <p class="text-xs text-muted-foreground">
                Can have different values per language when collection localization is enabled
              </p>
            </div>
            <Switch
              bind:checked={() => fieldDraft.localized ?? false, (v) => (fieldDraft.localized = v)}
              disabled={!canMarkFieldLocalized()}
            />
          </label>
          {#if !canMarkFieldLocalized()}
            <p class="text-xs text-muted-foreground">
              Enable localization for the collection before marking individual fields as localizable.
            </p>
          {/if}
        </div>
      </Dialog.Body>

      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showFieldEditor = false)}>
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
<AlertDialog.Root
  open={showDeleteDialog}
  onOpenChange={(open) => {
    if (!deleting) showDeleteDialog = open;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete collection</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Delete "{collection?.label ?? collectionName}"? Deletion is blocked while the collection
          still has entries, is referenced by relation fields, or is used by site settings.
        </AlertDialog.Description>
      {#if deleteError}<p role="alert" class="text-sm text-destructive">{deleteError}</p>{/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>Cancel</AlertDialog.Cancel>
      <Button variant="destructive" onclick={handleDeleteCollection} disabled={deleting}>
        {deleting ? "Deleting..." : "Delete collection"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<style>
  .setting-select {
    display: block;
    width: 100%;
    min-width: 0;
    height: 2.25rem;
    border: 1px solid var(--input);
    border-radius: var(--radius-md);
    background: var(--background);
    padding: 0 0.75rem;
    font-size: 0.875rem;
  }
  .setting-select:focus-visible {
    outline: 2px solid var(--ring);
    outline-offset: 2px;
  }
  .setting-select:disabled {
    opacity: 0.5;
  }
</style>
