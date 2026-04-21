import type { CollectionField } from "$lib/api/spaces";
import type { EntryReviewState, ReviewThread, ReviewThreadTargetSummary } from "$lib/api/content";
import type { MaterializableThread } from "$lib/editor/suggestion-engine";
import {
  activeAnchoredReviewThread as readActiveAnchoredReviewThread,
  activeAnchoredReviewThreadIndex as readActiveAnchoredReviewThreadIndex,
  fieldAnchoredOpenThreadCount as countAnchoredOpenThreads,
  fieldAnchoredThreadLabel as describeAnchoredThread,
  fieldAppliedSuggestionCount as countAppliedSuggestions,
  fieldOpenThreadCount as countOpenThreads,
  fieldPendingSuggestionCount as countPendingSuggestions,
  fieldResolvedThreadCount as countResolvedThreads,
  fieldReviewAnchors as buildFieldReviewAnchors,
  fieldReviewThreads as filterFieldReviewThreads,
  generalOpenThreadCount as countGeneralOpenThreads,
  primaryReviewBlocker as readPrimaryReviewBlocker,
  reviewBlockerSummary as summarizeReviewBlockers,
  reviewTargetAnchorLabel as describeReviewTargetAnchor,
  reviewTargetAnchorQuote as readReviewTargetAnchorQuote,
  reviewTargetFieldLabel as labelReviewTargetField,
  reviewTargetLocaleLabel as labelReviewTargetLocale,
  reviewTargetMatchesCurrentLocale as reviewTargetInCurrentLocale,
  reviewTargetScopeLabel as labelReviewTargetScope,
  reviewTargetSuggestionLabel as describeReviewTargetSuggestions,
  reviewTargetSummaryFromTargets as summarizeReviewTargets,
  sortAnchoredOpenThreads,
  threadAppliesToCurrentLocale as threadMatchesCurrentLocale,
  type ReviewAnchorFocus,
} from "$lib/components/entries/entry-editor-review-utils";

type ReviewTarget = NonNullable<EntryReviewState["open_thread_targets"]>[number];

type BoundReviewOptions = {
  getReviewThreadsByField: () => Map<string, ReviewThread[]>;
  getReviewThreads: () => ReviewThread[];
  getVisibleFields: () => CollectionField[];
  getOpenReviewTargets: () => ReviewTarget[];
  getCurrentLocale: () => string;
  getDocumentReviewFocus: (fieldName: string) => ReviewAnchorFocus;
  fieldDefinition: (fieldName: string) => CollectionField | null;
};

export function createEntryEditorBoundReviewUtils(options: BoundReviewOptions) {
  function threadAppliesToCurrentLocale(thread: ReviewThread, field: CollectionField | null): boolean {
    return threadMatchesCurrentLocale(thread, field, options.getCurrentLocale());
  }

  function fieldReviewThreads(fieldName: string): ReviewThread[] {
    const field = options.fieldDefinition(fieldName);
    return filterFieldReviewThreads(options.getReviewThreadsByField(), fieldName, field, options.getCurrentLocale());
  }

  function reviewTargetFieldLabel(fieldName: string): string {
    return labelReviewTargetField(fieldName, options.fieldDefinition);
  }

  function reviewTargetScopeLabel(target: ReviewTarget): string {
    return labelReviewTargetScope(target, options.fieldDefinition);
  }

  function reviewTargetMatchesCurrentLocale(target: ReviewTarget): boolean {
    return reviewTargetInCurrentLocale(target, options.getCurrentLocale());
  }

  function reviewTargetLocaleLabel(target: ReviewTarget, getLocaleLabel: (code: string) => string): string {
    return labelReviewTargetLocale(target, getLocaleLabel);
  }

  function reviewBlockerSummary(): string {
    return summarizeReviewBlockers(options.getOpenReviewTargets(), options.fieldDefinition);
  }

  function primaryReviewBlocker(): ReviewTarget | null {
    return readPrimaryReviewBlocker(options.getOpenReviewTargets(), options.getCurrentLocale());
  }

  function reviewTargetAnchorLabel(target: ReviewTarget): string | null {
    return describeReviewTargetAnchor(target);
  }

  function reviewTargetSuggestionLabel(target: ReviewTarget): string | null {
    return describeReviewTargetSuggestions(target);
  }

  function reviewTargetAnchorQuote(target: ReviewTarget): string {
    return readReviewTargetAnchorQuote(target);
  }

  function reviewTargetSummaryFromTargets(targets: ReviewThreadTargetSummary[] | undefined): string {
    return summarizeReviewTargets(targets, options.fieldDefinition);
  }

  function fieldOpenThreadCount(fieldName: string): number {
    return countOpenThreads(fieldReviewThreads(fieldName));
  }

  function fieldAnchoredOpenThreads(fieldName: string): ReviewThread[] {
    return sortAnchoredOpenThreads(fieldReviewThreads(fieldName));
  }

  function fieldAnchoredOpenThreadCount(fieldName: string): number {
    return countAnchoredOpenThreads(fieldReviewThreads(fieldName));
  }

  function fieldPendingSuggestionCount(fieldName: string): number {
    return countPendingSuggestions(fieldReviewThreads(fieldName));
  }

  function fieldAppliedSuggestionCount(fieldName: string): number {
    return countAppliedSuggestions(fieldReviewThreads(fieldName));
  }

  function fieldReviewAnchors(fieldName: string) {
    return buildFieldReviewAnchors(fieldReviewThreads(fieldName), options.getDocumentReviewFocus(fieldName));
  }

  function fieldMaterializableThreads(fieldName: string): MaterializableThread[] {
    return fieldReviewThreads(fieldName).filter(
      (thread) =>
        thread.anchor &&
        thread.suggestion_kind &&
        thread.suggestion_kind !== "format" &&
        thread.status === "open" &&
        !thread.suggestion_applied_at,
    );
  }

  function activeAnchoredReviewThread(fieldName: string): ReviewThread | null {
    return readActiveAnchoredReviewThread(fieldReviewThreads(fieldName), options.getDocumentReviewFocus(fieldName));
  }

  function activeAnchoredReviewThreadIndex(fieldName: string): number {
    return readActiveAnchoredReviewThreadIndex(fieldReviewThreads(fieldName), options.getDocumentReviewFocus(fieldName));
  }

  function fieldAnchoredThreadLabel(thread: ReviewThread): string {
    return describeAnchoredThread(thread);
  }

  function nextAnchoredReviewThread(fieldName: string): ReviewThread | null {
    return activeAnchoredReviewThread(fieldName);
  }

  function fieldResolvedThreadCount(fieldName: string): number {
    return countResolvedThreads(fieldReviewThreads(fieldName));
  }

  function generalOpenThreadCount(): number {
    return countGeneralOpenThreads(options.getReviewThreadsByField());
  }

  return {
    threadAppliesToCurrentLocale,
    fieldReviewThreads,
    reviewTargetFieldLabel,
    reviewTargetScopeLabel,
    reviewTargetMatchesCurrentLocale,
    reviewTargetLocaleLabel,
    reviewBlockerSummary,
    primaryReviewBlocker,
    reviewTargetAnchorLabel,
    reviewTargetSuggestionLabel,
    reviewTargetAnchorQuote,
    reviewTargetSummaryFromTargets,
    fieldOpenThreadCount,
    fieldAnchoredOpenThreads,
    fieldAnchoredOpenThreadCount,
    fieldPendingSuggestionCount,
    fieldAppliedSuggestionCount,
    fieldReviewAnchors,
    fieldMaterializableThreads,
    activeAnchoredReviewThread,
    activeAnchoredReviewThreadIndex,
    fieldAnchoredThreadLabel,
    nextAnchoredReviewThread,
    fieldResolvedThreadCount,
    generalOpenThreadCount,
  };
}
