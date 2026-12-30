<script lang="ts">
  import { authApi, type Organization, type OrganizationDirectory } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { Input } from "$lib/components/ui/input";
  import { Button } from "$lib/components/ui/button";
  import { Search, Loader2, ChevronLeft, ChevronRight } from "@lucide/svelte";

  let { onselect, search = $bindable(""), page = $bindable(1) }: {
    onselect: (organization: Organization) => void;
    search?: string;
    page?: number;
  } = $props();
  let result = $state<OrganizationDirectory | null>(null);
  let loading = $state(true);
  let error = $state("");
  let retry = $state(0);

  $effect(() => {
    const query = search.trim();
    const requestedPage = page;
    void retry;
    let cancelled = false;
    loading = true;
    error = "";
    const timer = setTimeout(async () => {
      try {
        const response = await authApi.searchOrganizations(query, requestedPage);
        if (cancelled) return;
        result = response;
        auth.setAccounts(response.accounts);
      } catch {
        if (!cancelled) error = "Could not load organizations.";
      } finally {
        if (!cancelled) loading = false;
      }
    }, query ? 200 : 0);
    return () => { cancelled = true; clearTimeout(timer); };
  });

  function status(organization: Organization): string {
    const sessions = result?.accounts.filter(account => account.organization.id === organization.id) ?? [];
    if (sessions.some(account => account.current)) return "Current";
    return sessions.length ? "Signed in" : "";
  }
</script>

<section class="space-y-3" aria-label="Organizations">
  <div class="relative">
    <label for="organization-search" class="sr-only">Search organizations</label>
    <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
    <Input id="organization-search" type="search" class="pl-9" bind:value={search} oninput={() => { page = 1; }} placeholder="Search organizations…" autocomplete="off" />
  </div>
  <div class="min-h-48" aria-busy={loading}>
    {#if result?.organizations.length}
      <ul class="divide-y overflow-hidden rounded-lg border">
        {#each result.organizations as organization (organization.id)}
          {@const label = status(organization)}
          <li>
            <button type="button" class="flex min-h-14 w-full items-center justify-between gap-4 px-4 py-3 text-left text-sm transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring disabled:opacity-60" disabled={loading || !!error} onclick={() => onselect(organization)}>
              <span class="min-w-0 font-medium [overflow-wrap:anywhere]">{organization.name}</span>
              {#if label}<span class="shrink-0 text-xs text-muted-foreground">{label}</span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    {:else if !loading && !error}
      <p class="py-8 text-center text-sm text-muted-foreground">{search.trim() ? "No organizations found." : "No organizations available."}</p>
    {/if}
    {#if error}
      <div class="flex items-center justify-between gap-3 py-4 text-sm">
        <p role="alert" class="text-destructive">{error}</p>
        <Button variant="outline" size="sm" onclick={() => retry++}>Try again</Button>
      </div>
    {/if}
  </div>
  <div class="flex min-h-8 flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
    <span role="status" aria-live="polite">
      {#if loading}<span class="inline-flex items-center gap-2"><Loader2 class="size-3 animate-spin" aria-hidden="true" />Loading organizations…</span>
      {:else if result && result.total > 0}{(result.page - 1) * result.page_size + 1}–{Math.min(result.page * result.page_size, result.total)} of {result.total}{/if}
    </span>
    {#if result && result.total > result.page_size}
      <nav class="flex items-center gap-1" aria-label="Organization pages">
        <Button variant="ghost" size="icon" class="size-8 pointer-coarse:size-11" aria-label="Previous page" disabled={loading || !!error || result.page <= 1} onclick={() => { page = result!.page - 1; }}><ChevronLeft class="size-4" /></Button>
        <Button variant="ghost" size="icon" class="size-8 pointer-coarse:size-11" aria-label="Next page" disabled={loading || !!error || result.page * result.page_size >= result.total} onclick={() => { page = result!.page + 1; }}><ChevronRight class="size-4" /></Button>
      </nav>
    {/if}
  </div>
</section>
