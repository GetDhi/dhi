<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";

  let name = $state("");
  let organizationName = $state("");
  let email = $state("");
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
      await auth.setup(name, email, password, organizationName);
      toast.success("Account created! Welcome to Dhi.");
      navigate("/");
    } catch (err) {
      error = err instanceof Error ? err.message : "Setup failed";
    } finally {
      loading = false;
    }
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-sm space-y-6">
    <div class="space-y-2 text-center">
      <h1 class="text-2xl font-semibold tracking-tight">Welcome to Dhi</h1>
      <p class="text-sm text-muted-foreground">
        Create your admin account to get started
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
        <label for="name" class="text-sm font-medium">Name</label>
        <Input
          id="name"
          type="text"
          placeholder="Your name"
          bind:value={name}
          required
          autocomplete="name"
        />
      </div>

      <div class="space-y-2">
        <label for="organization" class="text-sm font-medium">Organization</label>
        <Input
          id="organization"
          type="text"
          placeholder="My Organization"
          bind:value={organizationName}
          required
          autocomplete="organization"
        />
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
        <label for="password" class="text-sm font-medium">Password</label>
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
        {loading ? "Creating account..." : "Create account"}
      </Button>
    </form>
  </div>
</div>
