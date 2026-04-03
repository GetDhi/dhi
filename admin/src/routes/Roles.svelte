<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    permissionsApi,
    type Role,
    type Capabilities,
  } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Separator } from "$lib/components/ui/separator";
  import {
    ArrowLeft,
    Plus,
    Pencil,
    Trash2,
    Shield,
    Loader2,
  } from "@lucide/svelte";

  let roles: Role[] = $state([]);
  let loading = $state(true);

  // Editor
  let showEditor = $state(false);
  let editing = $state<Role | null>(null);
  let roleName = $state("");
  let roleLabel = $state("");
  let roleDescription = $state("");
  let capabilities = $state<Capabilities>(emptyCapabilities());
  let saving = $state(false);

  // Delete
  let deleteTarget = $state<Role | null>(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  const CAPABILITY_LABELS: Record<keyof Capabilities, string> = {
    manage_site: "Manage site settings",
    manage_members: "Manage members",
    manage_collections: "Manage collections",
    manage_api_keys: "Manage API keys",
    manage_roles: "Manage roles",
    manage_assets: "Manage assets",
    manage_entries: "Manage entries",
    publish_entries: "Publish entries",
    read_admin: "Access admin panel",
  };

  function emptyCapabilities(): Capabilities {
    return {
      manage_site: false,
      manage_members: false,
      manage_collections: false,
      manage_api_keys: false,
      manage_roles: false,
      manage_assets: false,
      manage_entries: false,
      publish_entries: false,
      read_admin: true,
    };
  }

  $effect(() => {
    if (app.currentSpace) loadRoles();
  });

  async function loadRoles() {
    loading = true;
    try {
      const res = await permissionsApi.listRoles(app.currentSpace!.slug);
      roles = res.roles ?? [];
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
    showEditor = true;
  }

  function openEdit(role: Role) {
    editing = role;
    roleName = role.name;
    roleLabel = role.label;
    roleDescription = role.description;
    capabilities = { ...role.capabilities };
    showEditor = true;
  }

  async function handleSave() {
    if (!app.currentSpace) return;
    saving = true;
    try {
      if (editing) {
        await permissionsApi.updateRole(
          app.currentSpace.slug,
          editing.name,
          { label: roleLabel, description: roleDescription, capabilities },
        );
        toast.success("Role updated");
      } else {
        const name = roleName || roleLabel.toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^_|_$/g, "");
        await permissionsApi.createRole(app.currentSpace.slug, {
          name,
          label: roleLabel,
          description: roleDescription,
          capabilities,
        });
        toast.success("Role created");
      }
      showEditor = false;
      await loadRoles();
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
      await loadRoles();
    } catch {
      toast.error("Failed to delete role");
    } finally {
      deleting = false;
    }
  }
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
    <Button onclick={openCreate}>
      <Plus class="mr-2 size-4" />
      New role
    </Button>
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
                <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
                  <Shield class="size-5 text-primary" />
                </div>
                <div>
                  <p class="font-semibold">{role.label}</p>
                  <p class="text-xs text-muted-foreground">{role.name}</p>
                </div>
              </div>
              {#if role.is_system}
                <Badge variant="secondary">System</Badge>
              {:else}
                <div class="flex gap-1">
                  <Button variant="ghost" size="sm" class="size-8 p-0" onclick={() => openEdit(role)}>
                    <Pencil class="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-8 p-0 text-destructive hover:text-destructive"
                    onclick={() => { deleteTarget = role; showDeleteDialog = true; }}
                  >
                    <Trash2 class="size-4" />
                  </Button>
                </div>
              {/if}
            </div>
            {#if role.description}
              <p class="mt-2 text-sm text-muted-foreground">{role.description}</p>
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
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<!-- Role editor dialog -->
<Dialog.Root bind:open={showEditor}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{editing ? "Edit role" : "New role"}</Dialog.Title>
      <Dialog.Description>
        Configure role name and permissions
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={(e) => { e.preventDefault(); handleSave(); }} class="space-y-4">
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <label for="role-label" class="text-sm font-medium">Label</label>
          <Input id="role-label" placeholder="e.g. Editor" bind:value={roleLabel} required />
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
        <label for="role-desc" class="text-sm font-medium">Description</label>
        <Input id="role-desc" placeholder="What can this role do?" bind:value={roleDescription} />
      </div>

      <Separator />

      <div class="space-y-3">
        <p class="text-sm font-medium">Permissions</p>
        {#each Object.entries(CAPABILITY_LABELS) as [key, label]}
          <label class="flex items-center justify-between">
            <span class="text-sm">{label}</span>
            <Switch
              checked={capabilities[key as keyof Capabilities]}
              onCheckedChange={(v) => {
                capabilities = { ...capabilities, [key]: v };
              }}
            />
          </label>
        {/each}
      </div>

      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showEditor = false)}>Cancel</Button>
        <Button type="submit" disabled={saving || !roleLabel}>
          {saving ? "Saving..." : editing ? "Update" : "Create"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Delete confirmation -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete role</AlertDialog.Title>
      <AlertDialog.Description>
        Delete the "{deleteTarget?.label}" role? Members with this role will lose access.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={handleDelete}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
