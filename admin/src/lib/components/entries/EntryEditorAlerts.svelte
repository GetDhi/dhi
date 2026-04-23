<script lang="ts">
  import * as Avatar from "$lib/components/ui/avatar";
  import { Button } from "$lib/components/ui/button";
  import { AlertCircle, Lock } from "@lucide/svelte";
  import type { EntryLease, PresenceUser, SaveConflictError } from "$lib/api/collaboration";

  let {
    leaseBlockedBy = null,
    softWarningBy = null,
    staleConflict = null,
    canOverrideLocks = false,
    onshowtakeoverconfirm,
    onreload,
  }: {
    leaseBlockedBy?: EntryLease | null;
    softWarningBy?: PresenceUser | null;
    staleConflict?: SaveConflictError | null;
    canOverrideLocks?: boolean;
    onshowtakeoverconfirm?: () => void;
    onreload?: () => void;
  } = $props();

  function initials(name: string): string {
    return name
      .split(" ")
      .map((part) => part[0] ?? "")
      .join("");
  }
</script>

{#if leaseBlockedBy}
  <div class="flex items-center gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 dark:border-amber-700 dark:bg-amber-950/30">
    <Avatar.Root class="size-7">
      <Avatar.Fallback class="text-xs">{initials(leaseBlockedBy.user_name)}</Avatar.Fallback>
    </Avatar.Root>
    <div class="flex-1">
      <p class="text-sm font-medium text-amber-800 dark:text-amber-300">
        {leaseBlockedBy.user_name} is currently editing this entry
      </p>
      <p class="text-xs text-amber-600 dark:text-amber-400">
        This collection is using a blocking lock policy. Started editing {new Date(leaseBlockedBy.acquired_at).toLocaleTimeString()}.
      </p>
    </div>
    {#if canOverrideLocks}
      <Button
        variant="outline"
        size="sm"
        class="border-amber-400 text-amber-700 hover:bg-amber-100 dark:text-amber-300"
        onclick={() => onshowtakeoverconfirm?.()}
      >
        <Lock class="mr-1.5 size-3" />
        Take over lock
      </Button>
    {:else}
      <div class="text-right">
        <p class="text-xs font-medium text-amber-800 dark:text-amber-300">Locked for active editing</p>
        <p class="text-[11px] text-amber-600 dark:text-amber-400">
          Ask a lock manager to override this session if needed.
        </p>
      </div>
    {/if}
  </div>
{/if}

{#if !leaseBlockedBy && softWarningBy}
  <div class="flex items-center gap-3 rounded-lg border border-sky-300 bg-sky-50 px-4 py-3 dark:border-sky-700 dark:bg-sky-950/30">
    <Avatar.Root class="size-7">
      <Avatar.Fallback class="text-xs">{initials(softWarningBy.name)}</Avatar.Fallback>
    </Avatar.Root>
    <div class="flex-1">
      <p class="text-sm font-medium text-sky-800 dark:text-sky-300">
        {softWarningBy.name} is also editing this entry
      </p>
      <p class="text-xs text-sky-600 dark:text-sky-400">
        Soft warning mode allows concurrent editing. Save conflicts will still be blocked if the server version changes.
      </p>
    </div>
  </div>
{/if}

{#if staleConflict}
  <div class="flex items-center gap-3 rounded-lg border border-destructive/40 bg-destructive/5 px-4 py-3">
    <AlertCircle class="size-4 text-destructive" />
    <div class="flex-1">
      <p class="text-sm font-medium">This entry changed on the server</p>
      <p class="text-xs text-muted-foreground">
        A newer version is available. Reload this entry before saving again.
      </p>
    </div>
    <Button variant="outline" size="sm" onclick={() => onreload?.()}>
      Reload
    </Button>
  </div>
{/if}
