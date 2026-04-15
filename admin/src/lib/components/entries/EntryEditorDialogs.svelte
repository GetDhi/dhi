<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import { Switch } from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Select from "$lib/components/ui/select";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import RelationPicker from "$lib/components/entries/RelationPicker.svelte";
  import { Columns2, Globe, Languages, Loader2 } from "@lucide/svelte";
  import type {
    EntryContributionState,
    EntryReviewState,
    ReviewParticipant,
    TranslationInfo,
  } from "$lib/api/content";

  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    showDeleteDialog = $bindable(false),
    deleting = false,
    ondelete,
    showSharedDraftResetDialog = $bindable(false),
    sharedDraftResetTargetLabel = "",
    sharedDraftResetSubmitting = false,
    oncloseshareddraftreset,
    onconfirmshareddraftreset,
    assetPickerOpen = $bindable(false),
    onselectasset,
    relationPickerOpen = $bindable(false),
    relationPickerTarget = "",
    relationPickerSelected = [],
    relationPickerMultiple = false,
    onchangerelation,
    showTranslateDialog = $bindable(false),
    translateTargetLocale = $bindable(""),
    translateCopySource = $bindable(true),
    missingLocales = [],
    getLocaleLabel,
    rtlLocales,
    currentLocaleDocumentCompatibilitySummary = "",
    creatingTranslation = false,
    oncreatetranslation,
    showContributionDecisionDialog = $bindable(false),
    pendingContributionDecision = null,
    contributionDecisionNote = $bindable(""),
    contributionDecisionLabel,
    contributionDecisionDescription,
    contributionDecisionNoteRequired,
    contributionStateMutating = false,
    onclosecontributiondecision,
    onsubmitcontributiondecision,
    showReviewDecisionDialog = $bindable(false),
    pendingReviewDecision = null,
    reviewDecisionNote = $bindable(""),
    reviewDecisionLabel,
    reviewDecisionDescription,
    reviewDecisionNoteRequired,
    reviewStateMutating = false,
    onclosereviewdecision,
    onsubmitreviewdecision,
    showReviewerDialog = $bindable(false),
    reviewParticipantsLoading = false,
    reviewParticipants = [],
    selectedReviewerIds = [],
    ontogglereviewerselection,
    reviewAssigneesMutating = false,
    onsavereviewers,
    showSideBySide = $bindable(false),
    currentLocale = "",
    localizedFieldsCount = 0,
    localizationActive = false,
    currentLocaleCompareCompatibilitySummary = "",
    sideBySideLocale = $bindable(""),
    compareableTranslations = [],
    translationStatusLabel,
    loadingSideBySide = false,
    onopentranslationcompare,
    showTakeoverConfirm = $bindable(false),
    takeoverUserName = "",
    canOverrideLocks = false,
    ontakeoverediting,
  }: {
    showDeleteDialog?: boolean;
    deleting?: boolean;
    ondelete?: () => void;
    showSharedDraftResetDialog?: boolean;
    sharedDraftResetTargetLabel?: string;
    sharedDraftResetSubmitting?: boolean;
    oncloseshareddraftreset?: () => void;
    onconfirmshareddraftreset?: () => void;
    assetPickerOpen?: boolean;
    onselectasset?: (assetId: string) => void;
    relationPickerOpen?: boolean;
    relationPickerTarget?: string;
    relationPickerSelected?: string[];
    relationPickerMultiple?: boolean;
    onchangerelation?: (ids: string[]) => void;
    showTranslateDialog?: boolean;
    translateTargetLocale?: string;
    translateCopySource?: boolean;
    missingLocales?: LocaleOption[];
    getLocaleLabel?: (code: string) => string;
    rtlLocales?: Set<string>;
    currentLocaleDocumentCompatibilitySummary?: string;
    creatingTranslation?: boolean;
    oncreatetranslation?: () => void;
    showContributionDecisionDialog?: boolean;
    pendingContributionDecision?: EntryContributionState["status"] | null;
    contributionDecisionNote?: string;
    contributionDecisionLabel?: (status: EntryContributionState["status"] | null) => string;
    contributionDecisionDescription?: (status: EntryContributionState["status"] | null) => string;
    contributionDecisionNoteRequired?: (status: EntryContributionState["status"] | null) => boolean;
    contributionStateMutating?: boolean;
    onclosecontributiondecision?: () => void;
    onsubmitcontributiondecision?: () => void;
    showReviewDecisionDialog?: boolean;
    pendingReviewDecision?: EntryReviewState["status"] | null;
    reviewDecisionNote?: string;
    reviewDecisionLabel?: (status: EntryReviewState["status"] | null) => string;
    reviewDecisionDescription?: (status: EntryReviewState["status"] | null) => string;
    reviewDecisionNoteRequired?: (status: EntryReviewState["status"] | null) => boolean;
    reviewStateMutating?: boolean;
    onclosereviewdecision?: () => void;
    onsubmitreviewdecision?: () => void;
    showReviewerDialog?: boolean;
    reviewParticipantsLoading?: boolean;
    reviewParticipants?: ReviewParticipant[];
    selectedReviewerIds?: string[];
    ontogglereviewerselection?: (userId: string, checked: boolean) => void;
    reviewAssigneesMutating?: boolean;
    onsavereviewers?: () => void;
    showSideBySide?: boolean;
    currentLocale?: string;
    localizedFieldsCount?: number;
    localizationActive?: boolean;
    currentLocaleCompareCompatibilitySummary?: string;
    sideBySideLocale?: string;
    compareableTranslations?: TranslationInfo[];
    translationStatusLabel?: (statusValue: string) => string;
    loadingSideBySide?: boolean;
    onopentranslationcompare?: () => void;
    showTakeoverConfirm?: boolean;
    takeoverUserName?: string;
    canOverrideLocks?: boolean;
    ontakeoverediting?: () => void;
  } = $props();
</script>

<AlertDialog.Root bind:open={showDeleteDialog}>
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

<AlertDialog.Root bind:open={showSharedDraftResetDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Reset shared draft</AlertDialog.Title>
      <AlertDialog.Description>
        {#if sharedDraftResetTargetLabel}
          This will replace the current collaborative draft for <span class="font-medium text-foreground">{sharedDraftResetTargetLabel}</span> with the last saved entry content and update your local field to match.
        {:else}
          This will replace the current collaborative draft with the last saved entry content.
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
        {sharedDraftResetSubmitting ? "Resetting..." : "Reset shared draft"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AssetPicker
  bind:open={assetPickerOpen}
  onselect={(asset) => onselectasset?.(asset.id)}
/>

{#if relationPickerTarget}
  <RelationPicker
    bind:open={relationPickerOpen}
    targetCollection={relationPickerTarget}
    selected={relationPickerSelected}
    multiple={relationPickerMultiple}
    onchange={(ids) => onchangerelation?.(ids)}
  />
{/if}

<Dialog.Root bind:open={showTranslateDialog}>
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
              translateTargetLocale = value;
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
        <Switch checked={translateCopySource} onCheckedChange={(value) => (translateCopySource = Boolean(value))} />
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
          <p class="font-medium">Localized editor compatibility</p>
          <p class="mt-1 leading-5 text-amber-900/90">
            {currentLocaleDocumentCompatibilitySummary}
          </p>
          <p class="mt-2 leading-5 text-amber-900/80">
            Any partial or unsupported extension blocks will be preserved in the new translation and remain read-only until their editor contract is complete.
          </p>
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showTranslateDialog = false)}>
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

<Dialog.Root bind:open={showContributionDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{contributionDecisionLabel?.(pendingContributionDecision) ?? "Contribution decision"}</Dialog.Title>
      <Dialog.Description>
        {contributionDecisionDescription?.(pendingContributionDecision) ?? ""}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <label class="space-y-2">
        <span class="text-sm font-medium">Contribution note</span>
        <textarea
          class="min-h-28 w-full rounded-md border bg-background px-3 py-2 text-sm outline-none ring-offset-background placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          bind:value={contributionDecisionNote}
          maxlength="2000"
          placeholder="Add context for this contribution decision"
        ></textarea>
      </label>
      <p class="text-xs text-muted-foreground">
        {contributionDecisionNote.trim().length}/2000 characters
      </p>
      {#if contributionDecisionNoteRequired?.(pendingContributionDecision)}
        <p class="text-xs text-orange-600 dark:text-orange-400">
          A contribution note is required when rejecting a contribution.
        </p>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => onclosecontributiondecision?.()} disabled={contributionStateMutating}>
        Cancel
      </Button>
      <Button
        onclick={() => onsubmitcontributiondecision?.()}
        disabled={contributionStateMutating || !pendingContributionDecision || (contributionDecisionNoteRequired?.(pendingContributionDecision) && !contributionDecisionNote.trim())}
      >
        {#if contributionStateMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        {contributionDecisionLabel?.(pendingContributionDecision) ?? "Save decision"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showReviewDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{reviewDecisionLabel?.(pendingReviewDecision) ?? "Review decision"}</Dialog.Title>
      <Dialog.Description>
        {reviewDecisionDescription?.(pendingReviewDecision) ?? ""}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <label class="space-y-2">
        <span class="text-sm font-medium">Review note</span>
        <textarea
          class="min-h-28 w-full rounded-md border bg-background px-3 py-2 text-sm outline-none ring-offset-background placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          bind:value={reviewDecisionNote}
          maxlength="2000"
          placeholder="Add context for this review decision"
        ></textarea>
      </label>
      <p class="text-xs text-muted-foreground">
        {reviewDecisionNote.trim().length}/2000 characters
      </p>
      {#if reviewDecisionNoteRequired?.(pendingReviewDecision)}
        <p class="text-xs text-orange-600 dark:text-orange-400">
          A review note is required when requesting changes.
        </p>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => onclosereviewdecision?.()} disabled={reviewStateMutating}>
        Cancel
      </Button>
      <Button
        onclick={() => onsubmitreviewdecision?.()}
        disabled={reviewStateMutating || !pendingReviewDecision || (reviewDecisionNoteRequired?.(pendingReviewDecision) && !reviewDecisionNote.trim())}
      >
        {#if reviewStateMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        {reviewDecisionLabel?.(pendingReviewDecision) ?? "Save decision"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showReviewerDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Reviewers</Dialog.Title>
      <Dialog.Description>
        Assign people who should own review for this entry.
      </Dialog.Description>
    </Dialog.Header>
    <div class="max-h-[55vh] space-y-3 overflow-y-auto">
      {#if reviewParticipantsLoading}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-4 animate-spin text-muted-foreground" />
        </div>
      {:else if reviewParticipants.length === 0}
        <div class="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
          No eligible reviewers are available for this collection yet.
        </div>
      {:else}
        {#each reviewParticipants as reviewer}
          <label class="flex items-start gap-3 rounded-lg border p-3">
            <Checkbox
              checked={selectedReviewerIds.includes(reviewer.user_id)}
              onCheckedChange={(checked) => ontogglereviewerselection?.(reviewer.user_id, Boolean(checked))}
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <p class="truncate text-sm font-medium">
                  {reviewer.name || reviewer.email || reviewer.user_id}
                </p>
                {#if reviewer.is_current}
                  <Badge variant="secondary">You</Badge>
                {/if}
                {#if reviewer.can_approve}
                  <Badge variant="default">Can approve</Badge>
                {:else if reviewer.can_review}
                  <Badge variant="outline">Can review</Badge>
                {/if}
              </div>
              <p class="text-xs text-muted-foreground">
                {reviewer.email} • {reviewer.role}
              </p>
            </div>
          </label>
        {/each}
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showReviewerDialog = false)} disabled={reviewAssigneesMutating}>
        Cancel
      </Button>
      <Button onclick={() => onsavereviewers?.()} disabled={reviewAssigneesMutating || reviewParticipantsLoading}>
        {#if reviewAssigneesMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Save reviewers
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showSideBySide}>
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
            Editor compatibility: {currentLocaleCompareCompatibilitySummary}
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
                sideBySideLocale = value;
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
                sideBySideLocale = translation.locale;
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
      <Button variant="outline" onclick={() => (showSideBySide = false)}>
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

<AlertDialog.Root bind:open={showTakeoverConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over editing?</AlertDialog.Title>
      <AlertDialog.Description>
        {takeoverUserName || "Another user"} is currently editing this entry. Taking over will lock them out and they may lose unsaved changes.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={() => ontakeoverediting?.()} disabled={!canOverrideLocks}>
        Take over
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
