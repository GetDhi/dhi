<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { permissionsApi, type ApiKey, type Role } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Table from "$lib/components/ui/table";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Card from "$lib/components/ui/card";
  import {
    ArrowLeft,
    Plus,
    Key,
    Trash2,
    Loader2,
    Copy,
    Check,
  } from "@lucide/svelte";

  let apiKeys: ApiKey[] = $state([]);
  let roles: Role[] = $state([]);
  let loading = $state(true);

  // Create
  let showCreate = $state(false);
  let keyName = $state("");
  let keyRole = $state("");
  let keyReadOnly = $state(false);
  let keyExpiry = $state("");
  let creating = $state(false);

  // Token display (after creation)
  let showToken = $state(false);
  let createdToken = $state("");

  // Revoke
  let revokeTarget = $state<ApiKey | null>(null);
  let showRevokeDialog = $state(false);
  let revoking = $state(false);

  // Copy feedback
  let copied = $state(false);

  $effect(() => {
    if (app.currentSpace) loadData();
  });

  async function loadData() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      if (app.currentSpace.capabilities?.manage_api_keys) {
        const [keysRes, rolesRes] = await Promise.all([
          permissionsApi.listApiKeys(app.currentSpace.slug),
          permissionsApi.listRoles(app.currentSpace.slug),
        ]);
        apiKeys = keysRes.api_keys ?? [];
        roles = rolesRes.roles ?? [];
      } else {
        apiKeys = [];
        roles = [];
      }
    } catch {
      toast.error("Failed to load API keys");
    } finally {
      loading = false;
    }
  }

  async function handleCreate() {
    if (!app.currentSpace || !keyName || !keyRole) return;
    creating = true;
    try {
      const res = await permissionsApi.createApiKey(app.currentSpace.slug, {
        name: keyName,
        role: keyRole,
        read_only: keyReadOnly,
        expires_at: keyExpiry || undefined,
      });
      createdToken = res.api_key.token ?? "";
      showCreate = false;
      keyName = "";
      keyRole = "";
      keyReadOnly = false;
      keyExpiry = "";
      showToken = true;
      await loadData();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to create API key",
      );
    } finally {
      creating = false;
    }
  }

  async function handleRevoke() {
    if (!app.currentSpace || !revokeTarget) return;
    revoking = true;
    try {
      await permissionsApi.revokeApiKey(
        app.currentSpace.slug,
        revokeTarget.id,
      );
      toast.success("API key revoked");
      showRevokeDialog = false;
      revokeTarget = null;
      await loadData();
    } catch {
      toast.error("Failed to revoke API key");
    } finally {
      revoking = false;
    }
  }

  async function copyToken() {
    await navigator.clipboard.writeText(createdToken);
    copied = true;
    setTimeout(() => (copied = false), 2000);
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }

  function isExpired(key: ApiKey): boolean {
    if (!key.expires_at) return false;
    return new Date(key.expires_at) < new Date();
  }

  function roleByName(name: string): Role | undefined {
    return roles.find((role) => role.name === name);
  }

  const canManageApiKeys = $derived(
    !!app.currentSpace?.capabilities?.manage_api_keys,
  );
  const canManageRoles = $derived(
    !!app.currentSpace?.capabilities?.manage_roles,
  );
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-start gap-3 sm:gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/members")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="min-w-0 flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">API Keys</h1>
      <p class="text-sm text-muted-foreground">
        Manage programmatic access to this space
      </p>
    </div>
    {#if canManageApiKeys}
      <Button class="sm:ml-auto" onclick={() => (showCreate = true)}>
        <Plus class="mr-2 size-4" />
        New key
      </Button>
    {/if}
  </div>

  <div class="flex flex-wrap gap-2">
    <Button variant="outline" size="sm" onclick={() => navigate("/members")}>
      Members
    </Button>
    {#if canManageRoles}
      <Button variant="outline" size="sm" onclick={() => navigate("/members/roles")}>
        Roles
      </Button>
    {/if}
    <Button variant="default" size="sm" disabled>
      API Keys
    </Button>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if !canManageApiKeys}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16 text-center">
        <Key class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">API key access required</h2>
        <p class="text-sm text-muted-foreground">
          Viewing or managing API keys requires the API key management capability for this space.
        </p>
      </Card.Content>
    </Card.Root>
  {:else if apiKeys.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <Key class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No API keys</h2>
        <p class="mb-6 text-sm text-muted-foreground">
          Create an API key for programmatic access.
        </p>
        <Button onclick={() => (showCreate = true)} disabled={!canManageApiKeys}>
          <Plus class="mr-2 size-4" />
          Create first key
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="rounded-lg border">
      <Table.Root>
        <Table.Header>
          <Table.Row>
            <Table.Head>Name</Table.Head>
            <Table.Head>Role</Table.Head>
            <Table.Head>Access</Table.Head>
            <Table.Head>Created</Table.Head>
            <Table.Head>Expires</Table.Head>
            <Table.Head>Last used</Table.Head>
            <Table.Head class="w-10"></Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each apiKeys as key (key.id)}
            <Table.Row class={isExpired(key) ? "opacity-50" : ""}>
              <Table.Cell class="font-medium">
                <div class="flex items-center gap-2">
                  <Key class="size-4 text-muted-foreground" />
                  {key.name}
                </div>
              </Table.Cell>
              <Table.Cell>
                <div class="space-y-1">
                  <Badge variant="outline">
                    {roleByName(key.role)?.label ?? key.role}
                  </Badge>
                  {#if roleByName(key.role)?.description}
                    <p class="text-xs text-muted-foreground">
                      {roleByName(key.role)?.description}
                    </p>
                  {/if}
                </div>
              </Table.Cell>
              <Table.Cell>
                {#if key.read_only}
                  <Badge variant="secondary">Read only</Badge>
                {:else}
                  <Badge>Full access</Badge>
                {/if}
              </Table.Cell>
              <Table.Cell class="text-muted-foreground">
                {formatDate(key.created_at)}
              </Table.Cell>
              <Table.Cell class="text-muted-foreground">
                {#if isExpired(key)}
                  <span class="text-destructive">Expired</span>
                {:else if key.expires_at}
                  {formatDate(key.expires_at)}
                {:else}
                  <span class="text-muted-foreground/50">Never</span>
                {/if}
              </Table.Cell>
              <Table.Cell class="text-muted-foreground">
                {#if key.last_used_at}
                  {formatDate(key.last_used_at)}
                {:else}
                  <span class="text-muted-foreground/50">Never</span>
                {/if}
              </Table.Cell>
              <Table.Cell>
                <Button
                  variant="ghost"
                  size="sm"
                  class="size-8 p-0 text-destructive hover:text-destructive"
                  disabled={!canManageApiKeys}
                  onclick={() => {
                    revokeTarget = key;
                    showRevokeDialog = true;
                  }}
                >
                  <Trash2 class="size-4" />
                </Button>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Root>
    </div>
  {/if}
</div>

<!-- Create key dialog -->
<Dialog.Root bind:open={showCreate}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Create API key</Dialog.Title>
      <Dialog.Description>
        Generate a new key for programmatic access.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleCreate();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="key-name" class="text-sm font-medium">Name</label>
        <Input
          id="key-name"
          placeholder="e.g. CI/CD Pipeline"
          bind:value={keyName}
          required
        />
      </div>
      <div class="space-y-2">
        <label for="key-role" class="text-sm font-medium">Role</label>
        <Select.Root
          type="single"
          value={keyRole}
          onValueChange={(v) => {
            if (v) keyRole = v;
          }}
        >
          <Select.Trigger class="w-full">
            {roles.find((r) => r.name === keyRole)?.label ?? "Select role"}
          </Select.Trigger>
          <Select.Content>
            {#each roles as role}
              <Select.Item value={role.name}>{role.label}</Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
        {#if roleByName(keyRole)?.description}
          <p class="text-xs text-muted-foreground">
            {roleByName(keyRole)?.description}
          </p>
        {/if}
      </div>
      <label class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Read only</p>
          <p class="text-xs text-muted-foreground">
            Restrict to GET requests only
          </p>
        </div>
        <Switch
          checked={keyReadOnly}
          onCheckedChange={(v) => (keyReadOnly = v)}
        />
      </label>
      <div class="space-y-2">
        <label for="key-expiry" class="text-sm font-medium">
          Expiry
          <span class="font-normal text-muted-foreground">(optional)</span>
        </label>
        <Input id="key-expiry" type="date" bind:value={keyExpiry} />
      </div>
      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showCreate = false)}>Cancel</Button
        >
        <Button type="submit" disabled={!canManageApiKeys || creating || !keyName || !keyRole}>
          {creating ? "Creating..." : "Create key"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Token display dialog -->
<Dialog.Root bind:open={showToken}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>API key created</Dialog.Title>
      <Dialog.Description>
        Copy your key now. You won't be able to see it again.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <div
        class="flex items-center gap-2 rounded-lg border bg-muted/50 p-3 font-mono text-sm"
      >
        <code class="flex-1 break-all">{createdToken}</code>
        <Button variant="ghost" size="sm" class="size-8 shrink-0 p-0" onclick={copyToken}>
          {#if copied}
            <Check class="size-4 text-green-500" />
          {:else}
            <Copy class="size-4" />
          {/if}
        </Button>
      </div>
      <p class="text-xs text-muted-foreground">
        Store this key securely. It will not be shown again after you close this
        dialog.
      </p>
    </div>
    <Dialog.Footer>
      <Button onclick={() => (showToken = false)}>Done</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Revoke confirmation -->
<AlertDialog.Root bind:open={showRevokeDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Revoke API key</AlertDialog.Title>
      <AlertDialog.Description>
        Revoke "{revokeTarget?.name}"? Any integrations using this key will stop
        working immediately.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleRevoke}
        disabled={!canManageApiKeys || revoking}
      >
        {revoking ? "Revoking..." : "Revoke"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
