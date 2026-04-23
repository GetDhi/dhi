import type { Entry, TranslationInfo } from "$lib/api/content";
import type { Collection, CollectionField } from "$lib/api/spaces";
import type { Capabilities, CollectionScope } from "$lib/api/permissions";
import {
  canCreateCollectionEntries,
  canDeleteCollectionEntries,
  canUpdateCollectionEntries,
} from "$lib/access";
import {
  buildEntryEditorCanvasWidthClass,
  buildEntryEditorGridClass,
  type EntryEditorWorkspacePreset,
} from "$lib/components/entries/entry-editor-workspace-presets";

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
  const localizedRichFields = params.visibleFields.filter((field) => field.type === "document" && field.localized);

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
  workspacePreset: EntryEditorWorkspacePreset;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
  previewOpen: boolean;
  compactMode: boolean;
  editorPolicy: EditorPolicy;
}) {
  const defaultWorkspacePreset: EntryEditorWorkspacePreset = "write";
  const normalizedWorkspacePreset: EntryEditorWorkspacePreset = params.workspacePreset === "fullscreen"
    ? "fullscreen"
    : "write";
  const shellStorageKey = params.spaceSlug && params.collectionName
    ? `dhi:editor-shell:${params.spaceSlug}:${params.collectionName}`
    : "";
  const shellContainerClass = normalizedWorkspacePreset === "fullscreen" ? "max-w-[1880px]" : "max-w-[1720px]";
  const canUseSourceMode = (params.editorPolicy.source_modes ?? []).includes("source");
  const previewEnabled = params.editorPolicy.preview_mode !== "none";
  const splitPreviewOpen = previewEnabled && params.previewOpen && params.editorPolicy.preview_mode === "split";
  const inlinePreviewOpen = previewEnabled && params.previewOpen && params.editorPolicy.preview_mode === "inline";
  const canvasWidthClass = buildEntryEditorCanvasWidthClass({
    preset: normalizedWorkspacePreset,
    splitPreviewOpen,
    compactMode: params.compactMode,
  });
  const previewModeLabel = params.editorPolicy.preview_mode === "split"
    ? "Split preview"
    : params.editorPolicy.preview_mode === "inline"
      ? "Inline preview"
      : "Preview disabled";
  const editorGridClass = buildEntryEditorGridClass({
    preset: normalizedWorkspacePreset,
    splitPreviewOpen,
    leftRailOpen: params.leftRailOpen,
    rightRailOpen: params.rightRailOpen,
    compactMode: params.compactMode,
  });

  return {
    availableWorkspacePresets: [],
    defaultWorkspacePreset,
    workspacePreset: normalizedWorkspacePreset,
    workspacePresetFocus: normalizedWorkspacePreset === "fullscreen" ? "Immersive" : "Editor",
    compactMode: params.compactMode,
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
  editorPolicy: EditorPolicy;
  isSystemRole: (roleName: string) => boolean;
}) {
  const canCreateEntries = canCreateCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const canUpdateEntries = canUpdateCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const canDeleteEntries = canDeleteCollectionEntries(params.capabilities, params.collectionName, params.currentRoleScopes);
  const currentUserOwnsEntry = Boolean(params.currentUserId) && params.entry?.created_by === params.currentUserId;

  let canEditCurrentEntry = false;
  if (params.isNew) {
    canEditCurrentEntry = canCreateEntries;
  } else if (!canUpdateEntries) {
    canEditCurrentEntry = false;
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

  return {
    canCreateEntries,
    canUpdateEntries,
    canDeleteEntries,
    currentUserOwnsEntry,
    canEditCurrentEntry,
    canDeleteCurrentEntry,
  };
}

export function buildWorkflowViewModel(params: {
  entry: Entry | null;
  status: string;
  editorPolicy: EditorPolicy;
  translationReadyForLive: boolean;
  translationCompletionPolicy: "optional" | "require_all_locales_present" | "require_all_locales_live";
  missingLocales: { code: string }[];
  nonLiveTranslationCount: number;
}) {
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

  let publishGateMessage = "";
  if (params.translationCompletionPolicy === "require_all_locales_present" && params.missingLocales.length > 0) {
    publishGateMessage = params.missingLocales.length === 1
      ? "Live publishing stays locked until the remaining locale is created."
      : `Live publishing stays locked until ${params.missingLocales.length} missing locales are created.`;
  } else if (params.translationCompletionPolicy === "require_all_locales_live") {
    if (params.missingLocales.length > 0) {
      publishGateMessage = params.missingLocales.length === 1
        ? "Live publishing stays locked until the remaining locale is created."
        : `Live publishing stays locked until ${params.missingLocales.length} missing locales are created.`;
    } else if (params.nonLiveTranslationCount > 0) {
      publishGateMessage = params.nonLiveTranslationCount === 1
        ? "Live publishing stays locked until the remaining locale is published or scheduled."
        : `Live publishing stays locked until ${params.nonLiveTranslationCount} locales are published or scheduled.`;
    }
  }

  return {
    publishReadyForLive: params.translationReadyForLive,
    publishGateMessage,
    liveState,
    hasLiveBaseline,
  } as const;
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
