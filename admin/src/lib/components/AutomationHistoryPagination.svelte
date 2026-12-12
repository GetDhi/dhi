<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  let {
    page,
    limit,
    total,
    loading,
    label,
    onPageChange,
    onLimitChange,
  }: {
    page: number;
    limit: number;
    total: number;
    loading: boolean;
    label: string;
    onPageChange: (page: number) => void;
    onLimitChange: (limit: number) => void;
  } = $props();
</script>

<div
  role="group"
  aria-label={`${label} pagination`}
  class="flex shrink-0 flex-wrap items-center justify-between gap-3 text-xs"
>
  <p role="status" class="text-muted-foreground">
    {#if loading}Loading…{:else}{total === 0 ? 0 : (page - 1) * limit + 1}–{Math.min(
        page * limit,
        total,
      )} of {total}
      {label.toLowerCase()}{/if}
  </p>
  <div class="flex flex-wrap items-center gap-2">
    <label class="flex items-center gap-2 text-muted-foreground">
      Per page
      <select
        aria-label={`${label} per page`}
        value={String(limit)}
        disabled={loading}
        class="h-8 rounded-md border bg-background px-2 text-xs text-foreground"
        onchange={(event) => onLimitChange(Number(event.currentTarget.value))}
      >
        <option value="25">25</option><option value="50">50</option><option value="100">100</option>
      </select>
    </label>
    <div class="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        class="px-2"
        disabled={loading || page <= 1}
        onclick={() => onPageChange(page - 1)}
      >
        Previous
      </Button>
      <span class="text-muted-foreground">{page} / {Math.max(1, Math.ceil(total / limit))}</span>
      <Button
        variant="outline"
        size="sm"
        class="px-2"
        disabled={loading || page * limit >= total}
        onclick={() => onPageChange(page + 1)}
      >
        Next
      </Button>
    </div>
  </div>
</div>
