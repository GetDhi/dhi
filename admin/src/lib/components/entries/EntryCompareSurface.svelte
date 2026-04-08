<script lang="ts">
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import type { CollectionField } from "$lib/api/spaces";
  import type { EntryVersion } from "$lib/api/content";
  import { Badge } from "$lib/components/ui/badge";

  let {
    fields = [],
    leftVersion,
    rightVersion,
    layout = "side-by-side",
    leftLabel = "Earlier",
    rightLabel = "Later",
  }: {
    fields: CollectionField[];
    leftVersion: EntryVersion;
    rightVersion: EntryVersion;
    layout?: "side-by-side" | "stacked";
    leftLabel?: string;
    rightLabel?: string;
  } = $props();

  let changedFields = $derived(
    fields.filter((field) => !fieldValuesEqual(field, leftVersion.data?.[field.name], rightVersion.data?.[field.name])),
  );

  function fieldValuesEqual(field: CollectionField, left: unknown, right: unknown): boolean {
    if (field.type === "document" || field.type === "blocks") {
      return JSON.stringify(normalizeDocumentValue(left)) === JSON.stringify(normalizeDocumentValue(right));
    }
    return JSON.stringify(left ?? null) === JSON.stringify(right ?? null);
  }

  function formatValue(field: CollectionField, value: unknown): string {
    if (value === null || value === undefined || value === "") return "—";
    if (field.type === "boolean") return value ? "Yes" : "No";
    if (field.type === "multiselect" && Array.isArray(value)) return value.map(String).join(", ");
    if (field.type === "relation" && Array.isArray(value)) return value.map(String).join(", ");
    if (typeof value === "object") return JSON.stringify(value, null, 2);
    return String(value);
  }

  function fieldIsRich(field: CollectionField): boolean {
    return field.type === "document" || field.type === "blocks";
  }

  function fieldHtml(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value));
  }
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-center gap-2">
    <Badge variant="outline">{leftLabel}</Badge>
    <Badge variant="outline">{rightLabel}</Badge>
    <Badge variant="secondary">{changedFields.length} changed fields</Badge>
  </div>

  {#if changedFields.length === 0}
    <div class="rounded-lg border bg-muted/20 px-4 py-6 text-center text-sm text-muted-foreground">
      No differences found between these versions.
    </div>
  {:else}
    <div class="space-y-4">
      {#each changedFields as field}
        <section class="rounded-xl border bg-card">
          <header class="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-3">
            <div>
              <h3 class="text-sm font-medium">{field.label || field.name}</h3>
              <p class="text-xs text-muted-foreground">{field.type}</p>
            </div>
            {#if field.localized}
              <Badge variant="outline">Localized</Badge>
            {/if}
          </header>

          {#if layout === "side-by-side"}
            <div class="grid gap-px bg-border lg:grid-cols-2">
              <div class="bg-background p-4">
                <p class="mb-3 text-xs font-medium text-muted-foreground">{leftLabel}</p>
                {#if fieldIsRich(field)}
                  <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                    {@html fieldHtml(leftVersion.data?.[field.name])}
                  </div>
                {:else}
                  <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(field, leftVersion.data?.[field.name])}</pre>
                {/if}
              </div>
              <div class="bg-background p-4">
                <p class="mb-3 text-xs font-medium text-muted-foreground">{rightLabel}</p>
                {#if fieldIsRich(field)}
                  <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                    {@html fieldHtml(rightVersion.data?.[field.name])}
                  </div>
                {:else}
                  <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(field, rightVersion.data?.[field.name])}</pre>
                {/if}
              </div>
            </div>
          {:else}
            <div class="space-y-3 p-4">
              <div>
                <p class="mb-2 text-xs font-medium text-muted-foreground">{leftLabel}</p>
                {#if fieldIsRich(field)}
                  <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                    {@html fieldHtml(leftVersion.data?.[field.name])}
                  </div>
                {:else}
                  <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(field, leftVersion.data?.[field.name])}</pre>
                {/if}
              </div>
              <div>
                <p class="mb-2 text-xs font-medium text-muted-foreground">{rightLabel}</p>
                {#if fieldIsRich(field)}
                  <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                    {@html fieldHtml(rightVersion.data?.[field.name])}
                  </div>
                {:else}
                  <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(field, rightVersion.data?.[field.name])}</pre>
                {/if}
              </div>
            </div>
          {/if}
        </section>
      {/each}
    </div>
  {/if}
</div>
