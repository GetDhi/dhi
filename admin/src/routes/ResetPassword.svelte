<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { authApi } from "$lib/api/auth";
  import { adminAddress, navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";

  let { token = "" }: { token: string } = $props();

  let details = $state<Awaited<ReturnType<typeof authApi.passwordResetDetails>> | null>(null);
  let detailsLoading = $state(true);
  $effect(() => {
    const current = token; let cancelled = false; detailsLoading = true;
    authApi.passwordResetDetails(current).then(value => {if (!cancelled) details = value;}).catch(err => {if (!cancelled) error = err.message;}).finally(() => {if (!cancelled) detailsLoading = false;});
    return () => {cancelled = true;};
  });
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
    if (password.length < (details?.policy.password_min_length ?? 10)) {
      error = `Password must be at least ${details?.policy.password_min_length ?? 10} characters`;
      return;
    }

    loading = true;
    try {
      await authApi.resetPassword({ token, password });
      await auth.initialize();
      toast.success("Password reset successfully");
      navigate(`/login?add=1&org=${encodeURIComponent(details?.organization.slug ?? adminAddress.organization?.slug ?? new URLSearchParams(window.location.search).get("org") ?? "")}`);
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
      <h1 class="text-2xl font-semibold tracking-tight">Set new password{details ? ` for ${details.organization.name}` : ""}</h1>
      <p class="text-sm text-muted-foreground">
        {details?.email ?? "Choose a new password for your account."}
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
          placeholder={`At least ${details?.policy.password_min_length ?? 10} characters`}
          bind:value={password}
          required
          minlength={details?.policy.password_min_length ?? 10}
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
          minlength={details?.policy.password_min_length ?? 10}
          autocomplete="new-password"
        />
      </div>

      <Button type="submit" class="w-full" disabled={loading || detailsLoading || !details}>
        {loading ? "Resetting..." : "Reset password"}
      </Button>
    </form>
  </div>
</div>
