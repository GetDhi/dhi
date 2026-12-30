<script lang="ts">
  import { untrack } from "svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import {
    authApi,
    type AuthSession,
    type MFASetup,
    type MFAStatus,
    type LinkedOAuthAccount,
    type OAuthProviderConfig,
    type SecurityPolicy,
  } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Input } from "$lib/components/ui/input";
  import * as Switch from "$lib/components/ui/switch";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Copy, Globe, Loader2, Monitor, Smartphone } from "@lucide/svelte";

  const initialParams = new URLSearchParams(window.location.search);
  let activeTab = $state(initialParams.get("tab") || "sessions");
  const canManageSecurity = $derived(Boolean(auth.user?.is_owner));
  let sessionsError = $state("");
  let mfaError = $state("");
  let providersError = $state("");
  let linkedError = $state("");
  let policyError = $state("");
  let setupError = $state("");
  let disableError = $state("");
  let providerError = $state("");
  let policySaveError = $state("");

  let sessions = $state<AuthSession[]>([]);
  let sessionsLoaded = $state(false);
  let loadingSessions = $state(false);
  let revokingSessionId = $state<string | null>(null);
  let revokingOthers = $state(false);

  let mfaStatus = $state<MFAStatus>({
    enabled: false,
    backup_codes_remaining: 0,
  });
  let mfaStatusLoaded = $state(false);
  let loadingMFAStatus = $state(false);
  let setup = $state<MFASetup | null>(null);
  let loadingSetup = $state(false);
  let enablingMFA = $state(false);
  let setupVerificationCode = $state("");
  let setupStage = $state<"scan" | "verify" | "backup">("scan");
  let qrLoadFailed = $state(false);
  let disableDialogOpen = $state(false);
  let disablingMFA = $state(false);
  let disablePassword = $state("");
  let disableCode = $state("");

  let providers = $state<OAuthProviderConfig[]>([]);
  let providersLoaded = $state(false);
  let loadingProviders = $state(false);
  let editingProvider = $state<OAuthProviderConfig | null>(null);
  let providerDialogOpen = $state(false);
  let savingProvider = $state(false);
  let providerClientID = $state("");
  let providerClientSecret = $state("");
  let providerIssuerURL = $state("");
  let providerDiscoveryURL = $state("");
  let providerEnabled = $state(false);

  let linkedAccounts = $state<LinkedOAuthAccount[]>([]);
  let loadingLinkedAccounts = $state(false);
  let unlinkingProvider = $state<string | null>(null);

  let policy = $state<SecurityPolicy | null>(null);
  let loadingPolicy = $state(false);
  let savingPolicy = $state(false);
  let policySessionTTLHours = $state(720);
  let policyPasswordMinLength = $state(10);
  let policyRequireUppercase = $state(false);
  let policyRequireNumbers = $state(false);
  let policyRequireSpecial = $state(false);

  const policyDirty = $derived(
    Boolean(
      policy &&
      (policy.session_ttl_hours !== policySessionTTLHours ||
        policy.password_min_length !== policyPasswordMinLength ||
        policy.require_uppercase !== policyRequireUppercase ||
        policy.require_numbers !== policyRequireNumbers ||
        policy.require_special !== policyRequireSpecial),
    ),
  );
  const policyValid = $derived(
    Number.isInteger(policySessionTTLHours) &&
      policySessionTTLHours >= 1 &&
      policySessionTTLHours <= 87600 &&
      Number.isInteger(policyPasswordMinLength) &&
      policyPasswordMinLength >= 8 &&
      policyPasswordMinLength <= 128,
  );

  let otherSessionCount = $derived(sessions.filter((session) => !session.current).length);

  let setupExpiresAt = $derived(setup ? formatTimestamp(setup.expires_at) : "Unknown");

  $effect(() => {
    const tab = activeTab;
    if (
      !["sessions", "oauth", "2fa", "policies"].includes(tab) ||
      (tab === "policies" && !canManageSecurity)
    ) {
      activeTab = "sessions";
      return;
    }
    const params = new URLSearchParams(window.location.search);
    params.set("tab", tab);
    if (params.has("linked")) {
      toast.success("Account linked");
      params.delete("linked");
    }
    window.history.replaceState({}, "", `${window.location.pathname}?${params}`);
    untrack(() => {
      if (tab === "sessions") void loadSessions(true);
      if (tab === "2fa") void loadMFAStatus(true);
      if (tab === "oauth") {
        void loadProviders(true);
        void loadLinkedAccounts();
      }
      if (tab === "policies" && !policyDirty) void loadPolicy();
    });
  });

  async function loadSessions(force = false) {
    if (loadingSessions) return;
    if (sessionsLoaded && !force) return;

    loadingSessions = true;
    sessionsError = "";
    try {
      const response = await authApi.sessions();
      sessions = response.sessions;
      sessionsLoaded = true;
    } catch (err) {
      sessionsError = err instanceof Error ? err.message : "Failed to load active sessions";
    } finally {
      loadingSessions = false;
    }
  }

  async function revokeSession(sessionId: string) {
    if (revokingSessionId || revokingOthers) return;
    revokingSessionId = sessionId;
    try {
      await authApi.revokeSession(sessionId);
      sessions = sessions.filter((session) => session.id !== sessionId);
      toast.success("Session revoked");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to revoke session");
    } finally {
      revokingSessionId = null;
    }
  }

  async function revokeOtherSessions() {
    if (revokingSessionId || revokingOthers) return;
    revokingOthers = true;
    try {
      const response = await authApi.revokeOtherSessions();
      sessions = sessions.filter((session) => session.current);
      toast.success(
        response.revoked > 0
          ? `${response.revoked} session${response.revoked === 1 ? "" : "s"} revoked`
          : "No other active sessions found",
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to revoke other sessions");
    } finally {
      revokingOthers = false;
    }
  }

  async function loadMFAStatus(force = false) {
    if (loadingMFAStatus) return;
    if (mfaStatusLoaded && !force) return;

    loadingMFAStatus = true;
    mfaError = "";
    try {
      const response = await authApi.mfaStatus();
      mfaStatus = response.mfa;
      mfaStatusLoaded = true;
    } catch (err) {
      mfaError = err instanceof Error ? err.message : "Failed to load MFA status";
    } finally {
      loadingMFAStatus = false;
    }
  }

  async function beginMFASetup() {
    if (loadingSetup || setup || !mfaStatusLoaded || mfaStatus.enabled) return;
    loadingSetup = true;
    setupError = "";
    setupVerificationCode = "";
    qrLoadFailed = false;
    setupStage = "scan";

    try {
      const response = await authApi.beginMFASetup();
      setup = response.setup;
      setupStage = "verify";
    } catch (err) {
      setupError = err instanceof Error ? err.message : "Failed to start MFA setup";
    } finally {
      loadingSetup = false;
    }
  }

  function cancelMFASetup() {
    setupError = "";
    setup = null;
    setupVerificationCode = "";
    setupStage = "scan";
    qrLoadFailed = false;
  }

  async function enableMFA() {
    if (!setup || enablingMFA) return;

    enablingMFA = true;
    setupError = "";
    try {
      const response = await authApi.enableMFA({
        setup_token: setup.setup_token,
        code: setupVerificationCode,
      });
      if (auth.user) {
        auth.user.mfa_enabled = true;
      }
      mfaStatus = {
        enabled: true,
        backup_codes_remaining: setup.backup_codes.length,
      };
      mfaStatusLoaded = true;
      setupStage = "backup";
      setupVerificationCode = "";
      auth.setUser(response.user);
      toast.success("Two-factor authentication enabled");
    } catch (err) {
      setupError = err instanceof Error ? err.message : "Failed to enable MFA";
    } finally {
      enablingMFA = false;
    }
  }

  function finishMFASetup() {
    setup = null;
    setupStage = "scan";
    qrLoadFailed = false;
  }

  async function disableMFA() {
    if (disablingMFA) return;
    disablingMFA = true;
    disableError = "";
    try {
      const response = await authApi.disableMFA({
        password: disablePassword,
        code: disableCode,
      });
      if (auth.user) {
        auth.user.mfa_enabled = false;
      }
      mfaStatus = { enabled: false, backup_codes_remaining: 0 };
      mfaStatusLoaded = true;
      disableDialogOpen = false;
      disablePassword = "";
      disableCode = "";
      auth.setUser(response.user);
      toast.success("Two-factor authentication disabled");
    } catch (err) {
      disableError = err instanceof Error ? err.message : "Failed to disable MFA";
    } finally {
      disablingMFA = false;
    }
  }

  async function loadProviders(force = false) {
    if (loadingProviders) return;
    if (providersLoaded && !force) return;

    loadingProviders = true;
    providersError = "";
    try {
      const response = canManageSecurity
        ? await authApi.providers()
        : await authApi.enabledProviders(
            `?org=${encodeURIComponent(auth.user?.organization.slug ?? "")}`,
          );
      providers = response.providers;
      providersLoaded = true;
    } catch (err) {
      providersError = err instanceof Error ? err.message : "Failed to load OAuth providers";
    } finally {
      loadingProviders = false;
    }
  }

  async function loadLinkedAccounts() {
    loadingLinkedAccounts = true;
    linkedError = "";
    try {
      const response = await authApi.linkedAccounts();
      linkedAccounts = response.accounts;
    } catch (err) {
      linkedError = err instanceof Error ? err.message : "Failed to load linked accounts";
    } finally {
      loadingLinkedAccounts = false;
    }
  }

  function openProviderDialog(provider: OAuthProviderConfig) {
    providerError = "";
    editingProvider = provider;
    providerEnabled = provider.enabled;
    providerClientID = provider.client_id;
    providerClientSecret = "";
    providerIssuerURL = provider.issuer_url ?? "";
    providerDiscoveryURL = provider.discovery_url ?? "";
    providerDialogOpen = true;
  }

  async function saveProvider() {
    if (!editingProvider || savingProvider) return;

    savingProvider = true;
    providerError = "";
    try {
      const response = await authApi.updateProvider(editingProvider.provider, {
        enabled: providerEnabled,
        client_id: providerClientID,
        client_secret: providerClientSecret,
        issuer_url: providerIssuerURL,
        discovery_url: providerDiscoveryURL,
      });
      providers = providers.map((provider) =>
        provider.provider === response.provider.provider ? response.provider : provider,
      );
      providerDialogOpen = false;
      editingProvider = null;
      providerClientSecret = "";
      toast.success("OAuth provider saved");
    } catch (err) {
      providerError = err instanceof Error ? err.message : "Failed to save OAuth provider";
    } finally {
      savingProvider = false;
    }
  }

  async function unlinkAccount(provider: string) {
    if (unlinkingProvider) return;
    unlinkingProvider = provider;
    try {
      await authApi.unlinkAccount(provider);
      linkedAccounts = linkedAccounts.filter((account) => account.provider !== provider);
      toast.success("OAuth account unlinked");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to unlink OAuth account");
    } finally {
      unlinkingProvider = null;
    }
  }

  function startLinkFlow(provider: string) {
    window.location.href = `/api/v1/auth/oauth/${provider}/start?flow=link`;
  }

  async function loadPolicy() {
    loadingPolicy = true;
    policyError = "";
    try {
      const response = await authApi.policy();
      policy = response.policy;
      policySessionTTLHours = response.policy.session_ttl_hours;
      policyPasswordMinLength = response.policy.password_min_length;
      policyRequireUppercase = response.policy.require_uppercase;
      policyRequireNumbers = response.policy.require_numbers;
      policyRequireSpecial = response.policy.require_special;
    } catch (err) {
      policyError = err instanceof Error ? err.message : "Failed to load security policy";
    } finally {
      loadingPolicy = false;
    }
  }

  async function savePolicy() {
    if (savingPolicy || !policyValid || !policyDirty) return;
    savingPolicy = true;
    policySaveError = "";
    try {
      const response = await authApi.updatePolicy({
        session_ttl_hours: policySessionTTLHours,
        password_min_length: policyPasswordMinLength,
        require_uppercase: policyRequireUppercase,
        require_numbers: policyRequireNumbers,
        require_special: policyRequireSpecial,
      });
      policy = response.policy;
      toast.success("Security policy saved");
    } catch (err) {
      policySaveError = err instanceof Error ? err.message : "Failed to save security policy";
    } finally {
      savingPolicy = false;
    }
  }

  async function copyText(value: string, message: string) {
    try {
      await navigator.clipboard.writeText(value);
      toast.success(message);
    } catch {
      toast.error("Could not copy. Select and copy the text manually.");
    }
  }

  function copyBackupCodes() {
    if (!setup) return;
    copyText(setup.backup_codes.join("\n"), "Backup codes copied");
  }

  function formatTimestamp(iso: string) {
    return regionalFormatDateTime(iso);
  }

  function deviceIcon(device: string) {
    const normalized = device.toLowerCase();
    if (
      normalized.includes("iphone") ||
      normalized.includes("ipad") ||
      normalized.includes("android")
    ) {
      return Smartphone;
    }
    if (normalized.includes("unknown")) {
      return Globe;
    }
    return Monitor;
  }

  function mfaQRCodeURL(setupToken: string) {
    return `/api/v1/auth/mfa/setup/qr?setup_token=${encodeURIComponent(setupToken)}`;
  }
</script>

{#snippet loadFailure(message: string, retry: () => void)}
  <div role="alert" class="flex flex-wrap items-center gap-3 py-6 text-sm">
    <p class="text-destructive">{message}</p>
    <Button variant="outline" size="sm" onclick={retry}>Try again</Button>
  </div>
{/snippet}

<div class="min-w-0 space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Security</h1>
  <Tabs.Root bind:value={activeTab}>
    <Tabs.List class="admin-sticky-bar max-w-full flex-wrap justify-start gap-1 group-data-[orientation=horizontal]/tabs:h-auto" aria-label="Security settings">
      <Tabs.Trigger value="sessions" class="h-8">Sessions</Tabs.Trigger>
      <Tabs.Trigger value="oauth" class="h-8">Sign-in providers</Tabs.Trigger>
      <Tabs.Trigger value="2fa" class="h-8" aria-label="Two-factor authentication">Two-factor auth</Tabs.Trigger>
      {#if canManageSecurity}<Tabs.Trigger value="policies" class="h-8">Policies</Tabs.Trigger>{/if}
    </Tabs.List>

    <Tabs.Content value="sessions" class="min-w-0 space-y-3 pt-3">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-sm text-muted-foreground">Devices signed in to your account</p>
        <Button
          variant="outline"
          size="sm"
          disabled={loadingSessions ||
            !!sessionsError ||
            revokingOthers ||
            !!revokingSessionId ||
            !otherSessionCount}
          onclick={revokeOtherSessions}
        >
          {#if revokingOthers}<Loader2 class="size-4 animate-spin" />{/if}Sign out all others
        </Button>
      </div>
      {#if sessionsError}
        {@render loadFailure(sessionsError, () => loadSessions(true))}
      {:else if loadingSessions}
        <p role="status" class="py-10 text-sm text-muted-foreground">Loading sessions…</p>
      {:else if !sessions.length}
        <p class="py-10 text-center text-sm text-muted-foreground">No active sessions.</p>
      {:else}
        <div class="divide-y rounded-lg border">
          {#each sessions as session (session.id)}
            {@const DeviceIcon = deviceIcon(session.device)}
            <div class="flex min-w-0 items-start gap-3 p-4">
              <DeviceIcon class="mt-1 hidden size-5 shrink-0 text-muted-foreground sm:block" />
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <p class="text-sm font-medium">
                    {session.browser} · {session.device}
                  </p>
                  {#if session.current}<Badge variant="secondary">This device</Badge>{/if}
                </div>
                <p class="break-all text-sm text-muted-foreground">
                  {session.ip_address || "IP unavailable"} · {session.current
                    ? "Active now"
                    : `Last active ${formatTimestamp(session.last_used_at)}`}
                </p>
                <details class="text-xs text-muted-foreground">
                  <summary class="w-fit cursor-pointer py-1"> Session details </summary>
                  <div class="space-y-1 pt-1">
                    <p>Signed in {formatTimestamp(session.created_at)}</p>
                    <p>Expires {formatTimestamp(session.expires_at)}</p>
                    {#if session.user_agent}<p class="break-all">
                        {session.user_agent}
                      </p>{/if}
                  </div>
                </details>
              </div>
              {#if !session.current}
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!!revokingSessionId || revokingOthers}
                  onclick={() => revokeSession(session.id)}
                  aria-label={`Sign out ${session.browser} on ${session.device}`}
                >
                  {#if revokingSessionId === session.id}<Loader2
                      class="size-4 animate-spin"
                    />{/if}Sign out
                </Button>
              {/if}
            </div>
          {/each}
        </div>
        <p class="text-xs text-muted-foreground">
          {sessions.length} active session{sessions.length === 1 ? "" : "s"}
        </p>
      {/if}
    </Tabs.Content>

    <Tabs.Content value="oauth" class="min-w-0 space-y-6 pt-3">
      <section class="space-y-3" aria-labelledby="providers-title">
        <div>
          <h2 id="providers-title" class="text-base font-medium">
            {canManageSecurity ? "Organization sign-in providers" : "Available sign-in providers"}
          </h2>
          {#if canManageSecurity}<p class="text-sm text-muted-foreground">
              Provider settings apply to {auth.user?.organization.name}.
            </p>{/if}
        </div>
        {#if providersError}
          {@render loadFailure(providersError, () => loadProviders(true))}
        {:else if loadingProviders}
          <p role="status" class="py-6 text-sm text-muted-foreground">Loading providers…</p>
        {:else if !providers.length}
          <p class="py-6 text-sm text-muted-foreground">No sign-in providers are available.</p>
        {:else}
          <div class="divide-y rounded-lg border">
            {#each providers as provider (provider.provider)}
              <div class="flex min-w-0 flex-wrap items-center justify-between gap-3 p-4">
                <div class="min-w-0 space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <h3 class="text-sm font-medium">{provider.label}</h3>
                    <Badge variant={provider.enabled ? "default" : "secondary"}>
                      {provider.enabled ? "Enabled" : "Disabled"}
                    </Badge>
                  </div>
                  {#if canManageSecurity}<p class="text-xs text-muted-foreground">
                      Credentials {provider.client_id && provider.client_secret_set
                        ? "stored"
                        : "incomplete"}
                    </p>{/if}
                </div>
                <div class="flex flex-wrap gap-2">
                  {#if canManageSecurity}<Button
                      variant="outline"
                      size="sm"
                      onclick={() => openProviderDialog(provider)}
                      aria-label={`Configure ${provider.label}`}
                    >
                      Configure
                    </Button>{/if}
                  {#if provider.enabled && !loadingLinkedAccounts && !linkedError && !linkedAccounts.some((account) => account.provider === provider.provider)}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => startLinkFlow(provider.provider)}
                      aria-label={`Link ${provider.label} account`}
                    >
                      Link account
                    </Button>
                  {/if}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </section>
      <section class="space-y-3" aria-labelledby="linked-title">
        <h2 id="linked-title" class="text-base font-medium">Your linked accounts</h2>
        {#if linkedError}
          {@render loadFailure(linkedError, loadLinkedAccounts)}
        {:else if loadingLinkedAccounts}
          <p role="status" class="py-6 text-sm text-muted-foreground">Loading linked accounts…</p>
        {:else if !linkedAccounts.length}
          <p class="text-sm text-muted-foreground">
            No linked accounts. Link an enabled provider to use it for sign-in.
          </p>
        {:else}
          <div class="divide-y rounded-lg border">
            {#each linkedAccounts as account (account.provider)}
              <div class="flex min-w-0 items-start justify-between gap-3 p-4">
                <div class="min-w-0 space-y-1">
                  <p class="text-sm font-medium">{account.label}</p>
                  <p class="break-all text-sm text-muted-foreground">
                    {account.email || "No email provided"}
                  </p>
                  <p class="text-xs text-muted-foreground">
                    Linked {formatTimestamp(account.created_at)}
                  </p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!!unlinkingProvider}
                  onclick={() => unlinkAccount(account.provider)}
                  aria-label={`Unlink ${account.label}`}
                >
                  {#if unlinkingProvider === account.provider}<Loader2
                      class="size-4 animate-spin"
                    />{/if}Unlink
                </Button>
              </div>
            {/each}
          </div>
        {/if}
      </section>
    </Tabs.Content>

    <Tabs.Content value="2fa" class="min-w-0 space-y-4 pt-3">
      {#if mfaError}
        {@render loadFailure(mfaError, () => loadMFAStatus(true))}
      {:else if loadingMFAStatus || !mfaStatusLoaded}
        <p role="status" class="py-10 text-sm text-muted-foreground">
          Loading two-factor authentication…
        </p>
      {:else}
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-base font-medium">Authenticator app</h2>
              <Badge variant={mfaStatus.enabled ? "default" : "secondary"}>
                {mfaStatus.enabled ? "Enabled" : "Disabled"}
              </Badge>
            </div>
            <p class="text-sm text-muted-foreground">
              Require an authenticator or backup code when signing in with a password.
            </p>
            {#if mfaStatus.enabled}<p class="text-sm text-muted-foreground">
                {mfaStatus.backup_codes_remaining} backup codes remaining.
              </p>{/if}
          </div>
          {#if !setup}
            {#if mfaStatus.enabled}
              {#if auth.user?.mfa_enforced}<p class="text-sm text-muted-foreground">
                  Required by your organization.
                </p>
              {:else}<Button
                  variant="outline"
                  size="sm"
                  aria-label="Disable two-factor authentication"
                  onclick={() => {
                    disableError = "";
                    disablePassword = "";
                    disableCode = "";
                    disableDialogOpen = true;
                  }}
                >
                  Disable authenticator
                </Button>{/if}
            {:else}<Button size="sm" disabled={loadingSetup} onclick={beginMFASetup}>
                {#if loadingSetup}<Loader2 class="size-4 animate-spin" />{/if}Set up authenticator
              </Button>{/if}
          {/if}
        </div>
        {#if setupError}<p role="alert" class="text-sm text-destructive">
            {setupError}
          </p>{/if}
        {#if setup && setupStage !== "backup"}
          <form
            class="grid min-w-0 gap-6 border-t pt-5 md:grid-cols-[240px_minmax(0,1fr)]"
            onsubmit={(event) => {
              event.preventDefault();
              void enableMFA();
            }}
          >
            <div class="space-y-3">
              <h3 class="text-sm font-medium">1. Add to your authenticator</h3>
              <div
                class="flex size-60 max-w-full items-center justify-center rounded-md border bg-white p-3"
              >
                {#if qrLoadFailed}<p class="p-3 text-sm text-black">
                    QR code unavailable. Use the manual setup key.
                  </p>
                {:else}<img
                    src={mfaQRCodeURL(setup.setup_token)}
                    alt="Scan with your authenticator app"
                    class="size-full object-contain"
                    onerror={() => (qrLoadFailed = true)}
                  />{/if}
              </div>
              <p class="text-xs text-muted-foreground">
                Setup expires {setupExpiresAt}.
              </p>
            </div>
            <div class="min-w-0 max-w-xl space-y-4">
              <div class="space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-sm font-medium">Manual setup key</p>
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => copyText(setup!.secret, "Setup key copied")}
                  >
                    <Copy class="size-4" />Copy key
                  </Button>
                </div>
                <code class="block break-all rounded-md bg-muted p-3 text-sm">
                  {setup.secret_display}
                </code>
              </div>
              <details class="text-xs text-muted-foreground">
                <summary class="cursor-pointer py-1">Setup URI</summary><code
                  class="block break-all py-2"
                >
                  {setup.otpauth_url}
                </code><Button
                  variant="outline"
                  size="sm"
                  onclick={() => copyText(setup!.otpauth_url, "Setup URI copied")}
                >
                  Copy URI
                </Button>
              </details>
              <div class="space-y-2">
                <label for="setup-verification-code" class="block text-sm font-medium">
                  2. Enter the six-digit code
                </label><Input
                  id="setup-verification-code"
                  class="max-w-60"
                  bind:value={setupVerificationCode}
                  inputmode="numeric"
                  autocomplete="one-time-code"
                  maxlength={6}
                  pattern={"[0-9]{6}"}
                  required
                  disabled={enablingMFA}
                />
              </div>
              <div class="flex flex-wrap gap-2">
                <Button
                  type="submit"
                  disabled={enablingMFA || !/^\d{6}$/.test(setupVerificationCode)}
                >
                  {#if enablingMFA}<Loader2 class="size-4 animate-spin" />{/if}Verify and enable
                </Button><Button variant="outline" disabled={enablingMFA} onclick={cancelMFASetup}>
                  Cancel
                </Button>
              </div>
            </div>
          </form>
        {:else if setup && setupStage === "backup"}
          <section class="max-w-2xl space-y-4 rounded-lg border p-4" aria-labelledby="backup-title">
            <h3 id="backup-title" class="font-medium">Save your backup codes</h3>
            <p class="text-sm text-muted-foreground">
              Each code works once. Keep them somewhere safe, separate from your authenticator. They
              will not be shown again.
            </p>
            <div class="grid gap-2 sm:grid-cols-2">
              {#each setup.backup_codes as code}<code class="rounded bg-muted p-2 text-sm">
                  {code}
                </code>{/each}
            </div>
            <div class="flex flex-wrap gap-2">
              <Button variant="outline" size="sm" onclick={copyBackupCodes}>
                <Copy class="size-4" />Copy codes
              </Button><Button size="sm" onclick={finishMFASetup}>I saved my codes</Button>
            </div>
          </section>
        {/if}
      {/if}
    </Tabs.Content>

    {#if canManageSecurity}
      <Tabs.Content value="policies" class="space-y-4 pt-3">
        <p class="text-sm text-muted-foreground">
          Password and session rules for {auth.user?.organization.name}. Changes apply to new
          passwords and new sessions.
        </p>
        {#if policyError}
          {@render loadFailure(policyError, loadPolicy)}
        {:else if loadingPolicy || !policy}
          <p role="status" class="py-10 text-sm text-muted-foreground">Loading security policy…</p>
        {:else}
          <form
            class="space-y-5"
            onsubmit={(event) => {
              event.preventDefault();
              void savePolicy();
            }}
          >
            <fieldset disabled={savingPolicy} class="grid min-w-0 gap-6 lg:grid-cols-2">
              <section class="min-w-0 space-y-4" aria-labelledby="password-title">
                <h2 id="password-title" class="text-base font-medium">Password requirements</h2>
                <div class="space-y-2">
                  <label for="policy-password-length" class="block text-sm font-medium">
                    Minimum length
                  </label><Input
                    id="policy-password-length"
                    class="max-w-40"
                    type="number"
                    min="8"
                    max="128"
                    step="1"
                    required
                    bind:value={policyPasswordMinLength}
                  />
                  <p class="text-xs text-muted-foreground">8–128 characters</p>
                </div>
                <div class="max-w-md divide-y">
                  <div class="flex items-center justify-between gap-4 py-3">
                    <label for="policy-uppercase" class="text-sm">
                      Require an uppercase letter
                    </label><Switch.Root
                      id="policy-uppercase"
                      bind:checked={policyRequireUppercase}
                    />
                  </div>
                  <div class="flex items-center justify-between gap-4 py-3">
                    <label for="policy-numbers" class="text-sm">
                      Require a number
                    </label><Switch.Root id="policy-numbers" bind:checked={policyRequireNumbers} />
                  </div>
                  <div class="flex items-center justify-between gap-4 py-3">
                    <label for="policy-special" class="text-sm">
                      Require a special character
                    </label><Switch.Root id="policy-special" bind:checked={policyRequireSpecial} />
                  </div>
                </div>
              </section>
              <section class="space-y-4" aria-labelledby="lifetime-title">
                <h2 id="lifetime-title" class="text-base font-medium">Session lifetime</h2>
                <div class="space-y-2">
                  <label for="policy-session-ttl" class="block text-sm font-medium">
                    Duration in hours
                  </label><Input
                    id="policy-session-ttl"
                    class="max-w-40"
                    type="number"
                    min="1"
                    max="87600"
                    step="1"
                    required
                    bind:value={policySessionTTLHours}
                  />
                  <p class="text-xs text-muted-foreground">1–87,600 hours (up to 10 years)</p>
                </div>
              </section>
            </fieldset>
            {#if policySaveError}<p role="alert" class="text-sm text-destructive">
                {policySaveError}
              </p>{/if}
            <div class="flex flex-wrap items-center gap-3 border-t pt-4">
              <Button type="submit" disabled={savingPolicy || !policyDirty || !policyValid}>
                {#if savingPolicy}<Loader2 class="size-4 animate-spin" />{/if}Save policy
              </Button>
              <p class="text-xs text-muted-foreground">
                Updated {formatTimestamp(policy.updated_at)}
              </p>
            </div>
          </form>
        {/if}
      </Tabs.Content>
    {/if}
  </Tabs.Root>
</div>

<Dialog.Root bind:open={disableDialogOpen}>
  <Dialog.Content
    showCloseButton={!disablingMFA}
    onInteractOutside={(event) => {
      if (disablingMFA) event.preventDefault();
    }}
    onEscapeKeydown={(event) => {
      if (disablingMFA) event.preventDefault();
    }}
  >
    <Dialog.Header>
      <Dialog.Title>Disable two-factor auth?</Dialog.Title><Dialog.Description>
        Password sign-in will no longer require a second code. Confirm with your current password
        and an authenticator or backup code.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(event) => {
        event.preventDefault();
        void disableMFA();
      }}
    >
      <Dialog.Body>
        <fieldset disabled={disablingMFA} class="space-y-4">
          <div class="space-y-2">
            <label for="disable-password" class="block text-sm font-medium"> Current password </label><Input
              id="disable-password"
              type="password"
              autocomplete="current-password"
              bind:value={disablePassword}
              required
            />
          </div>
          <div class="space-y-2">
            <label for="disable-code" class="block text-sm font-medium">
              Authenticator or backup code
            </label><Input
              id="disable-code"
              autocomplete="one-time-code"
              bind:value={disableCode}
              required
            />
          </div>
        </fieldset>
        {#if disableError}<p role="alert" class="text-sm text-destructive">
            {disableError}
          </p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          variant="outline"
          disabled={disablingMFA}
          onclick={() => (disableDialogOpen = false)}
        >
          Cancel
        </Button><Button
          type="submit"
          variant="destructive"
          disabled={disablingMFA || !disablePassword || !disableCode.trim()}
        >
          {#if disablingMFA}<Loader2 class="size-4 animate-spin" />{/if}Disable
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={providerDialogOpen}>
  <Dialog.Content
    class="sm:max-w-xl"
    showCloseButton={!savingProvider}
    onInteractOutside={(event) => {
      if (savingProvider) event.preventDefault();
    }}
    onEscapeKeydown={(event) => {
      if (savingProvider) event.preventDefault();
    }}
  >
    <Dialog.Header>
      <Dialog.Title>
        Configure {editingProvider?.label ?? "provider"}
      </Dialog.Title><Dialog.Description>
        Sign-in settings for {auth.user?.organization.name}.
      </Dialog.Description>
    </Dialog.Header>
    {#if editingProvider}
      <form
        onsubmit={(event) => {
          event.preventDefault();
          void saveProvider();
        }}
      >
        <Dialog.Body>
          <fieldset disabled={savingProvider} class="min-w-0 space-y-4">
            <div class="flex items-center justify-between gap-3">
              <label for="provider-enabled" class="block text-sm font-medium">
                Enable provider
              </label><Switch.Root id="provider-enabled" bind:checked={providerEnabled} />
            </div>
            <div class="space-y-2">
              <label for="provider-client-id" class="block text-sm font-medium"> Client ID </label><Input
                id="provider-client-id"
                bind:value={providerClientID}
                required={providerEnabled}
              />
            </div>
            <div class="space-y-2">
              <label for="provider-client-secret" class="block text-sm font-medium">
                Client secret
              </label><Input
                id="provider-client-secret"
                type="password"
                autocomplete="new-password"
                bind:value={providerClientSecret}
                required={providerEnabled && !editingProvider.client_secret_set}
              />{#if editingProvider.client_secret_set}<p class="text-xs text-muted-foreground">
                  A secret is stored. Leave blank to keep it.
                </p>{/if}
            </div>
            {#if editingProvider.supports_oidc}
              <div class="space-y-2">
                <label for="provider-issuer-url" class="block text-sm font-medium">
                  Issuer URL
                </label><Input
                  id="provider-issuer-url"
                  type="url"
                  placeholder="https://identity.example.com"
                  bind:value={providerIssuerURL}
                  required={providerEnabled}
                />
              </div>
              <div class="space-y-2">
                <label for="provider-discovery-url" class="block text-sm font-medium">
                  Discovery URL (optional)
                </label><Input
                  id="provider-discovery-url"
                  type="url"
                  bind:value={providerDiscoveryURL}
                />
                <p class="text-xs text-muted-foreground">
                  Defaults to the issuer’s /.well-known/openid-configuration endpoint.
                </p>
              </div>
            {/if}
          </fieldset>
          <div class="min-w-0 space-y-2">
            <div class="flex items-center justify-between gap-2">
              <p class="text-sm font-medium">Callback URL</p>
              <Button
                variant="outline"
                size="sm"
                onclick={() => copyText(editingProvider!.callback_url, "Callback URL copied")}
              >
                Copy URL
              </Button>
            </div>
            <code class="block break-all rounded bg-muted p-3 text-xs">
              {editingProvider.callback_url}
            </code>
            <p class="text-xs text-muted-foreground">
              Register this URL in your provider’s application settings.
            </p>
          </div>
          {#if providerError}<p role="alert" class="text-sm text-destructive">
              {providerError}
            </p>{/if}
        </Dialog.Body>
        <Dialog.Footer>
          <Button
            variant="outline"
            disabled={savingProvider}
            onclick={() => (providerDialogOpen = false)}
          >
            Cancel
          </Button><Button type="submit" disabled={savingProvider}>
            {#if savingProvider}<Loader2 class="size-4 animate-spin" />{/if}Save provider
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>
