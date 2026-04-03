<script lang="ts">
  import { authApi } from "$lib/api/auth";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";

  let email = $state("");
  let loading = $state(false);
  let sent = $state(false);
  let error = $state("");

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";
    loading = true;
    try {
      await authApi.forgotPassword(email);
      sent = true;
    } catch (err) {
      error = err instanceof Error ? err.message : "Request failed";
    } finally {
      loading = false;
    }
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-sm space-y-6">
    <div class="space-y-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Reset password</h1>
      <p class="text-sm text-muted-foreground">
        {#if sent}
          Check your email for a reset link.
        {:else}
          Enter your email and we'll send you a reset link.
        {/if}
      </p>
    </div>

    {#if !sent}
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

        <Button type="submit" class="w-full" disabled={loading}>
          {loading ? "Sending..." : "Send reset link"}
        </Button>
      </form>
    {/if}

    <div class="text-center">
      <button
        type="button"
        class="text-sm text-muted-foreground hover:text-foreground"
        onclick={() => navigate("/login")}
      >
        Back to sign in
      </button>
    </div>
  </div>
</div>
