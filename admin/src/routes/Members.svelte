<script lang="ts">
  import { untrack } from "svelte";
  import { formatDate } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { permissionsApi, type Member, type MFAPolicy, type Role } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { navigate } from "$lib/router";
  import {
    UserPlus,
    MoreHorizontal,
    Trash2,
    Shield,
    Key,
    Users,
    Loader2,
    Search,
  } from "@lucide/svelte";

  let members = $state<Member[]>([]);
  let roles = $state<Role[]>([]);
  let assignableNames = $state<string[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let rolesError = $state("");
  let search = $state("");
  let roleFilter = $state("");
  let mfaFilter = $state("");
  let showAdd = $state(false);
  let addEmail = $state("");
  let addRole = $state("");
  let target = $state<Member | null>(null);
  let memberDialog = $state<"role" | "remove" | "mfa" | null>(null);
  let newRole = $state("");
  let newOverride = $state<Member["mfa_override"]>("inherit");
  let actionError = $state("");
  let busy = $state(false);
  let showPolicy = $state(false);
  let policy = $state<MFAPolicy>({ mode: "optional", required_roles: [], updated_at: "" });
  let savedPolicy = $state("");
  let policyLoading = $state(false);
  let policyError = $state("");
  let savingPolicy = $state(false);
  let loadToken = 0;
  let policyToken = 0;
  let contextVersion = 0;
  const canManageMembers = $derived(Boolean(app.currentSpace?.capabilities?.manage_members));
  const canManageRoles = $derived(Boolean(app.currentSpace?.capabilities?.manage_roles));
  const canManageApiKeys = $derived(Boolean(app.currentSpace?.capabilities?.manage_api_keys));
  const assignableRoles = $derived(roles.filter((role) => assignableNames.includes(role.name)));
  const policyValue = $derived(
    JSON.stringify({
      mode: policy.mode,
      required_roles: policy.mode === "selected_roles" ? [...policy.required_roles].sort() : [],
    }),
  );
  const filteredMembers = $derived(
    members.filter((member) => {
      const query = search.trim().toLowerCase();
      return (
        (!query || `${member.name} ${member.email}`.toLowerCase().includes(query)) &&
        (!roleFilter || member.role === roleFilter) &&
        (!mfaFilter ||
          (mfaFilter === "enabled"
            ? member.mfa_enabled
            : mfaFilter === "not_enabled"
              ? !member.mfa_enabled
              : !member.mfa_compliant))
      );
    }),
  );

  $effect(() => {
    const slug = app.currentSpace?.slug;
    const allowed = canManageMembers;
    untrack(() => {
      contextVersion++;
      loadToken++;
      policyToken++;
      members = [];
      roles = [];
      assignableNames = [];
      search = "";
      roleFilter = "";
      mfaFilter = "";
      showAdd = false;
      memberDialog = null;
      target = null;
      showPolicy = false;
      busy = false;
      savingPolicy = false;
      policyLoading = false;
      loadError = "";
      rolesError = "";
      actionError = "";
      if (slug && allowed) void loadData(slug);
      else loading = false;
    });
    return () => {
      loadToken++;
      policyToken++;
      contextVersion++;
    };
  });

  function message(error: unknown, fallback: string) {
    return error instanceof Error ? error.message : fallback;
  }
  function roleLabel(name: string) {
    return roles.find((role) => role.name === name)?.label ?? name;
  }
  function roleDescription(name: string) {
    return roles.find((role) => role.name === name)?.description;
  }
  function canEditMember(member: Member) {
    return !member.is_current && assignableNames.includes(member.role);
  }

  async function loadData(slug = app.currentSpace?.slug) {
    if (!slug || !canManageMembers) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    rolesError = "";
    const [memberResult, roleResult] = await Promise.allSettled([
      permissionsApi.listMembers(slug),
      permissionsApi.listRoles(slug),
    ]);
    if (token !== loadToken || app.currentSpace?.slug !== slug) return;
    if (memberResult.status === "fulfilled") members = memberResult.value.members ?? [];
    else loadError = message(memberResult.reason, "Members could not be loaded.");
    if (roleResult.status === "fulfilled") {
      roles = roleResult.value.roles ?? [];
      assignableNames = roleResult.value.assignable_roles ?? [];
    } else {
      rolesError = "Roles could not be loaded.";
      assignableNames = [];
    }
    loading = false;
  }

  function openAdd() {
    toast.dismissSuccess();
    addEmail = "";
    addRole = "";
    actionError = "";
    showAdd = true;
  }
  function openMember(member: Member, dialog: "role" | "remove" | "mfa") {
    toast.dismissSuccess();
    target = member;
    newRole = member.role;
    newOverride = member.mfa_override;
    actionError = "";
    memberDialog = dialog;
  }
  async function mutate(kind: "add" | "role" | "remove" | "mfa") {
    const slug = app.currentSpace?.slug;
    const member = target;
    if (!slug || !canManageMembers || busy || loading || loadError) return;
    if (kind !== "add" && !member) return;
    if (kind === "add" && (!addEmail.trim() || !assignableNames.includes(addRole))) return;
    if (
      kind === "role" &&
      (!member ||
        !canEditMember(member) ||
        newRole === member.role ||
        !assignableNames.includes(newRole))
    )
      return;
    if (kind === "remove" && (!member || !canEditMember(member) || member.role === "owner")) return;
    const version = contextVersion;
    busy = true;
    actionError = "";
    try {
      if (kind === "add")
        await permissionsApi.addMember(slug, { email: addEmail.trim(), role: addRole });
      else if (kind === "role")
        await permissionsApi.updateMemberRole(slug, member!.user_id, { role: newRole });
      else if (kind === "remove") await permissionsApi.removeMember(slug, member!.user_id);
      else
        await permissionsApi.updateMemberMFAOverride(slug, member!.user_id, {
          override: newOverride,
        });
      if (version !== contextVersion) return;
      showAdd = false;
      memberDialog = null;
      target = null;
      toast.success(
        kind === "add"
          ? "Member added"
          : kind === "remove"
            ? "Member removed"
            : kind === "role"
              ? "Role updated"
              : "2FA requirement updated",
      );
      await loadData(slug);
    } catch (error) {
      if (version === contextVersion)
        actionError = message(error, "Could not save this change. Try again.");
    } finally {
      if (version === contextVersion) busy = false;
    }
  }

  async function loadPolicy() {
    const slug = app.currentSpace?.slug;
    if (!slug || !canManageMembers) return;
    const token = ++policyToken;
    policyLoading = true;
    policyError = "";
    try {
      const result = await permissionsApi.mfaPolicy(slug);
      if (token !== policyToken || slug !== app.currentSpace?.slug) return;
      policy = { ...result.policy, required_roles: result.policy.required_roles ?? [] };
      savedPolicy = JSON.stringify({
        mode: policy.mode,
        required_roles: policy.mode === "selected_roles" ? [...policy.required_roles].sort() : [],
      });
    } catch (error) {
      if (token === policyToken) policyError = message(error, "2FA policy could not be loaded.");
    } finally {
      if (token === policyToken) policyLoading = false;
    }
  }
  async function savePolicy() {
    const slug = app.currentSpace?.slug;
    if (!slug || !canManageMembers || savingPolicy || policyLoading || savedPolicy === policyValue)
      return;
    if (policy.mode === "selected_roles" && !policy.required_roles.length) {
      policyError = "Select at least one role.";
      return;
    }
    const version = contextVersion;
    savingPolicy = true;
    policyError = "";
    try {
      await permissionsApi.updateMFAPolicy(slug, {
        mode: policy.mode,
        required_roles: policy.mode === "selected_roles" ? policy.required_roles : [],
      });
      if (version !== contextVersion) return;
      showPolicy = false;
      toast.success("2FA policy saved");
      await loadData(slug);
    } catch (error) {
      if (version === contextVersion)
        policyError = message(error, "Could not save the 2FA policy. Try again.");
    } finally {
      if (version === contextVersion) savingPolicy = false;
    }
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Members</h1>
    <div class="flex flex-wrap items-center gap-2">
      <div class="hidden items-center gap-2 sm:flex">{@render secondaryNavigation()}</div>
      {#if canManageMembers}<Button
          size="sm"
          onclick={openAdd}
          disabled={loading || !!loadError || !!rolesError || !assignableRoles.length}
        >
          <UserPlus class="size-4" />Add member
        </Button>{/if}
    </div>
  </div>

  {#if !canManageMembers}
    <div class="flex flex-wrap gap-2 sm:hidden">{@render secondaryNavigation()}</div>
    <div class="py-12 text-center">
      <Shield class="mx-auto mb-3 size-8 text-muted-foreground" />
      <h2 class="font-medium">Member access required</h2>
      <p class="mt-1 text-sm text-muted-foreground">Your role cannot view or manage members.</p>
    </div>
  {:else}
    <div class="flex flex-wrap items-center gap-2">
      <div class="relative min-w-0 basis-full sm:basis-auto sm:flex-1 sm:max-w-sm">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          aria-label="Search members"
          placeholder="Search members…"
          bind:value={search}
          class="pl-9"
        />
      </div>
      <select
        aria-label="Filter by role"
        bind:value={roleFilter}
        class="h-9 min-w-0 max-w-full rounded-md border bg-background px-2 text-sm"
      >
        <option value="">All roles</option>
        {#each roles as role}<option value={role.name}>{role.label}</option>{/each}
        {#each [...new Set(members.map((member) => member.role))].filter((name) => !roles.some((role) => role.name === name)) as name}<option
            value={name}
          >
            {name}
          </option>{/each}
      </select>
      <select
        aria-label="Filter by 2FA"
        bind:value={mfaFilter}
        class="h-9 min-w-0 max-w-full rounded-md border bg-background px-2 text-sm"
      >
        <option value="">All 2FA states</option><option value="enabled">Enabled</option><option
          value="not_enabled"
        >
          Not enabled
        </option><option value="required">Setup required</option>
      </select>
      <Button
        variant="outline"
        size="sm"
        onclick={() => {
          toast.dismissSuccess();
          showPolicy = true;
          savedPolicy = "";
          void loadPolicy();
        }}
        disabled={savingPolicy || !!rolesError || loading}
      >
        <Shield class="size-4" />2FA policy
      </Button>
      <div class="flex items-center gap-2 sm:hidden">{@render secondaryNavigation()}</div>
    </div>
    {#if rolesError}<div
        role="alert"
        class="flex flex-wrap items-center gap-2 text-sm text-destructive"
      >
        {rolesError}<Button variant="outline" size="sm" onclick={() => loadData()}>
          Retry roles
        </Button>
      </div>{/if}
    <div aria-busy={loading}>
      {#if loading}
        <div
          role="status"
          class="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground"
        >
          <Loader2 class="size-4 animate-spin" />Loading members…
        </div>
      {:else if loadError}
        <div role="alert" class="space-y-3 py-12 text-center">
          <p class="text-sm text-destructive">{loadError}</p>
          <Button variant="outline" size="sm" onclick={() => loadData()}>Retry</Button>
        </div>
      {:else if !filteredMembers.length}
        <div class="py-12 text-center">
          <Users class="mx-auto mb-3 size-8 text-muted-foreground" />
          <h2 class="font-medium">{members.length ? "No matching members" : "No members"}</h2>
          {#if members.length}<Button
              variant="link"
              size="sm"
              onclick={() => {
                search = "";
                roleFilter = "";
                mfaFilter = "";
              }}
            >
              Clear filters
            </Button>
          {:else}<p class="mt-1 text-sm text-muted-foreground">
              Add an existing organization user to this space.
            </p>{/if}
        </div>
      {:else}
        <div
          class="hidden overflow-x-auto rounded-lg border md:block"
          role="region"
          aria-label="Members table"
        >
          <Table.Root class="w-full min-w-0 table-fixed">
            <Table.Header class="[&_th]:static">
              <Table.Row>
                <Table.Head class="w-[34%]">Member</Table.Head><Table.Head class="w-[17%]">
                  Role
                </Table.Head><Table.Head class="w-[24%]">2FA</Table.Head><Table.Head>
                  Joined
                </Table.Head><Table.Head class="w-12">
                  <span class="sr-only">Actions</span>
                </Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each filteredMembers as member (member.user_id)}
                <Table.Row>
                  <Table.Cell class="whitespace-normal [overflow-wrap:anywhere]">
                    {@render identity(member)}
                  </Table.Cell>
                  <Table.Cell class="whitespace-normal [overflow-wrap:anywhere]">
                    <Badge variant="outline" class="h-auto min-h-5 max-w-full whitespace-normal">
                      {roleLabel(member.role)}
                    </Badge>
                  </Table.Cell>
                  <Table.Cell class="whitespace-normal">{@render mfaState(member)}</Table.Cell>
                  <Table.Cell class="whitespace-normal text-muted-foreground">
                    {member.invitation_pending ? "Pending" : formatDate(member.joined_at)}
                  </Table.Cell>
                  <Table.Cell class="px-1">{@render actions(member)}</Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        </div>
        <div class="divide-y rounded-lg border md:hidden">
          {#each filteredMembers as member (member.user_id)}
            <div class="space-y-2 p-3">
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 text-sm [overflow-wrap:anywhere]">
                  {@render identity(member)}
                </div>
                {@render actions(member)}
              </div>
              <div class="flex flex-wrap items-center gap-x-3 gap-y-2 text-xs">
                <Badge
                  variant="outline"
                  class="h-auto min-h-5 max-w-full whitespace-normal [overflow-wrap:anywhere]"
                >
                  {roleLabel(member.role)}
                </Badge>{@render mfaState(member)}
              </div>
              <p class="text-xs text-muted-foreground">{member.invitation_pending ? "Invitation pending" : `Joined ${formatDate(member.joined_at)}`}</p>
            </div>
          {/each}
        </div>
      {/if}
    </div>
    {#if !loading && !loadError}<p class="text-xs text-muted-foreground" role="status">
        {filteredMembers.length === members.length
          ? `${members.length} ${members.length === 1 ? "member" : "members"}`
          : `${filteredMembers.length} of ${members.length} members`}
      </p>{/if}
  {/if}
</div>

{#snippet secondaryNavigation()}
  {#if canManageRoles}<Button
      variant="outline"
      size="sm"
      onclick={() => navigate("/members/roles")}
    >
      <Shield class="hidden size-4 sm:block" />Roles
    </Button>{/if}
  {#if canManageApiKeys}<Button
      variant="outline"
      size="sm"
      onclick={() => navigate("/members/api-keys")}
    >
      <Key class="hidden size-4 sm:block" />API keys
    </Button>{/if}
{/snippet}

{#snippet identity(member: Member)}
  <div class="font-medium">
    {member.name || member.email}{#if member.is_current}<Badge variant="secondary" class="ml-2">
        You
      </Badge>{/if}
  </div>
  {#if member.invitation_pending}<Badge variant="outline">Pending invitation</Badge>{/if}
  {#if member.name}<div class="mt-0.5 text-muted-foreground">{member.email}</div>{/if}
{/snippet}

{#snippet mfaState(member: Member)}
  <div class="flex flex-wrap items-center gap-1.5">
    <Badge variant={!member.mfa_compliant ? "destructive" : "secondary"}>
      {!member.mfa_compliant ? "Setup required" : member.mfa_enabled ? "Enabled" : "Not enabled"}
    </Badge>
    {#if member.mfa_override === "not_required"}<span class="text-xs text-muted-foreground">
        Exempt
      </span>
    {:else if member.mfa_required && member.mfa_enabled}<span class="text-xs text-muted-foreground">
        Required
      </span>{/if}
    {#if member.mfa_override === "required"}<span class="text-xs text-muted-foreground">
        Individual rule
      </span>{/if}
  </div>
{/snippet}

{#snippet actions(member: Member)}
  <DropdownMenu.Root>
    <DropdownMenu.Trigger>
      {#snippet child({ props })}<Button
          {...props}
          variant="ghost"
          size="icon-sm"
          aria-label={`Actions for ${member.name || member.email}`}
          disabled={busy || loading}
        >
          <MoreHorizontal class="size-4" />
        </Button>{/snippet}
    </DropdownMenu.Trigger>
    <DropdownMenu.Content align="end">
      {#if canEditMember(member)}<DropdownMenu.Item onclick={() => openMember(member, "role")}>
          <Shield class="size-4" />Change role
        </DropdownMenu.Item>{/if}
      <DropdownMenu.Item onclick={() => openMember(member, "mfa")}>
        <Key class="size-4" />2FA requirement
      </DropdownMenu.Item>
      {#if canEditMember(member) && member.role !== "owner"}<DropdownMenu.Separator
        /><DropdownMenu.Item class="text-destructive" onclick={() => openMember(member, "remove")}>
          <Trash2 class="size-4" />Remove member
        </DropdownMenu.Item>{/if}
    </DropdownMenu.Content>
  </DropdownMenu.Root>
{/snippet}

<Dialog.Root
  open={showAdd}
  onOpenChange={(open) => {
    if (!busy) showAdd = open;
  }}
>
  <Dialog.Content
    showCloseButton={!busy}
    escapeKeydownBehavior={busy ? "ignore" : "close"}
    interactOutsideBehavior={busy ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>Add member</Dialog.Title><Dialog.Description>
        Add an existing organization user. Access starts immediately; no invitation email is sent.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(event) => {
        event.preventDefault();
        void mutate("add");
      }}
    >
      <Dialog.Body>
        <fieldset disabled={busy} class="min-w-0 space-y-4">
          <div class="space-y-2">
            <label for="member-email" class="text-sm font-medium">Email</label><Input
              id="member-email"
              type="email"
              autocomplete="email"
              bind:value={addEmail}
              required
            />
          </div>
          <div class="space-y-2">
            <label for="member-role" class="text-sm font-medium">Role</label><select
              id="member-role"
              bind:value={addRole}
              required
              class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
            >
              <option value="" disabled>Select role</option>{#each assignableRoles as role}<option
                  value={role.name}
                >
                  {role.label}
                </option>{/each}
            </select>
            {#if roleDescription(addRole)}<p class="text-xs text-muted-foreground">
                {roleDescription(addRole)}
              </p>{/if}
          </div>
        </fieldset>
        {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button variant="outline" disabled={busy} onclick={() => (showAdd = false)}>
          Cancel
        </Button><Button type="submit" disabled={busy || !addEmail.trim() || !addRole}>
          {busy ? "Adding…" : "Add member"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={memberDialog !== null}
  onOpenChange={(open) => {
    if (!open && !busy) memberDialog = null;
  }}
>
  <Dialog.Content
    showCloseButton={!busy}
    escapeKeydownBehavior={busy ? "ignore" : "close"}
    interactOutsideBehavior={busy ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>
        {memberDialog === "remove"
          ? "Remove member?"
          : memberDialog === "role"
            ? "Change role"
            : "2FA requirement"}
      </Dialog.Title><Dialog.Description class="[overflow-wrap:anywhere]">
        {target?.name || target?.email}{target?.name ? ` · ${target.email}` : ""}
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(event) => {
        event.preventDefault();
        if (memberDialog) void mutate(memberDialog);
      }}
    >
      <Dialog.Body>
        {#if memberDialog === "remove"}<p class="text-sm">
            They will lose access to this space. Their content will remain.
          </p>
        {:else if memberDialog === "role"}
          <div class="space-y-2">
            <label for="change-role" class="text-sm font-medium">Role</label><select
              id="change-role"
              bind:value={newRole}
              disabled={busy}
              class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
            >
              {#each assignableRoles as role}<option value={role.name}>{role.label}</option>{/each}
            </select>{#if roleDescription(newRole)}<p class="text-xs text-muted-foreground">
                {roleDescription(newRole)}
              </p>{/if}
          </div>
          {#if newRole === "owner" && target?.role !== "owner"}<p class="text-sm">
              Owners have full access and cannot be removed until their role changes.
            </p>{/if}
        {:else}
          <div class="space-y-2">
            <label for="member-mfa" class="text-sm font-medium">Requirement</label><select
              id="member-mfa"
              bind:value={newOverride}
              disabled={busy}
              class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
            >
              <option value="inherit">Use space policy</option><option value="required">
                Require 2FA
              </option>{#if target?.role !== "owner"}<option value="not_required">
                  Exempt from 2FA
                </option>{/if}
            </select>
          </div>
          <p class="text-sm text-muted-foreground">
            {newOverride === "required"
              ? "This member must set up 2FA to access the space."
              : newOverride === "not_required"
                ? "This member can access the space without 2FA, even when the space policy requires it."
                : "The space policy determines whether this member needs 2FA."}
          </p>
        {/if}
        {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button variant="outline" disabled={busy} onclick={() => (memberDialog = null)}>
          Cancel
        </Button><Button
          type="submit"
          variant={memberDialog === "remove" ? "destructive" : "default"}
          disabled={busy ||
            (memberDialog === "role" && newRole === target?.role) ||
            (memberDialog === "mfa" && newOverride === target?.mfa_override)}
        >
          {busy ? "Saving…" : memberDialog === "remove" ? "Remove member" : "Save changes"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={showPolicy}
  onOpenChange={(open) => {
    if (!savingPolicy) showPolicy = open;
  }}
>
  <Dialog.Content
    showCloseButton={!savingPolicy}
    escapeKeydownBehavior={savingPolicy ? "ignore" : "close"}
    interactOutsideBehavior={savingPolicy ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>2FA policy</Dialog.Title><Dialog.Description>
        Members who need 2FA must set it up to access this space. Individual requirements take
        precedence.
      </Dialog.Description>
    </Dialog.Header>
    {#if policyLoading}
    <Dialog.Body>
      <div role="status" class="flex items-center gap-2 text-sm">
          <Loader2 class="size-4 animate-spin" />Loading policy…
        </div>
    </Dialog.Body>
    {:else if !savedPolicy}
    <Dialog.Body>
      <div role="alert" class="space-y-3">
          <p class="text-sm text-destructive">{policyError}</p>
          <Button variant="outline" size="sm" onclick={loadPolicy}>Retry policy</Button>
        </div>
    </Dialog.Body>
    {:else}
      <form
        onsubmit={(event) => {
          event.preventDefault();
          void savePolicy();
        }}
      >
        <Dialog.Body>
          <fieldset disabled={savingPolicy} class="min-w-0 space-y-4">
            <div class="space-y-2">
              <label for="mfa-policy-mode" class="text-sm font-medium">Require 2FA for</label><select
                id="mfa-policy-mode"
                bind:value={policy.mode}
                class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
              >
                <option value="optional">No one by default</option><option value="admins_and_above">
                  Owners and admins
                </option><option value="selected_roles">Selected roles</option><option
                  value="all_members"
                >
                  All members
                </option>
              </select>
            </div>
            {#if policy.mode === "selected_roles"}<fieldset class="space-y-2">
                <legend class="mb-2 text-sm font-medium">Roles requiring 2FA</legend>
                <div class="grid gap-2 sm:grid-cols-2">
                  {#each roles as role}<label class="flex min-w-0 items-center gap-2 text-sm">
                      <input
                        type="checkbox"
                        value={role.name}
                        bind:group={policy.required_roles}
                        class="size-4 shrink-0 accent-primary"
                      /><span class="[overflow-wrap:anywhere]">{role.label}</span>
                    </label>{/each}
                </div>
              </fieldset>{/if}
          </fieldset>
          {#if policyError}<p role="alert" class="text-sm text-destructive">{policyError}</p>{/if}
        </Dialog.Body>
        <Dialog.Footer>
          <Button variant="outline" disabled={savingPolicy} onclick={() => (showPolicy = false)}>
            Cancel
          </Button><Button
            type="submit"
            disabled={savingPolicy ||
              savedPolicy === policyValue ||
              (policy.mode === "selected_roles" && !policy.required_roles.length)}
          >
            {savingPolicy ? "Saving…" : "Save policy"}
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>
