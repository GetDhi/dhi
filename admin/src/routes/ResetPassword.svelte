<script lang="ts">
  import { authApi } from "$lib/api/auth";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";

  let { token = "" }: { token: string } = $props();

  let password = $state("");
  let confirmPassword = $state("");
  let loading = $state(false);
  let error = $state("");

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";

    if (password !== confirmPassword) {
      error = "Passwords do not match";
      return;
    }
    if (password.length < 8) {
      error = "Password must be at least 8 characters";
      return;
    }

    loading = true;
    try {
      await authApi.resetPassword({ token, password });
      toast.success("Password reset successfully");
      navigate("/login");
    } catch (err) {
      error = err instanceof Error ? err.message : "Reset failed";
    } finally {
      loading = false;
    }
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-sm space-y-6">
    <div class="space-y-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Set new password</h1>
      <p class="text-sm text-muted-foreground">
        Choose a new password for your account.
      </p>
    </div>

    <form onsubmit={handleSubmit} class="space-y-4">
      {#if error}
        <div
          class="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive"
        >
          {error}
        </div>
      {/if}

      <div class="space-y-2">
        <label for="password" class="text-sm font-medium">New password</label>
        <Input
          id="password"
          type="password"
          placeholder="At least 8 characters"
          bind:value={password}
          required
          minlength={8}
          autocomplete="new-password"
        />
      </div>

      <div class="space-y-2">
        <label for="confirm" class="text-sm font-medium"
          >Confirm password</label
        >
        <Input
          id="confirm"
          type="password"
          placeholder="Confirm your password"
          bind:value={confirmPassword}
          required
          minlength={8}
          autocomplete="new-password"
        />
      </div>

      <Button type="submit" class="w-full" disabled={loading}>
        {loading ? "Resetting..." : "Reset password"}
      </Button>
    </form>
  </div>
</div>
