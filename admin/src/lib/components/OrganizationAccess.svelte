<script lang="ts">
  import { authApi, type AdminAddressSettings, type PendingInvitation } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { adminAddress } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { toast } from "$lib/stores/toast.svelte";
  let address = $state<AdminAddressSettings | null>(null);
  let url = $state("");
  let invitations = $state<PendingInvitation[]>([]);
  let links = $state<Record<string, string>>({});
  let loading = $state(true);
  let busy = $state("");
  let error = $state("");
  let invitationError = $state("");
  let invitationErrorID = $state("");
  $effect(() => {
    const id = auth.user?.organization.id;
    let cancelled = false;
    address = null; invitations = []; links = {}; loading = true; error = ""; invitationError = ""; invitationErrorID = "";
    if (id) Promise.all([authApi.adminAddress(), authApi.invitations()]).then(([a,i]) => {
      if (cancelled) return;
      address = a; url = a.pending_url || a.url; invitations = i.invitations;
    }).catch(err => {if (!cancelled) error = err.message;}).finally(() => {if (!cancelled) loading = false;});
    return () => {cancelled = true;};
  });
  async function changeAddress(mode: "save" | "verify" | "remove" | "cancel") {
    busy = mode; error = "";
    try {
      address = mode === "save" ? await authApi.saveAdminAddress(url) : mode === "verify" ? await authApi.verifyAdminAddress() : mode === "cancel" ? await authApi.cancelPendingAdminAddress() : await authApi.clearAdminAddress();
      url = address.pending_url || address.url;
      toast.success(mode === "save" ? "Address saved. Add the DNS record to activate it." : mode === "verify" ? "CMS address activated" : mode === "cancel" ? "Pending address cancelled" : "CMS address removed");
    } catch (err) {error = err instanceof Error ? err.message : "Could not update address.";}
    finally {busy = "";}
  }
  async function invite(id: string) {
    busy = id; invitationError = ""; invitationErrorID = id;
    try {
      const result = await authApi.sendInvitation(id); links[id] = result.link;
      invitations = (await authApi.invitations()).invitations;
      if (result.error) invitationError = result.error;
      else toast.success(result.sent ? "Invitation sent" : "Invitation link created. Share it with this person.");
    } catch (err) {invitationError = err instanceof Error ? err.message : "Could not create invitation.";}
    finally {busy = "";}
  }
  async function copyLink(id: string) {
    try {await navigator.clipboard.writeText(links[id]); toast.success("Invitation link copied");}
    catch {invitationErrorID = id; invitationError = "Could not copy. Select the invitation link and copy it manually.";}
  }
  async function revoke(id: string) {
    busy = id; invitationError = ""; invitationErrorID = id;
    try {await authApi.revokeInvitation(id); invitations = invitations.filter(item => item.user_id !== id); delete links[id]; toast.success("Invitation revoked");}
    catch (err) {invitationError = err instanceof Error ? err.message : "Could not revoke invitation.";}
    finally {busy = "";}
  }
</script>
<section class="space-y-4" aria-labelledby="org-signin-heading">
  <h2 id="org-signin-heading" class="text-lg font-semibold">Sign-in address</h2>
  {#if loading}<p role="status" class="text-sm text-muted-foreground">Loading sign-in settings…</p>
  {:else if address}
    <form class="max-w-xl space-y-3" onsubmit={(event) => {event.preventDefault(); void changeAddress("save");}}>
      <label for="organization-cms-url" class="block text-sm font-medium">CMS address</label>
      <Input id="organization-cms-url" type="url" bind:value={url} placeholder="https://admin.example.com/ or https://example.com/admin/" required disabled={!!busy} />
      <p class="text-xs text-muted-foreground">Only {auth.user?.organization.name} accounts can sign in here. Configure DNS, HTTPS, and your reverse proxy before activation.</p>
      {#if address.url}<p class="text-sm [overflow-wrap:anywhere]">Active: <a class="underline" href={address.url} target="_blank" rel="noreferrer">{address.url}</a></p>{/if}
      <div class="flex flex-wrap gap-2"><Button type="submit" disabled={!!busy}>{busy === "save" ? "Saving…" : "Save address"}</Button>
        {#if address.url || address.pending_url}<Button type="button" variant="outline" disabled={!!busy || !adminAddress.shared} onclick={() => void changeAddress("remove")}>Remove address</Button>{/if}
      </div>
      {#if !adminAddress.shared && (address.url || address.pending_url)}<p class="text-xs text-muted-foreground">Use the shared CMS to remove this address.</p>{/if}
    </form>
    {#if address.pending_url}
      <div class="max-w-xl space-y-3 border-l-2 pl-4">
        <p class="text-sm font-medium [overflow-wrap:anywhere]">Pending: {address.pending_url}</p>
        <dl class="space-y-1 text-sm"><dt class="text-muted-foreground">DNS TXT name</dt><dd class="select-all break-all font-mono">{address.verification_host}</dd><dt class="text-muted-foreground">DNS TXT value</dt><dd class="select-all break-all font-mono">{address.verification_value}</dd></dl>
        <Button variant="outline" disabled={!!busy} onclick={() => void changeAddress("verify")}>{busy === "verify" ? "Verifying…" : "Verify and activate"}</Button>
        <Button variant="ghost" disabled={!!busy} onclick={() => void changeAddress("cancel")}>Cancel pending address</Button>
      </div>
    {/if}
  {/if}
  {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
</section>
{#if invitations.length}
  <section class="space-y-3" aria-labelledby="pending-invites-heading">
    <h2 id="pending-invites-heading" class="text-lg font-semibold">Pending invitations</h2>
    <p class="text-sm text-muted-foreground">Copied accounts have no access until they accept an invitation. Creating a new link expires the previous one.</p>
    <div class="divide-y rounded-md border">
      {#each invitations as invitation (invitation.user_id)}
        <div class="space-y-3 p-4">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0"><p class="break-all text-sm font-medium">{invitation.email}</p><p class="text-xs text-muted-foreground">{invitation.is_owner ? "Organization owner · " : ""}{invitation.spaces.join(", ") || "No spaces"} · Pending</p></div>
            <div class="flex flex-wrap gap-2"><Button variant="outline" disabled={!!busy} onclick={() => void invite(invitation.user_id)}>{busy === invitation.user_id ? "Working…" : invitation.expires_at ? "Renew invitation" : "Invite"}</Button><Button variant="ghost" disabled={!!busy} onclick={() => void revoke(invitation.user_id)}>Revoke invitation</Button></div>
          </div>
          {#if invitationError && invitationErrorID === invitation.user_id}<p role="alert" class="text-sm text-destructive">{invitationError}</p>{/if}
          {#if links[invitation.user_id]}<div class="space-y-1"><label for={`invite-link-${invitation.user_id}`} class="text-xs font-medium">Invitation link · expires in 7 days</label><Input id={`invite-link-${invitation.user_id}`} value={links[invitation.user_id]} readonly onfocus={(event) => event.currentTarget.select()} /><Button variant="outline" onclick={() => void copyLink(invitation.user_id)}>Copy link</Button></div>{/if}
        </div>
      {/each}
    </div>
  </section>
{/if}
