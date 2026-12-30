<script lang="ts">
  import { untrack, onMount } from "svelte";
  import {
    fromDateTimeInput,
    formatDate,
    formatDateTime,
    settings,
  } from "$lib/regional/index.svelte";
  import RegionalDateInput from "$lib/regional/DateInput.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { permissionsApi, type ApiKey, type Role } from "$lib/api/permissions";

  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Plus, Key, Trash2, Loader2, Copy, Check, Search } from "@lucide/svelte";
  let apiKeys = $state<ApiKey[]>([]),
    roles = $state<Role[]>([]);
  const collections = $derived(app.collections);
  let assignableNames = $state<string[]>([]);
  let loading = $state(true),
    loadError = $state(""),
    rolesError = $state("");
  const collectionsError = $derived(app.collectionsError);
  let search = $state(""),
    statusFilter = $state("");
  let showCreate = $state(false),
    creating = $state(false),
    tokenStage = $state(false);
  let keyName = $state(""),
    keyRole = $state(""),
    keyReadOnly = $state(true),
    keyExpiry = $state("");
  let restrictCollections = $state(false),
    selectedCollections = $state<string[]>([]);
  let createError = $state(""),
    createdToken = $state(""),
    createdName = $state("");
  let copied = $state(false),
    copyError = $state("");
  let revokeTarget = $state<ApiKey | null>(null),
    revoking = $state(false),
    revokeError = $state("");
  let now = $state(Date.now());
  let version = 0,
    loadToken = 0;
  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_api_keys));
  const canManageRoles = $derived(Boolean(app.currentSpace?.capabilities?.manage_roles));
  const assignableRoles = $derived(roles.filter((role) => assignableNames.includes(role.name)));
  const roleCollections = $derived(
    collections.filter((collection) => {
      const role = roles.find((role) => role.name === keyRole);
      const scope = role?.collection_scopes?.find((scope) => scope.collection === collection.name);
      if (scope) return Object.values(scope.permissions).some(Boolean);
      if (role && !role.is_system && role.collection_scopes?.length) return false;
      return Boolean(role?.capabilities.read_admin || role?.capabilities.manage_entries);
    }),
  );
  const filteredKeys = $derived(
    apiKeys.filter(
      (key) =>
        (!statusFilter || (statusFilter === "expired" ? isExpired(key) : !isExpired(key))) &&
        `${key.name} ${roleLabel(key.role)}`.toLowerCase().includes(search.trim().toLowerCase()),
    ),
  );
  onMount(() => {
    const timer = setInterval(() => (now = Date.now()), 30000);
    return () => clearInterval(timer);
  });
  $effect(() => {
    const slug = app.currentSpace?.slug,
      allowed = canManage;
    untrack(() => {
      version++;
      loadToken++;
      apiKeys = [];
      roles = [];
      assignableNames = [];
      search = "";
      statusFilter = "";
      showCreate = false;
      createdToken = "";
      tokenStage = false;
      revokeTarget = null;
      creating = false;
      revoking = false;
      loadError = "";
      rolesError = "";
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
  function roleLabel(name: string) {
    return roles.find((role) => role.name === name)?.label ?? name;
  }
  function isExpired(key: ApiKey) {
    return !!key.expires_at && new Date(key.expires_at).getTime() <= now;
  }
  function collectionLabel(name: string) {
    return collections.find((collection) => collection.name === name)?.label ?? name;
  }
  async function loadData(slug = app.currentSpace?.slug) {
    if (!slug || !canManage) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    rolesError = "";
    const [keysResult, rolesResult] = await Promise.allSettled([
      permissionsApi.listApiKeys(slug),
      permissionsApi.listRoles(slug),
      app.loadCollections(),
    ]);
    if (token !== loadToken || slug !== app.currentSpace?.slug) return;
    if (keysResult.status === "fulfilled") apiKeys = keysResult.value.api_keys ?? [];
    else loadError = message(keysResult.reason, "API keys could not be loaded.");
    if (rolesResult.status === "fulfilled") {
      roles = rolesResult.value.roles ?? [];
      assignableNames = rolesResult.value.assignable_roles ?? [];
    } else {
      rolesError = "Roles could not be loaded.";
      assignableNames = [];
    }
    now = Date.now();
    loading = false;
  }
  function openCreate() {
    toast.dismissSuccess();
    keyName = "";
    keyRole = "";
    keyReadOnly = true;
    keyExpiry = "";
    restrictCollections = false;
    selectedCollections = [];
    createError = "";
    createdToken = "";
    createdName = "";
    copied = false;
    copyError = "";
    tokenStage = false;
    showCreate = true;
  }
  function closeCreate() {
    if (creating) return;
    showCreate = false;
    createdToken = "";
    tokenStage = false;
    copied = false;
    copyError = "";
  }
  async function createKey() {
    const slug = app.currentSpace?.slug;
    if (
      !slug ||
      !canManage ||
      creating ||
      tokenStage ||
      loading ||
      app.collectionsLoading ||
      loadError ||
      rolesError ||
      collectionsError
    )
      return;
    createError = "";
    if (!keyName.trim() || !assignableNames.includes(keyRole)) {
      createError = "Enter a name and choose a role.";
      return;
    }
    if (restrictCollections && !selectedCollections.length) {
      createError = "Select at least one collection.";
      return;
    }
    let expiresAt: string | undefined;
    try {
      expiresAt = keyExpiry ? fromDateTimeInput(keyExpiry) : undefined;
      if (expiresAt && new Date(expiresAt).getTime() <= Date.now())
        throw new Error("Choose an expiry in the future.");
    } catch (error) {
      createError = message(error, "Choose a valid expiry.");
      return;
    }
    const scopeVersion = version;
    creating = true;
    try {
      const result = await permissionsApi.createApiKey(slug, {
        name: keyName.trim(),
        role: keyRole,
        read_only: keyReadOnly,
        expires_at: expiresAt,
        allowed_collections: restrictCollections ? selectedCollections : [],
      });
      if (scopeVersion !== version) return;
      createdToken = result.api_key.token ?? "";
      createdName = result.api_key.name || keyName.trim();
      tokenStage = true;
      if (!createdToken)
        copyError = "The key was created without a token. Revoke it and create another key.";
      void loadData(slug);
    } catch (error) {
      if (scopeVersion === version)
        createError = message(error, "Could not create this key. Try again.");
    } finally {
      if (scopeVersion === version) creating = false;
    }
  }
  async function copyToken() {
    const token = createdToken,
      scopeVersion = version;
    copyError = "";
    try {
      await navigator.clipboard.writeText(token);
      if (scopeVersion === version && createdToken === token) copied = true;
    } catch {
      if (scopeVersion === version && createdToken === token)
        copyError = "Could not copy. Select the key and copy it manually.";
    }
  }
  async function revokeKey() {
    const slug = app.currentSpace?.slug,
      key = revokeTarget;
    if (!slug || !canManage || !key || revoking || !assignableNames.includes(key.role)) return;
    const scopeVersion = version;
    revoking = true;
    revokeError = "";
    try {
      await permissionsApi.revokeApiKey(slug, key.id);
      if (scopeVersion !== version) return;
      revokeTarget = null;
      toast.success("API key revoked");
      await loadData(slug);
    } catch (error) {
      if (scopeVersion === version)
        revokeError = message(error, "Could not revoke this key. Try again.");
    } finally {
      if (scopeVersion === version) revoking = false;
    }
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">API keys</h1>
    <div class="flex items-center gap-2">
      <div class="hidden gap-2 sm:flex">{@render navigation()}</div>
      {#if canManage}<Button
          size="sm"
          onclick={openCreate}
          disabled={loading ||
            app.collectionsLoading ||
            !!loadError ||
            !!rolesError ||
            !!collectionsError ||
            !assignableRoles.length}
        >
          <Plus class="size-4" />New key
        </Button>{/if}
    </div>
  </div>
  {#if !canManage}<div class="flex gap-2 sm:hidden">{@render navigation()}</div>
    <div class="py-12 text-center">
      <Key class="mx-auto mb-3 size-8 text-muted-foreground" />
      <h2 class="font-medium">API key access required</h2>
      <p class="mt-1 text-sm text-muted-foreground">Your role cannot manage API keys.</p>
    </div>
  {:else}
    <div class="flex flex-wrap items-center gap-2">
      <div class="relative min-w-0 flex-1 basis-full sm:basis-auto sm:max-w-sm">
        <Search
          class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
        /><Input
          aria-label="Search API keys"
          placeholder="Search API keys…"
          bind:value={search}
          class="pl-9"
        />
      </div>
      <select
        aria-label="Filter API keys"
        bind:value={statusFilter}
        class="h-9 min-w-0 max-w-full rounded-md border bg-background px-2 text-sm"
      >
        <option value="">All keys</option><option value="active">Active</option><option
          value="expired"
        >
          Expired
        </option>
      </select>
      <div class="flex gap-2 sm:hidden">{@render navigation()}</div>
    </div>
    {#if rolesError || collectionsError}<div
        role="alert"
        class="flex flex-wrap items-center gap-2 text-sm text-destructive"
      >
        {rolesError || collectionsError}<Button
          variant="outline"
          size="sm"
          onclick={() => loadData()}
        >
          Retry settings
        </Button>
      </div>{/if}
    <div aria-busy={loading}>
      {#if loading}<div
          role="status"
          class="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground"
        >
          <Loader2 class="size-4 animate-spin" />Loading API keys…
        </div>
      {:else if loadError}<div role="alert" class="space-y-3 py-12 text-center">
          <p class="text-sm text-destructive">{loadError}</p>
          <Button variant="outline" size="sm" onclick={() => loadData()}>Retry</Button>
        </div>
      {:else if !filteredKeys.length}<div class="py-12 text-center">
          <Key class="mx-auto mb-3 size-8 text-muted-foreground" />
          <h2 class="font-medium">{apiKeys.length ? "No matching API keys" : "No API keys"}</h2>
          {#if apiKeys.length}<Button
              variant="link"
              size="sm"
              onclick={() => {
                search = "";
                statusFilter = "";
              }}
            >
              Clear filters
            </Button>{/if}
        </div>
      {:else}
        <div
          class="hidden overflow-x-auto rounded-lg border lg:block"
          role="region"
          aria-label="API keys table"
        >
          <Table.Root class="w-full min-w-0 table-fixed">
            <Table.Header class="[&_th]:static">
              <Table.Row>
                <Table.Head class="w-[33%]">Key</Table.Head><Table.Head class="w-[20%]">
                  Access
                </Table.Head><Table.Head class="w-[24%]">Status / expiry</Table.Head><Table.Head>
                  Last used
                </Table.Head><Table.Head class="w-12">
                  <span class="sr-only">Actions</span>
                </Table.Head>
              </Table.Row>
            </Table.Header><Table.Body>
              {#each filteredKeys as key (key.id)}<Table.Row>
                  <Table.Cell class="whitespace-normal [overflow-wrap:anywhere]">
                    {@render identity(key)}
                  </Table.Cell><Table.Cell class="whitespace-normal [overflow-wrap:anywhere]">
                    {@render access(key)}
                  </Table.Cell><Table.Cell class="whitespace-normal">
                    {@render status(key)}
                  </Table.Cell><Table.Cell class="whitespace-normal text-muted-foreground">
                    {key.last_used_at ? formatDateTime(key.last_used_at) : "Never"}
                  </Table.Cell><Table.Cell class="px-1">{@render revokeAction(key)}</Table.Cell>
                </Table.Row>{/each}
            </Table.Body>
          </Table.Root>
        </div>
        <ul class="divide-y rounded-lg border lg:hidden" aria-label="API keys">
          {#each filteredKeys as key (key.id)}<li class="min-w-0 space-y-2 p-3">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0 text-sm [overflow-wrap:anywhere]">{@render identity(key)}</div>
                {@render revokeAction(key)}
              </div>
              <div class="flex min-w-0 flex-wrap items-start gap-x-4 gap-y-2 text-sm">
                {@render access(key)}{@render status(key)}
              </div>
              <p class="text-xs text-muted-foreground">
                Last used {key.last_used_at ? formatDateTime(key.last_used_at) : "never"}
              </p>
            </li>{/each}
        </ul>
      {/if}
    </div>
    {#if !loading && !loadError}<p role="status" class="text-xs text-muted-foreground">
        {filteredKeys.length === apiKeys.length
          ? `${apiKeys.length} API ${apiKeys.length === 1 ? "key" : "keys"}`
          : `${filteredKeys.length} of ${apiKeys.length} API keys`}
      </p>{/if}
  {/if}
</div>

{#snippet navigation()}<Button variant="outline" size="sm" onclick={() => navigate("/members")}>
    Members
  </Button>{#if canManageRoles}<Button
      variant="outline"
      size="sm"
      onclick={() => navigate("/members/roles")}
    >
      Roles
    </Button>{/if}{/snippet}
{#snippet identity(key: ApiKey)}<p class="font-medium">{key.name}</p>
  <p class="mt-0.5 text-xs text-muted-foreground">Created {formatDate(key.created_at)}</p>
  <p class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
    {key.allowed_collections?.length
      ? key.allowed_collections.map(collectionLabel).join(", ")
      : "Role’s collections"}
  </p>{/snippet}
{#snippet access(key: ApiKey)}<div class="min-w-0 space-y-1">
    <Badge
      variant="outline"
      class="h-auto min-h-5 max-w-full whitespace-normal [overflow-wrap:anywhere]"
    >
      {roleLabel(key.role)}
    </Badge>
    <p class="text-xs text-muted-foreground">{key.read_only ? "Read only" : "Role permissions"}</p>
  </div>{/snippet}
{#snippet status(key: ApiKey)}<div class="min-w-0 space-y-1">
    <Badge variant={isExpired(key) ? "secondary" : "outline"}>
      {isExpired(key) ? "Expired" : "Active"}
    </Badge>
    <p class="text-xs text-muted-foreground">
      {key.expires_at
        ? `${isExpired(key) ? "Expired" : "Expires"} ${formatDateTime(key.expires_at)}`
        : "No expiry"}
    </p>
  </div>{/snippet}
{#snippet revokeAction(key: ApiKey)}{#if assignableNames.includes(key.role)}<Button
      variant="ghost"
      size="icon-sm"
      class="text-destructive"
      aria-label={`Revoke ${key.name}`}
      disabled={loading || revoking}
      onclick={() => {
        toast.dismissSuccess();
        revokeTarget = key;
        revokeError = "";
      }}
    >
      <Trash2 class="size-4" />
    </Button>{/if}{/snippet}

<Dialog.Root
  open={showCreate}
  onOpenChange={(open) => {
    if (!open) closeCreate();
  }}
>
  <Dialog.Content
    showCloseButton={!creating && !tokenStage}
    escapeKeydownBehavior={creating || tokenStage ? "ignore" : "close"}
    interactOutsideBehavior={creating || tokenStage ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>
        {tokenStage ? "API key created" : "Create API key"}
      </Dialog.Title><Dialog.Description>
        {tokenStage
          ? "Copy this key now. It will not be shown again."
          : "The role sets this key’s permissions. Collection restrictions further limit its content access."}
      </Dialog.Description>
    </Dialog.Header>
    {#if tokenStage}
      <Dialog.Body>
        <div class="min-w-0 space-y-3">
          <p class="text-sm font-medium [overflow-wrap:anywhere]">{createdName}</p>
          {#if createdToken}<div class="flex min-w-0 items-center gap-2">
              <Input
                aria-label="API key token"
                value={createdToken}
                readonly
                class="min-w-0 font-mono text-xs"
                onfocus={(event) => event.currentTarget.select()}
              /><Button variant="outline" size="icon" aria-label="Copy API key" onclick={copyToken}>
                {#if copied}<Check class="size-4" />{:else}<Copy class="size-4" />{/if}
              </Button>
            </div>{/if}{#if copied}<p role="status" class="text-sm text-muted-foreground">
              Copied
            </p>{/if}{#if copyError}<p role="alert" class="text-sm text-destructive">
              {copyError}
            </p>{/if}
        </div>
      </Dialog.Body>
      <Dialog.Footer><Button disabled={creating} onclick={closeCreate}>Done</Button></Dialog.Footer>
    {:else}
      <form
        oninput={() => (createError = "")}
        onsubmit={(event) => {
          event.preventDefault();
          void createKey();
        }}
      >
        <Dialog.Body>
          <fieldset disabled={creating} class="min-w-0 space-y-4">
            <div class="space-y-2">
              <label for="key-name" class="text-sm font-medium">Name</label><Input
                id="key-name"
                bind:value={keyName}
                required
              />
            </div>
            <div class="space-y-2">
              <label for="key-role" class="text-sm font-medium">Role</label><select
                id="key-role"
                bind:value={keyRole}
                onchange={() => (selectedCollections = [])}
                required
                class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
              >
                <option value="" disabled>Select role</option>{#each assignableRoles as role}<option
                    value={role.name}
                  >
                    {role.label}
                  </option>{/each}
              </select>{#if roles.find((role) => role.name === keyRole)?.description}<p
                  class="text-xs text-muted-foreground"
                >
                  {roles.find((role) => role.name === keyRole)?.description}
                </p>{/if}
            </div>
            <label class="flex items-center gap-2 text-sm font-medium">
              <input type="checkbox" bind:checked={keyReadOnly} class="size-4 accent-primary" />Read
              only
            </label>
            <div class="space-y-2">
              <label for="key-collections" class="text-sm font-medium">Collections</label><select
                id="key-collections"
                class="h-9 w-full min-w-0 rounded-md border bg-background px-2 text-sm"
                value={restrictCollections ? "selected" : "all"}
                onchange={(event) => (restrictCollections = event.currentTarget.value === "selected")}
              >
                <option value="all">All collections allowed by the role</option><option
                  value="selected"
                >
                  Selected collections
                </option>
              </select>{#if restrictCollections}<div
                  class="space-y-2 rounded-md border p-3"
                >
                  {#each roleCollections as collection}<label
                      class="flex min-w-0 items-center gap-2 text-sm"
                    >
                      <input
                        type="checkbox"
                        bind:group={selectedCollections}
                        value={collection.name}
                        class="size-4 shrink-0 accent-primary"
                      /><span class="[overflow-wrap:anywhere]">{collection.label}</span>
                    </label>{:else}<p class="text-sm text-muted-foreground">
                      No collections are available for this role.
                    </p>{/each}
                </div>{/if}
            </div>
            <div class="space-y-2">
              <label for="key-expiry" class="text-sm font-medium">
                Expires at <span class="font-normal text-muted-foreground">(optional)</span>
              </label><RegionalDateInput
                id="key-expiry"
                type="datetime-local"
                bind:value={keyExpiry}
              />
              <p class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                {settings().timezone}
              </p>
            </div>
          </fieldset>
          {#if createError}<p role="alert" class="text-sm text-destructive">
              {createError}
            </p>{/if}
        </Dialog.Body><Dialog.Footer>
          <Button variant="outline" disabled={creating} onclick={closeCreate}>Cancel</Button><Button
            type="submit"
            disabled={creating ||
              !keyName.trim() ||
              !keyRole ||
              (restrictCollections && !selectedCollections.length)}
          >
            {creating ? "Creating…" : "Create key"}
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={revokeTarget !== null}
  onOpenChange={(open) => {
    if (!open) revokeTarget = null;
  }}
>
  <Dialog.Content
    showCloseButton={!revoking}
    escapeKeydownBehavior={revoking ? "ignore" : "close"}
    interactOutsideBehavior={revoking ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>Revoke API key?</Dialog.Title><Dialog.Description
        class="[overflow-wrap:anywhere]"
      >
        Integrations using “{revokeTarget?.name}” will stop working immediately. This cannot be
        undone.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if revokeError}<p role="alert" class="text-sm text-destructive">
          {revokeError}
        </p>{/if}
    </Dialog.Body><Dialog.Footer>
      <Button variant="outline" disabled={revoking} onclick={() => (revokeTarget = null)}>
        Cancel
      </Button><Button variant="destructive" disabled={revoking} onclick={revokeKey}>
        {revoking ? "Revoking…" : "Revoke key"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
