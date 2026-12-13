<script lang="ts">
  import { authApi, type Organization } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { ArrowRightLeft, Check } from "@lucide/svelte";

  let organizations = $state<Organization[]>([]);
  let loading = $state(false);
  let error = $state(false);
  let switching = $state(false);
  let request = 0;

  async function loadOrganizations() {
    const currentRequest = ++request;
    loading = true;
    error = false;
    organizations = [];
    try {
      const response = await authApi.organizations();
      if (currentRequest === request) organizations = response.organizations ?? [];
    } catch {
      if (currentRequest === request) error = true;
    } finally {
      if (currentRequest === request) loading = false;
    }
  }

  async function switchOrganization(slug: string) {
    if (switching || slug === auth.user?.organization?.slug) return;
    switching = true;
    try {
      await auth.logout();
    } catch {
      toast.error("Sign-out failed. Sign in to continue.");
    } finally {
      app.reset();
      navigate(`/login?org=${encodeURIComponent(slug)}`);
      switching = false;
    }
  }
</script>

<DropdownMenu.Sub onOpenChange={(open) => { if (open) void loadOrganizations(); }}>
  <DropdownMenu.SubTrigger>
    <ArrowRightLeft class="size-4" />
    <span>Switch organization</span>
  </DropdownMenu.SubTrigger>
  <DropdownMenu.SubContent class="w-56 max-w-[calc(100vw-1rem)] max-h-80 overflow-y-auto">
    {#if loading}
      <DropdownMenu.Item disabled>Loading organizations…</DropdownMenu.Item>
    {:else if error}
      <DropdownMenu.Label role="alert" class="font-normal text-destructive">
        Could not load organizations.
      </DropdownMenu.Label>
      <DropdownMenu.Item closeOnSelect={false} onSelect={() => void loadOrganizations()}>
        Try again
      </DropdownMenu.Item>
    {:else if organizations.length === 0}
      <DropdownMenu.Item disabled>No organizations available</DropdownMenu.Item>
    {:else}
      <DropdownMenu.Label class="font-normal">Sign in to switch organizations</DropdownMenu.Label>
      {#each organizations as organization (organization.id)}
        <DropdownMenu.Item
          onSelect={() => void switchOrganization(organization.slug)}
          disabled={switching || organization.slug === auth.user?.organization?.slug}
        >
          <div class="flex min-w-0 flex-1 flex-col">
            <span class="truncate">{organization.name}</span>
            <span class="truncate text-xs text-muted-foreground">{organization.slug}</span>
          </div>
          {#if organization.slug === auth.user?.organization?.slug}
            <Check class="size-4" aria-label="Current organization" />
          {/if}
        </DropdownMenu.Item>
      {/each}
    {/if}
  </DropdownMenu.SubContent>
</DropdownMenu.Sub>
