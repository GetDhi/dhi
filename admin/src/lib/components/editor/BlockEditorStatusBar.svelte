<script lang="ts">
  let {
    characterCount = 0,
    wordCount = 0,
    readingTime = "0 min",
    showUploadHint = false,
  }: {
    characterCount?: number;
    wordCount?: number;
    readingTime?: string;
    showUploadHint?: boolean;
  } = $props();
</script>

<div class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground">
  <div class="flex items-center gap-4">
    <span>{characterCount} characters</span>
    <span>{wordCount} words</span>
  </div>
  <div class="flex items-center gap-4">
    {#if showUploadHint}
      <span class="hidden md:inline">Paste or drop images to upload</span>
    {/if}
    <span>{readingTime}</span>
  </div>
</div>
