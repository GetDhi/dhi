import { contentApi, type Entry, type EntryContributionState, type EntryReviewState, type TranslationInfo } from "$lib/api/content";

export async function saveReviewAssigneesAction(options: {
  spaceSlug: string;
  collectionName: string;
  entry: Entry;
  selectedReviewerIds: string[];
  reviewState: EntryReviewState | null;
  requiredApprovalCount: number;
}): Promise<{ reviewState: EntryReviewState; notice: "reopened" | "updated" }> {
  const res = await contentApi.updateReviewAssignees(
    options.spaceSlug,
    options.collectionName,
    options.entry.id,
    { user_ids: options.selectedReviewerIds },
  );
  const previousStatus = options.reviewState?.status;
  const reviewState = res.review_state ?? {
    ...(options.reviewState ?? {
      entry_id: options.entry.id,
      space_id: options.entry.space_id,
      collection_id: options.entry.collection_id,
      status: "drafting",
      open_thread_count: 0,
      approval_count: 0,
      required_approvals: options.requiredApprovalCount,
      current_user_approved: false,
      approvals: [],
      decisions: [],
      assignees: [],
      updated_at: new Date().toISOString(),
    }),
    assignees: res.assignees ?? [],
  };
  return {
    reviewState,
    notice: previousStatus === "approved" && reviewState.status !== "approved" ? "reopened" : "updated",
  };
}

export async function updateEntryReviewStateAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  nextStatus: EntryReviewState["status"];
  note?: string;
}): Promise<{ reviewState: EntryReviewState; message: string; shouldSwitchToReview: boolean }> {
  const res = await contentApi.updateReviewState(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    { status: options.nextStatus, note: options.note?.trim() || undefined },
  );
  const reviewState = res.review_state;
  return {
    reviewState,
    message:
      options.nextStatus === "in_review"
        ? "Review requested"
        : options.nextStatus === "approved"
          ? reviewState.status === "approved"
            ? "Entry approved"
            : `Approval recorded (${reviewState.approval_count}/${reviewState.required_approvals})`
          : options.nextStatus === "changes_requested"
            ? "Changes requested"
            : "Review state reset",
    shouldSwitchToReview: options.nextStatus === "in_review",
  };
}

export async function updateEntryContributionStateAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  nextStatus: EntryContributionState["status"];
  note?: string;
  mergeFields?: string[];
}): Promise<{ entry?: Entry; contributionState: NonNullable<Entry["contribution_state"]>; message: string }> {
  const res = await contentApi.updateContributionState(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    { status: options.nextStatus, note: options.note?.trim() || undefined, merge_fields: options.mergeFields },
  );
  return {
    entry: res.entry,
    contributionState: res.contribution_state,
    message:
      options.nextStatus === "accepted"
        ? options.mergeFields?.length
          ? `Contribution partially merged (${options.mergeFields.length} field${options.mergeFields.length === 1 ? "" : "s"})`
          : "Contribution accepted"
        : options.nextStatus === "rejected"
          ? "Contribution rejected"
          : "Contribution moved back to proposed",
  };
}

export async function saveEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  isNew: boolean;
  entryId: string;
  payload: {
    data: Record<string, unknown>;
    status: string;
    comment_mode: "inherit" | "disabled" | "open" | "closed";
    scheduled_at: string | null;
  };
  expectedVersion?: number;
}): Promise<{ created: boolean; entry: Entry }> {
  if (options.isNew) {
    const res = await contentApi.create(options.spaceSlug, options.collectionName, options.payload);
    return { created: true, entry: res.entry };
  }
  const res = await contentApi.update(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    { ...options.payload, expected_version: options.expectedVersion },
  );
  return { created: false, entry: res.entry };
}

export async function scheduleEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  scheduledAt: string;
  expectedVersion: number;
}): Promise<Entry> {
  const res = await contentApi.schedule(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    options.scheduledAt,
    options.expectedVersion,
  );
  return res.entry;
}

export async function deleteEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
}): Promise<void> {
  await contentApi.delete(options.spaceSlug, options.collectionName, options.entryId);
}

export async function changeStatusAction(options: {
  spaceSlug: string;
  collectionName: string;
  entryId: string;
  newStatus: string;
  commentMode: "inherit" | "disabled" | "open" | "closed";
  scheduledAt: string | null;
  expectedVersion: number;
}): Promise<Entry> {
  const res = await contentApi.patch(
    options.spaceSlug,
    options.collectionName,
    options.entryId,
    {
      status: options.newStatus,
      comment_mode: options.commentMode,
      scheduled_at: options.newStatus === "scheduled" ? options.scheduledAt : null,
      expected_version: options.expectedVersion,
    },
  );
  return res.entry;
}

export async function duplicateEntryAction(options: {
  spaceSlug: string;
  collectionName: string;
  data: Record<string, unknown>;
  commentMode: "inherit" | "disabled" | "open" | "closed";
}): Promise<Entry> {
  const res = await contentApi.create(
    options.spaceSlug,
    options.collectionName,
    { data: options.data, status: "draft", comment_mode: options.commentMode, scheduled_at: null },
  );
  return res.entry;
}

export async function createTranslationAction(options: {
  spaceSlug: string;
  collectionName: string;
  sourceEntryId: string;
  locale: string;
}): Promise<Entry> {
  const res = await contentApi.createTranslation(
    options.spaceSlug,
    options.collectionName,
    {
      source_entry_id: options.sourceEntryId,
      locale: options.locale,
      status: "draft",
    },
  );
  return res.entry;
}

export function toggleSelectedId(currentIds: string[], id: string, checked: boolean): string[] {
  const next = new Set(currentIds);
  if (checked) {
    next.add(id);
  } else {
    next.delete(id);
  }
  return Array.from(next);
}

export function openTranslationComparePickerLocale(
  baseLocaleTranslation: TranslationInfo | null,
  currentLocale: string,
  compareableTranslations: TranslationInfo[],
): string {
  return baseLocaleTranslation?.locale && baseLocaleTranslation.locale !== currentLocale
    ? baseLocaleTranslation.locale
    : compareableTranslations[0]?.locale ?? "";
}
