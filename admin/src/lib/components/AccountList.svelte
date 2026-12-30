<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { adminAddress, navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  let switching = $state(false);
  let error = $state("");
  async function open(id: string) {
    switching = true; error = "";
    try {await auth.switchAccount(id); navigate("/");}
    catch (err) {error = err instanceof Error ? err.message : "Session expired. Sign in again.";}
    finally {switching = false;}
  }
</script>
{#if adminAddress.shared && auth.accounts.length}
  <section class="space-y-2" aria-label="Signed-in accounts">
    <h2 class="text-sm font-medium">Your accounts</h2>
    {#each auth.accounts as account (account.id)}
      <Button variant="outline" class="h-auto w-full justify-between gap-3 py-3 text-left" disabled={switching} onclick={() => void open(account.id)}>
        <span class="min-w-0"><span class="block truncate">{account.organization.name}</span><span class="block truncate text-xs font-normal text-muted-foreground">{account.email}</span></span><span>Open</span>
      </Button>
    {/each}
    {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
  </section>
{/if}
