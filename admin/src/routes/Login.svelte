<script lang="ts">
  import { authApi, type OAuthProviderConfig } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import { ShieldCheck } from "@lucide/svelte";

  let email = $state("");
  let password = $state("");
  let loading = $state(false);
  let error = $state("");
  let challengeToken = $state("");
  let verificationCode = $state("");
  let verifyingMFA = $state(false);
  let awaitingMFA = $derived(challengeToken.length > 0);
  let providers = $state<OAuthProviderConfig[]>([]);
  let loadingProviders = $state(false);

  $effect(() => {
    const params = new URLSearchParams(window.location.search);
    const nextError = params.get("error");
    if (nextError) {
      error = nextError;
    }
  });

  $effect(() => {
    if (providers.length > 0 || loadingProviders) return;
    void loadProviders();
  });

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";
    loading = true;
    try {
      const response = await auth.login(email, password);
      if (response.mfa_required && response.challenge_token) {
        challengeToken = response.challenge_token;
        verificationCode = "";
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

  async function loadProviders() {
    loadingProviders = true;
    try {
      const response = await authApi.enabledProviders();
      providers = response.providers;
    } catch {
      providers = [];
    } finally {
      loadingProviders = false;
    }
  }

  function startOAuth(provider: string) {
    window.location.href = `/api/v1/auth/oauth/${provider}/start?flow=login`;
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="flex w-full max-w-sm flex-col gap-6">
    <div class="flex flex-col gap-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Sign in</h1>
      <p class="text-sm text-muted-foreground">
        Enter your credentials to continue
      </p>
    </div>

    {#if awaitingMFA}
      <form onsubmit={handleMFAVerify} class="flex flex-col gap-4">
        {#if error}
          <div
            class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </div>
        {/if}

        <div class="rounded-lg border bg-muted/20 p-4 text-sm text-muted-foreground">
          <div class="flex items-start gap-3">
            <ShieldCheck class="mt-0.5 size-5 shrink-0 text-primary" />
            <div class="flex flex-col gap-1">
              <p class="font-medium text-foreground">Two-factor authentication required</p>
              <p>
                Enter the 6-digit authenticator code or one of your backup codes to
                complete sign-in.
              </p>
            </div>
          </div>
        </div>

        <div class="flex flex-col gap-2">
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

        <Button type="submit" class="w-full" disabled={verifyingMFA || verificationCode.trim().length === 0}>
          {verifyingMFA ? "Verifying..." : "Verify and continue"}
        </Button>

        <button
          type="button"
          class="text-xs text-muted-foreground hover:text-foreground"
          onclick={resetMFAChallenge}
        >
          Use a different account
        </button>
      </form>
    {:else}
      <form onsubmit={handleSubmit} class="flex flex-col gap-4">
        {#if error}
          <div
            class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </div>
        {/if}

        <div class="flex flex-col gap-2">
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

        <div class="flex flex-col gap-2">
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

        <Button type="submit" class="w-full" disabled={loading}>
          {loading ? "Signing in..." : "Sign in"}
        </Button>
      </form>

      {#if providers.length > 0}
        <div class="flex flex-col gap-3">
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
    {/if}

    <div class="rounded-lg border border-dashed bg-muted/20 p-4 text-sm text-muted-foreground">
      <div class="flex items-start gap-3">
        <ShieldCheck class="mt-0.5 size-5 shrink-0 text-primary" />
        <div class="flex flex-col gap-1">
          <p class="font-medium text-foreground">Advanced auth is now rolling out</p>
          <p>
            Password login, MFA challenge verification, and enabled OAuth provider
            entry points are live now.
          </p>
        </div>
      </div>
    </div>
  </div>
</div>
