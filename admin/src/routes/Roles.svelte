<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    permissionsApi,
    type Role,
    type Capabilities,
    type CollectionScope,
    type FieldAccessLevel,
  } from "$lib/api/permissions";
  import { type Collection } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import { Badge } from "$lib/components/ui/badge";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Separator } from "$lib/components/ui/separator";
  import {
    ArrowLeft,
    Plus,
    Pencil,
    Trash2,
    Shield,
    Loader2,
    ChevronDown,
    ChevronRight,
  } from "@lucide/svelte";

  let roles: Role[] = $state([]);
  let collections: Collection[] = $state([]);
  let loading = $state(true);

  // Editor
  let showEditor = $state(false);
  let editing = $state<Role | null>(null);
  let roleName = $state("");
  let roleLabel = $state("");
  let roleDescription = $state("");
  let capabilities = $state<Capabilities>(emptyCapabilities());
  let saving = $state(false);

  let collectionPerms = $state<
    Record<string, { create: boolean; read: boolean; update: boolean; delete: boolean }>
  >({});

  let fieldPerms = $state<Record<string, Record<string, FieldAccessLevel>>>({});

  // Expanded collection rows in field-level editor
  let expandedCollections = $state<Set<string>>(new Set());

  // Delete
  let deleteTarget = $state<Role | null>(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  // Active tab in editor
  let editorTab = $state("general");

  const CAPABILITY_LABELS: Record<keyof Capabilities, string> = {
    manage_site: "Manage site settings",
    manage_domains: "Manage domains",
    manage_members: "Manage members",
    manage_collections: "Manage collections",
    manage_api_keys: "Manage API keys",
    manage_roles: "Manage roles",
    manage_assets: "Manage assets",
    manage_entries: "Manage entries",
    submit_contributions: "Submit contributions",
    manage_contributions: "Manage contribution inbox",
    create_proposals: "Create proposals",
    submit_proposals: "Submit proposals",
    review_proposals: "Review proposals",
    merge_proposals: "Merge proposals",
    reject_proposals: "Reject proposals",
    override_locks: "Override active editing locks",
    publish_entries: "Publish entries",
    schedule_entries: "Schedule entries",
    restore_versions: "Restore versions",
    moderate_comments: "Moderate comments",
    manage_subscribers: "Manage subscribers",
    send_newsletters: "Send newsletters",
    manage_automation: "Manage automation",
    view_audit_logs: "View audit logs",
    export_data: "Export space data",
    read_admin: "Access admin panel",
  };

  function emptyCapabilities(): Capabilities {
    return {
      manage_site: false,
      manage_domains: false,
      manage_members: false,
      manage_collections: false,
      manage_api_keys: false,
      manage_roles: false,
      manage_assets: false,
      manage_entries: false,
      submit_contributions: false,
      manage_contributions: false,
      create_proposals: false,
      submit_proposals: false,
      review_proposals: false,
      merge_proposals: false,
      reject_proposals: false,
      override_locks: false,
      publish_entries: false,
      schedule_entries: false,
      restore_versions: false,
      moderate_comments: false,
      manage_subscribers: false,
      send_newsletters: false,
      manage_automation: false,
      view_audit_logs: false,
      export_data: false,
      read_admin: true,
    };
  }

  function initCollectionPerms() {
    const perms: typeof collectionPerms = {};
    for (const col of collections) {
      perms[col.name] = {
        create: capabilities.manage_entries,
        read: capabilities.read_admin,
        update: capabilities.manage_entries,
        delete: capabilities.manage_entries,
      };
    }
    collectionPerms = perms;
  }

  function initFieldPerms() {
    const perms: typeof fieldPerms = {};
    for (const col of collections) {
      perms[col.name] = {};
      for (const field of col.schema?.fields ?? []) {
        perms[col.name][field.name] = "write";
      }
    }
    fieldPerms = perms;
  }

  function loadScopeState(role: Role | null) {
    initCollectionPerms();
    initFieldPerms();
    for (const scope of role?.collection_scopes ?? []) {
      collectionPerms = {
        ...collectionPerms,
        [scope.collection]: {
          create: scope.permissions.create,
          read: scope.permissions.read,
          update: scope.permissions.update,
          delete: scope.permissions.delete,
        },
      };
      fieldPerms = {
        ...fieldPerms,
        [scope.collection]: {
          ...fieldPerms[scope.collection],
          ...(scope.field_access ?? {}),
        },
      };
    }
  }

  $effect(() => {
    if (app.currentSpace) loadData();
  });

  async function loadData() {
    loading = true;
    try {
      const [rolesRes] = await Promise.all([
        permissionsApi.listRoles(app.currentSpace!.slug),
      ]);
      roles = rolesRes.roles ?? [];
      collections = app.collections;
    } catch {
      toast.error("Failed to load roles");
    } finally {
      loading = false;
    }
  }

  function openCreate() {
    editing = null;
    roleName = "";
    roleLabel = "";
    roleDescription = "";
    capabilities = emptyCapabilities();
    editorTab = "general";
    loadScopeState(null);
    expandedCollections = new Set();
    showEditor = true;
  }

  function openEdit(role: Role) {
    editing = role;
    roleName = role.name;
    roleLabel = role.label;
    roleDescription = role.description;
    capabilities = { ...role.capabilities };
    editorTab = "general";
    loadScopeState(role);
    expandedCollections = new Set();
    showEditor = true;
  }

  function toggleCollectionExpand(name: string) {
    const next = new Set(expandedCollections);
    if (next.has(name)) {
      next.delete(name);
    } else {
      next.add(name);
    }
    expandedCollections = next;
  }

  function setFieldPerm(collection: string, field: string, level: FieldAccessLevel) {
    fieldPerms = {
      ...fieldPerms,
      [collection]: {
        ...fieldPerms[collection],
        [field]: level,
      },
    };
  }

  function buildCollectionScopes(): CollectionScope[] {
    return collections.map((col) => {
      const fields = fieldPerms[col.name] ?? {};
      const fieldAccess = Object.fromEntries(
        Object.entries(fields).filter(([, level]) => level !== "write"),
      ) as Record<string, FieldAccessLevel>;

      return {
        collection: col.name,
        permissions: collectionPerms[col.name] ?? {
          create: capabilities.manage_entries,
          read: capabilities.read_admin,
          update: capabilities.manage_entries,
          delete: capabilities.manage_entries,
        },
        field_access: fieldAccess,
      };
    });
  }

  function setCollectionPerm(
    collection: string,
    action: "create" | "read" | "update" | "delete",
    value: boolean,
  ) {
    collectionPerms = {
      ...collectionPerms,
      [collection]: {
        ...collectionPerms[collection],
        [action]: value,
      },
    };
  }

  async function handleSave() {
    if (!app.currentSpace) return;
    saving = true;
    try {
      const collectionScopes = buildCollectionScopes();
      if (editing) {
        if (editing.is_system) {
          await permissionsApi.updateRoleScopes(
            app.currentSpace.slug,
            editing.name,
            { collection_scopes: collectionScopes },
          );
          toast.success("Role access updated");
        } else {
          await permissionsApi.updateRole(
            app.currentSpace.slug,
            editing.name,
            {
              label: roleLabel,
              description: roleDescription,
              capabilities,
              collection_scopes: collectionScopes,
            },
          );
          toast.success("Role updated");
        }
      } else {
        const name =
          roleName ||
          roleLabel
            .toLowerCase()
            .replace(/[^a-z0-9]+/g, "_")
            .replace(/^_|_$/g, "");
        await permissionsApi.createRole(app.currentSpace.slug, {
          name,
          label: roleLabel,
          description: roleDescription,
          capabilities,
          collection_scopes: collectionScopes,
        });
        toast.success("Role created");
      }
      showEditor = false;
      await loadData();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save role");
    } finally {
      saving = false;
    }
  }

  async function handleDelete() {
    if (!app.currentSpace || !deleteTarget) return;
    deleting = true;
    try {
      await permissionsApi.deleteRole(app.currentSpace.slug, deleteTarget.name);
      toast.success("Role deleted");
      showDeleteDialog = false;
      deleteTarget = null;
      await loadData();
    } catch {
      toast.error("Failed to delete role");
    } finally {
      deleting = false;
    }
  }

  const FIELD_PERM_OPTIONS = [
    { value: "hidden", label: "Hidden" },
    { value: "read", label: "Read" },
    { value: "write", label: "Write" },
  ] as const;

  let saveLabel = $derived(
    editing
      ? editing.is_system
        ? "Save access rules"
        : "Update"
      : "Create",
  );

  const canManageRoles = $derived(!!app.currentSpace?.capabilities?.manage_roles);
  const canManageApiKeys = $derived(!!app.currentSpace?.capabilities?.manage_api_keys);
</script>

<div class="space-y-6">
  <div class="flex items-center gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/members")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Roles</h1>
      <p class="text-sm text-muted-foreground">
        Define access levels and permissions
      </p>
    </div>
    {#if canManageRoles}
      <Button onclick={openCreate}>
        <Plus class="mr-2 size-4" />
        New role
      </Button>
    {/if}
  </div>

  <div class="flex flex-wrap gap-2">
    <Button variant="outline" size="sm" onclick={() => navigate("/members")}>
      Members
    </Button>
    <Button variant="default" size="sm" disabled>
      Roles
    </Button>
    {#if canManageApiKeys}
      <Button variant="outline" size="sm" onclick={() => navigate("/members/api-keys")}>
        API Keys
      </Button>
    {/if}
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="grid gap-4 sm:grid-cols-2">
      {#each roles as role}
        <Card.Root>
          <Card.Content class="pt-6">
            <div class="flex items-start justify-between">
              <div class="flex items-center gap-3">
                <div
                  class="flex size-10 items-center justify-center rounded-lg bg-primary/10"
                >
                  <Shield class="size-5 text-primary" />
                </div>
                <div>
                  <p class="font-semibold">{role.label}</p>
                  <p class="text-xs text-muted-foreground">{role.name}</p>
                </div>
              </div>
              <div class="flex gap-1">
                {#if role.is_system}
                  <Badge variant="secondary">System</Badge>
                {/if}
                <Button
                  variant="ghost"
                  size="sm"
                  class="size-8 p-0"
                  onclick={() => openEdit(role)}
                >
                  <Pencil class="size-4" />
                </Button>
                {#if !role.is_system}
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0 text-destructive hover:text-destructive"
                    onclick={() => {
                      deleteTarget = role;
                      showDeleteDialog = true;
                    }}
                  >
                    <Trash2 class="size-4" />
                  </Button>
                {/if}
              </div>
            </div>
            {#if role.description}
              <p class="mt-2 text-sm text-muted-foreground">
                {role.description}
              </p>
            {/if}
            <div class="mt-3 flex flex-wrap gap-1">
              {#each Object.entries(role.capabilities) as [key, enabled]}
                {#if enabled}
                  <Badge variant="outline" class="text-[10px]">
                    {CAPABILITY_LABELS[key as keyof Capabilities] ?? key}
                  </Badge>
                {/if}
              {/each}
            </div>
            <p class="mt-3 text-xs text-muted-foreground">
              {role.collection_scopes?.length ?? 0} collection scope{(role.collection_scopes?.length ?? 0) !== 1 ? "s" : ""}
              configured
            </p>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<!-- Role editor dialog -->
<Dialog.Root bind:open={showEditor}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>{editing ? "Edit role" : "New role"}</Dialog.Title>
      <Dialog.Description>
        Configure role capabilities, collection rules, and field-level access
      </Dialog.Description>
    </Dialog.Header>

    <Tabs.Root value={editorTab} onValueChange={(v) => (editorTab = v)}>
      <Tabs.List class="w-full">
        <Tabs.Trigger value="general">General</Tabs.Trigger>
        <Tabs.Trigger value="collections">Collections</Tabs.Trigger>
        <Tabs.Trigger value="fields">Field Access</Tabs.Trigger>
      </Tabs.List>

      <!-- General tab -->
      <Tabs.Content value="general">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            handleSave();
          }}
          class="space-y-4 pt-4"
        >
          <div class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-2">
              <label for="role-label" class="text-sm font-medium">Label</label>
              <Input
                id="role-label"
                placeholder="e.g. Editor"
                bind:value={roleLabel}
                disabled={!!editing?.is_system}
                required
              />
            </div>
            <div class="space-y-2">
              <label for="role-name" class="text-sm font-medium">Name</label>
              <Input
                id="role-name"
                placeholder="auto-generated"
                bind:value={roleName}
                disabled={!!editing}
              />
            </div>
          </div>
          <div class="space-y-2">
            <label for="role-desc" class="text-sm font-medium"
              >Description</label
            >
            <Input
              id="role-desc"
              placeholder="What can this role do?"
              bind:value={roleDescription}
              disabled={!!editing?.is_system}
            />
          </div>

          <Separator />

          {#if editing?.is_system}
            <div class="rounded-lg border border-dashed p-3">
              <p class="text-xs text-muted-foreground">
                System role identity and global capabilities stay managed by the platform. You can still tailor collection and field access in the other tabs.
              </p>
            </div>
          {/if}

          <div class="space-y-3">
            <p class="text-sm font-medium">Global Permissions</p>
            {#each Object.entries(CAPABILITY_LABELS) as [key, label]}
              <label class="flex items-center justify-between">
                <span class="text-sm">{label}</span>
                <Switch
                  checked={capabilities[key as keyof Capabilities]}
                  disabled={!!editing?.is_system}
                  onCheckedChange={(v) => {
                    capabilities = { ...capabilities, [key]: v };
                  }}
                />
              </label>
            {/each}
          </div>

          <Dialog.Footer>
            <Button
              variant="outline"
              type="button"
              onclick={() => (showEditor = false)}>Cancel</Button
            >
            <Button type="submit" disabled={saving || !roleLabel}>
              {saving ? "Saving..." : saveLabel}
            </Button>
          </Dialog.Footer>
        </form>
      </Tabs.Content>

      <!-- Collection permissions tab -->
      <Tabs.Content value="collections">
        <div class="space-y-4 pt-4">
          <div>
            <p class="text-sm font-medium">Collection Permissions</p>
            <p class="text-xs text-muted-foreground">
              Control CRUD access per collection for this role
            </p>
          </div>

          {#if collections.length === 0}
            <p class="py-8 text-center text-sm text-muted-foreground">
              No collections in this space yet.
            </p>
          {:else}
            <div class="overflow-x-auto rounded-lg border">
              <table class="w-full text-sm">
                <thead>
                  <tr class="border-b bg-muted/50">
                    <th class="sticky top-0 z-10 bg-muted/95 px-4 py-2 text-left font-medium backdrop-blur">Collection</th>
                    <th class="sticky top-0 z-10 w-16 bg-muted/95 px-3 py-2 text-center font-medium backdrop-blur">
                      Create
                    </th>
                    <th class="sticky top-0 z-10 w-16 bg-muted/95 px-3 py-2 text-center font-medium backdrop-blur">
                      Read
                    </th>
                    <th class="sticky top-0 z-10 w-16 bg-muted/95 px-3 py-2 text-center font-medium backdrop-blur">
                      Update
                    </th>
                    <th class="sticky top-0 z-10 w-16 bg-muted/95 px-3 py-2 text-center font-medium backdrop-blur">
                      Delete
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {#each collections as col}
                    {@const perms = collectionPerms[col.name]}
                    {#if perms}
                      <tr class="border-b last:border-0">
                        <td class="px-4 py-2">
                          <div>
                            <p class="font-medium">{col.label}</p>
                            <p class="text-xs text-muted-foreground">
                              {col.name}
                            </p>
                          </div>
                        </td>
                        <td class="px-3 py-2 text-center">
                          <Checkbox
                            checked={perms.create}
                            onCheckedChange={(v) =>
                              setCollectionPerm(col.name, "create", !!v)}
                          />
                        </td>
                        <td class="px-3 py-2 text-center">
                          <Checkbox
                            checked={perms.read}
                            onCheckedChange={(v) =>
                              setCollectionPerm(col.name, "read", !!v)}
                          />
                        </td>
                        <td class="px-3 py-2 text-center">
                          <Checkbox
                            checked={perms.update}
                            onCheckedChange={(v) =>
                              setCollectionPerm(col.name, "update", !!v)}
                          />
                        </td>
                        <td class="px-3 py-2 text-center">
                          <Checkbox
                            checked={perms.delete}
                            onCheckedChange={(v) =>
                              setCollectionPerm(col.name, "delete", !!v)}
                          />
                        </td>
                      </tr>
                    {/if}
                  {/each}
                </tbody>
              </table>
            </div>

            <p class="text-xs text-muted-foreground">
              These rules are persisted and enforced for entry access in this space.
            </p>
          {/if}

          <Dialog.Footer>
            <Button
              variant="outline"
              type="button"
              onclick={() => (showEditor = false)}>Cancel</Button
            >
            <Button
              disabled={saving || !roleLabel}
              onclick={handleSave}
            >
              {saving ? "Saving..." : saveLabel}
            </Button>
          </Dialog.Footer>
        </div>
      </Tabs.Content>

      <!-- Field-level permissions tab -->
      <Tabs.Content value="fields">
        <div class="space-y-4 pt-4">
          <div>
            <p class="text-sm font-medium">Field-Level Access</p>
            <p class="text-xs text-muted-foreground">
              Control visibility and editability of individual fields per
              collection
            </p>
          </div>

          {#if collections.length === 0}
            <p class="py-8 text-center text-sm text-muted-foreground">
              No collections in this space yet.
            </p>
          {:else}
            <div class="space-y-2">
              {#each collections as col}
                {@const fields = col.schema?.fields ?? []}
                {@const isExpanded = expandedCollections.has(col.name)}
                <div class="rounded-lg border">
                  <button
                    type="button"
                    class="flex w-full items-center justify-between px-4 py-3 text-left hover:bg-muted/50"
                    onclick={() => toggleCollectionExpand(col.name)}
                  >
                    <div>
                      <p class="text-sm font-medium">{col.label}</p>
                      <p class="text-xs text-muted-foreground">
                        {fields.length} field{fields.length !== 1 ? "s" : ""}
                      </p>
                    </div>
                    {#if isExpanded}
                      <ChevronDown class="size-4 text-muted-foreground" />
                    {:else}
                      <ChevronRight class="size-4 text-muted-foreground" />
                    {/if}
                  </button>

                  {#if isExpanded && fields.length > 0}
                    <div class="overflow-x-auto border-t">
                      <table class="w-full text-sm">
                        <thead>
                          <tr class="border-b bg-muted/30">
                            <th class="sticky top-0 z-10 bg-muted/95 px-4 py-2 text-left font-medium backdrop-blur">
                              Field
                            </th>
                            <th class="sticky top-0 z-10 bg-muted/95 px-4 py-2 text-left font-medium backdrop-blur">
                              Type
                            </th>
                            <th class="sticky top-0 z-10 w-32 bg-muted/95 px-4 py-2 text-left font-medium backdrop-blur">
                              Access
                            </th>
                          </tr>
                        </thead>
                        <tbody>
                          {#each fields as field}
                            {@const currentLevel =
                              fieldPerms[col.name]?.[field.name] ?? "write"}
                            <tr class="border-b last:border-0">
                              <td class="px-4 py-2">
                                <p class="font-medium">{field.label}</p>
                                <p class="text-xs text-muted-foreground">
                                  {field.name}
                                </p>
                              </td>
                              <td class="px-4 py-2">
                                <Badge variant="outline" class="text-[10px]"
                                  >{field.type}</Badge
                                >
                              </td>
                              <td class="px-4 py-2">
                                <Select.Root
                                  type="single"
                                  value={currentLevel}
                                  onValueChange={(v) => {
                                    if (v)
                                      setFieldPerm(
                                        col.name,
                                        field.name,
                                        v as "hidden" | "read" | "write",
                                      );
                                  }}
                                >
                                  <Select.Trigger class="h-8 w-full text-xs">
                                    {FIELD_PERM_OPTIONS.find(
                                      (o) => o.value === currentLevel,
                                    )?.label ?? currentLevel}
                                  </Select.Trigger>
                                  <Select.Content>
                                    {#each FIELD_PERM_OPTIONS as opt}
                                      <Select.Item value={opt.value}>
                                        {opt.label}
                                      </Select.Item>
                                    {/each}
                                  </Select.Content>
                                </Select.Root>
                              </td>
                            </tr>
                          {/each}
                        </tbody>
                      </table>
                    </div>
                  {:else if isExpanded}
                    <div class="border-t px-4 py-4">
                      <p class="text-sm text-muted-foreground">
                        No fields defined in this collection.
                      </p>
                    </div>
                  {/if}
                </div>
              {/each}
            </div>

            <p class="text-xs text-muted-foreground">
              Hidden fields are removed from role-visible entry payloads. Read allows visibility without edits, and write allows full editing.
            </p>
          {/if}

          <Dialog.Footer>
            <Button
              variant="outline"
              type="button"
              onclick={() => (showEditor = false)}>Cancel</Button
            >
            <Button
              disabled={saving || !roleLabel}
              onclick={handleSave}
            >
              {saving ? "Saving..." : saveLabel}
            </Button>
          </Dialog.Footer>
        </div>
      </Tabs.Content>
    </Tabs.Root>
  </Dialog.Content>
</Dialog.Root>

<!-- Delete confirmation -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete role</AlertDialog.Title>
      <AlertDialog.Description>
        Delete the "{deleteTarget?.label}" role? Members with this role will lose
        access.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleDelete}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
