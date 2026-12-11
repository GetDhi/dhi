<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { permissionsApi, type Member, type MFAPolicy, type Role } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import * as Table from "$lib/components/ui/table";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Separator } from "$lib/components/ui/separator";
  import { navigate } from "$lib/router";
  import { UserPlus, MoreHorizontal, Trash2, Shield, Key, Users, Loader2 } from "@lucide/svelte";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as Card from "$lib/components/ui/card";
  // --- Members state ---
  let members: Member[] = $state([]);
  let roles: Role[] = $state([]);
  let loading = $state(true);
  let mfaPolicy = $state<MFAPolicy>({
    mode: "optional",
    required_roles: [],
    updated_at: "",
  });
  let apiKeyCount = $state<number | null>(null);
  let savingMFAPolicy = $state(false);
  let updatingMFAOverride = $state<string | null>(null);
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
        tasks.push(
          permissionsApi.mfaPolicy(app.currentSpace.slug).then((policyRes) => {
            mfaPolicy = policyRes.policy;
          }),
        );
      } else {
        members = [];
      }
      if (
        app.currentSpace.capabilities?.manage_roles ||
        app.currentSpace.capabilities?.manage_members ||
        app.currentSpace.capabilities?.manage_api_keys
      ) {
        tasks.push(
          permissionsApi.listRoles(app.currentSpace.slug).then((rolesRes) => {
            roles = rolesRes.roles ?? [];
          }),
        );
      } else {
        roles = [];
      }
      if (app.currentSpace.capabilities?.manage_api_keys) {
        tasks.push(
          permissionsApi.listApiKeys(app.currentSpace.slug).then((keysRes) => {
            apiKeyCount = keysRes.api_keys?.length ?? 0;
          }),
        );
      } else {
        apiKeyCount = null;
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
      await permissionsApi.removeMember(app.currentSpace.slug, removeTarget.user_id);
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
      await permissionsApi.updateMemberRole(app.currentSpace.slug, roleChangeTarget.user_id, {
        role: newRole,
      });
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
  async function saveMFAPolicy() {
    if (!app.currentSpace) return;
    savingMFAPolicy = true;
    try {
      const { policy } = await permissionsApi.updateMFAPolicy(app.currentSpace.slug, {
        mode: mfaPolicy.mode,
        required_roles: mfaPolicy.required_roles,
      });
      mfaPolicy = policy;
      toast.success("2FA policy saved");
      await loadData();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save 2FA policy");
    } finally {
      savingMFAPolicy = false;
    }
  }
  function toggleRequiredRole(roleName: string, checked: boolean) {
    const next = new Set(mfaPolicy.required_roles);
    if (checked) {
      next.add(roleName);
    } else {
      next.delete(roleName);
    }
    mfaPolicy = {
      ...mfaPolicy,
      required_roles: [...next],
    };
  }
  async function updateMemberMFAOverride(member: Member, override: Member["mfa_override"]) {
    if (!app.currentSpace) return;
    updatingMFAOverride = member.user_id;
    try {
      await permissionsApi.updateMemberMFAOverride(app.currentSpace.slug, member.user_id, {
        override,
      });
      toast.success("2FA override updated");
      await loadData();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update 2FA override");
    } finally {
      updatingMFAOverride = null;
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
  function formatMFAMode(mode: MFAPolicy["mode"]): string {
    switch (mode) {
      case "all_members":
        return "All members";
      case "admins_and_above":
        return "Admins and above";
      case "selected_roles":
        return "Selected roles";
      default:
        return "Optional";
    }
  }
  const capabilities = $derived(app.currentSpace?.capabilities);
  const canManageMembers = $derived(!!capabilities?.manage_members);
  const canManageRoles = $derived(!!capabilities?.manage_roles);
  const canManageApiKeys = $derived(!!capabilities?.manage_api_keys);
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Members</h1>
      <p class="text-sm text-muted-foreground">
        Manage team access for {app.currentSpace?.name ?? "your space"}
      </p>
    </div>
    <div class="flex flex-wrap gap-2">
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

  <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
    <button type="button" class="w-full text-left" onclick={() => navigate("/members")}>
      <Card.Root class="border-primary/30 bg-primary/5 transition-colors hover:bg-primary/10">
        <Card.Content class="py-5">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <p class="text-sm font-medium">Members</p>
              <p class="text-xs text-muted-foreground">Team directory and access assignments</p>
            </div>
            <Users class="size-4 text-primary" />
          </div>
          <div class="mt-4 text-2xl font-semibold">
            {loading ? "—" : members.length}
          </div>
          <p class="mt-1 text-xs text-muted-foreground">
            {canManageMembers ? "Manage people in this space" : "Current section"}
          </p>
        </Card.Content>
      </Card.Root>
    </button>

    {#if canManageRoles}
      <button type="button" class="w-full text-left" onclick={() => navigate("/members/roles")}>
        <Card.Root class="transition-colors hover:bg-muted/40">
          <Card.Content class="py-5">
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1">
                <p class="text-sm font-medium">Roles</p>
                <p class="text-xs text-muted-foreground">
                  Permissions, scopes, and access profiles
                </p>
              </div>
              <Shield class="size-4 text-muted-foreground" />
            </div>
            <div class="mt-4 text-2xl font-semibold">
              {loading ? "—" : roles.length}
            </div>
            <p class="mt-1 text-xs text-muted-foreground">Open role management</p>
          </Card.Content>
        </Card.Root>
      </button>
    {/if}

    {#if canManageApiKeys}
      <button type="button" class="w-full text-left" onclick={() => navigate("/members/api-keys")}>
        <Card.Root class="transition-colors hover:bg-muted/40">
          <Card.Content class="py-5">
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1">
                <p class="text-sm font-medium">API Keys</p>
                <p class="text-xs text-muted-foreground">
                  Programmatic access and automation credentials
                </p>
              </div>
              <Key class="size-4 text-muted-foreground" />
            </div>
            <div class="mt-4 text-2xl font-semibold">
              {loading || apiKeyCount === null ? "—" : apiKeyCount}
            </div>
            <p class="mt-1 text-xs text-muted-foreground">Open API key management</p>
          </Card.Content>
        </Card.Root>
      </button>
    {/if}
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
          You can open roles and API keys from here if you have those capabilities, but viewing and
          managing members requires member administration access.
        </p>
      </Card.Content>
    </Card.Root>
  {:else if members.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <Users class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No members</h2>
        <p class="mb-6 text-sm text-muted-foreground">Add team members to collaborate.</p>
        <Button onclick={() => (showInvite = true)}>
          <UserPlus class="mr-2 size-4" />
          Add first member
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <Card.Root>
      <Card.Header>
        <Card.Title>Two-factor requirements</Card.Title>
        <Card.Description>
          Require 2FA for this space by policy, role, or individual exception.
        </Card.Description>
      </Card.Header>
      <Card.Content class="space-y-6">
        <div class="grid gap-4 md:grid-cols-2">
          <div class="space-y-2">
            <label for="mfa-mode" class="text-sm font-medium">Policy</label>
            <Select.Root
              type="single"
              value={mfaPolicy.mode}
              onValueChange={(value) => {
                if (!value) return;
                mfaPolicy = {
                  ...mfaPolicy,
                  mode: value as MFAPolicy["mode"],
                };
              }}
            >
              <Select.Trigger id="mfa-mode" class="w-full">
                {formatMFAMode(mfaPolicy.mode)}
              </Select.Trigger>
              <Select.Content>
                <Select.Item value="optional">Optional</Select.Item>
                <Select.Item value="admins_and_above">Admins and above</Select.Item>
                <Select.Item value="selected_roles">Selected roles</Select.Item>
                <Select.Item value="all_members">All members</Select.Item>
              </Select.Content>
            </Select.Root>
          </div>

          <div class="rounded-lg border bg-muted/20 px-4 py-3 text-sm text-muted-foreground">
            <p class="font-medium text-foreground">Current rule</p>
            <p class="mt-1">
              {#if mfaPolicy.mode === "selected_roles"}
                Members in the selected roles must enroll in 2FA unless they have an explicit
                exception.
              {:else if mfaPolicy.mode === "admins_and_above"}
                Owners and admins must enroll in 2FA unless they have an explicit exception.
              {:else if mfaPolicy.mode === "all_members"}
                Every member in this space must enroll in 2FA unless they have an explicit
                exception.
              {:else}
                2FA is optional unless a member has an explicit requirement override.
              {/if}
            </p>
          </div>
        </div>

        {#if mfaPolicy.mode === "selected_roles"}
          <div class="space-y-3">
            <p class="text-sm font-medium">Roles that require 2FA</p>
            <div class="grid gap-3 md:grid-cols-2">
              {#each roles as role}
                <label class="flex items-start gap-3 rounded-lg border px-4 py-3">
                  <Checkbox
                    checked={mfaPolicy.required_roles.includes(role.name)}
                    onCheckedChange={(checked) => toggleRequiredRole(role.name, !!checked)}
                  />
                  <div class="space-y-1">
                    <p class="font-medium">{role.label}</p>
                    <p class="text-sm text-muted-foreground">{role.description}</p>
                  </div>
                </label>
              {/each}
            </div>
          </div>
        {/if}
      </Card.Content>
      <Card.Footer class="justify-end">
        <Button onclick={saveMFAPolicy} disabled={savingMFAPolicy}>
          {savingMFAPolicy ? "Saving..." : "Save 2FA policy"}
        </Button>
      </Card.Footer>
    </Card.Root>

    <div class="rounded-lg border">
      <Table.Root>
        <Table.Header>
          <Table.Row>
            <Table.Head>Name</Table.Head>
            <Table.Head>Email</Table.Head>
            <Table.Head>Role</Table.Head>
            <Table.Head>2FA</Table.Head>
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
              <Table.Cell>
                <div class="space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge variant={member.mfa_enabled ? "default" : "secondary"}>
                      {member.mfa_enabled ? "Enabled" : "Not enabled"}
                    </Badge>
                    {#if member.mfa_required}
                      <Badge variant={member.mfa_compliant ? "outline" : "destructive"}>
                        {member.mfa_compliant ? "Required" : "Required now"}
                      </Badge>
                    {/if}
                    {#if member.mfa_override !== "inherit"}
                      <Badge variant="outline">
                        Override: {member.mfa_override === "required" ? "Required" : "Exempt"}
                      </Badge>
                    {/if}
                  </div>
                  <p class="text-xs text-muted-foreground">
                    {#if member.mfa_required}
                      {member.mfa_requirement_source || "Required by policy"}
                    {:else}
                      Optional
                    {/if}
                  </p>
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
                        disabled={updatingMFAOverride === member.user_id}
                        onclick={() => updateMemberMFAOverride(member, "inherit")}
                      >
                        <span>Use space default</span>
                      </DropdownMenu.Item>
                      <DropdownMenu.Item
                        disabled={updatingMFAOverride === member.user_id}
                        onclick={() => updateMemberMFAOverride(member, "required")}
                      >
                        <span>Require 2FA</span>
                      </DropdownMenu.Item>
                      <DropdownMenu.Item
                        disabled={updatingMFAOverride === member.user_id}
                        onclick={() => updateMemberMFAOverride(member, "not_required")}
                      >
                        <span>Exempt from 2FA</span>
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
      <Dialog.Description>Invite a user by email address.</Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleInvite();
      }}
      class="space-y-4"
    >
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
        <Select.Root
          type="single"
          value={inviteRole}
          onValueChange={(v) => {
            if (v) inviteRole = v;
          }}
        >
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
        <Button
          type="submit"
          disabled={!canManageMembers || inviting || !inviteEmail || !inviteRole}
        >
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
    <Select.Root
      type="single"
      value={newRole}
      onValueChange={(v) => {
        if (v) newRole = v;
      }}
    >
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
        Remove {removeTarget?.name} ({removeTarget?.email}) from this space? They will lose all
        access.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleRemove}
        disabled={!canManageMembers || removing}
      >
        {removing ? "Removing..." : "Remove"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
