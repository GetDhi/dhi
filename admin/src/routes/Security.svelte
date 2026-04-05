<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Switch from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import {
    Shield,
    Key,
    Smartphone,
    Monitor,
    Globe,
    Copy,
    Trash2,
    Plus,
    Loader2,
    CheckCircle,
    XCircle,
    AlertTriangle,
    RefreshCw,
    QrCode,
    Link2,
    Unlink,
    Clock,
    MapPin,
    LogOut,
    Lock,
    Eye,
    EyeOff,
  } from "@lucide/svelte";

  let activeTab = $state("oauth");

  // --- OAuth Providers ---
  interface OAuthProvider {
    id: string;
    name: string;
    icon: string;
    enabled: boolean;
    clientId: string;
    clientSecret: string;
    callbackUrl: string;
  }

  let providers = $state<OAuthProvider[]>([
    {
      id: "google",
      name: "Google",
      icon: "G",
      enabled: false,
      clientId: "",
      clientSecret: "",
      callbackUrl: `${window.location.origin}/api/auth/callback/google`,
    },
    {
      id: "github",
      name: "GitHub",
      icon: "GH",
      enabled: false,
      clientId: "",
      clientSecret: "",
      callbackUrl: `${window.location.origin}/api/auth/callback/github`,
    },
    {
      id: "oidc",
      name: "Custom OIDC",
      icon: "ID",
      enabled: false,
      clientId: "",
      clientSecret: "",
      callbackUrl: `${window.location.origin}/api/auth/callback/oidc`,
    },
  ]);

  let editingProvider = $state<OAuthProvider | null>(null);
  let showProviderDialog = $state(false);
  let savingProvider = $state(false);
  let showSecret = $state<Record<string, boolean>>({});

  // Additional OIDC fields
  let oidcIssuerUrl = $state("");
  let oidcDiscoveryUrl = $state("");

  function openProviderEditor(provider: OAuthProvider) {
    editingProvider = { ...provider };
    showProviderDialog = true;
  }

  async function saveProvider() {
    if (!editingProvider) return;
    savingProvider = true;
    // Prototype: simulate save
    await new Promise((r) => setTimeout(r, 600));
    const idx = providers.findIndex((p) => p.id === editingProvider!.id);
    if (idx >= 0) {
      providers[idx] = { ...editingProvider };
    }
    savingProvider = false;
    showProviderDialog = false;
    editingProvider = null;
    toast.success("OAuth provider settings saved");
  }

  // --- 2FA Setup ---
  let twoFactorEnabled = $state(false);
  let showSetup2FA = $state(false);
  let setup2FAStep = $state<"qr" | "verify" | "backup">("qr");
  let totpCode = $state("");
  let verifying2FA = $state(false);
  // Prototype QR code (base64 placeholder)
  let qrDataUrl = $state("data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyMDAiIGhlaWdodD0iMjAwIj48cmVjdCB3aWR0aD0iMjAwIiBoZWlnaHQ9IjIwMCIgZmlsbD0iI2YzZjRmNiIvPjx0ZXh0IHg9IjUwJSIgeT0iNTAlIiBkb21pbmFudC1iYXNlbGluZT0ibWlkZGxlIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LWZhbWlseT0ibW9ub3NwYWNlIiBmb250LXNpemU9IjE0IiBmaWxsPSIjNjY2Ij5RUiBDb2RlPC90ZXh0Pjwvc3ZnPg==");
  let totpSecret = $state("JBSW Y3DP EHPK 3PXP");
  let backupCodes = $state([
    "a1b2-c3d4-e5f6",
    "g7h8-i9j0-k1l2",
    "m3n4-o5p6-q7r8",
    "s9t0-u1v2-w3x4",
    "y5z6-a7b8-c9d0",
    "e1f2-g3h4-i5j6",
    "k7l8-m9n0-o1p2",
    "q3r4-s5t6-u7v8",
  ]);

  function start2FASetup() {
    setup2FAStep = "qr";
    totpCode = "";
    showSetup2FA = true;
  }

  async function verify2FA() {
    if (totpCode.length !== 6) return;
    verifying2FA = true;
    await new Promise((r) => setTimeout(r, 800));
    verifying2FA = false;
    setup2FAStep = "backup";
  }

  function complete2FASetup() {
    twoFactorEnabled = true;
    showSetup2FA = false;
    toast.success("Two-factor authentication enabled");
  }

  async function disable2FA() {
    twoFactorEnabled = false;
    toast.info("Two-factor authentication disabled");
  }

  // --- Linked Accounts ---
  interface LinkedAccount {
    provider: string;
    providerLabel: string;
    email: string;
    linkedAt: string;
  }

  let linkedAccounts = $state<LinkedAccount[]>([
    {
      provider: "google",
      providerLabel: "Google",
      email: "john@gmail.com",
      linkedAt: "2025-11-15T10:00:00Z",
    },
  ]);

  let unlinkTarget = $state<LinkedAccount | null>(null);
  let showUnlinkDialog = $state(false);

  function confirmUnlink(account: LinkedAccount) {
    unlinkTarget = account;
    showUnlinkDialog = true;
  }

  async function unlinkAccount() {
    if (!unlinkTarget) return;
    linkedAccounts = linkedAccounts.filter(
      (a) => a.provider !== unlinkTarget!.provider,
    );
    showUnlinkDialog = false;
    unlinkTarget = null;
    toast.success("Account unlinked");
  }

  // --- Active Sessions ---
  interface Session {
    id: string;
    device: string;
    browser: string;
    ip: string;
    location: string;
    lastUsed: string;
    current: boolean;
  }

  let sessions = $state<Session[]>([
    {
      id: "s1",
      device: "macOS",
      browser: "Chrome 120",
      ip: "192.168.1.42",
      location: "San Francisco, US",
      lastUsed: new Date().toISOString(),
      current: true,
    },
    {
      id: "s2",
      device: "Windows 11",
      browser: "Firefox 121",
      ip: "10.0.0.15",
      location: "New York, US",
      lastUsed: new Date(Date.now() - 3600000 * 24).toISOString(),
      current: false,
    },
    {
      id: "s3",
      device: "iPhone 15",
      browser: "Safari",
      ip: "172.16.0.88",
      location: "London, UK",
      lastUsed: new Date(Date.now() - 3600000 * 72).toISOString(),
      current: false,
    },
  ]);

  let revokingSession = $state<string | null>(null);

  async function revokeSession(sessionId: string) {
    revokingSession = sessionId;
    await new Promise((r) => setTimeout(r, 500));
    sessions = sessions.filter((s) => s.id !== sessionId);
    revokingSession = null;
    toast.success("Session revoked");
  }

  async function revokeAllOtherSessions() {
    sessions = sessions.filter((s) => s.current);
    toast.success("All other sessions revoked");
  }

  // --- Security Policies ---
  let enforce2FA = $state(false);
  let enforce2FARoles = $state<string[]>(["owner", "admin"]);
  let minPasswordLength = $state("8");
  let requireUppercase = $state(true);
  let requireNumbers = $state(true);
  let requireSpecialChars = $state(false);
  let sessionTimeout = $state("30");
  let maxLoginAttempts = $state("5");
  let savingPolicies = $state(false);

  async function savePolicies() {
    savingPolicies = true;
    await new Promise((r) => setTimeout(r, 600));
    savingPolicies = false;
    toast.success("Security policies saved");
  }

  function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function deviceIcon(device: string) {
    if (device.toLowerCase().includes("iphone") || device.toLowerCase().includes("android")) return Smartphone;
    return Monitor;
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Security</h1>
    <p class="text-sm text-muted-foreground">
      Authentication providers, two-factor auth, sessions, and security policies
    </p>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List>
      <Tabs.Trigger value="oauth">OAuth Providers</Tabs.Trigger>
      <Tabs.Trigger value="2fa">Two-Factor Auth</Tabs.Trigger>
      <Tabs.Trigger value="sessions">Active Sessions</Tabs.Trigger>
      <Tabs.Trigger value="policies">Security Policies</Tabs.Trigger>
    </Tabs.List>

    <!-- OAuth Providers -->
    <Tabs.Content value="oauth" class="space-y-4 pt-4">
      <p class="text-sm text-muted-foreground">
        Configure OAuth providers to enable social login for your users.
      </p>

      <div class="space-y-3">
        {#each providers as provider}
          <Card.Root>
            <Card.Content class="flex items-center justify-between py-4">
              <div class="flex items-center gap-3">
                <div class="flex size-10 items-center justify-center rounded-lg bg-muted font-bold text-sm">
                  {provider.icon}
                </div>
                <div>
                  <p class="font-medium">{provider.name}</p>
                  <p class="text-xs text-muted-foreground">
                    {#if provider.enabled && provider.clientId}
                      Client ID: {provider.clientId.slice(0, 16)}...
                    {:else}
                      Not configured
                    {/if}
                  </p>
                </div>
              </div>
              <div class="flex items-center gap-3">
                <Badge variant={provider.enabled ? "default" : "secondary"}>
                  {provider.enabled ? "Enabled" : "Disabled"}
                </Badge>
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => openProviderEditor(provider)}
                >
                  Configure
                </Button>
              </div>
            </Card.Content>
          </Card.Root>
        {/each}
      </div>

      <Card.Root class="border-dashed">
        <Card.Content class="flex items-center gap-3 py-4">
          <div class="flex size-10 items-center justify-center rounded-lg border-2 border-dashed">
            <Plus class="size-4 text-muted-foreground" />
          </div>
          <div>
            <p class="text-sm font-medium text-muted-foreground">
              Need another provider?
            </p>
            <p class="text-xs text-muted-foreground">
              Use "Custom OIDC" above, or request a new provider integration.
            </p>
          </div>
        </Card.Content>
      </Card.Root>

      <!-- Linked Accounts section -->
      <Separator />
      <div>
        <h3 class="text-base font-semibold">Linked Accounts</h3>
        <p class="text-sm text-muted-foreground">
          OAuth accounts linked to your profile
        </p>
      </div>

      {#if linkedAccounts.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center py-8">
            <Link2 class="mb-2 size-8 text-muted-foreground/50" />
            <p class="text-sm text-muted-foreground">No linked accounts</p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-2">
          {#each linkedAccounts as account}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-3">
                <div class="flex items-center gap-3">
                  <div class="flex size-8 items-center justify-center rounded bg-muted text-xs font-bold">
                    {account.providerLabel.charAt(0)}
                  </div>
                  <div>
                    <p class="text-sm font-medium">{account.providerLabel}</p>
                    <p class="text-xs text-muted-foreground">{account.email}</p>
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  <span class="text-xs text-muted-foreground">
                    Linked {formatDate(account.linkedAt)}
                  </span>
                  <Button
                    variant="ghost"
                    size="sm"
                    onclick={() => confirmUnlink(account)}
                  >
                    <Unlink class="size-4" />
                  </Button>
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>

    <!-- Two-Factor Auth -->
    <Tabs.Content value="2fa" class="space-y-4 pt-4">
      <Card.Root>
        <Card.Header>
          <Card.Title class="flex items-center gap-2">
            <Shield class="size-5" />
            Two-Factor Authentication
          </Card.Title>
          <Card.Description>
            Add an extra layer of security to your account using a time-based one-time password (TOTP).
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              {#if twoFactorEnabled}
                <div class="flex size-10 items-center justify-center rounded-full bg-green-500/10">
                  <CheckCircle class="size-5 text-green-600" />
                </div>
                <div>
                  <p class="font-medium text-green-700 dark:text-green-400">2FA is enabled</p>
                  <p class="text-xs text-muted-foreground">Your account is protected with TOTP</p>
                </div>
              {:else}
                <div class="flex size-10 items-center justify-center rounded-full bg-amber-500/10">
                  <AlertTriangle class="size-5 text-amber-600" />
                </div>
                <div>
                  <p class="font-medium">2FA is not enabled</p>
                  <p class="text-xs text-muted-foreground">
                    We strongly recommend enabling two-factor authentication
                  </p>
                </div>
              {/if}
            </div>
            {#if twoFactorEnabled}
              <Button variant="destructive" size="sm" onclick={disable2FA}>
                Disable 2FA
              </Button>
            {:else}
              <Button onclick={start2FASetup}>
                <Key class="mr-2 size-4" />
                Enable 2FA
              </Button>
            {/if}
          </div>
        </Card.Content>
      </Card.Root>

      {#if twoFactorEnabled}
        <Card.Root>
          <Card.Header>
            <Card.Title class="text-sm">Backup Codes</Card.Title>
            <Card.Description>
              Use these codes if you lose access to your authenticator app. Each code can only be used once.
            </Card.Description>
          </Card.Header>
          <Card.Content>
            <div class="grid grid-cols-2 gap-2 rounded-lg bg-muted p-4 font-mono text-sm">
              {#each backupCodes as code}
                <span>{code}</span>
              {/each}
            </div>
            <div class="mt-3 flex gap-2">
              <Button variant="outline" size="sm" onclick={() => {
                navigator.clipboard.writeText(backupCodes.join("\n"));
                toast.success("Backup codes copied");
              }}>
                <Copy class="mr-2 size-3" />
                Copy codes
              </Button>
              <Button variant="outline" size="sm" onclick={() => toast.info("Regenerate not yet available")}>
                <RefreshCw class="mr-2 size-3" />
                Regenerate codes
              </Button>
            </div>
          </Card.Content>
        </Card.Root>
      {/if}
    </Tabs.Content>

    <!-- Active Sessions -->
    <Tabs.Content value="sessions" class="space-y-4 pt-4">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-base font-semibold">Active Sessions</h3>
          <p class="text-sm text-muted-foreground">
            Devices where you're currently logged in
          </p>
        </div>
        {#if sessions.length > 1}
          <Button variant="outline" size="sm" onclick={revokeAllOtherSessions}>
            <LogOut class="mr-2 size-4" />
            Sign out all others
          </Button>
        {/if}
      </div>

      <div class="space-y-3">
        {#each sessions as session}
          {@const DeviceIcon = deviceIcon(session.device)}
          <Card.Root class={session.current ? "border-primary/30" : ""}>
            <Card.Content class="flex items-center justify-between py-4">
              <div class="flex items-center gap-4">
                <div class="flex size-10 items-center justify-center rounded-lg bg-muted">
                  <DeviceIcon class="size-5 text-muted-foreground" />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <p class="font-medium">{session.device}</p>
                    <span class="text-sm text-muted-foreground">&middot;</span>
                    <p class="text-sm text-muted-foreground">{session.browser}</p>
                    {#if session.current}
                      <Badge variant="default" class="text-[10px]">Current</Badge>
                    {/if}
                  </div>
                  <div class="mt-0.5 flex items-center gap-3 text-xs text-muted-foreground">
                    <span class="flex items-center gap-1">
                      <MapPin class="size-3" />
                      {session.location}
                    </span>
                    <span class="flex items-center gap-1">
                      <Globe class="size-3" />
                      {session.ip}
                    </span>
                    <span class="flex items-center gap-1">
                      <Clock class="size-3" />
                      {session.current ? "Now" : formatDate(session.lastUsed)}
                    </span>
                  </div>
                </div>
              </div>
              {#if !session.current}
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={revokingSession === session.id}
                  onclick={() => revokeSession(session.id)}
                >
                  {#if revokingSession === session.id}
                    <Loader2 class="size-4 animate-spin" />
                  {:else}
                    <XCircle class="size-4 text-destructive" />
                  {/if}
                </Button>
              {/if}
            </Card.Content>
          </Card.Root>
        {/each}
      </div>
    </Tabs.Content>

    <!-- Security Policies -->
    <Tabs.Content value="policies" class="space-y-4 pt-4">
      <p class="text-sm text-muted-foreground">
        Set security requirements for all users in this space.
      </p>

      <Card.Root>
        <Card.Header>
          <Card.Title class="text-sm">Enforce Two-Factor Authentication</Card.Title>
          <Card.Description>
            Require 2FA for specific roles. Users without 2FA will be prompted to set it up on next login.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="flex items-center justify-between">
            <label for="enforce-2fa" class="text-sm font-medium">
              Enforce 2FA
            </label>
            <Switch.Root id="enforce-2fa" bind:checked={enforce2FA} />
          </div>
          {#if enforce2FA}
            <div class="space-y-2">
              <span class="text-sm font-medium">Enforce for roles</span>
              <div class="flex flex-wrap gap-2">
                {#each ["owner", "admin", "editor", "author", "viewer"] as role}
                  <button
                    type="button"
                    class="rounded-full border px-3 py-1 text-xs transition-colors {enforce2FARoles.includes(role) ? 'border-primary bg-primary/10 text-primary' : 'border-muted text-muted-foreground hover:bg-muted'}"
                    onclick={() => {
                      if (enforce2FARoles.includes(role)) {
                        enforce2FARoles = enforce2FARoles.filter(r => r !== role);
                      } else {
                        enforce2FARoles = [...enforce2FARoles, role];
                      }
                    }}
                  >
                    {role}
                  </button>
                {/each}
              </div>
            </div>
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title class="text-sm">Password Policy</Card.Title>
          <Card.Description>
            Set minimum requirements for user passwords.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-2">
              <label for="min-pw-length" class="text-sm font-medium">Minimum length</label>
              <Input
                id="min-pw-length"
                type="number"
                min="6"
                max="128"
                bind:value={minPasswordLength}
              />
            </div>
            <div class="space-y-2">
              <label for="max-attempts" class="text-sm font-medium">Max login attempts</label>
              <Input
                id="max-attempts"
                type="number"
                min="3"
                max="20"
                bind:value={maxLoginAttempts}
              />
              <p class="text-xs text-muted-foreground">Before temporary lockout</p>
            </div>
          </div>

          <Separator />

          <div class="space-y-3">
            <div class="flex items-center justify-between">
              <label for="req-upper" class="text-sm">Require uppercase letters</label>
              <Switch.Root id="req-upper" bind:checked={requireUppercase} />
            </div>
            <div class="flex items-center justify-between">
              <label for="req-numbers" class="text-sm">Require numbers</label>
              <Switch.Root id="req-numbers" bind:checked={requireNumbers} />
            </div>
            <div class="flex items-center justify-between">
              <label for="req-special" class="text-sm">Require special characters</label>
              <Switch.Root id="req-special" bind:checked={requireSpecialChars} />
            </div>
          </div>
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title class="text-sm">Session Settings</Card.Title>
          <Card.Description>
            Configure session timeout and expiration.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <div class="space-y-2">
            <label for="session-timeout" class="text-sm font-medium">
              Session timeout (days)
            </label>
            <Input
              id="session-timeout"
              type="number"
              min="1"
              max="365"
              bind:value={sessionTimeout}
            />
            <p class="text-xs text-muted-foreground">
              Users will be required to sign in again after this period of inactivity.
            </p>
          </div>
        </Card.Content>
      </Card.Root>

      <div class="flex justify-end">
        <Button onclick={savePolicies} disabled={savingPolicies}>
          {#if savingPolicies}
            <Loader2 class="mr-2 size-4 animate-spin" />
          {/if}
          Save policies
        </Button>
      </div>
    </Tabs.Content>
  </Tabs.Root>
</div>

<!-- OAuth Provider Config Dialog -->
<Dialog.Root bind:open={showProviderDialog} onOpenChange={(open) => { if (!open) editingProvider = null; }}>
  <Dialog.Content class="sm:max-w-lg">
    {#if editingProvider}
      <Dialog.Header>
        <Dialog.Title>Configure {editingProvider.name}</Dialog.Title>
        <Dialog.Description>
          Enter your OAuth application credentials. You'll need to create an app in the {editingProvider.name} developer console.
        </Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(e) => {
          e.preventDefault();
          saveProvider();
        }}
        class="space-y-4"
      >
        <div class="flex items-center justify-between">
          <label for="provider-enabled" class="text-sm font-medium">Enable provider</label>
          <Switch.Root id="provider-enabled" bind:checked={editingProvider.enabled} />
        </div>

        <div class="space-y-2">
          <label for="client-id" class="text-sm font-medium">Client ID</label>
          <Input
            id="client-id"
            placeholder="Enter client ID"
            bind:value={editingProvider.clientId}
          />
        </div>

        <div class="space-y-2">
          <label for="client-secret" class="text-sm font-medium">Client Secret</label>
          <div class="relative">
            <Input
              id="client-secret"
              type={showSecret[editingProvider.id] ? "text" : "password"}
              placeholder="Enter client secret"
              bind:value={editingProvider.clientSecret}
            />
            <button
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              onclick={() => showSecret[editingProvider!.id] = !showSecret[editingProvider!.id]}
            >
              {#if showSecret[editingProvider.id]}
                <EyeOff class="size-4" />
              {:else}
                <Eye class="size-4" />
              {/if}
            </button>
          </div>
        </div>

        {#if editingProvider.id === "oidc"}
          <div class="space-y-2">
            <label for="oidc-issuer" class="text-sm font-medium">Issuer URL</label>
            <Input
              id="oidc-issuer"
              placeholder="https://accounts.example.com"
              bind:value={oidcIssuerUrl}
            />
          </div>
          <div class="space-y-2">
            <label for="oidc-discovery" class="text-sm font-medium">Discovery URL (optional)</label>
            <Input
              id="oidc-discovery"
              placeholder="https://accounts.example.com/.well-known/openid-configuration"
              bind:value={oidcDiscoveryUrl}
            />
          </div>
        {/if}

        <div class="space-y-2">
          <span class="text-sm font-medium">Callback URL</span>
          <div class="flex items-center gap-2">
            <Input
              value={editingProvider.callbackUrl}
              disabled
              class="font-mono text-xs"
            />
            <Button
              type="button"
              variant="outline"
              size="sm"
              onclick={() => {
                navigator.clipboard.writeText(editingProvider!.callbackUrl);
                toast.success("Copied");
              }}
            >
              <Copy class="size-4" />
            </Button>
          </div>
          <p class="text-xs text-muted-foreground">
            Add this URL to your {editingProvider.name} OAuth app settings.
          </p>
        </div>

        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (showProviderDialog = false)}>
            Cancel
          </Button>
          <Button type="submit" disabled={savingProvider}>
            {#if savingProvider}
              <Loader2 class="mr-2 size-4 animate-spin" />
            {/if}
            Save
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- 2FA Setup Dialog -->
<Dialog.Root bind:open={showSetup2FA}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Set Up Two-Factor Authentication</Dialog.Title>
      <Dialog.Description>
        {#if setup2FAStep === "qr"}
          Scan this QR code with your authenticator app (Google Authenticator, Authy, etc.)
        {:else if setup2FAStep === "verify"}
          Enter the 6-digit code from your authenticator app
        {:else}
          Save these backup codes in a secure location
        {/if}
      </Dialog.Description>
    </Dialog.Header>

    {#if setup2FAStep === "qr"}
      <div class="flex flex-col items-center gap-4 py-4">
        <div class="rounded-lg border bg-white p-4">
          <img src={qrDataUrl} alt="2FA QR Code" class="size-48" />
        </div>
        <div class="text-center">
          <p class="text-xs text-muted-foreground">Can't scan? Enter this key manually:</p>
          <div class="mt-1 flex items-center justify-center gap-2">
            <code class="rounded bg-muted px-2 py-1 font-mono text-sm tracking-wider">
              {totpSecret}
            </code>
            <Button
              variant="ghost"
              size="sm"
              onclick={() => {
                navigator.clipboard.writeText(totpSecret.replace(/\s/g, ""));
                toast.success("Secret copied");
              }}
            >
              <Copy class="size-3" />
            </Button>
          </div>
        </div>
      </div>
      <Dialog.Footer>
        <Button variant="outline" onclick={() => (showSetup2FA = false)}>Cancel</Button>
        <Button onclick={() => (setup2FAStep = "verify")}>
          Next
        </Button>
      </Dialog.Footer>

    {:else if setup2FAStep === "verify"}
      <form
        onsubmit={(e) => {
          e.preventDefault();
          verify2FA();
        }}
        class="space-y-4 py-4"
      >
        <div class="flex justify-center">
          <Input
            type="text"
            placeholder="000000"
            maxlength={6}
            bind:value={totpCode}
            class="max-w-[160px] text-center font-mono text-2xl tracking-[0.5em]"
            autofocus
          />
        </div>
        <p class="text-center text-xs text-muted-foreground">
          Enter the 6-digit code displayed in your authenticator app
        </p>
        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (setup2FAStep = "qr")}>Back</Button>
          <Button type="submit" disabled={totpCode.length !== 6 || verifying2FA}>
            {#if verifying2FA}
              <Loader2 class="mr-2 size-4 animate-spin" />
            {/if}
            Verify
          </Button>
        </Dialog.Footer>
      </form>

    {:else}
      <div class="space-y-4 py-4">
        <div class="rounded-lg border bg-amber-50 p-3 dark:bg-amber-950/20">
          <p class="flex items-center gap-2 text-sm font-medium text-amber-700 dark:text-amber-400">
            <AlertTriangle class="size-4" />
            Save these codes now
          </p>
          <p class="mt-1 text-xs text-amber-600 dark:text-amber-500">
            You won't be able to see them again. If you lose your authenticator, use a backup code to sign in.
          </p>
        </div>
        <div class="grid grid-cols-2 gap-2 rounded-lg bg-muted p-4 font-mono text-sm">
          {#each backupCodes as code}
            <span>{code}</span>
          {/each}
        </div>
        <div class="flex justify-center">
          <Button
            variant="outline"
            size="sm"
            onclick={() => {
              navigator.clipboard.writeText(backupCodes.join("\n"));
              toast.success("Backup codes copied");
            }}
          >
            <Copy class="mr-2 size-3" />
            Copy all codes
          </Button>
        </div>
      </div>
      <Dialog.Footer>
        <Button onclick={complete2FASetup}>
          <CheckCircle class="mr-2 size-4" />
          I've saved my codes
        </Button>
      </Dialog.Footer>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Unlink account confirmation -->
<AlertDialog.Root bind:open={showUnlinkDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Unlink {unlinkTarget?.providerLabel} account</AlertDialog.Title>
      <AlertDialog.Description>
        This will disconnect your {unlinkTarget?.providerLabel} account ({unlinkTarget?.email}).
        You won't be able to sign in using this provider until you link it again.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={unlinkAccount}>Unlink</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
