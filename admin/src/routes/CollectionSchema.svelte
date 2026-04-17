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
    type CollectionSettings,
  } from "$lib/api/spaces";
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
    workflow_profile: "editorial",
    default_workspace: "write",
    allowed_workspaces: ["write", "collaborate", "structured", "review", "fullscreen"],
    source_modes: ["visual"],
    preview_mode: "split",
    locking_policy: "lease_takeover",
    review_policy: "optional",
    self_approval_policy: "allow",
    review_assignment_policy: "optional",
    required_approvals: 1,
    contribution_mode: "closed",
    translation_completion_policy: "optional",
    node_whitelist: [],
  });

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
    {
      value: "blocks",
      label: "Blocks (Legacy)",
      description: "Legacy block editor content retained only for cutover data",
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
  const WORKSPACE_OPTIONS = [
    { value: "write", label: "Write" },
    { value: "collaborate", label: "Collaborate" },
    { value: "structured", label: "Structured" },
    { value: "review", label: "Review" },
    { value: "fullscreen", label: "Fullscreen" },
  ] as const;
  const WORKFLOW_PROFILE_OPTIONS = [
    {
      value: "solo",
      label: "Solo",
      description: "Minimal authoring for small teams or single creators.",
      highlights: ["Write + fullscreen", "Inline preview", "Soft warning locking"],
    },
    {
      value: "editorial",
      label: "Editorial",
      description: "Balanced publishing workflow for blogs, docs, and content teams.",
      highlights: ["All workspaces", "Split preview", "Lease takeover locking"],
    },
    {
      value: "community",
      label: "Community",
      description: "Open contribution and collaborative drafting for broader contributor groups.",
      highlights: ["Collaborate-first", "Source mode enabled", "Soft warning locking"],
    },
    {
      value: "structured",
      label: "Structured",
      description: "Metadata-first editing for operational collections and records.",
      highlights: ["Structured workspace", "Source mode enabled", "Lease takeover locking"],
    },
    {
      value: "strict",
      label: "Strict",
      description: "Governed editorial workflow with stronger review controls.",
      highlights: ["Review-first", "Hard lock", "2 approvals + assigned reviewers"],
    },
  ] as const;
  const VERSIONING_OPTIONS = [
    {
      value: "timeline_plus_live",
      label: "Timeline + Live",
      description: "Full revision history with editorial draft/live workflows.",
    },
    {
      value: "timeline",
      label: "Timeline",
      description: "Keep every saved revision in a complete historical timeline.",
    },
    {
      value: "snapshot_latest",
      label: "Latest Snapshot",
      description: "Keep a single rolling snapshot while preserving conflict detection.",
    },
    {
      value: "none",
      label: "No History",
      description: "Skip stored revision history for disposable or low-governance content.",
    },
  ] as const;
  const WORKFLOW_PROFILE_DEFAULTS: Record<CollectionEditorSettings["workflow_profile"], CollectionEditorSettings> = {
    solo: {
      workflow_profile: "solo",
      default_workspace: "write",
      allowed_workspaces: ["write", "fullscreen"],
      source_modes: ["visual"],
      preview_mode: "inline",
      locking_policy: "soft_warning",
      review_policy: "optional",
      self_approval_policy: "allow",
      review_assignment_policy: "optional",
      required_approvals: 1,
      contribution_mode: "closed",
      translation_completion_policy: "optional",
      node_whitelist: [],
    },
    editorial: {
      workflow_profile: "editorial",
      default_workspace: "write",
      allowed_workspaces: ["write", "collaborate", "structured", "review", "fullscreen"],
      source_modes: ["visual"],
      preview_mode: "split",
      locking_policy: "lease_takeover",
      review_policy: "optional",
      self_approval_policy: "allow",
      review_assignment_policy: "optional",
      required_approvals: 1,
      contribution_mode: "closed",
      translation_completion_policy: "optional",
      node_whitelist: [],
    },
    community: {
      workflow_profile: "community",
      default_workspace: "collaborate",
      allowed_workspaces: ["collaborate", "write", "review", "fullscreen"],
      source_modes: ["visual", "source"],
      preview_mode: "inline",
      locking_policy: "soft_warning",
      review_policy: "optional",
      self_approval_policy: "allow",
      review_assignment_policy: "optional",
      required_approvals: 1,
      contribution_mode: "open",
      translation_completion_policy: "optional",
      node_whitelist: [],
    },
    structured: {
      workflow_profile: "structured",
      default_workspace: "structured",
      allowed_workspaces: ["structured", "review", "fullscreen"],
      source_modes: ["visual", "source"],
      preview_mode: "inline",
      locking_policy: "lease_takeover",
      review_policy: "optional",
      self_approval_policy: "allow",
      review_assignment_policy: "optional",
      required_approvals: 1,
      contribution_mode: "closed",
      translation_completion_policy: "optional",
      node_whitelist: [],
    },
    strict: {
      workflow_profile: "strict",
      default_workspace: "review",
      allowed_workspaces: ["review", "write", "structured", "fullscreen"],
      source_modes: ["visual", "source"],
      preview_mode: "split",
      locking_policy: "hard_lock",
      review_policy: "required",
      self_approval_policy: "disallow",
      review_assignment_policy: "required",
      required_approvals: 2,
      contribution_mode: "closed",
      translation_completion_policy: "require_all_locales_live",
      node_whitelist: [],
    },
  };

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
      editorSettings = res.collection.settings?.editor ?? editorSettings;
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
      fields[editingIndex] = { ...fieldDraft };
    } else {
      fields.push({ ...fieldDraft });
    }

    hasChanges = true;
    showFieldEditor = false;
  }

  function removeField(index: number) {
    fields.splice(index, 1);
    fields = fields;
    hasChanges = true;
  }

  function moveField(index: number, direction: -1 | 1) {
    const newIndex = index + direction;
    if (newIndex < 0 || newIndex >= fields.length) return;
    const temp = fields[index];
    fields[index] = fields[newIndex];
    fields[newIndex] = temp;
    fields = fields;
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
      editorSettings = res.collection.settings?.editor ?? editorSettings;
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

  function toggleAllowedWorkspace(
    workspace: CollectionEditorSettings["allowed_workspaces"][number],
    checked: boolean,
  ) {
    const current = new Set(editorSettings.allowed_workspaces);
    if (checked) {
      current.add(workspace);
    } else {
      current.delete(workspace);
    }
    const nextAllowed = WORKSPACE_OPTIONS
      .map((option) => option.value)
      .filter((option) => current.has(option));
    const fallbackWorkspace = nextAllowed[0] ?? editorSettings.default_workspace;
    editorSettings = {
      ...editorSettings,
      allowed_workspaces: nextAllowed,
      default_workspace: nextAllowed.includes(editorSettings.default_workspace)
        ? editorSettings.default_workspace
        : fallbackWorkspace,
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

  function workflowProfileDefaults(profile: CollectionEditorSettings["workflow_profile"]): CollectionEditorSettings {
    const defaults = WORKFLOW_PROFILE_DEFAULTS[profile] ?? WORKFLOW_PROFILE_DEFAULTS.editorial;
    return {
      ...defaults,
      allowed_workspaces: [...defaults.allowed_workspaces],
      source_modes: [...defaults.source_modes],
      node_whitelist: [...(defaults.node_whitelist ?? [])],
    };
  }

  let selectedWorkflowProfile = $derived(
    WORKFLOW_PROFILE_OPTIONS.find((option) => option.value === editorSettings.workflow_profile) ?? WORKFLOW_PROFILE_OPTIONS[1],
  );
  let profileDefaultsApplied = $derived.by(() => {
    const defaults = workflowProfileDefaults(editorSettings.workflow_profile);
    return (
      editorSettings.default_workspace === defaults.default_workspace &&
      JSON.stringify(editorSettings.allowed_workspaces) === JSON.stringify(defaults.allowed_workspaces) &&
      JSON.stringify(editorSettings.source_modes) === JSON.stringify(defaults.source_modes) &&
      editorSettings.preview_mode === defaults.preview_mode &&
      editorSettings.locking_policy === defaults.locking_policy &&
      editorSettings.review_policy === defaults.review_policy &&
      editorSettings.self_approval_policy === defaults.self_approval_policy &&
      editorSettings.review_assignment_policy === defaults.review_assignment_policy &&
      editorSettings.required_approvals === defaults.required_approvals &&
      editorSettings.contribution_mode === defaults.contribution_mode &&
      editorSettings.translation_completion_policy === defaults.translation_completion_policy
    );
  });

  function applyWorkflowProfileDefaults() {
    const defaults = workflowProfileDefaults(editorSettings.workflow_profile);
    editorSettings = {
      ...editorSettings,
      ...defaults,
      node_whitelist: editorSettings.node_whitelist ?? [],
    };
    hasChanges = true;
    toast.success(`${selectedWorkflowProfile.label} defaults applied`);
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
              Pick the persistence model that matches how this collection should draft, compare, restore, and publish.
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
              Define the default shell, workflow posture, and source/preview capabilities for this collection.
            </p>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <div class="space-y-2 rounded-lg border p-4">
              <div class="flex items-start justify-between gap-4">
                <div>
                  <p class="text-sm font-medium">Workflow profile</p>
                  <p class="text-xs text-muted-foreground">
                    Profiles set recommended editor defaults for the collection.
                  </p>
                </div>
                <Badge variant={profileDefaultsApplied ? "secondary" : "outline"}>
                  {profileDefaultsApplied ? "Defaults applied" : "Customizing"}
                </Badge>
              </div>
              <Select.Root
                type="single"
                value={editorSettings.workflow_profile}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("workflow_profile", value as CollectionEditorSettings["workflow_profile"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {selectedWorkflowProfile.label}
                </Select.Trigger>
                <Select.Content>
                  {#each WORKFLOW_PROFILE_OPTIONS as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
              <div class="rounded-lg border bg-muted/20 p-3">
                <p class="text-sm font-medium">{selectedWorkflowProfile.label}</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  {selectedWorkflowProfile.description}
                </p>
                <div class="mt-3 flex flex-wrap gap-2">
                  {#each selectedWorkflowProfile.highlights as highlight}
                    <Badge variant="outline" class="text-[10px]">{highlight}</Badge>
                  {/each}
                </div>
              </div>
              <Button
                type="button"
                variant="outline"
                class="w-full"
                onclick={applyWorkflowProfileDefaults}
                disabled={profileDefaultsApplied}
              >
                Apply profile defaults
              </Button>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Default workspace</p>
              <Select.Root
                type="single"
                value={editorSettings.default_workspace}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("default_workspace", value as CollectionEditorSettings["default_workspace"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {WORKSPACE_OPTIONS.find((item) => item.value === editorSettings.default_workspace)?.label ?? editorSettings.default_workspace}
                </Select.Trigger>
                <Select.Content>
                  {#each WORKSPACE_OPTIONS.filter((option) => editorSettings.allowed_workspaces.includes(option.value)) as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          </div>

          <div class="rounded-lg border p-4">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm font-medium">Allowed workspaces</p>
                <p class="text-xs text-muted-foreground">
                  These presets appear in the editor shell. The default workspace must stay enabled.
                </p>
              </div>
              <Badge variant="outline">{editorSettings.allowed_workspaces.length} enabled</Badge>
            </div>
            <div class="mt-4 grid gap-3 md:grid-cols-2">
              {#each WORKSPACE_OPTIONS as option}
                <div class="rounded-lg border p-4">
                  <div class="flex items-start justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium">{option.label}</p>
                      <p class="text-xs text-muted-foreground">
                        {option.value === "write"
                          ? "Centered writing canvas"
                          : option.value === "collaborate"
                            ? "Live-oriented drafting surface"
                            : option.value === "structured"
                              ? "Metadata-first editor"
                              : option.value === "review"
                                ? "Diff and approval workflows"
                                : "Minimal chrome across the viewport"}
                      </p>
                    </div>
                    <Switch
                      checked={editorSettings.allowed_workspaces.includes(option.value)}
                      disabled={editorSettings.default_workspace === option.value && editorSettings.allowed_workspaces.length <= 1}
                      onCheckedChange={(checked) => toggleAllowedWorkspace(option.value, checked)}
                    />
                  </div>
                </div>
              {/each}
            </div>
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
              <p class="text-sm font-medium">Preview mode</p>
              <Select.Root
                type="single"
                value={editorSettings.preview_mode}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("preview_mode", value as CollectionEditorSettings["preview_mode"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.preview_mode[0].toUpperCase() + editorSettings.preview_mode.slice(1)}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="none">None</Select.Item>
                  <Select.Item value="inline">Inline</Select.Item>
                  <Select.Item value="split">Split</Select.Item>
                </Select.Content>
              </Select.Root>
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
                    : editorSettings.locking_policy === "lease_takeover"
                      ? "Lease takeover"
                      : editorSettings.locking_policy === "soft_warning"
                        ? "Soft warning"
                        : "Hard lock"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="inherit">Inherit space default</Select.Item>
                  <Select.Item value="lease_takeover">Lease takeover</Select.Item>
                  <Select.Item value="soft_warning">Soft warning</Select.Item>
                  <Select.Item value="hard_lock">Hard lock</Select.Item>
                </Select.Content>
              </Select.Root>
              <p class="text-xs text-muted-foreground">
                Let this collection follow the space default, warn only, allow takeovers, or enforce hard locks for active editing.
              </p>
            </div>
          </div>

          <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Review policy</p>
              <Select.Root
                type="single"
                value={editorSettings.review_policy}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("review_policy", value as CollectionEditorSettings["review_policy"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.review_policy === "required" ? "Required" : "Optional"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="optional">Optional</Select.Item>
                  <Select.Item value="required">Required</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Self approval</p>
              <Select.Root
                type="single"
                value={editorSettings.self_approval_policy}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("self_approval_policy", value as CollectionEditorSettings["self_approval_policy"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.self_approval_policy === "disallow" ? "Disallow" : "Allow"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="allow">Allow</Select.Item>
                  <Select.Item value="disallow">Disallow</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Reviewer assignment</p>
              <Select.Root
                type="single"
                value={editorSettings.review_assignment_policy}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("review_assignment_policy", value as CollectionEditorSettings["review_assignment_policy"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.review_assignment_policy === "required" ? "Required" : "Optional"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="optional">Optional</Select.Item>
                  <Select.Item value="required">Required</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Required approvals</p>
              <Input
                type="number"
                min="1"
                max="10"
                value={String(editorSettings.required_approvals)}
                oninput={(event) => {
                  const value = Number.parseInt((event.currentTarget as HTMLInputElement).value, 10);
                  updateEditorSetting("required_approvals", Number.isNaN(value) ? 1 : Math.min(10, Math.max(1, value)));
                }}
              />
              <p class="text-xs text-muted-foreground">
                Number of approval actions required before the entry becomes approved.
              </p>
            </div>

            <div class="space-y-2 rounded-lg border p-4">
              <p class="text-sm font-medium">Contribution mode</p>
              <Select.Root
                type="single"
                value={editorSettings.contribution_mode}
                onValueChange={(value) => {
                  if (value) {
                    updateEditorSetting("contribution_mode", value as CollectionEditorSettings["contribution_mode"]);
                  }
                }}
              >
                <Select.Trigger class="w-full">
                  {editorSettings.contribution_mode[0].toUpperCase() + editorSettings.contribution_mode.slice(1)}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="closed">Closed</Select.Item>
                  <Select.Item value="inbox">Inbox</Select.Item>
                  <Select.Item value="open">Open</Select.Item>
                </Select.Content>
              </Select.Root>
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
              Optional comma-separated default allowed nodes for document fields in this collection. Field-level allowed blocks still take precedence.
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
              No extra statuses yet. Add custom workflow steps like <code>in_review</code> or <code>approved</code>.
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
