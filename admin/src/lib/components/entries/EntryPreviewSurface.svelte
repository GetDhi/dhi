<script lang="ts">
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import {
    documentCompatibilitySurfaceTitle,
    documentExtensionCompatibilitySummary,
  } from "$lib/editor/document-compatibility";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import type { CollectionField } from "$lib/api/spaces";
  import { Badge } from "$lib/components/ui/badge";

  let {
    fields = [],
    data = {},
    status = "draft",
    slug = "",
    locale = "",
    defaultLocale = "",
    liveState = "Draft only",
    collectionLabel = "Entry",
    customBlocks = [],
  }: {
    fields: CollectionField[];
    data: Record<string, unknown>;
    status: string;
    slug?: string;
    locale?: string;
    defaultLocale?: string;
    liveState?: string;
    collectionLabel?: string;
    customBlocks?: ExtensionBlockType[];
  } = $props();

  const PREVIEW_META_FIELDS = new Set([
    "title",
    "name",
    "excerpt",
    "summary",
    "dek",
    "description",
    "seo_title",
    "seo_description",
  ]);

  let titleField = $derived(
    fields.find((field) => field.name === "title" || field.name === "name") ?? null,
  );
  let previewTitle = $derived.by(() => {
    if (titleField) {
      const value = data[titleField.name];
      if (typeof value === "string" && value.trim()) return value.trim();
    }
    return slug?.trim() || `Untitled ${collectionLabel.toLowerCase()}`;
  });
  let dekField = $derived(
    fields.find((field) => ["excerpt", "summary", "dek", "description"].includes(field.name)) ?? null,
  );
  let previewDek = $derived.by(() => {
    if (!dekField) return "";
    const value = data[dekField.name];
    return typeof value === "string" ? value.trim() : "";
  });
  let documentFields = $derived(
    fields.filter((field) => field.type === "document" || field.type === "blocks"),
  );
  let primaryDocumentField = $derived(documentFields[0] ?? null);
  let secondaryDocumentFields = $derived(documentFields.slice(1));
  let metadataFields = $derived(
    fields.filter((field) => {
      if (field.type === "document" || field.type === "blocks") return false;
      if (PREVIEW_META_FIELDS.has(field.name)) return false;
      const value = data[field.name];
      return formatValue(field, value) !== "—";
    }),
  );

  function formatValue(field: CollectionField, value: unknown): string {
    if (value === null || value === undefined || value === "") return "—";
    if (field.type === "boolean") return value ? "Yes" : "No";
    if ((field.type === "multiselect" || field.type === "relation") && Array.isArray(value)) {
      return value.map(String).join(", ");
    }
    if (field.type === "datetime") {
      const parsed = new Date(String(value));
      if (!Number.isNaN(parsed.getTime())) {
        return parsed.toLocaleString();
      }
    }
    if (typeof value === "object") {
      return JSON.stringify(value);
    }
    return String(value);
  }

  function renderDocument(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value), customBlocks, "preview");
  }

  function previewCompatibilitySummary(value: unknown): string | null {
    return documentExtensionCompatibilitySummary(value, customBlocks, "preview");
  }
</script>

<div class="flex h-full min-h-[420px] flex-col overflow-hidden rounded-xl border bg-card">
  <div class="border-b bg-muted/20 px-5 py-4">
    <div class="flex flex-wrap items-center gap-2">
      <Badge variant="outline">Preview</Badge>
      <Badge variant="secondary">{status}</Badge>
      <Badge variant="outline">{liveState}</Badge>
      {#if locale}
        <Badge variant="outline">
          {locale === defaultLocale || !defaultLocale ? locale : `${locale} translation`}
        </Badge>
      {/if}
    </div>
    <p class="mt-3 text-xs uppercase tracking-[0.22em] text-muted-foreground">
      {collectionLabel}
    </p>
    <h2 class="mt-2 text-2xl font-semibold tracking-tight text-foreground">
      {previewTitle}
    </h2>
    {#if previewDek}
      <p class="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
        {previewDek}
      </p>
    {/if}
    {#if slug}
      <p class="mt-3 text-xs text-muted-foreground">
        /{slug}
      </p>
    {/if}
    <p class="mt-4 text-xs text-muted-foreground">
      Live preview reflects the current draft, including unsaved changes in this editor session.
    </p>
  </div>

  <div class="flex-1 overflow-y-auto">
    {#if primaryDocumentField}
      <article class="space-y-8 px-5 py-5">
        <section class="space-y-3">
          {#if documentFields.length > 1}
            <p class="text-xs font-medium uppercase tracking-[0.2em] text-muted-foreground">
              {primaryDocumentField.label || primaryDocumentField.name}
            </p>
          {/if}
          {#if previewCompatibilitySummary(data[primaryDocumentField.name])}
            <p class="text-xs text-amber-700">
              {documentCompatibilitySurfaceTitle("preview")}: {previewCompatibilitySummary(data[primaryDocumentField.name])}
            </p>
          {/if}
          <div class="editor-document rounded-xl border bg-background px-5 py-6">
            {@html renderDocument(data[primaryDocumentField.name])}
          </div>
        </section>

        {#each secondaryDocumentFields as field}
          <section class="space-y-3">
            <p class="text-xs font-medium uppercase tracking-[0.2em] text-muted-foreground">
              {field.label || field.name}
            </p>
            {#if previewCompatibilitySummary(data[field.name])}
              <p class="text-xs text-amber-700">
                {documentCompatibilitySurfaceTitle("preview")}: {previewCompatibilitySummary(data[field.name])}
              </p>
            {/if}
            <div class="editor-document rounded-xl border bg-background px-5 py-6">
              {@html renderDocument(data[field.name])}
            </div>
          </section>
        {/each}

        {#if metadataFields.length > 0}
          <section class="space-y-3">
            <p class="text-xs font-medium uppercase tracking-[0.2em] text-muted-foreground">
              Entry metadata
            </p>
            <div class="grid gap-3 sm:grid-cols-2">
              {#each metadataFields as field}
                <div class="rounded-xl border bg-muted/15 px-4 py-3">
                  <p class="text-[11px] uppercase tracking-[0.18em] text-muted-foreground">
                    {field.label || field.name}
                  </p>
                  <p class="mt-2 break-words text-sm leading-6 text-foreground">
                    {formatValue(field, data[field.name])}
                  </p>
                </div>
              {/each}
            </div>
          </section>
        {/if}
      </article>
    {:else}
      <div class="space-y-4 px-5 py-5">
        <div class="rounded-xl border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">
          No document field is configured for this collection yet.
        </div>
        {#if metadataFields.length > 0}
          <div class="grid gap-3 sm:grid-cols-2">
            {#each metadataFields as field}
              <div class="rounded-xl border bg-muted/15 px-4 py-3">
                <p class="text-[11px] uppercase tracking-[0.18em] text-muted-foreground">
                  {field.label || field.name}
                </p>
                <p class="mt-2 break-words text-sm leading-6 text-foreground">
                  {formatValue(field, data[field.name])}
                </p>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  </div>
</div>
