<script lang="ts">
  import { untrack } from "svelte";
  import { authApi, type Organization } from "$lib/api/auth";
  import { adminAddress, navigate } from "$lib/router";
  import OrganizationChooser from "$lib/components/OrganizationChooser.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { ArrowLeft } from "@lucide/svelte";

  let organization = $state<Organization | null>(adminAddress.organization ?? null);
  let email = $state("");
  let locationSearch = $state(window.location.search);
  let resolving = $state(false);
  let loading = $state(false);
  let sent = $state(false);
  let debugURL = $state("");
  let error = $state("");
  let chooserSearch = $state("");
  let chooserPage = $state(1);

  $effect(() => {
    const onNavigation = () => { locationSearch = window.location.search; };
    window.addEventListener("popstate", onNavigation);
    return () => window.removeEventListener("popstate", onNavigation);
  });
  $effect(() => {
    if (!adminAddress.shared) return;
    const slug = new URLSearchParams(locationSearch).get("org");
    if (!slug) {organization = null; resolving = false; return;}
    if (slug === untrack(() => organization?.slug)) return;
    let cancelled = false;
    organization = null;
    resolving = true;
    authApi.loginOrganization(slug).then(response => {
      if (!cancelled) organization = response.organization;
    }).catch(() => {if (!cancelled) error = "Could not find this organization. Choose one below.";})
      .finally(() => {if (!cancelled) resolving = false;});
    return () => {cancelled = true;};
  });

  function choose(selected: Organization) {
    organization = selected; error = ""; email = "";
    navigate(`/forgot-password?org=${encodeURIComponent(selected.slug)}`);
  }
  function showOrganizations() {
    organization = null; error = ""; email = "";
    navigate("/forgot-password");
  }
  async function handleSubmit(event: Event) {
    event.preventDefault();
    if (!organization || loading) return;
    loading = true; error = "";
    try {
      const response = await authApi.forgotPassword(email, organization.slug);
      debugURL = response.debug_url ?? "";
      sent = true;
    } catch (err) {error = err instanceof Error ? err.message : "Could not send reset link.";}
    finally {loading = false;}
  }
</script>

<div class="flex min-h-screen items-center justify-center px-4 py-8">
  <div class="w-full max-w-md space-y-6">
    {#if organization && adminAddress.shared && !sent}
      <button type="button" class="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground" disabled={loading} onclick={showOrganizations}><ArrowLeft class="size-4" aria-hidden="true" />Choose another organization</button>
    {/if}
    <h1 class="text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">Reset password{organization ? ` for ${organization.name}` : ""}</h1>
    {#if resolving}<p role="status" class="text-sm text-muted-foreground">Loading organization…</p>
    {:else if sent}
      <p role="status" class="text-sm text-muted-foreground">If an account exists for this email in {organization?.name}, you’ll receive a reset link.</p>
      {#if debugURL}<a class="block break-all text-sm underline" href={debugURL}>Open reset link (development)</a>{/if}
    {:else if !organization && adminAddress.shared}
      {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
      <h2 class="text-sm font-medium">Choose an organization</h2>
      <OrganizationChooser onselect={choose} bind:search={chooserSearch} bind:page={chooserPage} />
    {:else}
      <form onsubmit={handleSubmit} class="space-y-4">
        {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
        <div class="space-y-2"><label for="reset-email" class="text-sm font-medium">Email</label><Input id="reset-email" type="email" bind:value={email} required autocomplete="email" /></div>
        <Button type="submit" class="w-full" disabled={loading || !organization}>{loading ? "Sending…" : "Send reset link"}</Button>
      </form>
    {/if}
    <button type="button" class="text-sm text-muted-foreground hover:text-foreground" onclick={() => navigate(organization ? `/login?add=1&org=${encodeURIComponent(organization.slug)}` : "/login?add=1")}>Back to sign in</button>
  </div>
</div>
