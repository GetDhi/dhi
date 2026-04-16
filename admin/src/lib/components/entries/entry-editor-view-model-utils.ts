import type { Entry, EntryContributionState, EntryReviewState, ReviewParticipant, ReviewThread, TranslationInfo } from "$lib/api/content";
import type { Collection, CollectionField } from "$lib/api/spaces";
import type { Capabilities, CollectionScope } from "$lib/api/permissions";
import {
  canCreateCollectionEntries,
  canDeleteCollectionEntries,
  canUpdateCollectionEntries,
} from "$lib/access";

type WorkspacePreset = "write" | "review" | "collaborate" | "structured" | "fullscreen";

type WorkspaceOption = {
  value: WorkspacePreset;
  label: string;
  description: string;
};

type EditorPolicy = {
  workflow_profile?: string;
  default_workspace?: string;
  allowed_workspaces?: string[];
  source_modes?: string[];
  preview_mode?: string;
  locking_policy?: string;
  review_policy?: string;
  self_approval_policy?: string;
  review_assignment_policy?: string;
  required_approvals?: number;
  contribution_mode?: string;
  translation_completion_policy?: string;
  node_whitelist?: string[];
};

type StatusOption = {
  value: string;
  label: string;
};

export function buildTranslationViewModel(params: {
  localizationEnabled: boolean;
  collectionLocalized: boolean;
  availableLocales: { code: string; label: string; direction?: "ltr" | "rtl" }[];
  visibleFields: CollectionField[];
  entry: Entry | null;
  status: string;
  translations: TranslationInfo[];
  currentLocale: string;
  defaultLocale: string;
  editorPolicy: EditorPolicy;
}) {
  const localizationActive = params.localizationEnabled && params.collectionLocalized && params.availableLocales.length > 1;
  const localizedFields = params.visibleFields.filter((field) => field.localized);
  const sharedFields = params.visibleFields.filter((field) => !field.localized);
  const compareableTranslations = params.translations.filter((translation) => translation.locale !== params.currentLocale);
  const baseLocaleTranslation = params.entry
    ? ((params.currentLocale || params.entry.locale) === params.defaultLocale
      ? {
          entry_id: params.entry.id,
          locale: params.defaultLocale,
          status: params.status,
          slug: params.entry.slug,
        }
      : params.translations.find((translation) => translation.locale === params.defaultLocale) ?? null)
    : null;
  const missingLocales = params.availableLocales
    .filter((locale) => locale.code !== params.defaultLocale)
    .filter((locale) => !params.translations.some((translation) => translation.locale === locale.code));
  const translationCompletionPolicy: "optional" | "require_all_locales_present" | "require_all_locales_live" = params.editorPolicy.translation_completion_policy === "require_all_locales_present" ||
      params.editorPolicy.translation_completion_policy === "require_all_locales_live"
      ? params.editorPolicy.translation_completion_policy
      : "optional";
  const publishedTranslationCount = (params.entry?.status === "published" ? 1 : 0) +
    params.translations.filter((translation) => translation.status === "published").length;
  const nonLiveTranslationCount = (params.entry && params.entry.status !== "published" && params.entry.status !== "scheduled" ? 1 : 0) +
    params.translations.filter((translation) => translation.status !== "published" && translation.status !== "scheduled").length;
  const translationTargetCount = localizationActive ? params.availableLocales.length : 1;
  const firstDraftTranslation = params.translations.find((translation) => translation.status !== "published" && translation.status !== "scheduled") ?? null;
  const firstMissingTranslationLocale = missingLocales[0]?.code ?? "";
  const translationProgressLabel = `${publishedTranslationCount}/${translationTargetCount} published`;
  const localizedRichFields = params.visibleFields.filter((field) => (field.type === "document" || field.type === "blocks") && field.localized);

  let translationReadyForLive = true;
  switch (translationCompletionPolicy) {
    case "require_all_locales_present":
      translationReadyForLive = missingLocales.length === 0;
      break;
    case "require_all_locales_live":
      translationReadyForLive = missingLocales.length === 0 && nonLiveTranslationCount === 0;
      break;
    default:
      translationReadyForLive = true;
  }

  let translationHealthMessage = "";
  if (localizationActive) {
    const missing = missingLocales.length;
    const drafts = nonLiveTranslationCount;
    if (missing === 0 && drafts === 0) {
      translationHealthMessage = "Every configured locale is already live or scheduled.";
    } else if (missing > 0 && drafts > 0) {
      translationHealthMessage = `${missing} locale${missing === 1 ? "" : "s"} missing and ${drafts} locale${drafts === 1 ? "" : "s"} still not live.`;
    } else if (missing > 0) {
      translationHealthMessage = `${missing} locale${missing === 1 ? "" : "s"} still need translation coverage.`;
    } else {
      translationHealthMessage = `${drafts} locale${drafts === 1 ? "" : "s"} still need publishing or scheduling.`;
    }
  }

  return {
    localizationActive,
    localizedFields,
    sharedFields,
    compareableTranslations,
    baseLocaleTranslation,
    missingLocales,
    translationCompletionPolicy,
    publishedTranslationCount,
    nonLiveTranslationCount,
    translationTargetCount,
    firstDraftTranslation,
    firstMissingTranslationLocale,
    translationProgressLabel,
    translationReadyForLive,
    translationHealthMessage,
    localizedRichFields,
  };
}

export function buildWorkspaceViewModel(params: {
  spaceSlug: string;
  collectionName: string;
  workspacePreset: WorkspacePreset;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
  previewOpen: boolean;
  editorPolicy: EditorPolicy;
  workspacePresets: WorkspaceOption[];
}) {
  const availableWorkspacePresets = params.workspacePresets.filter((preset) =>
    (params.editorPolicy.allowed_workspaces ?? []).includes(preset.value),
  );
  const shellStorageKey = params.spaceSlug && params.collectionName
    ? `dhi:editor-shell:${params.spaceSlug}:${params.collectionName}`
    : "";
  const shellContainerClass = params.workspacePreset === "write"
    ? "max-w-[1720px]"
    : params.workspacePreset === "fullscreen"
      ? "max-w-[1880px]"
      : "max-w-[1800px]";
  const canUseSourceMode = (params.editorPolicy.source_modes ?? []).includes("source");
  const previewEnabled = params.editorPolicy.preview_mode !== "none";
  const splitPreviewOpen = previewEnabled && params.previewOpen && params.editorPolicy.preview_mode === "split";
  const inlinePreviewOpen = previewEnabled && params.previewOpen && params.editorPolicy.preview_mode === "inline";
  const canvasWidthClass = splitPreviewOpen
    ? "w-full max-w-none"
    : params.workspacePreset === "write"
      ? "mx-auto w-full max-w-4xl"
      : params.workspacePreset === "structured"
        ? "w-full max-w-6xl"
        : "w-full max-w-5xl";
  const previewModeLabel = params.editorPolicy.preview_mode === "split"
    ? "Split preview"
    : params.editorPolicy.preview_mode === "inline"
      ? "Inline preview"
      : "Preview disabled";

  let editorGridClass = "lg:grid-cols-[minmax(0,1fr)]";
  if (params.workspacePreset === "fullscreen") {
    editorGridClass = splitPreviewOpen
      ? "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]"
      : "lg:grid-cols-[minmax(0,1fr)]";
  } else if (params.leftRailOpen && splitPreviewOpen && params.rightRailOpen) {
    editorGridClass = "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
  } else if (params.leftRailOpen && splitPreviewOpen) {
    editorGridClass = "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)]";
  } else if (splitPreviewOpen && params.rightRailOpen) {
    editorGridClass = "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
  } else if (splitPreviewOpen) {
    editorGridClass = "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]";
  } else if (params.leftRailOpen && params.rightRailOpen) {
    editorGridClass = "lg:grid-cols-[260px_minmax(0,1fr)_320px]";
  } else if (params.leftRailOpen || params.rightRailOpen) {
    editorGridClass = "lg:grid-cols-[260px_minmax(0,1fr)]";
  }

  return {
    availableWorkspacePresets,
    shellStorageKey,
    shellContainerClass,
    canUseSourceMode,
    previewEnabled,
    splitPreviewOpen,
    inlinePreviewOpen,
    canvasWidthClass,
    previewModeLabel,
    editorGridClass,
  };
}

export function buildPermissionViewModel(params: {
  capabilities: Capabilities | undefined;
  collectionName: string;
  currentRoleScopes: CollectionScope[] | undefined;
  currentRoleName: string;
  entry: Entry | null;
  isNew: boolean;
  currentUserId: string;
  contributionEnabled: boolean;
  contributionStatus: EntryContributionState["status"] | null;
  canSubmitContributions: boolean;
  canManageContributions: boolean;
  editorPolicy: EditorPolicy;
  reviewState: EntryReviewState | null;
  isSystemRole: (roleName: string) => boolean;
}) {
  const canCreateEntries = canCreateCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const canUpdateEntries = canUpdateCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const canDeleteEntries = canDeleteCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const currentUserOwnsEntry = Boolean(params.currentUserId) && params.entry?.created_by === params.currentUserId;
  const canStartContribution = params.contributionEnabled && params.canSubmitContributions;
  const canManageCurrentContribution = Boolean(params.entry?.contribution_state) && params.contributionEnabled && params.canManageContributions;
  const reviewPolicyRequired = params.editorPolicy.review_policy === "required";
  const reviewAssignmentRequired = params.editorPolicy.review_assignment_policy === "required";

  let canEditCurrentEntry = false;
  if (params.isNew) {
    canEditCurrentEntry = canCreateEntries || canStartContribution;
  } else if (!canUpdateEntries) {
    canEditCurrentEntry = Boolean(params.entry) &&
      Boolean(params.currentUserId) &&
      params.canSubmitContributions &&
      params.entry?.created_by === params.currentUserId &&
      (params.contributionStatus === "proposed" || params.contributionStatus === "rejected");
  } else if (!params.isSystemRole(params.currentRoleName)) {
    canEditCurrentEntry = true;
  } else if (params.currentRoleName === "owner" || params.currentRoleName === "admin" || params.currentRoleName === "editor") {
    canEditCurrentEntry = true;
  } else {
    canEditCurrentEntry = params.currentRoleName === "author" && currentUserOwnsEntry;
  }

  let canDeleteCurrentEntry = false;
  if (!params.isNew && params.entry && canDeleteEntries) {
    if (!params.isSystemRole(params.currentRoleName)) {
      canDeleteCurrentEntry = true;
    } else if (params.currentRoleName === "owner" || params.currentRoleName === "admin" || params.currentRoleName === "editor") {
      canDeleteCurrentEntry = true;
    } else {
      canDeleteCurrentEntry = params.currentRoleName === "author" && currentUserOwnsEntry;
    }
  }

  const selfApprovalBlocked = params.editorPolicy.self_approval_policy === "disallow" &&
    Boolean(params.entry) &&
    Boolean(params.currentUserId) &&
    params.entry?.updated_by === params.currentUserId;
  const currentUserAssignedReviewer = Boolean(params.currentUserId) &&
    (params.reviewState?.assignees ?? []).some((assignee) => assignee.user_id === params.currentUserId);
  const approvalCapableReviewerCount = (params.reviewState?.assignees ?? []).filter((assignee) => assignee.can_approve).length;

  return {
    canCreateEntries,
    canUpdateEntries,
    canDeleteEntries,
    currentUserOwnsEntry,
    canStartContribution,
    canManageCurrentContribution,
    reviewPolicyRequired,
    reviewAssignmentRequired,
    canEditCurrentEntry,
    canDeleteCurrentEntry,
    selfApprovalBlocked,
    currentUserAssignedReviewer,
    approvalCapableReviewerCount,
  };
}

export function buildWorkflowViewModel(params: {
  entry: Entry | null;
  status: string;
  contributionEnabled: boolean;
  contributionStatus: EntryContributionState["status"] | null;
  reviewState: EntryReviewState | null;
  editorPolicy: EditorPolicy;
  requiredApprovalCount: number;
  openReviewThreadCount: number;
  translationReadyForLive: boolean;
  translationCompletionPolicy: "optional" | "require_all_locales_present" | "require_all_locales_live";
  missingLocales: { code: string }[];
  nonLiveTranslationCount: number;
  reviewBlockerSummary: () => string;
}) {
  const approvalCount = params.reviewState?.approval_count ?? 0;
  const currentUserApprovedReview = Boolean(params.reviewState?.current_user_approved);
  const remainingApprovals = Math.max(params.requiredApprovalCount - approvalCount, 0);
  const approvalProgressLabel = `${approvalCount} / ${params.requiredApprovalCount}`;
  const reviewReadyForLive = ((!params.editorPolicy.review_policy || params.editorPolicy.review_policy !== "required") ||
      (params.reviewState?.status === "approved" && params.openReviewThreadCount === 0)) &&
    (!params.contributionEnabled || params.contributionStatus === "accepted") &&
    params.translationReadyForLive;

  let reviewGateMessage = "";
  if (params.contributionEnabled && params.contributionStatus && params.contributionStatus !== "accepted") {
    reviewGateMessage = params.contributionStatus === "rejected"
      ? "Live publishing stays locked until this rejected contribution is reworked and accepted."
      : "Live publishing stays locked until this contribution is accepted into the editorial workflow.";
  } else if (params.translationCompletionPolicy === "require_all_locales_present" && params.missingLocales.length > 0) {
    reviewGateMessage = params.missingLocales.length === 1
      ? "Live publishing stays locked until the remaining locale is created."
      : `Live publishing stays locked until ${params.missingLocales.length} missing locales are created.`;
  } else if (params.translationCompletionPolicy === "require_all_locales_live") {
    if (params.missingLocales.length > 0) {
      reviewGateMessage = params.missingLocales.length === 1
        ? "Live publishing stays locked until the remaining locale is created."
        : `Live publishing stays locked until ${params.missingLocales.length} missing locales are created.`;
    } else if (params.nonLiveTranslationCount > 0) {
      reviewGateMessage = params.nonLiveTranslationCount === 1
        ? "Live publishing stays locked until the remaining locale is published or scheduled."
        : `Live publishing stays locked until ${params.nonLiveTranslationCount} locales are published or scheduled.`;
    }
  } else if (params.editorPolicy.review_policy === "required") {
    if (params.reviewState?.status === "in_review" && remainingApprovals > 0) {
      reviewGateMessage = remainingApprovals === 1
        ? "Live publishing stays locked until one more approval is recorded."
        : `Live publishing stays locked until ${remainingApprovals} more approvals are recorded.`;
    } else if (params.reviewState?.status !== "approved") {
      reviewGateMessage = "Live publishing stays locked until an approver marks this draft as approved.";
    } else if (params.openReviewThreadCount > 0) {
      const summary = params.reviewBlockerSummary();
      reviewGateMessage = summary
        ? (params.openReviewThreadCount === 1
          ? `Live publishing stays locked until the remaining open review thread is resolved in ${summary}.`
          : `Live publishing stays locked until ${params.openReviewThreadCount} open review threads are resolved across ${summary}.`)
        : (params.openReviewThreadCount === 1
          ? "Live publishing stays locked until the remaining open review thread is resolved."
          : `Live publishing stays locked until ${params.openReviewThreadCount} open review threads are resolved.`);
    }
  }

  const contributionStateLabel = params.contributionStatus === "proposed"
    ? "Proposed"
    : params.contributionStatus === "rejected"
      ? "Rejected"
      : params.contributionStatus === "accepted"
        ? (params.contributionEnabled ? "Accepted" : "Closed")
        : "Closed";
  const contributionStateVariant =
    params.contributionStatus === "accepted"
      ? "default"
      : params.contributionStatus === "rejected"
        ? "destructive"
        : params.contributionStatus === "proposed"
          ? "outline"
          : "secondary";
  const reviewStateLabel = params.reviewState?.status === "in_review"
    ? "In review"
    : params.reviewState?.status === "approved"
      ? "Approved"
      : params.reviewState?.status === "changes_requested"
        ? "Changes requested"
        : "Drafting";
  const reviewStateVariant =
    params.reviewState?.status === "approved"
      ? "default"
      : params.reviewState?.status === "in_review"
        ? "outline"
        : "secondary";
  const liveState = !params.entry
    ? (params.status === "published" ? "Live" : "Draft only")
    : params.entry.status === "published"
      ? "Live"
      : params.entry.status === "scheduled"
        ? "Scheduled"
        : params.entry.published_at
          ? "Changes not live"
          : "Draft only";
  const hasLiveBaseline = Boolean(params.entry?.published_at || params.entry?.status === "published");

  return {
    approvalCount,
    currentUserApprovedReview,
    remainingApprovals,
    approvalProgressLabel,
    reviewReadyForLive,
    reviewGateMessage,
    contributionStateLabel,
    contributionStateVariant,
    reviewStateLabel,
    reviewStateVariant,
    liveState,
    hasLiveBaseline,
  } as const;
}

export function buildReviewThreadViewModel(params: {
  reviewState: EntryReviewState | null;
  reviewThreads: ReviewThread[];
  visibleFields: CollectionField[];
  currentLocale: string;
  latestChangesRequestedDecision: { note?: string } | null;
  entry: Entry | null;
}) {
  const openReviewTargets = params.reviewState?.open_thread_targets ?? [];
  const openReviewThreadCount = params.reviewState?.open_thread_count ?? 0;
  const openSuggestionThreads = params.reviewThreads.filter((thread) =>
    thread.status === "open" &&
    Boolean(thread.suggested_text?.trim()),
  );
  const suggestionBlockerCount = openReviewTargets.reduce((count, target) => count + (target.suggested_count ?? 0), 0);
  const appliedSuggestionBlockerCount = openReviewTargets.reduce((count, target) => count + (target.applied_suggestion_count ?? 0), 0);
  const emphasizedCompareFields = Array.from(new Set(openReviewTargets.map((target) => target.field_name?.trim() ?? "").filter(Boolean)));
  const latestRejectedContributionDecision =
    (params.entry?.contribution_state?.decisions ?? []).find(
      (decision) => decision.to_status === "rejected" && Boolean(decision.note?.trim()),
    ) ?? null;
  return {
    latestChangesRequestedDecision: params.latestChangesRequestedDecision,
    latestRejectedContributionDecision,
    openReviewTargets,
    openReviewThreadCount,
    openSuggestionThreads,
    suggestionBlockerCount,
    appliedSuggestionBlockerCount,
    emphasizedCompareFields,
  };
}

export function buildAvailableStatuses(collection: Collection | null): StatusOption[] {
  return [
    { value: "draft", label: "Draft" },
    { value: "scheduled", label: "Scheduled" },
    { value: "published", label: "Published" },
    { value: "archived", label: "Archived" },
    ...((collection?.settings?.additional_statuses ?? []).map((item) => ({
      value: item.value,
      label: item.label,
    }))),
  ];
}
