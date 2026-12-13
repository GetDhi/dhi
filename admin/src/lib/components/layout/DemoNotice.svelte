<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { demo } from "$lib/stores/demo.svelte";
  import { formatDateTime, settings } from "$lib/regional/index.svelte";

  $effect(() => {
    if (!demo.enabled) return;
    void demo.poll(auth.isAuthenticated);
    const timer = window.setInterval(() => { void demo.poll(auth.isAuthenticated); }, 15_000);
    return () => window.clearInterval(timer);
  });
</script>

{#if demo.enabled}
  <div class="border-b bg-muted px-4 py-2 text-xs text-muted-foreground" role="status">
    {#if demo.resetSoon}
      Demo resets in less than 5 minutes. Your changes will be cleared.
    {:else}
      Shared demo. Don’t enter personal information.
      {#if demo.nextResetAt}
        Resets {formatDateTime(demo.nextResetAt)} ({settings().timezone}).
      {/if}
    {/if}
  </div>
{/if}

{#if demo.refreshing}
  <div class="fixed inset-0 z-[100] flex items-center justify-center bg-background p-6" role="status" aria-live="polite">
    <div class="max-w-sm space-y-2 text-center">
      <h1 class="text-xl font-semibold">Refreshing demo…</h1>
      <p class="text-sm text-muted-foreground">You’ll return to sign in when it’s ready.</p>
    </div>
  </div>
{/if}
