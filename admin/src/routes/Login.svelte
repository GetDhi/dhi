<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import { ShieldCheck, Loader2 } from "@lucide/svelte";

  let email = $state("");
  let password = $state("");
  let loading = $state(false);
  let error = $state("");

  // 2FA state
  let needs2FA = $state(false);
  let totpCode = $state("");
  let verifying2FA = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";
    loading = true;
    try {
      const result = await auth.login(email, password);
      // Prototype: simulate 2FA requirement — if the response indicates 2FA is needed
      if (result?.requires_2fa) {
        needs2FA = true;
        loading = false;
        return;
      }
      toast.success("Welcome back!");
      navigate("/");
    } catch (err) {
      // Prototype: simulate 2FA trigger for demo (when server returns 2fa_required)
      const msg = err instanceof Error ? err.message : "Login failed";
      if (msg.includes("2fa_required")) {
        needs2FA = true;
        loading = false;
        return;
      }
      error = msg;
    } finally {
      loading = false;
    }
  }

  async function handle2FASubmit(e: Event) {
    e.preventDefault();
    if (totpCode.length !== 6) {
      error = "Please enter a 6-digit code";
      return;
    }
    error = "";
    verifying2FA = true;
    try {
      // Prototype: simulate 2FA verification
      await new Promise((r) => setTimeout(r, 800));
      toast.success("Welcome back!");
      navigate("/");
    } catch (err) {
      error = err instanceof Error ? err.message : "Invalid code";
    } finally {
      verifying2FA = false;
    }
  }

  function cancel2FA() {
    needs2FA = false;
    totpCode = "";
    error = "";
    password = "";
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-sm space-y-6">
    <div class="space-y-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Sign in</h1>
      <p class="text-sm text-muted-foreground">
        Enter your credentials to continue
      </p>
    </div>

    {#if needs2FA}
      <!-- 2FA Verification Step -->
      <form onsubmit={handle2FASubmit} class="space-y-4">
        <div class="flex flex-col items-center gap-2 rounded-lg border bg-muted/30 p-4">
          <ShieldCheck class="size-8 text-primary" />
          <p class="text-sm font-medium">Two-factor authentication</p>
          <p class="text-center text-xs text-muted-foreground">
            Enter the 6-digit code from your authenticator app
          </p>
        </div>

        {#if error}
          <div class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {error}
          </div>
        {/if}

        <div class="space-y-2">
          <label for="totp-code" class="text-sm font-medium">Verification code</label>
          <Input
            id="totp-code"
            type="text"
            inputmode="numeric"
            pattern="[0-9]*"
            maxlength={6}
            placeholder="000000"
            bind:value={totpCode}
            class="text-center font-mono text-lg tracking-[0.5em]"
            autofocus
            required
            autocomplete="one-time-code"
          />
        </div>

        <Button type="submit" class="w-full" disabled={verifying2FA || totpCode.length !== 6}>
          {#if verifying2FA}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Verifying...
          {:else}
            Verify
          {/if}
        </Button>

        <button
          type="button"
          class="w-full text-center text-xs text-muted-foreground hover:text-foreground"
          onclick={cancel2FA}
        >
          Use a different account
        </button>
      </form>
    {:else}
      <!-- Normal Login Form -->
      <form onsubmit={handleSubmit} class="space-y-4">
        {#if error}
          <div
            class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive"
          >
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

        <Button type="submit" class="w-full" disabled={loading}>
          {loading ? "Signing in..." : "Sign in"}
        </Button>
      </form>
    {/if}

    <!-- Social login buttons (shown when OAuth providers are configured, hidden during 2FA) -->
    {#if !needs2FA}
    <div class="space-y-3">
      <div class="relative">
        <div class="absolute inset-0 flex items-center">
          <span class="w-full border-t"></span>
        </div>
        <div class="relative flex justify-center text-xs uppercase">
          <span class="bg-background px-2 text-muted-foreground">Or continue with</span>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <Button
          variant="outline"
          class="w-full"
          onclick={() => toast.info("Google OAuth not yet configured")}
        >
          <svg class="mr-2 size-4" viewBox="0 0 24 24">
            <path fill="currentColor" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z"/>
            <path fill="currentColor" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
            <path fill="currentColor" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
            <path fill="currentColor" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
          </svg>
          Google
        </Button>
        <Button
          variant="outline"
          class="w-full"
          onclick={() => toast.info("GitHub OAuth not yet configured")}
        >
          <svg class="mr-2 size-4" viewBox="0 0 24 24" fill="currentColor">
            <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
          </svg>
          GitHub
        </Button>
      </div>
    </div>
    {/if}
  </div>
</div>
