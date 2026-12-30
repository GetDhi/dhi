<script lang="ts">
  import { untrack } from "svelte";
  import OrganizationChooser from "$lib/components/OrganizationChooser.svelte";
  import { ApiError } from "$lib/api/client";
  import { authApi, type OAuthProviderConfig, type Organization } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { adminAddress, stripAdminPath, navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import { ArrowLeft, Copy, ShieldCheck } from "@lucide/svelte";
  import { toast } from "$lib/stores/toast.svelte";

  import { demo } from "$lib/stores/demo.svelte";

  async function tryDemo() {
    loading = true;
    error = "";
    try {
      const { user } = await authApi.tryDemo();
      auth.setUser(user);
      navigate("/");
    } catch (err) {
      error = err instanceof Error ? err.message : "Could not open the demo. Try again.";
    } finally { loading = false; }
  }

  let email = $state("");
  let password = $state("");
  let organization = $state<Organization | null>(adminAddress.organization ?? null);
  let organizationSlug = $derived(organization?.slug ?? "");
  let selectedOrganizationName = $derived(organization?.name ?? "");
  let locationSearch = $state(window.location.search);
  let resolvingOrganization = $state(false);
  let openingOrganization = $state(false);
  let chooserSearch = $state("");
  let chooserPage = $state(1);
  let loading = $state(false);
  let error = $state("");
  let challengeToken = $state("");
  let verificationCode = $state("");
  let verifyingMFA = $state(false);
  let providers = $state<OAuthProviderConfig[]>([]);
  let loadingProviders = $state(false);
  let providerError = $state("");
  let providerRetry = $state(0);
  let enrollmentToken = $state("");
  let enrollmentRedirect = $state("/");
  let loadingEnrollmentSetup = $state(false);
  let enrollmentSetup = $state<null | {
    setup_token: string;
    secret: string;
    secret_display: string;
    otpauth_url: string;
    backup_codes: string[];
    expires_at: string;
  }>(null);
  let enrollmentVerificationCode = $state("");
  let enablingEnrollment = $state(false);
  let enrollmentStage = $state<"verify" | "backup">("verify");
  let enrollmentQRFailed = $state(false);

  let awaitingMFA = $derived(challengeToken.length > 0);
  let awaitingEnrollment = $derived(enrollmentToken.length > 0);
  let choosingOrganization = $derived(adminAddress.shared && !demo.enabled && !organization && !resolvingOrganization && !openingOrganization && !awaitingMFA && !awaitingEnrollment);

  $effect(() => {
    const onNavigation = () => { locationSearch = window.location.search; };
    window.addEventListener("popstate", onNavigation);
    return () => window.removeEventListener("popstate", onNavigation);
  });

  $effect(() => {
    const params = new URLSearchParams(locationSearch);
    const queryError = params.get("error");
    if (queryError) error = queryError;
    const challenge = params.get("challenge_token");
    if (challenge) challengeToken = challenge;
    const enrollment = params.get("enroll_token");
    if (enrollment && enrollment !== untrack(() => enrollmentToken)) {
      enrollmentToken = enrollment;
      void loadEnrollmentSetup(enrollment);
    }
    if (!adminAddress.shared || demo.enabled) return;
    const slug = params.get("org");
    if (!slug) { organization = null; resolvingOrganization = false; return; }
    if (slug === untrack(() => organization?.slug)) return;
    let cancelled = false;
    organization = null;
    resolvingOrganization = true;
    Promise.all([authApi.loginOrganization(slug), auth.refreshAccounts()]).then(([response]) => {
      if (cancelled) return;
      organization = response.organization;
      const session = auth.accounts.find(account => account.organization.id === response.organization.id && account.current)
        ?? auth.accounts.find(account => account.organization.id === response.organization.id);
      if (session && !challenge && !enrollment && !queryError) void enterOrganization(response.organization, session.id);
    }).catch(() => {
      if (!cancelled) error = "Could not find this organization. Choose one below or try again.";
    }).finally(() => { if (!cancelled) resolvingOrganization = false; });
    return () => { cancelled = true; };
  });

  $effect(() => {
    const slug = organizationSlug;
    const verifying = awaitingMFA || awaitingEnrollment;
    void providerRetry;
    providers = [];
    providerError = "";
    if (!slug || verifying || demo.enabled) { loadingProviders = false; return; }
    let cancelled = false;
    loadingProviders = true;
    authApi.enabledProviders(`?org=${encodeURIComponent(slug)}`).then(response => {
      if (!cancelled) providers = response.providers;
    }).catch(() => {
      if (!cancelled) providerError = "Could not load sign-in options.";
    }).finally(() => { if (!cancelled) loadingProviders = false; });
    return () => { cancelled = true; };
  });

  async function enterOrganization(selected: Organization, accountID: string) {
    openingOrganization = true;
    organization = selected;
    error = "";
    try { await auth.switchAccount(accountID); navigate("/"); }
    catch (err) {
      error = err instanceof ApiError && err.status === 401
        ? "Your session expired. Sign in to continue."
        : "Could not open this organization. Try again.";
      if (!(err instanceof ApiError && err.status === 401)) organization = null;
      void auth.refreshAccounts().catch(() => {});
    } finally { openingOrganization = false; }
  }

  function chooseOrganization(selected: Organization) {
    if (openingOrganization) return;
    error = ""; email = ""; password = "";
    const session = auth.accounts.find(account => account.organization.id === selected.id && account.current)
      ?? auth.accounts.find(account => account.organization.id === selected.id);
    if (session) { void enterOrganization(selected, session.id); return; }
    organization = selected;
    navigate(`/login?add=1&org=${encodeURIComponent(selected.slug)}`);
  }

  function showOrganizations() {
    organization = null; error = ""; password = ""; email = "";
    challengeToken = ""; verificationCode = "";
    enrollmentToken = ""; enrollmentSetup = null;
    navigate("/login?add=1");
  }

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";
    loading = true;

    try {
      const response = await auth.login(email, password, organizationSlug);
      if (response.mfa_required && response.challenge_token) {
        challengeToken = response.challenge_token;
        verificationCode = "";
        return;
      }
      if (response.mfa_enrollment_required && response.enrollment_token) {
        enrollmentToken = response.enrollment_token;
        await loadEnrollmentSetup(response.enrollment_token);
        return;
      }
      navigate("/");
    } catch (err) {
      error = err instanceof Error ? err.message : "Login failed";
    } finally {
      loading = false;
    }
  }

  async function handleMFAVerify(e: Event) {
    e.preventDefault();
    error = "";
    verifyingMFA = true;

    try {
      await auth.completeMFALogin(challengeToken, verificationCode);
      navigate("/");
    } catch (err) {
      error = err instanceof Error ? err.message : "Verification failed";
    } finally {
      verifyingMFA = false;
    }
  }

  function resetMFAChallenge() {
    challengeToken = "";
    verificationCode = "";
    error = "";
  }

  function resetEnrollment() {
    enrollmentToken = "";
    enrollmentSetup = null;
    enrollmentVerificationCode = "";
    enrollmentStage = "verify";
    enrollmentQRFailed = false;
    navigate(`/login?add=1&org=${encodeURIComponent(organizationSlug)}`);
  }

  function startOAuth(provider: string) {
    const query = organizationSlug
      ? `?flow=login&org=${encodeURIComponent(organizationSlug)}`
      : "?flow=login";
    window.location.href = `/api/v1/auth/oauth/${provider}/start${query}`;
  }

  async function loadEnrollmentSetup(token = enrollmentToken) {
    if (!token) return;
    loadingEnrollmentSetup = true;
    enrollmentVerificationCode = "";
    enrollmentStage = "verify";
    enrollmentQRFailed = false;
    try {
      const response = await authApi.beginMFAEnrollmentSetup(token);
      enrollmentSetup = response.setup;
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to start MFA setup";
    } finally {
      loadingEnrollmentSetup = false;
    }
  }

  async function completeEnrollment(e: Event) {
    e.preventDefault();
    if (!enrollmentSetup || !enrollmentToken) return;
    error = "";
    enablingEnrollment = true;
    try {
      const response = await authApi.enableMFA({
        setup_token: enrollmentSetup.setup_token,
        code: enrollmentVerificationCode,
        enrollment_token: enrollmentToken,
      });
      enrollmentRedirect = stripAdminPath(response.redirect_path ?? "/") || "/";
      navigate(`/login?add=1&org=${encodeURIComponent(response.user.organization.slug)}`);
      auth.setUser(response.user);
      enrollmentStage = "backup";
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to enable MFA";
    } finally {
      enablingEnrollment = false;
    }
  }

  function enrollmentQRCodeURL(setupToken: string) {
    return `/api/v1/auth/mfa/setup/qr?setup_token=${encodeURIComponent(setupToken)}&enrollment_token=${encodeURIComponent(enrollmentToken)}`;
  }

  async function copyText(value: string, message: string) {
    try {await navigator.clipboard.writeText(value); toast.success(message);}
    catch {toast.error("Could not copy. Select the text and copy it manually.");}
  }
</script>

<svelte:head>
  <title>{choosingOrganization ? "Choose an organization" : selectedOrganizationName ? `Sign in to ${selectedOrganizationName}` : "Sign in"} · Dhi</title>
</svelte:head>

<div class={`flex items-center justify-center px-4 py-8 ${demo.enabled ? "flex-1" : "min-h-screen"}`}>
  <div class="w-full max-w-md space-y-6">
    {#if adminAddress.shared && organization && !openingOrganization && enrollmentStage !== "backup" && !demo.enabled}
      <button type="button" class="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground" disabled={loading || verifyingMFA || enablingEnrollment} onclick={showOrganizations}>
        <ArrowLeft class="size-4" aria-hidden="true" />Choose another organization
      </button>
    {/if}
    <h1 class="text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">{demo.enabled ? "Dhi demo" : choosingOrganization ? "Choose an organization" : selectedOrganizationName ? `Sign in to ${selectedOrganizationName}` : "Sign in"}</h1>

    {#if openingOrganization || resolvingOrganization}
      <p role="status" class="text-sm text-muted-foreground">{openingOrganization ? "Opening organization…" : "Loading organization…"}</p>
    {:else if choosingOrganization}
      {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
      <OrganizationChooser onselect={chooseOrganization} bind:search={chooserSearch} bind:page={chooserPage} />
    {:else if awaitingEnrollment}
      {#if error}
        <div role="alert" class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {error}
        </div>
      {/if}

      {#if loadingEnrollmentSetup || !enrollmentSetup}
        <div class="rounded-md border px-4 py-10 text-center text-sm text-muted-foreground">
          Preparing MFA setup...
        </div>
      {:else if enrollmentStage === "backup"}
        <div class="space-y-4">
          <div class="rounded-md border px-4 py-4">
            <p class="text-sm font-medium">Backup codes</p>
            <p class="mt-1 text-sm text-muted-foreground">
              Save these now. They will not be shown again.
            </p>
            <div class="mt-4 grid gap-2 sm:grid-cols-2">
              {#each enrollmentSetup.backup_codes as code}
                <div class="rounded-md border bg-muted/30 px-3 py-2 font-mono text-sm">
                  {code}
                </div>
              {/each}
            </div>
          </div>

          <div class="flex gap-2">
            <Button
              type="button"
              variant="outline"
              class="flex-1"
              onclick={() => copyText(enrollmentSetup!.backup_codes.join("\n"), "Backup codes copied")}
            >
              <Copy class="mr-2 size-4" />
              Copy codes
            </Button>
            <Button type="button" class="flex-1" onclick={() => navigate(enrollmentRedirect)}>
              Continue
            </Button>
          </div>
        </div>
      {:else}
        <form onsubmit={completeEnrollment} class="space-y-4">
          <div class="rounded-md border px-4 py-3">
            <p class="text-sm font-medium">Organization policy requires 2FA</p>
            <p class="mt-1 text-sm text-muted-foreground">
              Set up an authenticator app to finish signing in.
            </p>
          </div>

          <div class="flex justify-center">
            <div class="flex size-56 items-center justify-center rounded-md border bg-white p-4">
              {#if enrollmentQRFailed}
                <div class="text-center text-sm text-muted-foreground">
                  Use the manual key below.
                </div>
              {:else}
                <img
                  src={enrollmentQRCodeURL(enrollmentSetup.setup_token)}
                  alt="MFA setup QR code"
                  class="size-48"
                  onerror={() => (enrollmentQRFailed = true)}
                />
              {/if}
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <p class="text-sm font-medium">Manual setup key</p>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => copyText(enrollmentSetup!.secret, "Authenticator secret copied")}
              >
                <Copy class="mr-2 size-4" />
                Copy
              </Button>
            </div>
            <code class="block rounded-md border bg-muted px-3 py-3 font-mono text-sm">
              {enrollmentSetup.secret_display}
            </code>
          </div>

          <div class="space-y-2">
            <label for="enrollment-code" class="text-sm font-medium">
              Verification code
            </label>
            <Input
              id="enrollment-code"
              placeholder="123456"
              bind:value={enrollmentVerificationCode}
              required
              autocomplete="one-time-code"
            />
          </div>

          <Button
            type="submit"
            class="w-full"
            disabled={enablingEnrollment || enrollmentVerificationCode.trim().length === 0}
          >
            {enablingEnrollment ? "Verifying..." : "Enable 2FA"}
          </Button>
        </form>
      {/if}
    {:else if awaitingMFA}
      <form onsubmit={handleMFAVerify} class="space-y-4">
        {#if error}
          <div role="alert" class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {error}
          </div>
        {/if}

        <div class="rounded-md border px-4 py-3">
          <div class="flex items-start gap-3">
            <ShieldCheck class="mt-0.5 size-5 shrink-0 text-primary" />
            <div class="space-y-1">
              <p class="text-sm font-medium">Two-factor verification</p>
              <p class="text-sm text-muted-foreground">
                Enter your authenticator code or a backup code.
              </p>
            </div>
          </div>
        </div>

        <div class="space-y-2">
          <label for="verification-code" class="text-sm font-medium">
            Verification or backup code
          </label>
          <Input
            id="verification-code"
            placeholder="123456 or AAAA-BBBB-CCCC"
            bind:value={verificationCode}
            required
            autocomplete="one-time-code"
          />
        </div>

        <Button
          type="submit"
          class="w-full"
          disabled={verifyingMFA || verificationCode.trim().length === 0}
        >
          {verifyingMFA ? "Verifying..." : "Verify and continue"}
        </Button>
      </form>
    {:else if demo.enabled}
      <div class="space-y-4">
        {#if error}
          <p role="alert" class="text-sm text-destructive">{error}</p>
        {/if}
        <Button class="w-full" onclick={tryDemo} disabled={loading}>
          {loading ? "Opening demo…" : "Try demo"}
        </Button>
      </div>
    {:else}
        <form onsubmit={handleSubmit} class="space-y-4">
          {#if error}
          <div role="alert" class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {error}
          </div>
        {/if}

          <div class="space-y-2">
            <label for="email" class="text-sm font-medium">Email</label>
          <Input
            id="email"
            type="email"
            placeholder="you@example.com"
            bind:value={email}
            required
            autocomplete="username" name="username"
          />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label for="password" class="text-sm font-medium">Password</label>
            <button
              type="button"
              class="text-xs text-muted-foreground hover:text-foreground"
              onclick={() => navigate(`/forgot-password?org=${encodeURIComponent(organizationSlug)}`)}
            >
              Forgot password?
            </button>
          </div>
          <Input
            id="password"
            type="password"
            placeholder={adminAddress.organization ? `Password for ${adminAddress.organization.name}` : "Password for this organization"}
            bind:value={password}
            required
            autocomplete="current-password"
          />
        </div>

          <Button type="submit" class="w-full" disabled={loading || organizationSlug.trim().length === 0}>
            {loading ? "Signing in..." : "Sign in"}
          </Button>
      </form>
    {/if}

    {#if organization && !awaitingMFA && !awaitingEnrollment && !openingOrganization && !resolvingOrganization && providers.length > 0}
      <div class="space-y-3">
        <div class="flex items-center gap-3">
          <Separator class="flex-1" />
          <span class="text-xs text-muted-foreground">or continue with</span>
          <Separator class="flex-1" />
        </div>

        <div class="grid gap-3">
          {#each providers as provider}
            <Button
              variant="outline"
              class="w-full"
              onclick={() => startOAuth(provider.provider)}
            >
              {provider.label}
            </Button>
          {/each}
        </div>
      </div>
    {/if}

    {#if organization && !awaitingMFA && !awaitingEnrollment && !openingOrganization && !resolvingOrganization}
      {#if loadingProviders}<p role="status" class="text-xs text-muted-foreground">Loading sign-in options…</p>{/if}
      {#if providerError}<div class="flex items-center justify-between gap-3 text-sm"><p role="alert" class="text-destructive">{providerError}</p><Button variant="outline" size="sm" onclick={() => providerRetry++}>Try again</Button></div>{/if}
    {/if}

    {#if awaitingMFA}
      <div class="text-center">
        <button
          type="button"
          class="text-sm text-muted-foreground hover:text-foreground"
          onclick={resetMFAChallenge}
        >
          Back to sign in
        </button>
      </div>
    {/if}

    {#if awaitingEnrollment}
      <div class="text-center">
        <button
          type="button"
          class="text-sm text-muted-foreground hover:text-foreground"
          onclick={resetEnrollment}
        >
          Start over
        </button>
      </div>
    {/if}
  </div>
</div>
