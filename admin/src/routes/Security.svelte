<script lang="ts">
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
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import * as Switch from "$lib/components/ui/switch";
  import * as Tabs from "$lib/components/ui/tabs";
  import {
    Clock,
    Copy,
    Globe,
    KeyRound,
    Link2,
    Loader2,
    LogOut,
    Monitor,
    RefreshCw,
    Shield,
    ShieldCheck,
    Smartphone,
  } from "@lucide/svelte";

  let activeTab = $state("sessions");

  let sessions = $state<AuthSession[]>([]);
  let sessionsLoaded = $state(false);
  let loadingSessions = $state(false);
  let revokingSessionId = $state<string | null>(null);
  let revokingOthers = $state(false);

  let mfaStatus = $state<MFAStatus>({ enabled: false, backup_codes_remaining: 0 });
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

  let otherSessionCount = $derived(
    sessions.filter((session) => !session.current).length,
  );

  let setupExpiresAt = $derived(
    setup ? formatTimestamp(setup.expires_at) : "Unknown",
  );

  $effect(() => {
    const params = new URLSearchParams(window.location.search);
    const tab = params.get("tab");
    if (tab && ["sessions", "oauth", "2fa", "policies"].includes(tab)) {
      activeTab = tab;
    }

    const linked = params.get("linked");
    if (linked) {
      toast.success(`${linked} account linked`);
      params.delete("linked");
      const next = params.toString();
      const url = `${window.location.pathname}${next ? `?${next}` : ""}`;
      window.history.replaceState({}, "", url);
    }
  });

  $effect(() => {
    if (activeTab !== "sessions" || sessionsLoaded || loadingSessions) {
      return;
    }
    void loadSessions();
  });

  $effect(() => {
    if (activeTab !== "2fa" || mfaStatusLoaded || loadingMFAStatus) {
      return;
    }
    void loadMFAStatus();
  });

  $effect(() => {
    if (activeTab !== "oauth" || providersLoaded || loadingProviders) {
      return;
    }
    void loadProviders();
  });

  $effect(() => {
    if (activeTab !== "policies" || policy || loadingPolicy) {
      return;
    }
    void loadPolicy();
  });

  async function loadSessions(force = false) {
    if (loadingSessions) return;
    if (sessionsLoaded && !force) return;

    loadingSessions = true;
    try {
      const response = await authApi.sessions();
      sessions = response.sessions;
      sessionsLoaded = true;
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to load active sessions",
      );
    } finally {
      loadingSessions = false;
    }
  }

  async function revokeSession(sessionId: string) {
    revokingSessionId = sessionId;
    try {
      await authApi.revokeSession(sessionId);
      sessions = sessions.filter((session) => session.id !== sessionId);
      toast.success("Session revoked");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to revoke session",
      );
    } finally {
      revokingSessionId = null;
    }
  }

  async function revokeOtherSessions() {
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
      toast.error(
        err instanceof Error ? err.message : "Failed to revoke other sessions",
      );
    } finally {
      revokingOthers = false;
    }
  }

  async function loadMFAStatus(force = false) {
    if (loadingMFAStatus) return;
    if (mfaStatusLoaded && !force) return;

    loadingMFAStatus = true;
    try {
      const response = await authApi.mfaStatus();
      mfaStatus = response.mfa;
      mfaStatusLoaded = true;
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to load MFA status",
      );
    } finally {
      loadingMFAStatus = false;
    }
  }

  async function beginMFASetup() {
    loadingSetup = true;
    setupVerificationCode = "";
    qrLoadFailed = false;
    setupStage = "scan";

    try {
      const response = await authApi.beginMFASetup();
      setup = response.setup;
      setupStage = "verify";
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to start MFA setup",
      );
    } finally {
      loadingSetup = false;
    }
  }

  function cancelMFASetup() {
    setup = null;
    setupVerificationCode = "";
    setupStage = "scan";
    qrLoadFailed = false;
  }

  async function enableMFA() {
    if (!setup) return;

    enablingMFA = true;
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
      toast.error(
        err instanceof Error ? err.message : "Failed to enable MFA",
      );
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
    disablingMFA = true;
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
      toast.error(
        err instanceof Error ? err.message : "Failed to disable MFA",
      );
    } finally {
      disablingMFA = false;
    }
  }

  async function loadProviders(force = false) {
    if (loadingProviders) return;
    if (providersLoaded && !force) return;

    loadingProviders = true;
    try {
      const response = await authApi.providers();
      providers = response.providers;
      providersLoaded = true;
      await loadLinkedAccounts();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to load OAuth providers",
      );
    } finally {
      loadingProviders = false;
    }
  }

  async function loadLinkedAccounts() {
    loadingLinkedAccounts = true;
    try {
      const response = await authApi.linkedAccounts();
      linkedAccounts = response.accounts;
    } catch {
      linkedAccounts = [];
    } finally {
      loadingLinkedAccounts = false;
    }
  }

  function openProviderDialog(provider: OAuthProviderConfig) {
    editingProvider = provider;
    providerEnabled = provider.enabled;
    providerClientID = provider.client_id;
    providerClientSecret = "";
    providerIssuerURL = provider.issuer_url ?? "";
    providerDiscoveryURL = provider.discovery_url ?? "";
    providerDialogOpen = true;
  }

  async function saveProvider() {
    if (!editingProvider) return;

    savingProvider = true;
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
      toast.error(
        err instanceof Error ? err.message : "Failed to save OAuth provider",
      );
    } finally {
      savingProvider = false;
    }
  }

  async function unlinkAccount(provider: string) {
    unlinkingProvider = provider;
    try {
      await authApi.unlinkAccount(provider);
      linkedAccounts = linkedAccounts.filter((account) => account.provider !== provider);
      toast.success("OAuth account unlinked");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to unlink OAuth account",
      );
    } finally {
      unlinkingProvider = null;
    }
  }

  function startLinkFlow(provider: string) {
    window.location.href = `/api/v1/auth/oauth/${provider}/start?flow=link`;
  }

  async function loadPolicy() {
    loadingPolicy = true;
    try {
      const response = await authApi.policy();
      policy = response.policy;
      policySessionTTLHours = response.policy.session_ttl_hours;
      policyPasswordMinLength = response.policy.password_min_length;
      policyRequireUppercase = response.policy.require_uppercase;
      policyRequireNumbers = response.policy.require_numbers;
      policyRequireSpecial = response.policy.require_special;
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to load security policy",
      );
    } finally {
      loadingPolicy = false;
    }
  }

  async function savePolicy() {
    savingPolicy = true;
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
      toast.error(
        err instanceof Error ? err.message : "Failed to save security policy",
      );
    } finally {
      savingPolicy = false;
    }
  }

  function copyText(value: string, message: string) {
    navigator.clipboard.writeText(value);
    toast.success(message);
  }

  function copyBackupCodes() {
    if (!setup) return;
    copyText(setup.backup_codes.join("\n"), "Backup codes copied");
  }

  function formatTimestamp(iso: string) {
    const value = new Date(iso);
    if (Number.isNaN(value.getTime())) return "Unknown";
    return value.toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function describeLastUsed(session: AuthSession) {
    if (session.current) return "Now";
    return formatTimestamp(session.last_used_at);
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

<div class="mx-auto max-w-5xl space-y-6">
  <div class="flex flex-col gap-1">
    <h1 class="text-2xl font-semibold tracking-tight">Security</h1>
    <p class="text-sm text-muted-foreground">
      Authentication settings, linked identity providers, and account protection controls.
    </p>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List class="admin-sticky-bar">
      <Tabs.Trigger value="sessions">Active Sessions</Tabs.Trigger>
      <Tabs.Trigger value="oauth">OAuth Providers</Tabs.Trigger>
      <Tabs.Trigger value="2fa">Two-Factor Auth</Tabs.Trigger>
      <Tabs.Trigger value="policies">Security Policies</Tabs.Trigger>
    </Tabs.List>

    <Tabs.Content value="sessions" class="pt-4">
      <Card.Root>
        <Card.Header>
          <Card.Title>Active sessions</Card.Title>
          <Card.Description>
            Review every device signed into this account and revoke sessions you no longer trust.
          </Card.Description>
        </Card.Header>

        <Card.Content>
          <div class="mb-6 flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={loadingSessions}
              onclick={() => loadSessions(true)}
            >
              {#if loadingSessions}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <RefreshCw class="mr-2 size-4" />
              {/if}
              Refresh
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={revokingOthers || otherSessionCount === 0}
              onclick={revokeOtherSessions}
            >
              {#if revokingOthers}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <LogOut class="mr-2 size-4" />
              {/if}
              Sign out all others
            </Button>
          </div>

          {#if loadingSessions && sessions.length === 0}
            <div class="flex min-h-48 items-center justify-center text-sm text-muted-foreground">
              Loading active sessions...
            </div>
          {:else if sessions.length === 0}
            <div class="flex min-h-48 flex-col items-center justify-center gap-2 text-center">
              <Shield class="size-8 text-muted-foreground" />
              <p class="font-medium">No active sessions found</p>
              <p class="max-w-md text-sm text-muted-foreground">
                This list will populate automatically the next time the account signs in.
              </p>
            </div>
          {:else}
            <div class="flex flex-col">
              {#each sessions as session, index}
                {@const DeviceIcon = deviceIcon(session.device)}
                {#if index > 0}
                  <Separator class="my-4" />
                {/if}

                <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                  <div class="flex items-start gap-4">
                    <div class="flex size-10 items-center justify-center rounded-md border bg-muted">
                      <DeviceIcon class="size-5 text-muted-foreground" />
                    </div>

                    <div class="flex flex-col gap-3">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="font-medium">{session.device}</p>
                        <span class="text-sm text-muted-foreground">•</span>
                        <p class="text-sm text-muted-foreground">{session.browser}</p>
                        {#if session.current}
                          <Badge>Current</Badge>
                        {/if}
                      </div>

                      <div class="grid gap-2 text-sm text-muted-foreground md:grid-cols-2">
                        <div class="flex items-center gap-2">
                          <Globe class="size-4" />
                          <span>{session.ip_address || "IP unavailable"}</span>
                        </div>
                        <div class="flex items-center gap-2">
                          <Clock class="size-4" />
                          <span>Last used {describeLastUsed(session)}</span>
                        </div>
                        <div class="flex items-center gap-2">
                          <Clock class="size-4" />
                          <span>Started {formatTimestamp(session.created_at)}</span>
                        </div>
                        <div class="flex items-center gap-2">
                          <Clock class="size-4" />
                          <span>Expires {formatTimestamp(session.expires_at)}</span>
                        </div>
                      </div>

                      {#if session.user_agent}
                        <p class="max-w-3xl text-xs text-muted-foreground">
                          {session.user_agent}
                        </p>
                      {/if}
                    </div>
                  </div>

                  <div class="flex items-center gap-2">
                    {#if session.current}
                      <Badge variant="secondary">This device</Badge>
                    {:else}
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={revokingSessionId === session.id}
                        onclick={() => revokeSession(session.id)}
                      >
                        {#if revokingSessionId === session.id}
                          <Loader2 class="mr-2 size-4 animate-spin" />
                        {:else}
                          <LogOut class="mr-2 size-4" />
                        {/if}
                        Revoke
                      </Button>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>
    </Tabs.Content>

    <Tabs.Content value="oauth" class="pt-4">
      <div class="space-y-6">
        <Card.Root>
          <Card.Header>
            <Card.Title>OAuth providers</Card.Title>
            <Card.Description>
              Configure Google, GitHub, and OIDC sign-in providers.
            </Card.Description>
          </Card.Header>

          <Card.Content>
            <div class="mb-6">
              <Button
                variant="outline"
                size="sm"
                disabled={loadingProviders}
                onclick={() => loadProviders(true)}
              >
                {#if loadingProviders}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {:else}
                  <RefreshCw class="mr-2 size-4" />
                {/if}
                Refresh
              </Button>
            </div>

            {#if loadingProviders && providers.length === 0}
              <div class="flex min-h-40 items-center justify-center text-sm text-muted-foreground">
                Loading provider configuration...
              </div>
            {:else}
              <div class="space-y-4">
                {#each providers as provider, index}
                  {#if index > 0}
                    <Separator />
                  {/if}
                  <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                    <div class="space-y-3">
                      <div class="flex items-center gap-2">
                        <p class="font-medium">{provider.label}</p>
                        <Badge variant={provider.enabled ? "default" : "secondary"}>
                          {provider.enabled ? "Enabled" : "Disabled"}
                        </Badge>
                        {#if provider.supports_oidc}
                          <Badge variant="outline">OIDC</Badge>
                        {/if}
                      </div>

                      <div class="space-y-1 text-sm text-muted-foreground">
                        <p>Client ID: {provider.client_id || "Not set"}</p>
                        <p>
                          Client secret: {provider.client_secret_set ? "Stored" : "Not set"}
                        </p>
                        <p class="break-all">Callback URL: {provider.callback_url}</p>
                        {#if provider.supports_oidc}
                          <p class="break-all">Issuer URL: {provider.issuer_url || "Not set"}</p>
                          <p class="break-all">
                            Discovery URL: {provider.discovery_url || "Not set"}
                          </p>
                        {/if}
                      </div>
                    </div>

                    <div class="flex items-center gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        onclick={() => openProviderDialog(provider)}
                      >
                        <Link2 class="mr-2 size-4" />
                        Configure
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onclick={() => startLinkFlow(provider.provider)}
                      >
                        Link account
                      </Button>
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>

        <Card.Root>
          <Card.Header>
            <Card.Title>Linked accounts</Card.Title>
            <Card.Description>
              External identities currently attached to this user.
            </Card.Description>
          </Card.Header>

          <Card.Content>
            {#if loadingLinkedAccounts}
              <div class="text-sm text-muted-foreground">Loading linked accounts...</div>
            {:else if linkedAccounts.length === 0}
              <div class="rounded-lg border bg-muted/20 p-4 text-sm text-muted-foreground">
                No linked OAuth accounts yet.
              </div>
            {:else}
              <div class="flex flex-col">
                {#each linkedAccounts as account, index}
                  {#if index > 0}
                    <Separator class="my-4" />
                  {/if}
                  <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
                    <div class="flex flex-col gap-1">
                      <div class="flex items-center gap-2">
                        <p class="font-medium">{account.label}</p>
                        <Badge variant="secondary">{account.provider}</Badge>
                      </div>
                      <p class="text-sm text-muted-foreground">
                        {account.email || "No email returned"}
                      </p>
                      <p class="text-xs text-muted-foreground">
                        Linked {formatTimestamp(account.created_at)}
                      </p>
                    </div>

                    <Button
                      variant="outline"
                      size="sm"
                      disabled={unlinkingProvider === account.provider}
                      onclick={() => unlinkAccount(account.provider)}
                    >
                      {#if unlinkingProvider === account.provider}
                        <Loader2 class="mr-2 size-4 animate-spin" />
                      {/if}
                      Unlink
                    </Button>
                  </div>
                {/each}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>
      </div>
    </Tabs.Content>

    <Tabs.Content value="2fa" class="pt-4">
      <div class="space-y-6">
        <Card.Root>
          <Card.Header>
            <div class="flex items-center gap-2">
              <Card.Title>Two-factor authentication</Card.Title>
              <Badge variant={mfaStatus.enabled ? "default" : "secondary"}>
                {mfaStatus.enabled ? "Enabled" : "Disabled"}
              </Badge>
            </div>
            <Card.Description>
              Protect password sign-in with authenticator codes and backup codes.
            </Card.Description>
          </Card.Header>

          <Card.Content>
            <div class="mb-6 flex flex-wrap items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={loadingMFAStatus}
                onclick={() => loadMFAStatus(true)}
              >
                {#if loadingMFAStatus}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {:else}
                  <RefreshCw class="mr-2 size-4" />
                {/if}
                Refresh
              </Button>
              {#if mfaStatus.enabled}
                <Button variant="outline" size="sm" onclick={() => (disableDialogOpen = true)}>
                  Disable MFA
                </Button>
              {:else}
                <Button size="sm" disabled={loadingSetup} onclick={beginMFASetup}>
                  {#if loadingSetup}
                    <Loader2 class="mr-2 size-4 animate-spin" />
                  {:else}
                    <KeyRound class="mr-2 size-4" />
                  {/if}
                  Set up MFA
                </Button>
              {/if}
            </div>

            <div class="space-y-1 text-sm text-muted-foreground">
              <p>Status: {mfaStatus.enabled ? "Enabled" : "Disabled"}</p>
              <p>Backup codes remaining: {mfaStatus.backup_codes_remaining}</p>
              <p>
                {mfaStatus.enabled
                  ? "Password sign-in requires an authenticator or backup code."
                  : "Password-only sign-in is currently allowed."}
              </p>
            </div>
          </Card.Content>
        </Card.Root>

        {#if setup && setupStage !== "backup"}
          <div class="grid gap-6 lg:grid-cols-2">
            <Card.Root>
              <Card.Header>
                <Card.Title>Scan QR code</Card.Title>
                <Card.Description>
                  Scan this with your authenticator app.
                </Card.Description>
              </Card.Header>
              <Card.Content class="flex flex-col gap-4">
                <div class="flex justify-center">
                  <div class="flex size-72 items-center justify-center rounded-md border bg-white p-4">
                    {#if qrLoadFailed}
                      <div class="flex flex-col items-center gap-2 text-center text-sm text-muted-foreground">
                        <ShieldCheck class="size-8 text-foreground" />
                        <p>QR preview unavailable.</p>
                        <p>Use the manual setup key shown in the next panel.</p>
                      </div>
                    {:else}
                      <img
                        src={mfaQRCodeURL(setup.setup_token)}
                        alt="MFA setup QR code"
                        class="size-64"
                        onerror={() => (qrLoadFailed = true)}
                      />
                    {/if}
                  </div>
                </div>

                <p class="text-sm text-muted-foreground">
                  This setup token expires {setupExpiresAt}.
                </p>
              </Card.Content>
            </Card.Root>

            <Card.Root>
              <Card.Header>
                <Card.Title>Verify setup</Card.Title>
                <Card.Description>
                  Use the manual setup key if needed, then verify with a current code.
                </Card.Description>
              </Card.Header>
              <Card.Content class="flex flex-col gap-5">
                <div class="space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <p class="text-sm font-medium">Manual setup key</p>
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => copyText(setup!.secret, "Authenticator secret copied")}
                    >
                      <Copy class="mr-2 size-4" />
                      Copy
                    </Button>
                  </div>
                  <code class="block rounded-md border bg-muted px-3 py-3 font-mono text-sm">
                    {setup.secret_display}
                  </code>
                </div>

                <div class="space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <p class="text-sm font-medium">OTPAuth URI</p>
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => copyText(setup!.otpauth_url, "OTPAuth URI copied")}
                    >
                      <Copy class="mr-2 size-4" />
                      Copy
                    </Button>
                  </div>
                  <code class="block break-all rounded-md border bg-muted px-3 py-3 font-mono text-xs">
                    {setup.otpauth_url}
                  </code>
                </div>

                <div class="flex flex-col gap-2">
                  <label for="setup-verification-code" class="text-sm font-medium">
                    Verification code
                  </label>
                  <Input
                    id="setup-verification-code"
                    placeholder="123456"
                    bind:value={setupVerificationCode}
                    autocomplete="one-time-code"
                  />
                  <p class="text-sm text-muted-foreground">
                    Enter the current six-digit code from the authenticator app to finish setup.
                  </p>
                </div>
              </Card.Content>
              <Card.Footer class="flex items-center justify-between gap-2">
                <Button variant="outline" onclick={cancelMFASetup}>
                  Cancel
                </Button>
                <Button
                  disabled={enablingMFA || setupVerificationCode.trim().length === 0}
                  onclick={enableMFA}
                >
                  {#if enablingMFA}
                    <Loader2 class="mr-2 size-4 animate-spin" />
                  {:else}
                    <ShieldCheck class="mr-2 size-4" />
                  {/if}
                  Verify and enable
                </Button>
              </Card.Footer>
            </Card.Root>
          </div>
        {/if}

        {#if setup && setupStage === "backup"}
          <Card.Root>
            <Card.Header>
              <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                <div class="flex flex-col gap-1">
                  <Card.Title>Recovery codes</Card.Title>
                  <Card.Description>
                    Save these now. They will not be shown again after you leave this screen.
                  </Card.Description>
                </div>
                <Button variant="outline" size="sm" onclick={copyBackupCodes}>
                  <Copy class="mr-2 size-4" />
                  Copy codes
                </Button>
              </div>
            </Card.Header>
            <Card.Content>
              <div class="grid gap-3 sm:grid-cols-2">
                {#each setup.backup_codes as code}
                  <div class="rounded-md border bg-muted/30 px-3 py-3 font-mono text-sm">
                    {code}
                  </div>
                {/each}
              </div>
            </Card.Content>
            <Card.Footer class="justify-end">
              <Button onclick={finishMFASetup}>Done</Button>
            </Card.Footer>
          </Card.Root>
        {/if}

        {#if !setup}
          <div class="grid gap-4 md:grid-cols-2">
            <Card.Root>
              <Card.Header>
                <Card.Title>How sign-in works</Card.Title>
              </Card.Header>
              <Card.Content class="text-sm text-muted-foreground">
                {#if mfaStatus.enabled}
                  Password sign-in now pauses for a second verification step. Users can enter a current authenticator code or a one-time backup code.
                {:else}
                  Enable MFA to require a second verification step after password login.
                {/if}
              </Card.Content>
            </Card.Root>

            <Card.Root>
              <Card.Header>
                <Card.Title>Recovery access</Card.Title>
              </Card.Header>
              <Card.Content class="text-sm text-muted-foreground">
                Backup codes are single-use recovery credentials. Keep them somewhere safe and private, separate from the primary device running the authenticator app.
              </Card.Content>
            </Card.Root>
          </div>
        {/if}
      </div>
    </Tabs.Content>

    <Tabs.Content value="policies" class="pt-4">
      <div class="space-y-6">
        <Card.Root>
          <Card.Header>
            <Card.Title>Security policy</Card.Title>
            <Card.Description>
              Define password rules and session lifetime for the admin instance.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <div class="mb-6">
              <Button
                variant="outline"
                size="sm"
                disabled={loadingPolicy}
                onclick={loadPolicy}
              >
                {#if loadingPolicy}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {:else}
                  <RefreshCw class="mr-2 size-4" />
                {/if}
                Refresh
              </Button>
            </div>
          </Card.Content>
        </Card.Root>

        <div class="grid gap-6 lg:grid-cols-2">
          <Card.Root>
            <Card.Header>
              <Card.Title>Password requirements</Card.Title>
              <Card.Description>
                Set the baseline password strength expected for local accounts.
              </Card.Description>
            </Card.Header>

            <Card.Content class="flex flex-col gap-5">
              <div class="flex flex-col gap-2">
                <label for="policy-password-length" class="text-sm font-medium">
                  Minimum password length
                </label>
                <Input
                  id="policy-password-length"
                  type="number"
                  min="8"
                  bind:value={policyPasswordMinLength}
                />
              </div>

              <div class="rounded-lg border">
                <div class="flex items-center justify-between gap-4 px-4 py-4">
                  <div class="flex flex-col gap-1">
                    <p class="font-medium">Require uppercase letters</p>
                    <p class="text-sm text-muted-foreground">
                      Enforce at least one uppercase character.
                    </p>
                  </div>
                  <Switch.Root bind:checked={policyRequireUppercase} />
                </div>
                <Separator />
                <div class="flex items-center justify-between gap-4 px-4 py-4">
                  <div class="flex flex-col gap-1">
                    <p class="font-medium">Require numbers</p>
                    <p class="text-sm text-muted-foreground">
                      Enforce at least one numeric character.
                    </p>
                  </div>
                  <Switch.Root bind:checked={policyRequireNumbers} />
                </div>
                <Separator />
                <div class="flex items-center justify-between gap-4 px-4 py-4">
                  <div class="flex flex-col gap-1">
                    <p class="font-medium">Require special characters</p>
                    <p class="text-sm text-muted-foreground">
                      Enforce at least one symbol or punctuation mark.
                    </p>
                  </div>
                  <Switch.Root bind:checked={policyRequireSpecial} />
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>Session lifetime</Card.Title>
              <Card.Description>
                Control how long a sign-in remains valid before reauthentication is required.
              </Card.Description>
            </Card.Header>

            <Card.Content class="flex flex-col gap-5">
              <div class="flex flex-col gap-2">
                <label for="policy-session-ttl" class="text-sm font-medium">
                  Session TTL in hours
                </label>
                <Input
                  id="policy-session-ttl"
                  type="number"
                  min="1"
                  bind:value={policySessionTTLHours}
                />
              </div>

              <div class="rounded-lg border bg-muted/20 p-4 text-sm text-muted-foreground">
                Sessions created through password or OAuth sign-in expire automatically when this time limit is reached.
              </div>

              {#if policy}
                <p class="text-xs text-muted-foreground">
                  Last updated {formatTimestamp(policy.updated_at)}
                </p>
              {/if}
            </Card.Content>

            <Card.Footer class="justify-end">
              <Button disabled={savingPolicy} onclick={savePolicy}>
                {#if savingPolicy}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {/if}
                Save policy
              </Button>
            </Card.Footer>
          </Card.Root>
        </div>
      </div>
    </Tabs.Content>
  </Tabs.Root>
</div>

<Dialog.Root bind:open={disableDialogOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Disable two-factor authentication</Dialog.Title>
      <Dialog.Description>
        Confirm with your password and a current authenticator or backup code.
      </Dialog.Description>
    </Dialog.Header>

    <div class="flex flex-col gap-4 py-2">
      <div class="flex flex-col gap-2">
        <label for="disable-password" class="text-sm font-medium">Current password</label>
        <Input
          id="disable-password"
          type="password"
          bind:value={disablePassword}
        />
      </div>

      <div class="flex flex-col gap-2">
        <label for="disable-code" class="text-sm font-medium">
          Authenticator or backup code
        </label>
        <Input
          id="disable-code"
          bind:value={disableCode}
          placeholder="123456 or AAAA-BBBB-CCCC"
        />
      </div>
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (disableDialogOpen = false)}>
        Cancel
      </Button>
      <Button
        variant="outline"
        disabled={
          disablingMFA ||
          disablePassword.trim().length === 0 ||
          disableCode.trim().length === 0
        }
        onclick={disableMFA}
      >
        {#if disablingMFA}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Disable MFA
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={providerDialogOpen}>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Configure {editingProvider?.label ?? "provider"}</Dialog.Title>
      <Dialog.Description>
        Update provider credentials and connection settings.
      </Dialog.Description>
    </Dialog.Header>

    {#if editingProvider}
      <div class="flex flex-col gap-5 py-2">
        <div class="flex items-center justify-between rounded-lg border p-4">
          <div class="flex flex-col gap-1">
            <p class="font-medium">Enable provider</p>
            <p class="text-sm text-muted-foreground">
              Leave disabled until the provider credentials are complete and verified.
            </p>
          </div>
          <Switch.Root bind:checked={providerEnabled} />
        </div>

        <div class="flex flex-col gap-2">
          <label for="provider-client-id" class="text-sm font-medium">Client ID</label>
          <Input id="provider-client-id" bind:value={providerClientID} />
        </div>

        <div class="flex flex-col gap-2">
          <label for="provider-client-secret" class="text-sm font-medium">
            Client secret
          </label>
          <Input
            id="provider-client-secret"
            type="password"
            bind:value={providerClientSecret}
            placeholder={editingProvider.client_secret_set ? "Leave blank to keep existing secret" : ""}
          />
        </div>

        {#if editingProvider.supports_oidc}
          <div class="grid gap-4 md:grid-cols-2">
            <div class="flex flex-col gap-2">
              <label for="provider-issuer-url" class="text-sm font-medium">Issuer URL</label>
              <Input id="provider-issuer-url" bind:value={providerIssuerURL} />
            </div>

            <div class="flex flex-col gap-2">
              <label for="provider-discovery-url" class="text-sm font-medium">
                Discovery URL
              </label>
              <Input id="provider-discovery-url" bind:value={providerDiscoveryURL} />
            </div>
          </div>
        {/if}

        <div class="rounded-lg border bg-muted/20 p-4 text-sm text-muted-foreground">
          <span class="font-medium text-foreground">Callback URL</span>
          <p class="mt-2 break-all font-mono text-xs">
            {editingProvider.callback_url}
          </p>
        </div>
      </div>
    {/if}

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (providerDialogOpen = false)}>
        Cancel
      </Button>
      <Button disabled={savingProvider} onclick={saveProvider}>
        {#if savingProvider}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {:else}
          <Link2 class="mr-2 size-4" />
        {/if}
        Save provider
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
