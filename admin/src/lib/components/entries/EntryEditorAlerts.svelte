<script lang="ts">
  import type { SaveConflictError } from "$lib/api/content";

  import * as Avatar from "$lib/components/ui/avatar";
  import { Button } from "$lib/components/ui/button";
  import { AlertCircle, Lock } from "@lucide/svelte";
  let {
    staleConflict = null,
    onreload,
  }: {
    staleConflict?: SaveConflictError | null;
    onreload?: () => void;
  } = $props();
  function initials(name: string): string {
    return name
      .split(" ")
      .map((part) => part[0] ?? "")
      .join("");
  }
</script>

{#if staleConflict}
  <div
    class="flex items-center gap-3 rounded-lg border border-destructive/40 bg-destructive/5 px-4 py-3"
  >
    <AlertCircle class="size-4 text-destructive" />
    <div class="flex-1">
      <p class="text-sm font-medium">This entry changed on the server</p>
      <p class="text-xs text-muted-foreground">
        A newer version is available. Reload this entry before saving again.
      </p>
    </div>
    <Button variant="outline" size="sm" onclick={() => onreload?.()}>Reload</Button>
  </div>
{/if}
