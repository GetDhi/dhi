<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    permissionsApi,
    type Member,
    type Role,
  } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { navigate } from "$lib/router";
  import {
    UserPlus,
    MoreHorizontal,
    Trash2,
    Shield,
    Key,
    Users,
    Loader2,
  } from "@lucide/svelte";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as Card from "$lib/components/ui/card";

  // --- Members state ---
  let members: Member[] = $state([]);
  let roles: Role[] = $state([]);
  let loading = $state(true);

  // Invite
  let showInvite = $state(false);
  let inviteEmail = $state("");
  let inviteRole = $state("");
  let inviting = $state(false);

  // Remove
  let removeTarget = $state<Member | null>(null);
  let showRemoveDialog = $state(false);
  let removing = $state(false);

  // Change role
  let roleChangeTarget = $state<Member | null>(null);
  let showRoleChange = $state(false);
  let newRole = $state("");
  let changingRole = $state(false);

  $effect(() => {
    if (app.currentSpace) {
      loadData();
    }
  });

  async function loadData() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const tasks: Promise<void>[] = [];
      if (app.currentSpace.capabilities?.manage_members) {
        tasks.push(
          permissionsApi.listMembers(app.currentSpace.slug).then((membersRes) => {
            members = membersRes.members ?? [];
          }),
        );
      } else {
        members = [];
      }
      if (app.currentSpace.capabilities?.manage_roles || app.currentSpace.capabilities?.manage_members || app.currentSpace.capabilities?.manage_api_keys) {
        tasks.push(
          permissionsApi.listRoles(app.currentSpace.slug).then((rolesRes) => {
            roles = rolesRes.roles ?? [];
          }),
        );
      } else {
        roles = [];
      }
      await Promise.all(tasks);
    } catch {
      toast.error("Failed to load team data");
    } finally {
      loading = false;
    }
  }

  async function handleInvite() {
    if (!app.currentSpace || !inviteEmail || !inviteRole) return;
    inviting = true;
    try {
      await permissionsApi.addMember(app.currentSpace.slug, {
        email: inviteEmail,
        role: inviteRole,
      });
      toast.success("Member added");
      showInvite = false;
      inviteEmail = "";
      inviteRole = "";
      await loadData();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to add member");
    } finally {
      inviting = false;
    }
  }

  async function handleRemove() {
    if (!app.currentSpace || !removeTarget) return;
    removing = true;
    try {
      await permissionsApi.removeMember(
        app.currentSpace.slug,
        removeTarget.user_id,
      );
      toast.success("Member removed");
      showRemoveDialog = false;
      removeTarget = null;
      await loadData();
    } catch {
      toast.error("Failed to remove member");
    } finally {
      removing = false;
    }
  }

  async function handleRoleChange() {
    if (!app.currentSpace || !roleChangeTarget || !newRole) return;
    changingRole = true;
    try {
      await permissionsApi.updateMemberRole(
        app.currentSpace.slug,
        roleChangeTarget.user_id,
        { role: newRole },
      );
      toast.success("Role updated");
      showRoleChange = false;
      roleChangeTarget = null;
      await loadData();
    } catch {
      toast.error("Failed to update role");
    } finally {
      changingRole = false;
    }
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }

  function roleByName(name: string): Role | undefined {
    return roles.find((role) => role.name === name);
  }

  const capabilities = $derived(app.currentSpace?.capabilities);
  const canManageMembers = $derived(!!capabilities?.manage_members);
  const canManageRoles = $derived(!!capabilities?.manage_roles);
  const canManageApiKeys = $derived(!!capabilities?.manage_api_keys);
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Members</h1>
      <p class="text-sm text-muted-foreground">
        Manage team access for {app.currentSpace?.name ?? "your space"}
      </p>
    </div>
    <div class="flex gap-2">
      {#if canManageRoles}
        <Button variant="outline" onclick={() => navigate("/members/roles")}>
          <Shield class="mr-2 size-4" />
          Roles
        </Button>
      {/if}
      {#if canManageApiKeys}
        <Button variant="outline" onclick={() => navigate("/members/api-keys")}>
          <Key class="mr-2 size-4" />
          API Keys
        </Button>
      {/if}
      {#if canManageMembers}
        <Button onclick={() => (showInvite = true)}>
          <UserPlus class="mr-2 size-4" />
          Add member
        </Button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if !canManageMembers}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16 text-center">
        <Shield class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">Member access required</h2>
        <p class="mb-4 text-sm text-muted-foreground">
          You can open roles and API keys from here if you have those capabilities, but viewing and managing members requires member administration access.
        </p>
      </Card.Content>
    </Card.Root>
  {:else if members.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <Users class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No members</h2>
        <p class="mb-6 text-sm text-muted-foreground">
          Add team members to collaborate.
        </p>
        <Button onclick={() => (showInvite = true)}>
          <UserPlus class="mr-2 size-4" />
          Add first member
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="rounded-lg border">
      <Table.Root>
        <Table.Header>
          <Table.Row>
            <Table.Head>Name</Table.Head>
            <Table.Head>Email</Table.Head>
            <Table.Head>Role</Table.Head>
            <Table.Head>Joined</Table.Head>
            <Table.Head class="w-10"></Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each members as member (member.user_id)}
            <Table.Row>
              <Table.Cell class="font-medium">
                {member.name}
                {#if member.is_current}
                  <Badge variant="secondary" class="ml-2">you</Badge>
                {/if}
              </Table.Cell>
              <Table.Cell class="text-muted-foreground">
                {member.email}
              </Table.Cell>
              <Table.Cell>
                <div class="space-y-1">
                  <Badge variant="outline">
                    {roleByName(member.role)?.label ?? member.role}
                  </Badge>
                  {#if roleByName(member.role)?.description}
                    <p class="text-xs text-muted-foreground">
                      {roleByName(member.role)?.description}
                    </p>
                  {/if}
                </div>
              </Table.Cell>
              <Table.Cell class="text-muted-foreground">
                {formatDate(member.joined_at)}
              </Table.Cell>
              <Table.Cell>
                {#if !member.is_current && canManageMembers}
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger>
                      <Button variant="ghost" size="sm" class="size-8 p-0">
                        <MoreHorizontal class="size-4" />
                      </Button>
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Content align="end">
                      <DropdownMenu.Item
                        onclick={() => {
                          roleChangeTarget = member;
                          newRole = member.role;
                          showRoleChange = true;
                        }}
                      >
                        <Shield class="size-4" />
                        <span>Change role</span>
                      </DropdownMenu.Item>
                      <DropdownMenu.Separator />
                      <DropdownMenu.Item
                        class="text-destructive"
                        onclick={() => {
                          removeTarget = member;
                          showRemoveDialog = true;
                        }}
                      >
                        <Trash2 class="size-4" />
                        <span>Remove</span>
                      </DropdownMenu.Item>
                    </DropdownMenu.Content>
                  </DropdownMenu.Root>
                {/if}
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Root>
    </div>
  {/if}
</div>

<!-- Invite dialog -->
<Dialog.Root bind:open={showInvite}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Add member</Dialog.Title>
      <Dialog.Description>
        Invite a user by email address.
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={(e) => { e.preventDefault(); handleInvite(); }} class="space-y-4">
      <div class="space-y-2">
        <label for="invite-email" class="text-sm font-medium">Email</label>
        <Input
          id="invite-email"
          type="email"
          placeholder="user@example.com"
          bind:value={inviteEmail}
          required
        />
      </div>
      <div class="space-y-2">
        <label for="invite-role" class="text-sm font-medium">Role</label>
        <Select.Root type="single" value={inviteRole} onValueChange={(v) => { if (v) inviteRole = v; }}>
          <Select.Trigger class="w-full">
            {roles.find((r) => r.name === inviteRole)?.label ?? "Select role"}
          </Select.Trigger>
          <Select.Content>
            {#each roles as role}
              <Select.Item value={role.name}>
                {role.label}
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
        {#if roleByName(inviteRole)?.description}
          <p class="text-xs text-muted-foreground">
            {roleByName(inviteRole)?.description}
          </p>
        {/if}
      </div>
      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showInvite = false)}>Cancel</Button>
        <Button type="submit" disabled={!canManageMembers || inviting || !inviteEmail || !inviteRole}>
          {inviting ? "Adding..." : "Add member"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Change role dialog -->
<Dialog.Root bind:open={showRoleChange}>
  <Dialog.Content class="sm:max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Change role</Dialog.Title>
      <Dialog.Description>
        Update role for {roleChangeTarget?.name}
      </Dialog.Description>
    </Dialog.Header>
    <Select.Root type="single" value={newRole} onValueChange={(v) => { if (v) newRole = v; }}>
      <Select.Trigger class="w-full">
        {roles.find((r) => r.name === newRole)?.label ?? "Select role"}
      </Select.Trigger>
      <Select.Content>
        {#each roles as role}
          <Select.Item value={role.name}>{role.label}</Select.Item>
        {/each}
      </Select.Content>
    </Select.Root>
    {#if roleByName(newRole)?.description}
      <p class="text-xs text-muted-foreground">
        {roleByName(newRole)?.description}
      </p>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showRoleChange = false)}>Cancel</Button>
      <Button onclick={handleRoleChange} disabled={!canManageMembers || changingRole}>
        {changingRole ? "Saving..." : "Save"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Remove confirmation -->
<AlertDialog.Root bind:open={showRemoveDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Remove member</AlertDialog.Title>
      <AlertDialog.Description>
        Remove {removeTarget?.name} ({removeTarget?.email}) from this space? They will lose all access.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={handleRemove}
        disabled={!canManageMembers || removing}
      >
        {removing ? "Removing..." : "Remove"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
