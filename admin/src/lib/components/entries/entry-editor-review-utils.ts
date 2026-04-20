import type { CollectionField } from "$lib/api/spaces";
import type {
  EntryReviewState,
  ReviewSuggestionKind,
  ReviewSuggestionPayload,
  ReviewThread,
  ReviewThreadTargetSummary,
} from "$lib/api/content";

export type ReviewTarget = NonNullable<EntryReviewState["open_thread_targets"]>[number];

export type ReviewAnchorFocus = {
  from: number;
  to: number;
  requestKey: string;
} | null;

export type ReviewAnchorMarker = {
  id: string;
  from: number;
  to: number;
  status: "open" | "resolved";
  suggestionState?: "pending" | "applied";
  active?: boolean;
  quote?: string;
  suggestionKind?: ReviewSuggestionKind;
  suggestedText?: string;
  suggestionPayload?: ReviewSuggestionPayload;
  transient?: boolean;
};

export function threadHasSuggestion(
  thread: Pick<ReviewThread, "suggestion_kind" | "suggested_text" | "suggestion_payload">,
): boolean {
  return Boolean(thread.suggestion_kind || thread.suggestion_payload || thread.suggested_text);
}

export function reviewSuggestionKind(
  thread: Pick<ReviewThread, "suggestion_kind" | "suggested_text" | "suggestion_payload" | "anchor">,
): ReviewSuggestionKind | null {
  if (thread.suggestion_kind) return thread.suggestion_kind;
  if (thread.suggestion_payload) return "format";
  if (!thread.anchor) return null;
  if (typeof thread.suggested_text !== "string") return null;
  if (thread.anchor.from === thread.anchor.to) return "insert";
  if (thread.suggested_text.length === 0) return "delete";
  return "replace";
}

export function reviewSuggestionDisplayText(
  text: string | undefined,
  kind: ReviewSuggestionKind | null,
): string | undefined {
  if (kind === "delete") return undefined;
  if (typeof text !== "string") return undefined;
  if (text.length === 0) return undefined;
  if (text.trim().length === 0) {
    return text
      .replaceAll(" ", "\u2420")
      .replaceAll("\n", "\u21B5");
  }
  return text;
}

export function suggestionPayloadLabel(payload: ReviewSuggestionPayload): string {
  switch (payload.scope) {
    case "inline":
      switch (payload.style) {
        case "bold":
          return payload.enabled ? "Apply bold" : "Remove bold";
        case "italic":
          return payload.enabled ? "Apply italic" : "Remove italic";
        case "underline":
          return payload.enabled ? "Apply underline" : "Remove underline";
        case "strike":
          return payload.enabled ? "Apply strikethrough" : "Remove strikethrough";
        case "inline_code":
          return payload.enabled ? "Format as inline code" : "Remove inline code";
        case "link":
          return payload.enabled ? "Add link" : "Remove link";
      }
      break;
    case "block":
      switch (payload.style) {
        case "paragraph":
          return "Turn into paragraph";
        case "heading":
          return `Turn into heading ${payload.level ?? ""}`.trim();
        case "bullet_list":
          return "Turn into bulleted list";
        case "ordered_list":
          return "Turn into numbered list";
        case "task_list":
          return "Turn into checklist";
        case "blockquote":
          return "Turn into quote";
        case "code_block":
          return "Turn into code block";
      }
      break;
  }
  return "Formatting change";
}

export function threadAppliesToCurrentLocale(
  thread: ReviewThread,
  field: CollectionField | null,
  currentLocale: string,
): boolean {
  if (!field?.localized) return true;
  const locale = thread.locale?.trim();
  if (!locale) return true;
  return locale === currentLocale;
}

export function fieldReviewThreads(
  threadsByField: Map<string, ReviewThread[]>,
  fieldName: string,
  field: CollectionField | null,
  currentLocale: string,
): ReviewThread[] {
  return (threadsByField.get(fieldName) ?? []).filter((thread) =>
    threadAppliesToCurrentLocale(thread, field, currentLocale),
  );
}

export function fieldOpenThreadCount(threads: ReviewThread[]): number {
  return threads.filter((thread) => thread.status === "open").length;
}

export function fieldResolvedThreadCount(threads: ReviewThread[]): number {
  return threads.filter((thread) => thread.status === "resolved").length;
}

export function generalOpenThreadCount(threadsByField: Map<string, ReviewThread[]>): number {
  return (threadsByField.get("") ?? []).filter((thread) => thread.status === "open" && !thread.locale?.trim()).length;
}

export function sortAnchoredOpenThreads(threads: ReviewThread[]): ReviewThread[] {
  return threads
    .filter((thread) => thread.status === "open" && Boolean(thread.anchor))
    .sort((left, right) => {
      const suggestionDiff = Number(threadHasSuggestion(right)) - Number(threadHasSuggestion(left));
      if (suggestionDiff !== 0) return suggestionDiff;
      const appliedDiff = Number(Boolean(left.suggestion_applied_at)) - Number(Boolean(right.suggestion_applied_at));
      if (appliedDiff !== 0) return appliedDiff;
      return new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime();
    });
}

export function fieldAnchoredOpenThreadCount(threads: ReviewThread[]): number {
  return sortAnchoredOpenThreads(threads).length;
}

export function fieldPendingSuggestionCount(threads: ReviewThread[]): number {
  return sortAnchoredOpenThreads(threads).filter((thread) => threadHasSuggestion(thread) && !thread.suggestion_applied_at).length;
}

export function fieldAppliedSuggestionCount(threads: ReviewThread[]): number {
  return sortAnchoredOpenThreads(threads).filter((thread) => threadHasSuggestion(thread) && Boolean(thread.suggestion_applied_at)).length;
}

export function fieldReviewAnchors(
  threads: ReviewThread[],
  focus: ReviewAnchorFocus,
): ReviewAnchorMarker[] {
  return sortAnchoredOpenThreads(threads)
    .filter((thread) => thread.anchor)
    .map((thread) => {
      const suggestionKind = reviewSuggestionKind(thread) ?? undefined;
      return {
        suggestionKind,
        id: thread.id,
        from: thread.anchor!.from,
        to: thread.anchor!.to,
        status: thread.status as "open" | "resolved",
        suggestionState: threadHasSuggestion(thread)
          ? (thread.suggestion_applied_at ? "applied" : "pending")
          : undefined,
        active: Boolean(
          focus
          && focus.from === thread.anchor!.from
          && focus.to === thread.anchor!.to,
        ),
        quote: thread.anchor?.quote,
        suggestedText: reviewSuggestionDisplayText(thread.suggested_text, suggestionKind ?? null),
        suggestionPayload: thread.suggestion_payload,
      };
    });
}

export function activeAnchoredReviewThread(
  threads: ReviewThread[],
  focus: ReviewAnchorFocus,
): ReviewThread | null {
  const anchoredThreads = sortAnchoredOpenThreads(threads);
  if (anchoredThreads.length === 0) return null;
  if (!focus) return anchoredThreads[0];
  return anchoredThreads.find((thread) =>
    thread.anchor
    && thread.anchor.from === focus.from
    && thread.anchor.to === focus.to,
  ) ?? anchoredThreads[0];
}

export function activeAnchoredReviewThreadIndex(
  threads: ReviewThread[],
  focus: ReviewAnchorFocus,
): number {
  const currentThread = activeAnchoredReviewThread(threads, focus);
  if (!currentThread) return -1;
  return sortAnchoredOpenThreads(threads).findIndex((thread) => thread.id === currentThread.id);
}

export function fieldAnchoredThreadLabel(thread: ReviewThread): string {
  if (threadHasSuggestion(thread)) {
    return thread.suggestion_applied_at ? "Applied suggestion" : "Pending suggestion";
  }
  return "Comment";
}

export function reviewTargetFieldLabel(
  fieldName: string,
  fieldDefinition: (fieldName: string) => CollectionField | null,
): string {
  return fieldDefinition(fieldName)?.label || fieldName;
}

export function reviewTargetScopeLabel(
  target: ReviewTarget,
  fieldDefinition: (fieldName: string) => CollectionField | null,
): string {
  if (target.field_name?.trim()) {
    return reviewTargetFieldLabel(target.field_name, fieldDefinition);
  }
  return "Entry feedback";
}

export function reviewTargetMatchesCurrentLocale(target: ReviewTarget, currentLocale: string): boolean {
  const locale = target.locale?.trim();
  if (!locale) return true;
  return locale === currentLocale;
}

export function reviewTargetLocaleLabel(target: ReviewTarget, getLocaleLabel: (code: string) => string): string {
  const locale = target.locale?.trim();
  if (!locale) return "Shared";
  return getLocaleLabel(locale);
}

export function reviewBlockerSummary(
  targets: ReviewTarget[],
  fieldDefinition: (fieldName: string) => CollectionField | null,
): string {
  const labels = targets
    .slice(0, 2)
    .map((target) => reviewTargetScopeLabel(target, fieldDefinition));
  const remaining = targets.length - labels.length;
  return remaining > 0 ? `${labels.join(", ")} +${remaining} more` : labels.join(", ");
}

export function primaryReviewBlocker(targets: ReviewTarget[], currentLocale: string): ReviewTarget | null {
  return targets.find((target) => reviewTargetMatchesCurrentLocale(target, currentLocale)) ?? targets[0] ?? null;
}

export function reviewTargetAnchorLabel(target: ReviewTarget): string | null {
  if (!target.anchored_count) return null;
  return target.anchored_count === 1 ? "1 anchored blocker" : `${target.anchored_count} anchored blockers`;
}

export function reviewTargetSuggestionLabel(target: ReviewTarget): string | null {
  const labels: string[] = [];
  if (target.suggested_count) {
    labels.push(target.suggested_count === 1 ? "1 pending suggestion" : `${target.suggested_count} pending suggestions`);
  }
  if (target.applied_suggestion_count) {
    labels.push(target.applied_suggestion_count === 1 ? "1 applied suggestion" : `${target.applied_suggestion_count} applied suggestions`);
  }
  return labels.length > 0 ? labels.join(" · ") : null;
}

export function reviewTargetAnchorQuote(target: ReviewTarget): string {
  return target.anchor_quote?.trim() ?? "";
}

export function reviewTargetSummaryFromTargets(
  targets: ReviewThreadTargetSummary[] | undefined,
  fieldDefinition: (fieldName: string) => CollectionField | null,
): string {
  const labels = (targets ?? [])
    .slice(0, 2)
    .map((target) => {
      const summaries = [reviewTargetAnchorLabel(target), reviewTargetSuggestionLabel(target)].filter(Boolean);
      const scope = reviewTargetScopeLabel(target, fieldDefinition);
      return summaries.length > 0 ? `${scope} · ${summaries.join(" · ")}` : scope;
    });
  const remaining = Math.max((targets ?? []).length - labels.length, 0);
  return remaining > 0 ? `${labels.join(", ")} +${remaining} more` : labels.join(", ");
}

export function reviewDecisionLabel(status: EntryReviewState["status"] | null): string {
  switch (status) {
    case "in_review":
      return "Request review";
    case "approved":
      return "Approve";
    case "changes_requested":
      return "Request changes";
    case "drafting":
      return "Move to drafting";
    default:
      return "Update review state";
  }
}

export function reviewDecisionDescription(status: EntryReviewState["status"] | null): string {
  switch (status) {
    case "in_review":
      return "Add optional context for reviewers before moving this draft into review.";
    case "approved":
      return "Record an optional approval note to explain what changed or what was validated.";
    case "changes_requested":
      return "Leave a clear review note so the author knows what needs to change next. This note is required.";
    case "drafting":
      return "Add optional context about why this entry is moving back to drafting.";
    default:
      return "Add an optional note for the review timeline.";
  }
}

export function reviewDecisionNoteRequired(status: EntryReviewState["status"] | null): boolean {
  return status === "changes_requested";
}

export function reviewDecisionBadge(status: EntryReviewState["status"]): "default" | "secondary" | "outline" {
  switch (status) {
    case "approved":
      return "default";
    case "in_review":
      return "outline";
    case "changes_requested":
      return "secondary";
    default:
      return "secondary";
  }
}

export function reviewDecisionTimelineLabel(status: EntryReviewState["status"]): string {
  switch (status) {
    case "in_review":
      return "Review requested";
    case "approved":
      return "Approved";
    case "changes_requested":
      return "Changes requested";
    default:
      return "Moved to drafting";
  }
}

export function firstVisibleBlockingCompareField(
  emphasizedCompareFields: string[],
  visibleFields: CollectionField[],
): string {
  return emphasizedCompareFields.find((fieldName) => visibleFields.some((field) => field.name === fieldName)) ?? "";
}

export function preferredCompareField(options: {
  focusFieldName?: string;
  compareFocusedField: string;
  selectedReviewField: string;
  emphasizedCompareFields: string[];
  visibleFields: CollectionField[];
}): string {
  const focusFieldName = options.focusFieldName ?? "";
  if (focusFieldName && options.visibleFields.some((field) => field.name === focusFieldName)) {
    return focusFieldName;
  }
  if (options.compareFocusedField && options.visibleFields.some((field) => field.name === options.compareFocusedField)) {
    return options.compareFocusedField;
  }
  if (options.selectedReviewField && options.visibleFields.some((field) => field.name === options.selectedReviewField)) {
    return options.selectedReviewField;
  }
  return firstVisibleBlockingCompareField(options.emphasizedCompareFields, options.visibleFields);
}

export function reviewRecoverySummaryLabel(options: {
  openReviewTargets: ReviewTarget[];
  fieldDefinition: (fieldName: string) => CollectionField | null;
  latestChangesRequestedNote: string;
  hasLiveBaseline: boolean;
  appliedSuggestionBlockerCount: number;
}): string {
  if (options.openReviewTargets.length > 0) {
    const summary = reviewBlockerSummary(options.openReviewTargets, options.fieldDefinition);
    const blockerMessage = summary
      ? `Resolve feedback in ${summary} before the next approval or live step.`
      : "Resolve the remaining review blockers before the next approval or live step.";
    if (options.appliedSuggestionBlockerCount > 0) {
      return `${blockerMessage} ${options.appliedSuggestionBlockerCount} suggestion${options.appliedSuggestionBlockerCount === 1 ? " is" : "s are"} already applied in the draft.`;
    }
    return blockerMessage;
  }
  if (options.latestChangesRequestedNote.trim()) {
    return options.latestChangesRequestedNote.trim();
  }
  if (options.hasLiveBaseline) {
    return "Compare the working draft against the live baseline before requesting review or sending it live.";
  }
  return "Continue the next review step for this draft.";
}
