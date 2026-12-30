<script lang="ts">
  import { authApi } from "$lib/api/auth";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  let { token }: {token: string} = $props();
  let details = $state<Awaited<ReturnType<typeof authApi.invitation>> | null>(null);
  let loading = $state(true);
  let busy = $state(false);
  let error = $state("");
  let password = $state("");
  let confirm = $state("");
  let accepted = $state(false);
  $effect(() => {
    const current = token; let cancelled = false;
    loading = true;
    authApi.invitation(current).then(value => {if (!cancelled) details = value;}).catch(err => {if (!cancelled) error = err.message;}).finally(() => {if (!cancelled) loading = false;});
    return () => {cancelled = true;};
  });
  async function accept(event: Event) {
    event.preventDefault(); error = "";
    if (password !== confirm) {error = "Passwords do not match."; return;}
    busy = true;
    try {await authApi.acceptInvitation(token, password); accepted = true; password = ""; confirm = "";}
    catch (err) {error = err instanceof Error ? err.message : "Could not accept invitation.";}
    finally {busy = false;}
  }
</script>
<div class="flex min-h-screen items-center justify-center px-4 py-8">
  <div class="w-full max-w-sm space-y-5">
    <h1 class="text-2xl font-semibold">{accepted ? "Account ready" : details ? `Join ${details.organization.name}` : "Accept invitation"}</h1>
    {#if loading}<p role="status">Loading invitation…</p>
    {:else if accepted}
      <p class="text-sm text-muted-foreground">Your account for {details?.organization.name} is ready. Sign in to continue.</p>
      <Button onclick={() => navigate(`/login?add=1&org=${encodeURIComponent(details?.organization.slug ?? "")}`)}>Sign in</Button>
    {:else if details}
      <form onsubmit={accept} class="space-y-4">
        <div class="space-y-2"><label for="invite-email">Email</label><Input id="invite-email" type="email" value={details.email} readonly autocomplete="username" /></div>
        <div class="space-y-2"><label for="invite-password">Password for {details.organization.name}</label><Input id="invite-password" type="password" bind:value={password} autocomplete="new-password" required minlength={details.policy.password_min_length} />
          <p class="text-xs text-muted-foreground">At least {details.policy.password_min_length} characters{details.policy.require_uppercase ? ", an uppercase letter" : ""}{details.policy.require_numbers ? ", a number" : ""}{details.policy.require_special ? ", a special character" : ""}.</p>
        </div>
        <div class="space-y-2"><label for="invite-confirm">Confirm password</label><Input id="invite-confirm" type="password" bind:value={confirm} autocomplete="new-password" required /></div>
        {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
        <Button type="submit" disabled={busy}>{busy ? "Creating account…" : "Accept invitation"}</Button>
      </form>
    {:else}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
  </div>
</div>
