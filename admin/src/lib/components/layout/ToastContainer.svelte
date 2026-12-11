<script lang="ts">
  import { Portal } from "bits-ui";
  import { toast } from "$lib/stores/toast.svelte";
  import { X, CheckCircle, AlertCircle, Info } from "@lucide/svelte";
</script>

<Portal>
  {#if toast.all.length > 0}
    <div
      class="pointer-events-auto fixed bottom-4 right-4 z-[10000] flex w-[calc(100%-2rem)] max-w-sm flex-col gap-2"
      role="region"
      aria-label="Notifications"
    >
      {#each toast.all as t (t.id)}
        <div
          role={t.type === "error" ? "alert" : "status"}
          class="flex items-center gap-3 rounded-lg border bg-background px-4 py-3 shadow-lg animate-in slide-in-from-bottom-2 fade-in {t.type ===
          'success'
            ? 'border-green-500/20'
            : t.type === 'error'
              ? 'border-destructive/20'
              : ''}"
        >
          {#if t.type === "success"}
            <CheckCircle class="size-4 shrink-0 text-green-500" />
          {:else if t.type === "error"}
            <AlertCircle class="size-4 shrink-0 text-destructive" />
          {:else}
            <Info class="size-4 shrink-0 text-blue-500" />
          {/if}
          <span class="text-sm">{t.message}</span>
          <button
            class="ml-2 shrink-0 rounded p-0.5 text-muted-foreground hover:text-foreground"
            onpointerdown={(event) => event.stopPropagation()}
            onclick={() => toast.dismiss(t.id)}
            aria-label="Dismiss"
          >
            <X class="size-3.5" />
          </button>
        </div>
      {/each}
    </div>
  {/if}
</Portal>
