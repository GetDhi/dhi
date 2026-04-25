<script lang="ts">
  let {
    characterCount = 0,
    wordCount = 0,
    readingTime = "0 min",
  }: {
    characterCount?: number;
    wordCount?: number;
    readingTime?: string;
  } = $props();
</script>

<div class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground">
  <div class="flex items-center gap-4">
    <span>{characterCount} characters</span>
    <span>{wordCount} words</span>
  </div>
  <span>{readingTime}</span>
</div>
