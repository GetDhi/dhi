<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Switch } from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Select from "$lib/components/ui/select";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import RelationPicker from "$lib/components/entries/RelationPicker.svelte";
  import type { Asset } from "$lib/api/assets";
  import type { EntryRelationDisplayItem } from "$lib/api/content";
  import { Columns2, Globe, Languages, Loader2 } from "@lucide/svelte";
  import { documentCompatibilitySurfaceTitle } from "$lib/editor/document-compatibility";
  import type {
    TranslationInfo,
  } from "$lib/api/content";

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    showDeleteDialog = false,
    onshowdeletedialogchange,
    deleting = false,
    ondelete,
    showSharedDraftResetDialog = false,
    onshowshareddraftresetdialogchange,
    sharedDraftResetTargetLabel = "",
    sharedDraftResetSubmitting = false,
    oncloseshareddraftreset,
    onconfirmshareddraftreset,
    assetPickerOpen = false,
    onassetpickeropenchange,
    onselectasset,
    relationPickerOpen = false,
    onrelationpickeropenchange,
    relationPickerTarget = "",
    relationPickerSelected = [],
    relationPickerMultiple = false,
    onchangerelation,
    onchangerelationdisplay,
    showTranslateDialog = false,
    onshowtranslatedialogchange,
    translateTargetLocale = "",
    ontranslatetargetlocalechange,
    translateCopySource = true,
    ontranslatecopysourcechange,
    missingLocales = [],
    getLocaleLabel,
    rtlLocales,
    currentLocaleDocumentCompatibilitySummary = "",
    creatingTranslation = false,
    oncreatetranslation,
    showSideBySide = false,
    onshowsidebysidechange,
    currentLocale = "",
    localizedFieldsCount = 0,
    localizationActive = false,
    currentLocaleCompareCompatibilitySummary = "",
    sideBySideLocale = "",
    onsidebysidelocalechange,
    compareableTranslations = [],
    translationStatusLabel,
    loadingSideBySide = false,
    onopentranslationcompare,
    showTakeoverConfirm = false,
    onshowtakeoverconfirmchange,
    takeoverUserName = "",
    canOverrideLocks = false,
    ontakeoverediting,
  }: {
    showDeleteDialog?: boolean;
    onshowdeletedialogchange?: (open: boolean) => void;
    deleting?: boolean;
    ondelete?: () => void;
    showSharedDraftResetDialog?: boolean;
    onshowshareddraftresetdialogchange?: (open: boolean) => void;
    sharedDraftResetTargetLabel?: string;
    sharedDraftResetSubmitting?: boolean;
    oncloseshareddraftreset?: () => void;
    onconfirmshareddraftreset?: () => void;
    assetPickerOpen?: boolean;
    onassetpickeropenchange?: (open: boolean) => void;
    onselectasset?: (assetId: string, asset?: Asset) => void;
    relationPickerOpen?: boolean;
    onrelationpickeropenchange?: (open: boolean) => void;
    relationPickerTarget?: string;
    relationPickerSelected?: string[];
    relationPickerMultiple?: boolean;
    onchangerelation?: (ids: string[]) => void;
    onchangerelationdisplay?: (items: EntryRelationDisplayItem[]) => void;
    showTranslateDialog?: boolean;
    onshowtranslatedialogchange?: (open: boolean) => void;
    translateTargetLocale?: string;
    ontranslatetargetlocalechange?: (locale: string) => void;
    translateCopySource?: boolean;
    ontranslatecopysourcechange?: (value: boolean) => void;
    missingLocales?: LocaleOption[];
    getLocaleLabel?: (code: string) => string;
    rtlLocales?: Set<string>;
    currentLocaleDocumentCompatibilitySummary?: string;
    creatingTranslation?: boolean;
    oncreatetranslation?: () => void;
    showSideBySide?: boolean;
    onshowsidebysidechange?: (open: boolean) => void;
    currentLocale?: string;
    localizedFieldsCount?: number;
    localizationActive?: boolean;
    currentLocaleCompareCompatibilitySummary?: string;
    sideBySideLocale?: string;
    onsidebysidelocalechange?: (locale: string) => void;
    compareableTranslations?: TranslationInfo[];
    translationStatusLabel?: (statusValue: string) => string;
    loadingSideBySide?: boolean;
    onopentranslationcompare?: () => void;
    showTakeoverConfirm?: boolean;
    onshowtakeoverconfirmchange?: (open: boolean) => void;
    takeoverUserName?: string;
    canOverrideLocks?: boolean;
    ontakeoverediting?: () => void;
  } = $props();
</script>

<AlertDialog.Root open={showDeleteDialog} onOpenChange={(open) => onshowdeletedialogchange?.(open)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete entry</AlertDialog.Title>
      <AlertDialog.Description>
        This action cannot be undone. The entry will be permanently deleted.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action variant="destructive" onclick={() => ondelete?.()} disabled={deleting}>
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root open={showSharedDraftResetDialog} onOpenChange={(open) => onshowshareddraftresetdialogchange?.(open)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Reset field draft</AlertDialog.Title>
      <AlertDialog.Description>
        {#if sharedDraftResetTargetLabel}
          This will replace the current saved field draft for <span class="font-medium text-foreground">{sharedDraftResetTargetLabel}</span> with the last saved entry content and update your local field to match.
        {:else}
          This will replace the current saved field draft with the last saved entry content.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel onclick={() => oncloseshareddraftreset?.()}>
        Cancel
      </AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={() => onconfirmshareddraftreset?.()}
        disabled={sharedDraftResetSubmitting}
      >
        {sharedDraftResetSubmitting ? "Resetting..." : "Reset field draft"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AssetPicker
  open={assetPickerOpen}
  onopenchange={(open) => onassetpickeropenchange?.(open)}
  onselect={(asset) => onselectasset?.(asset.id, asset)}
/>

{#if relationPickerTarget}
  <RelationPicker
    open={relationPickerOpen}
    onopenchange={(open) => onrelationpickeropenchange?.(open)}
    targetCollection={relationPickerTarget}
    selected={relationPickerSelected}
    multiple={relationPickerMultiple}
    onchange={(ids) => onchangerelation?.(ids)}
    onchangedisplay={(items) => onchangerelationdisplay?.(items)}
  />
{/if}

<Dialog.Root open={showTranslateDialog} onOpenChange={(open) => onshowtranslatedialogchange?.(open)}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Create translation</Dialog.Title>
      <Dialog.Description>
        Create a new translation for this entry
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <div class="space-y-2">
        <label for="translate-locale" class="text-sm font-medium">
          Target language
        </label>
        <Select.Root
          type="single"
          value={translateTargetLocale}
          onValueChange={(value) => {
            if (value) {
              ontranslatetargetlocalechange?.(value);
            }
          }}
        >
          <Select.Trigger class="w-full">
            {translateTargetLocale ? getLocaleLabel?.(translateTargetLocale) ?? translateTargetLocale : "Select language"}
          </Select.Trigger>
          <Select.Content>
            {#each missingLocales as locale}
              <Select.Item value={locale.code}>
                {locale.label}
                <span class="ml-1 text-muted-foreground">({locale.code})</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <label class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Copy source content</p>
          <p class="text-xs text-muted-foreground">
            Pre-fill the translation with the current entry's content
          </p>
        </div>
        <Switch checked={translateCopySource} onCheckedChange={(value) => ontranslatecopysourcechange?.(Boolean(value))} />
      </label>

      {#if translateTargetLocale && rtlLocales?.has(translateTargetLocale)}
        <div class="rounded-lg border border-orange-200 bg-orange-50 p-3 dark:border-orange-900 dark:bg-orange-950/30">
          <p class="text-xs text-orange-700 dark:text-orange-300">
            <Languages class="mb-0.5 mr-1 inline size-3" />
            {getLocaleLabel?.(translateTargetLocale) ?? translateTargetLocale} uses right-to-left (RTL) text direction.
            The editor will adapt accordingly.
          </p>
        </div>
      {/if}

      {#if currentLocaleDocumentCompatibilitySummary}
        <div class="rounded-lg border border-amber-300/60 bg-amber-50 p-3 text-xs text-amber-950">
          <p class="font-medium">{documentCompatibilitySurfaceTitle("localization")}</p>
          <p class="mt-1 leading-5 text-amber-900/90">
            {currentLocaleDocumentCompatibilitySummary}
          </p>
          <p class="mt-2 leading-5 text-amber-900/80">
            Any extension nodes that are not fully localizable yet will be carried into the new translation unchanged until that node type has native localization support.
          </p>
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => onshowtranslatedialogchange?.(false)}>
        Cancel
      </Button>
      <Button onclick={() => oncreatetranslation?.()} disabled={!translateTargetLocale || creatingTranslation}>
        {#if creatingTranslation}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Creating...
        {:else}
          <Globe class="mr-2 size-4" />
          Create translation
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root open={showSideBySide} onOpenChange={(open) => onshowsidebysidechange?.(open)}>
  <Dialog.Content class="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Compare translations</Dialog.Title>
      <Dialog.Description>
        Choose another locale to compare against the current draft. The compare surface will focus on localized fields.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <div class="rounded-lg border bg-muted/30 p-3 text-sm">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-medium">Current draft</span>
          <Badge variant="default">{getLocaleLabel?.(currentLocale) ?? currentLocale}</Badge>
          <Badge variant="outline">{localizedFieldsCount} localized fields</Badge>
        </div>
        {#if currentLocaleCompareCompatibilitySummary}
          <p class="mt-2 text-xs leading-5 text-amber-800">
            {documentCompatibilitySurfaceTitle("localization")}: {currentLocaleCompareCompatibilitySummary}
          </p>
        {/if}
      </div>

      <div class="space-y-2">
        <span class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Compare against</span>
        <div>
          <Select.Root
            type="single"
            value={sideBySideLocale}
            onValueChange={(value) => {
              if (value) {
                onsidebysidelocalechange?.(value);
              }
            }}
          >
            <Select.Trigger class="w-full">
              {sideBySideLocale ? getLocaleLabel?.(sideBySideLocale) ?? sideBySideLocale : "Select locale"}
            </Select.Trigger>
            <Select.Content>
              {#each compareableTranslations as translation}
                <Select.Item value={translation.locale}>
                  {getLocaleLabel?.(translation.locale) ?? translation.locale}
                  <span class="ml-1 text-muted-foreground">({translation.locale})</span>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>

      {#if !localizationActive}
        <p class="py-8 text-center text-sm text-muted-foreground">
          Localization is not active for this collection right now. Re-enable it at the space and collection levels to compare translations here.
        </p>
      {:else if localizedFieldsCount === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          No localizable fields defined. Mark fields as "Localizable" in the schema builder.
        </p>
      {:else if compareableTranslations.length === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          There are no other translations available yet for comparison.
        </p>
      {:else}
        <div class="space-y-2">
          {#each compareableTranslations as translation}
            <button
              type="button"
              class={`flex w-full items-center justify-between rounded-lg border px-3 py-2 text-left transition-colors hover:bg-muted/30 ${sideBySideLocale === translation.locale ? "border-primary bg-primary/5" : ""}`}
              onclick={() => {
                onsidebysidelocalechange?.(translation.locale);
              }}
            >
              <span class="flex items-center gap-2">
                <span class="font-medium">{getLocaleLabel?.(translation.locale) ?? translation.locale}</span>
                <code class="text-[10px] text-muted-foreground">{translation.locale}</code>
              </span>
              <Badge variant={translation.status === "published" || translation.status === "scheduled" ? "default" : "secondary"}>
                {translationStatusLabel?.(translation.status) ?? translation.status}
              </Badge>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => onshowsidebysidechange?.(false)}>
        Close
      </Button>
      {#if sideBySideLocale}
        {@const translation = compareableTranslations.find((item) => item.locale === sideBySideLocale)}
        {#if translation}
          <Button onclick={() => onopentranslationcompare?.()} disabled={loadingSideBySide}>
            {#if loadingSideBySide}
              <Loader2 class="mr-2 size-3 animate-spin" />
            {:else}
              <Columns2 class="mr-2 size-3" />
            {/if}
            Compare with {getLocaleLabel?.(sideBySideLocale) ?? sideBySideLocale}
          </Button>
        {/if}
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root open={showTakeoverConfirm} onOpenChange={(open) => onshowtakeoverconfirmchange?.(open)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over lock?</AlertDialog.Title>
      <AlertDialog.Description>
        {takeoverUserName || "Another user"} currently holds the blocking editing lock for this entry. Taking it over may interrupt their work and discard unsaved changes.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={() => ontakeoverediting?.()} disabled={!canOverrideLocks}>
        Take over lock
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
