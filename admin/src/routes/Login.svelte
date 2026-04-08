<script lang="ts">
  import { authApi, type OAuthProviderConfig, type Organization } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import { Copy, ShieldCheck } from "@lucide/svelte";
  import { toast } from "$lib/stores/toast.svelte";

  let email = $state("");
  let password = $state("");
  let organizations = $state<Organization[]>([]);
  let organizationSlug = $state("");
  let loading = $state(false);
  let error = $state("");
  let challengeToken = $state("");
  let verificationCode = $state("");
  let verifyingMFA = $state(false);
  let providers = $state<OAuthProviderConfig[]>([]);
  let loadingProviders = $state(false);
  let organizationsLoaded = $state(false);
  let loadedProvidersForOrg = $state<string | null>(null);
  let enrollmentToken = $state("");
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

  $effect(() => {
    const params = new URLSearchParams(window.location.search);
    const nextError = params.get("error");
    if (nextError) {
      error = nextError;
    }
    const nextChallengeToken = params.get("challenge_token");
    if (nextChallengeToken && nextChallengeToken !== challengeToken) {
      challengeToken = nextChallengeToken;
      verificationCode = "";
    }
    const nextEnrollmentToken = params.get("enroll_token");
    if (nextEnrollmentToken && nextEnrollmentToken !== enrollmentToken) {
      enrollmentToken = nextEnrollmentToken;
      error = "";
      void loadEnrollmentSetup(nextEnrollmentToken);
    }
    const nextOrganizationSlug = params.get("org");
    if (nextOrganizationSlug && nextOrganizationSlug !== organizationSlug) {
      organizationSlug = nextOrganizationSlug;
    }
  });

  $effect(() => {
    if (!organizationsLoaded) {
      void loadOrganizations();
    }
  });

  $effect(() => {
    if (loadingProviders) return;
    if (awaitingMFA || awaitingEnrollment) return;
    if (!organizationsLoaded) return;
    if (!organizationSlug) {
      providers = [];
      loadedProvidersForOrg = null;
      return;
    }
    if (loadedProvidersForOrg === organizationSlug) return;
    void loadProviders(organizationSlug);
  });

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
    const url = new URL(window.location.href);
    url.searchParams.delete("enroll_token");
    window.history.replaceState({}, "", url.pathname + url.search);
  }

  async function loadProviders(slug: string) {
    loadingProviders = true;
    try {
      const response = await authApi.enabledProviders(`?org=${encodeURIComponent(slug)}`);
      providers = response.providers;
      loadedProvidersForOrg = slug;
    } catch {
      providers = [];
      loadedProvidersForOrg = null;
    } finally {
      loadingProviders = false;
    }
  }

  async function loadOrganizations() {
    try {
      const response = await authApi.organizations();
      organizations = response.organizations;
      if (!organizationSlug && organizations.length === 1) {
        organizationSlug = organizations[0].slug;
      }
    } catch {
      organizations = [];
    } finally {
      organizationsLoaded = true;
    }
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
      auth.setUser(response.user);
      enrollmentStage = "backup";
      if (response.redirect_path) {
        navigate(response.redirect_path.replace(/^\/admin/, "") || "/");
      }
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to enable MFA";
    } finally {
      enablingEnrollment = false;
    }
  }

  function enrollmentQRCodeURL(setupToken: string) {
    return `/api/v1/auth/mfa/setup/qr?setup_token=${encodeURIComponent(setupToken)}&enrollment_token=${encodeURIComponent(enrollmentToken)}`;
  }

  function copyText(value: string, message: string) {
    navigator.clipboard.writeText(value);
    toast.success(message);
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-sm space-y-6">
    <div class="space-y-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Sign in</h1>
      <p class="text-sm text-muted-foreground">
        {#if awaitingEnrollment}
          Two-factor authentication is required before you can continue.
        {:else if awaitingMFA}
          Complete two-factor verification to continue.
        {:else}
          Enter your credentials to continue.
        {/if}
      </p>
    </div>

    {#if awaitingEnrollment}
      {#if error}
        <div class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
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
            <Button type="button" class="flex-1" onclick={() => navigate("/")}>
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
          <div class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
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
    {:else}
        <form onsubmit={handleSubmit} class="space-y-4">
          {#if error}
          <div class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {error}
          </div>
        {/if}

        <div class="space-y-2">
          <label for="organization" class="text-sm font-medium">Organization</label>
          {#if organizations.length > 0}
            <Input
              id="organization"
              bind:value={organizationSlug}
              list="organization-slugs"
              placeholder="organization-slug"
              required
              autocomplete="organization"
              autocapitalize="none"
              spellcheck={false}
            />
            <datalist id="organization-slugs">
              {#each organizations as organization}
                <option value={organization.slug}>{organization.name}</option>
              {/each}
            </datalist>
            {#if organizations.find((organization) => organization.slug === organizationSlug)?.name}
              <p class="text-xs text-muted-foreground">
                {organizations.find((organization) => organization.slug === organizationSlug)?.name}
              </p>
            {/if}
          {:else}
            <Input
              id="organization"
              bind:value={organizationSlug}
              placeholder="organization-slug"
              required
              autocomplete="organization"
              autocapitalize="none"
              spellcheck={false}
            />
            <p class="text-xs text-muted-foreground">
              Enter the organization slug from your admin URL.
            </p>
          {/if}
        </div>

          <div class="space-y-2">
            <label for="email" class="text-sm font-medium">Email</label>
          <Input
            id="email"
            type="email"
            placeholder="you@example.com"
            bind:value={email}
            required
            autocomplete="email"
          />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label for="password" class="text-sm font-medium">Password</label>
            <button
              type="button"
              class="text-xs text-muted-foreground hover:text-foreground"
              onclick={() => navigate("/forgot-password")}
            >
              Forgot password?
            </button>
          </div>
          <Input
            id="password"
            type="password"
            placeholder="Enter your password"
            bind:value={password}
            required
            autocomplete="current-password"
          />
        </div>

          <Button type="submit" class="w-full" disabled={loading || organizationSlug.length === 0}>
            {loading ? "Signing in..." : "Sign in"}
          </Button>
      </form>
    {/if}

    {#if !awaitingMFA && providers.length > 0}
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
