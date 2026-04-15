<script lang="ts">
  let {
    wordCount = 0,
    readingTime = "0 min",
  }: {
    wordCount?: number;
    readingTime?: string;
  } = $props();
</script>

<div class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground">
  <span>{wordCount} words</span>
  <span>{readingTime}</span>
</div>
