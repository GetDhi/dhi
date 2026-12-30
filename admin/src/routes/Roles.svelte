<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    permissionsApi,
    type Role,
    type Capabilities,
    type CollectionScope,
    type CollectionPermissions,
    type FieldAccessLevel,
  } from "$lib/api/permissions";

  import { spacesApi } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Plus, Trash2, Shield, Loader2, Search } from "@lucide/svelte";
  let roles = $state<Role[]>([]);
  const collections = $derived(app.collections);
  let assignableNames = $state<string[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  const collectionsError = $derived(app.collectionsError);
  let search = $state("");
  let typeFilter = $state("");
  let showEditor = $state(false);
  let editing = $state<Role | null>(null);
  let roleName = $state("");
  let roleLabel = $state("");
  let roleDescription = $state("");
  let roleCapabilities = $state<Capabilities>({} as Capabilities);
  let customRules = $state(false);
  let scopes = $state<Record<string, CollectionScope>>({});
  let editorTab = $state("general");
  let saving = $state(false);
  let saveError = $state("");
  let initialValue = $state("");
  let deleteTarget = $state<Role | null>(null);
  let deleting = $state(false);
  let deleteError = $state("");
  let version = 0,
    loadToken = 0;
  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_roles));
  const canManageKeys = $derived(Boolean(app.currentSpace?.capabilities?.manage_api_keys));
  const editable = $derived(canManage && (!editing || assignableNames.includes(editing.name)));
  const roleID = $derived(
    roleName.trim() ||
      roleLabel
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "_")
        .replace(/^_+|_+$/g, ""),
  );
  const scopeList = $derived(
    customRules
      ? Object.values(scopes).sort((a, b) => a.collection.localeCompare(b.collection))
      : [],
  );
  const currentValue = $derived(
    JSON.stringify({
      name: roleID,
      label: roleLabel.trim(),
      description: roleDescription.trim(),
      capabilities: roleCapabilities,
      collection_scopes: scopeList,
    }),
  );
  const filteredRoles = $derived(
    roles.filter(
      (role) =>
        (!typeFilter || (typeFilter === "system" ? role.is_system : !role.is_system)) &&
        `${role.label} ${role.name} ${role.description}`
          .toLowerCase()
          .includes(search.trim().toLowerCase()),
    ),
  );
  const CAPABILITY_LABELS: Record<keyof Capabilities, string> = {
    manage_site: "Manage site settings",
    manage_domains: "Manage domains",
    manage_members: "Manage members",
    manage_collections: "Manage collections",
    manage_api_keys: "Manage API keys",
    manage_roles: "Manage roles",
    manage_assets: "Manage assets",
    manage_entries: "Manage entries",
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
  const ACTIONS = ["create", "read", "update", "delete"] as const;
  const LEVELS = ["hidden", "read", "write"] as const;
  $effect(() => {
    const slug = app.currentSpace?.slug,
      allowed = canManage;
    untrack(() => {
      version++;
      loadToken++;
      roles = [];
      assignableNames = [];
      search = "";
      typeFilter = "";
      showEditor = false;
      deleteTarget = null;
      saving = false;
      deleting = false;
      loadError = "";
      if (slug && allowed) void loadData(slug);
      else loading = false;
    });
    return () => {
      version++;
      loadToken++;
    };
  });
  function message(error: unknown, fallback: string) {
    return error instanceof Error ? error.message : fallback;
  }
  async function loadData(slug = app.currentSpace?.slug) {
    if (!slug || !canManage) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    const [roleResult] = await Promise.allSettled([
      permissionsApi.listRoles(slug),
      app.loadCollections(),
    ]);
    if (token !== loadToken || slug !== app.currentSpace?.slug) return;
    if (roleResult.status === "fulfilled") {
      roles = roleResult.value.roles ?? [];
      assignableNames = roleResult.value.assignable_roles ?? [];
    } else {
      loadError = message(roleResult.reason, "Roles could not be loaded.");
      assignableNames = [];
    }
    loading = false;
  }
  function openEditor(role: Role | null) {
    toast.dismissSuccess();
    editing = role;
    roleName = role?.name ?? "";
    roleLabel = role?.label ?? "";
    roleDescription = role?.description ?? "";
    roleCapabilities = Object.fromEntries(
      Object.keys(CAPABILITY_LABELS).map((key) => [
        key,
        role?.capabilities[key as keyof Capabilities] ??
          (key === "read_admin" && Boolean(app.currentSpace?.capabilities?.read_admin)),
      ]),
    ) as unknown as Capabilities;
    scopes = Object.fromEntries(
      (role?.collection_scopes ?? []).map((scope) => [
        scope.collection,
        structuredClone($state.snapshot(scope)),
      ]),
    );
    const actor = roles.find((role) => role.name === app.currentSpace?.role);
    if (
      !role &&
      actor?.name !== "owner" &&
      actor?.collection_scopes?.length &&
      roleCapabilities.read_admin
    ) {
      // Include explicit denials too, so an administrator with no readable collections
      // still starts with rules instead of accidentally requesting global defaults.
      const names = new Set([
        ...actor.collection_scopes.map((scope) => scope.collection),
        ...collections
          .filter((collection) => actorAllowed(collection.name, "read"))
          .map((collection) => collection.name),
      ]);
      scopes = Object.fromEntries(
        [...names].map((name) => [
          name,
          {
            collection: name,
            permissions: {
              create: false,
              read: actorAllowed(name, "read"),
              update: false,
              delete: false,
            },
            field_access: {
              ...actor.collection_scopes?.find((scope) => scope.collection === name)?.field_access,
            },
          },
        ]),
      );
    }
    customRules = Object.keys(scopes).length > 0;
    editorTab = "general";
    saveError = "";
    showEditor = true;
    // Capture the exact initial rules so opening a role never materializes inherited access.
    initialValue = JSON.stringify({
      name: roleID,
      label: roleLabel.trim(),
      description: roleDescription.trim(),
      capabilities: roleCapabilities,
      collection_scopes: customRules
        ? Object.values(scopes).sort((a, b) => a.collection.localeCompare(b.collection))
        : [],
    });
  }
  function defaultPermissions(): CollectionPermissions {
    return {
      create: roleCapabilities.manage_entries,
      read: roleCapabilities.read_admin,
      update: roleCapabilities.manage_entries,
      delete: roleCapabilities.manage_entries,
    };
  }
  function toggleScope(name: string, enabled: boolean) {
    if (enabled)
      scopes = {
        ...scopes,
        [name]: {
          collection: name,
          permissions: Object.fromEntries(
            ACTIONS.map((action) => [
              action,
              defaultPermissions()[action] && actorAllowed(name, action),
            ]),
          ) as unknown as CollectionPermissions,
          field_access: {},
        },
      };
    else {
      const next = { ...scopes };
      delete next[name];
      scopes = next;
    }
  }
  function actorAllowed(name: string, action: keyof CollectionPermissions) {
    if (app.currentSpace?.role === "owner") return true;
    const actor = roles.find((role) => role.name === app.currentSpace?.role),
      scope = actor?.collection_scopes?.find((scope) => scope.collection === name);
    if (scope) return scope.permissions[action];
    if (actor && !actor.is_system && actor.collection_scopes?.length) return false;
    return Boolean(
      action === "read"
        ? app.currentSpace?.capabilities?.read_admin
        : app.currentSpace?.capabilities?.manage_entries,
    );
  }
  function fieldCeiling(name: string, field: string): number {
    if (app.currentSpace?.role === "owner") return 2;
    const actor = roles.find((role) => role.name === app.currentSpace?.role),
      scope = actor?.collection_scopes?.find((scope) => scope.collection === name);
    if (actor && !actor.is_system && actor.collection_scopes?.length && !scope) return 0;
    return LEVELS.indexOf(scope?.field_access?.[field] ?? "write");
  }
  async function saveRole() {
    const slug = app.currentSpace?.slug;
    if (
      !slug ||
      !editable ||
      saving ||
      loading ||
      app.collectionsLoading ||
      collectionsError ||
      currentValue === initialValue
    )
      return;
    saveError = "";
    if (!roleLabel.trim() || !/^[a-z][a-z0-9_]*$/.test(roleID)) {
      saveError =
        "Enter a name and a role ID starting with a letter, using lowercase letters, numbers, or underscores.";
      editorTab = "general";
      return;
    }
    if (customRules && !scopeList.length) {
      saveError = "Add at least one collection rule, or use role defaults.";
      editorTab = "access";
      return;
    }
    const scopeVersion = version;
    saving = true;
    try {
      const data = {
        label: roleLabel.trim(),
        description: roleDescription.trim(),
        capabilities: roleCapabilities,
        collection_scopes: scopeList,
      };
      if (editing?.is_system)
        await permissionsApi.updateRoleScopes(slug, editing.name, { collection_scopes: scopeList });
      else if (editing) await permissionsApi.updateRole(slug, editing.name, data);
      else await permissionsApi.createRole(slug, { ...data, name: roleID });
      if (scopeVersion !== version) return;
      showEditor = false;
      toast.success(editing ? "Role updated" : "Role created");
      if (editing?.name === app.currentSpace?.role) {
        try {
          const result = await spacesApi.get(slug);
          if (scopeVersion !== version) return;
          app.updateSpaceAccess(result.space);
        } catch {
          toast.error("Role saved. Reload this page to refresh your access.");
        }
      }
      await loadData(slug);
    } catch (error) {
      if (scopeVersion === version)
        saveError = message(error, "Could not save this role. Try again.");
    } finally {
      if (scopeVersion === version) saving = false;
    }
  }
  async function deleteRole() {
    const slug = app.currentSpace?.slug,
      role = deleteTarget;
    if (
      !slug ||
      !canManage ||
      !role ||
      role.is_system ||
      !assignableNames.includes(role.name) ||
      deleting
    )
      return;
    const scopeVersion = version;
    deleting = true;
    deleteError = "";
    try {
      await permissionsApi.deleteRole(slug, role.name);
      if (scopeVersion !== version) return;
      deleteTarget = null;
      toast.success("Role deleted");
      await loadData(slug);
    } catch (error) {
      if (scopeVersion === version)
        deleteError = message(error, "Could not delete this role. Try again.");
    } finally {
      if (scopeVersion === version) deleting = false;
    }
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Roles</h1>
    <div class="flex items-center gap-2">
      <div class="hidden gap-2 sm:flex">{@render navigation()}</div>
      {#if canManage}<Button
          size="sm"
          onclick={() => openEditor(null)}
          disabled={loading || app.collectionsLoading || !!loadError || !!collectionsError}
        >
          <Plus class="size-4" />New role
        </Button>{/if}
    </div>
  </div>
  {#if !canManage}<div class="flex gap-2 sm:hidden">{@render navigation()}</div>
    <div class="py-12 text-center">
      <Shield class="mx-auto mb-3 size-8 text-muted-foreground" />
      <h2 class="font-medium">Role access required</h2>
      <p class="mt-1 text-sm text-muted-foreground">Your role cannot manage roles.</p>
    </div>
  {:else}
    <div class="flex flex-wrap items-center gap-2">
      <div class="relative min-w-0 flex-1 basis-full sm:basis-auto sm:max-w-sm">
        <Search
          class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
        /><Input
          aria-label="Search roles"
          placeholder="Search roles…"
          bind:value={search}
          class="pl-9"
        />
      </div>
      <select
        aria-label="Filter roles"
        bind:value={typeFilter}
        class="h-9 min-w-0 max-w-full rounded-md border bg-background px-2 text-sm"
      >
        <option value="">All roles</option><option value="system">Built-in</option><option
          value="custom"
        >
          Custom
        </option>
      </select>
      <div class="flex gap-2 sm:hidden">{@render navigation()}</div>
    </div>
    {#if collectionsError}<div
        role="alert"
        class="flex flex-wrap items-center gap-2 text-sm text-destructive"
      >
        {collectionsError}<Button variant="outline" size="sm" onclick={() => loadData()}>
          Retry collections
        </Button>
      </div>{/if}
    <div aria-busy={loading}>
      {#if loading}<div
          role="status"
          class="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground"
        >
          <Loader2 class="size-4 animate-spin" />Loading roles…
        </div>
      {:else if loadError}<div role="alert" class="space-y-3 py-12 text-center">
          <p class="text-sm text-destructive">{loadError}</p>
          <Button variant="outline" size="sm" onclick={() => loadData()}>Retry</Button>
        </div>
      {:else if !filteredRoles.length}<div class="py-12 text-center">
          <Shield class="mx-auto mb-3 size-8 text-muted-foreground" />
          <h2 class="font-medium">{roles.length ? "No matching roles" : "No roles"}</h2>
          {#if roles.length}<Button
              variant="link"
              size="sm"
              onclick={() => {
                search = "";
                typeFilter = "";
              }}
            >
              Clear filters
            </Button>{/if}
        </div>
      {:else}<ul class="divide-y rounded-lg border" aria-label="Roles">
          {#each filteredRoles as role (role.name)}
            {@const allowed = assignableNames.includes(role.name)}
            <li class="flex items-start justify-between gap-3 p-3">
              <div class="min-w-0 space-y-1 [overflow-wrap:anywhere]">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium">{role.label}</span><Badge variant="secondary">
                    {role.is_system ? "Built-in" : "Custom"}
                  </Badge>
                </div>
                {#if role.description}<p class="text-sm text-muted-foreground">
                    {role.description}
                  </p>{/if}
                <p class="text-xs text-muted-foreground">
                  {Object.values(role.capabilities).filter(Boolean).length}
                  {Object.values(role.capabilities).filter(Boolean).length === 1
                    ? "permission"
                    : "permissions"} · {role.collection_scopes?.length
                    ? `${role.collection_scopes.length} collection ${role.collection_scopes.length === 1 ? "rule" : "rules"}`
                    : "Role defaults"}
                </p>
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  aria-label={`${allowed ? "Edit" : "View"} ${role.label}`}
                  onclick={() => openEditor(role)}
                >
                  {allowed ? "Edit" : "View"}
                </Button>{#if allowed && !role.is_system}<Button
                    variant="ghost"
                    size="icon-sm"
                    class="text-destructive"
                    aria-label={`Delete ${role.label}`}
                    onclick={() => {
                      toast.dismissSuccess();
                      deleteTarget = role;
                      deleteError = "";
                    }}
                  >
                    <Trash2 class="size-4" />
                  </Button>{/if}
              </div>
            </li>
          {/each}
        </ul>{/if}
    </div>
    {#if !loading && !loadError}<p role="status" class="text-xs text-muted-foreground">
        {filteredRoles.length === roles.length
          ? `${roles.length} roles`
          : `${filteredRoles.length} of ${roles.length} roles`}
      </p>{/if}
  {/if}
</div>

{#snippet navigation()}
  <Button variant="outline" size="sm" onclick={() => navigate("/members")}>
    Members
  </Button>{#if canManageKeys}<Button
      variant="outline"
      size="sm"
      onclick={() => navigate("/members/api-keys")}
    >
      API keys
    </Button>{/if}
{/snippet}

<Dialog.Root bind:open={showEditor}>
  <Dialog.Content
    class="flex flex-col overflow-hidden sm:max-w-2xl"
    showCloseButton={!saving}
    escapeKeydownBehavior={saving ? "ignore" : "close"}
    interactOutsideBehavior={saving ? "ignore" : "close"}
  >
    <Dialog.Header class="shrink-0">
      <Dialog.Title>
        {editing ? `${editable ? "Edit" : "View"} role` : "New role"}
      </Dialog.Title><Dialog.Description class={editing ? "" : "sr-only"}>
        {editing?.is_system
          ? "Built-in identity and permissions are fixed. Collection rules can be customized."
          : editing
            ? "Changes apply to members and API keys using this role."
            : "Choose permissions and collection access for this role."}
      </Dialog.Description>
    </Dialog.Header>
    <form
      class="flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-hidden"
      oninput={() => (saveError = "")}
      onsubmit={(event) => {
        event.preventDefault();
        void saveRole();
      }}
    >
      <Tabs.Root bind:value={editorTab} class="min-h-0 flex-1 overflow-hidden">
        <Tabs.List class="w-full shrink-0">
          <Tabs.Trigger value="general">Role</Tabs.Trigger><Tabs.Trigger value="access">
            Collection access
          </Tabs.Trigger>
        </Tabs.List>
        <Tabs.Content value="general" class="min-h-0 overflow-y-auto space-y-4 pt-3 pr-1">
          <fieldset
            disabled={saving || !editable || !!editing?.is_system}
            class="min-w-0 space-y-4"
          >
            <div class="grid gap-3 sm:grid-cols-2">
              <div class="space-y-2">
                <label for="role-label" class="text-sm font-medium">Name</label><Input
                  id="role-label"
                  bind:value={roleLabel}
                  required
                />
              </div>
              <div class="space-y-2">
                <label for="role-id" class="text-sm font-medium">Role ID</label><Input
                  id="role-id"
                  value={roleID}
                  oninput={(event) => (roleName = event.currentTarget.value)}
                  disabled={saving || !!editing || !editable}
                  pattern="[a-z][a-z0-9_]*"
                  required
                />
              </div>
            </div>
            <div class="space-y-2">
              <label for="role-description" class="text-sm font-medium">
                Description <span class="font-normal text-muted-foreground">(optional)</span>
              </label><Input id="role-description" bind:value={roleDescription} />
            </div>
            <fieldset>
              <legend class="mb-3 text-sm font-medium">Permissions</legend>
              <div class="grid gap-3 sm:grid-cols-2">
                {#each Object.entries(CAPABILITY_LABELS) as [key, label]}<label
                    class="flex min-w-0 items-center gap-2 text-sm"
                  >
                    <input
                      type="checkbox"
                      class="size-4 shrink-0 accent-primary"
                      checked={roleCapabilities[key as keyof Capabilities]}
                      disabled={saving ||
                        !editable ||
                        !!editing?.is_system ||
                        !app.currentSpace?.capabilities?.[key as keyof Capabilities]}
                      onchange={(event) =>
                        (roleCapabilities = {
                          ...roleCapabilities,
                          [key]: event.currentTarget.checked,
                        })}
                    /><span>{label}</span>
                  </label>{/each}
              </div>
            </fieldset>
          </fieldset>
        </Tabs.Content>
        <Tabs.Content value="access" class="min-h-0 overflow-y-auto space-y-3 pt-3 pr-1">
          {#if collectionsError}<div role="alert" class="space-y-2">
              <p class="text-sm text-destructive">{collectionsError}</p>
              <Button variant="outline" size="sm" onclick={() => loadData()}>
                Retry collections
              </Button>
            </div>
          {:else}
            <fieldset disabled={saving || !editable} class="min-w-0 space-y-3">
              <label class="flex items-center gap-2 text-sm font-medium">
                <input
                  type="checkbox"
                  class="size-4 accent-primary"
                  bind:checked={customRules}
                />Customize collection access
              </label>
              {#if customRules}
                <p class="text-xs text-muted-foreground">
                  {editing?.is_system
                    ? "Collections without a rule use this role’s defaults."
                    : "Only collections with rules are accessible. Other collections have no access."}
                </p>
                {#if !collections.length}<p class="py-4 text-sm text-muted-foreground">
                    No collections in this space.
                  </p>{/if}
                {#each collections as collection (collection.name)}
                  {@const scope = scopes[collection.name]}
                  <div class="min-w-0 rounded-lg border p-3">
                    <label class="flex min-w-0 items-center gap-2 text-sm font-medium">
                      <input
                        type="checkbox"
                        class="size-4 shrink-0 accent-primary"
                        aria-label={`Customize ${collection.label}`}
                        checked={!!scope}
                        onchange={(event) =>
                          toggleScope(collection.name, event.currentTarget.checked)}
                      /><span class="[overflow-wrap:anywhere]">{collection.label}</span>
                    </label>
                    {#if scope}<div class="mt-3 space-y-3">
                        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
                          {#each ACTIONS as action}<label class="flex items-center gap-2 text-sm">
                              <input
                                type="checkbox"
                                class="size-4 accent-primary"
                                aria-label={`${action} ${collection.label}`}
                                checked={scope.permissions[action]}
                                disabled={saving ||
                                  !editable ||
                                  !actorAllowed(collection.name, action)}
                                onchange={(event) =>
                                  (scopes = {
                                    ...scopes,
                                    [collection.name]: {
                                      ...scope,
                                      permissions: {
                                        ...scope.permissions,
                                        [action]: event.currentTarget.checked,
                                      },
                                    },
                                  })}
                              /><span class="capitalize">{action}</span>
                            </label>{/each}
                        </div>
                        <details>
                          <summary class="cursor-pointer text-sm">
                            Field access ({collection.schema.fields?.length ?? 0})
                          </summary>
                          <div class="mt-3 space-y-2">
                            <p class="text-xs text-muted-foreground">
                              Collection field restrictions also apply.
                            </p>
                            {#each collection.schema.fields ?? [] as field (field.name)}<div
                                class="flex min-w-0 items-center justify-between gap-3"
                              >
                                <label
                                  for={`field-${collection.name}-${field.name}`}
                                  class="min-w-0 text-sm [overflow-wrap:anywhere]"
                                >
                                  {field.label || field.name}
                                </label><select
                                  id={`field-${collection.name}-${field.name}`}
                                  aria-label={`${collection.label}: ${field.label || field.name}`}
                                  class="h-8 w-24 shrink-0 rounded-md border bg-background px-2 text-sm"
                                  value={scope.field_access?.[field.name] ?? "write"}
                                  onchange={(event) =>
                                    (scopes = {
                                      ...scopes,
                                      [collection.name]: {
                                        ...scope,
                                        field_access: {
                                          ...scope.field_access,
                                          [field.name]: event.currentTarget
                                            .value as FieldAccessLevel,
                                        },
                                      },
                                    })}
                                >
                                  {#each LEVELS as level, index}<option
                                      value={level}
                                      disabled={index > fieldCeiling(collection.name, field.name)}
                                    >
                                      {level === "hidden"
                                        ? "Hidden"
                                        : level === "read"
                                          ? "Read"
                                          : "Write"}
                                    </option>{/each}
                                </select>
                              </div>{/each}
                          </div>
                        </details>
                      </div>{:else}<p class="mt-1 text-xs text-muted-foreground">
                        {editing?.is_system ? "Role defaults" : "No access"}
                      </p>{/if}
                  </div>
                {/each}
                {#each Object.values(scopes).filter((scope) => !collections.some((collection) => collection.name === scope.collection)) as scope}<div
                    class="flex min-w-0 items-center justify-between gap-2 rounded-md border p-3"
                  >
                    <span class="min-w-0 text-sm [overflow-wrap:anywhere]">
                      {scope.collection} (unavailable collection)
                    </span><Button
                      variant="outline"
                      size="sm"
                      disabled={saving || !editable}
                      onclick={() => toggleScope(scope.collection, false)}
                    >
                      Remove rule
                    </Button>
                  </div>{/each}
                {#if !scopeList.length}<p class="text-sm text-muted-foreground">
                    Add at least one collection rule, or use role defaults.
                  </p>{/if}
              {:else}<p class="text-sm text-muted-foreground">
                  Collection access follows the role’s permissions. No collection or field
                  overrides.
                </p>{/if}
            </fieldset>
          {/if}
        </Tabs.Content>
      </Tabs.Root>
      <div class="shrink-0 space-y-3 border-t bg-popover pt-3">
        {#if saveError}<p role="alert" class="text-sm text-destructive">{saveError}</p>{/if}
        <Dialog.Footer>
          <Button variant="outline" disabled={saving} onclick={() => (showEditor = false)}>
            {editable ? "Cancel" : "Close"}
          </Button>{#if editable}<Button
              type="submit"
              disabled={saving ||
                loading ||
                app.collectionsLoading ||
                !!collectionsError ||
                currentValue === initialValue ||
                (customRules && !scopeList.length)}
            >
              {saving ? "Saving…" : editing ? "Save changes" : "Create role"}
            </Button>{/if}
        </Dialog.Footer>
      </div>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={deleteTarget !== null}
  onOpenChange={(open) => {
    if (!open) deleteTarget = null;
  }}
>
  <Dialog.Content
    showCloseButton={!deleting}
    escapeKeydownBehavior={deleting ? "ignore" : "close"}
    interactOutsideBehavior={deleting ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>Delete role?</Dialog.Title><Dialog.Description class="[overflow-wrap:anywhere]">
        Delete “{deleteTarget?.label}”? Roles used by members, API keys, or a 2FA policy must be
        unassigned first.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if deleteError}<p role="alert" class="text-sm text-destructive">{deleteError}</p>{/if}
    </Dialog.Body>
    <Dialog.Footer>
      <Button variant="outline" disabled={deleting} onclick={() => (deleteTarget = null)}>
        Cancel
      </Button><Button variant="destructive" disabled={deleting} onclick={deleteRole}>
        {deleting ? "Deleting…" : "Delete role"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
