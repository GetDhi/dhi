<script lang="ts">
  import { authApi } from "$lib/api/auth";
  import { adminAddress, navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";

  let email = $state("");
  let organizations = $state<{ id: string; name: string; slug: string }[]>([]);
  let organizationSlug = $state(adminAddress.organization?.slug ?? new URLSearchParams(window.location.search).get("org") ?? "");
  let loading = $state(false);
  let sent = $state(false);
  let debugURL = $state("");
  let error = $state("");
  let organizationsLoaded = $state(false);
  let organizationsLoading = $state(false);

  $effect(() => {
    if (!organizationsLoaded && !organizationsLoading) {
      void loadOrganizations();
    }
  });

  async function loadOrganizations() {
    organizationsLoading = true;
    try {
      const response = await authApi.organizations();
      organizations = response.organizations;
      if (!organizationSlug && organizations.length === 1) {
        organizationSlug = organizations[0].slug;
      }
    } catch {
      organizations = [];
    } finally {
      organizationsLoading = false;
      organizationsLoaded = true;
    }
  }

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = "";
    loading = true;
    try {
      const response = await authApi.forgotPassword(email, organizationSlug);
      debugURL = response.debug_url ?? "";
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
      <h1 class="text-2xl font-semibold tracking-tight">Reset password{adminAddress.organization ? ` for ${adminAddress.organization.name}` : ""}</h1>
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

        {#if adminAddress.shared}<div class="space-y-2">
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

        <Button type="submit" class="w-full" disabled={loading || organizationSlug.length === 0}>
          {loading ? "Sending..." : "Send reset link"}
        </Button>
      </form>
    {/if}

    {#if debugURL}<a class="block break-all text-sm underline" href={debugURL}>Open reset link (development)</a>{/if}
    <div class="text-center">
      <button
        type="button"
        class="text-sm text-muted-foreground hover:text-foreground"
        onclick={() => navigate(`/login?add=1&org=${encodeURIComponent(organizationSlug)}`)}
      >
        Back to sign in
      </button>
    </div>
  </div>
</div>
