<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { adminAddress, navigate } from "$lib/router";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { ArrowRightLeft, Check, Plus } from "@lucide/svelte";
  let loading = $state(false);
  let error = $state("");
  let switching = $state(false);
  async function loadAccounts() {
    loading = true; error = "";
    try { await auth.refreshAccounts(); }
    catch { error = "Could not load accounts."; }
    finally { loading = false; }
  }
  async function switchAccount(id: string) {
    if (switching) return;
    switching = true;
    try { await auth.switchAccount(id); navigate("/"); }
    catch (err) { toast.error(err instanceof Error ? err.message : "Could not switch accounts."); }
    finally { switching = false; }
  }
</script>

{#if adminAddress.shared}
  <DropdownMenu.Sub onOpenChange={(open) => { if (open) void loadAccounts(); }}>
    <DropdownMenu.SubTrigger><ArrowRightLeft class="size-4" /><span>Switch account</span></DropdownMenu.SubTrigger>
    <DropdownMenu.SubContent class="w-64 max-w-[calc(100vw-1rem)]">
      {#if loading}<DropdownMenu.Label>Loading accounts…</DropdownMenu.Label>{/if}
      {#if error}
        <DropdownMenu.Label role="alert">{error}</DropdownMenu.Label>
        <DropdownMenu.Item closeOnSelect={false} onSelect={() => void loadAccounts()}>Try again</DropdownMenu.Item>
      {/if}
      {#each auth.accounts as account (account.id)}
        <DropdownMenu.Item onSelect={() => void switchAccount(account.id)} disabled={switching || account.id === auth.user?.id}>
          <div class="flex min-w-0 flex-1 flex-col"><span class="truncate">{account.organization.name}</span><span class="truncate text-xs text-muted-foreground">{account.email}</span></div>
          {#if account.id === auth.user?.id}<Check class="size-4" aria-label="Current account" />{/if}
        </DropdownMenu.Item>
      {/each}
      <DropdownMenu.Separator />
      <DropdownMenu.Item onSelect={() => navigate("/login?add=1")}><Plus class="size-4" />Sign in to another account</DropdownMenu.Item>
    </DropdownMenu.SubContent>
  </DropdownMenu.Sub>
{/if}
