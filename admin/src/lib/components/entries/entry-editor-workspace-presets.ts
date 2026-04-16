export type EntryEditorWorkspacePreset = "write" | "review" | "collaborate" | "structured" | "fullscreen";
export type EntryEditorReviewLayout = "side-by-side" | "stacked";
export type EntryEditorDocumentEditingMode = "visual" | "source";

export type EntryEditorWorkspaceOption = {
  value: EntryEditorWorkspacePreset;
  label: string;
  description: string;
  focus: string;
};

type EntryEditorWorkspaceDefinition = EntryEditorWorkspaceOption & {
  shellContainerClass: string;
  defaultCanvasWidthClass: string;
  defaultLeftRailOpen: boolean;
  defaultRightRailOpen: boolean;
  defaultPreviewOpen: boolean;
  defaultReviewSurfaceOpen: boolean;
  defaultReviewLayout: EntryEditorReviewLayout;
};

type EntryEditorPolicyLike = {
  default_workspace?: string;
  allowed_workspaces?: string[];
  preview_mode?: string;
};

type EntryEditorWorkspaceChromeState = {
  preset: EntryEditorWorkspacePreset;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
  previewOpen: boolean;
  reviewSurfaceOpen: boolean;
  reviewLayout: EntryEditorReviewLayout;
};

const WORKSPACE_PRESET_DEFINITIONS: Record<EntryEditorWorkspacePreset, EntryEditorWorkspaceDefinition> = {
  write: {
    value: "write",
    label: "Write",
    description: "Focused drafting with the canvas prioritized over surrounding chrome.",
    focus: "Draft-first",
    shellContainerClass: "max-w-[1720px]",
    defaultCanvasWidthClass: "mx-auto w-full max-w-4xl",
    defaultLeftRailOpen: false,
    defaultRightRailOpen: true,
    defaultPreviewOpen: false,
    defaultReviewSurfaceOpen: false,
    defaultReviewLayout: "side-by-side",
  },
  collaborate: {
    value: "collaborate",
    label: "Collaborate",
    description: "Presence, comments, and coordination stay visible while editing together.",
    focus: "Coordination-first",
    shellContainerClass: "max-w-[1800px]",
    defaultCanvasWidthClass: "w-full max-w-5xl",
    defaultLeftRailOpen: true,
    defaultRightRailOpen: true,
    defaultPreviewOpen: false,
    defaultReviewSurfaceOpen: false,
    defaultReviewLayout: "side-by-side",
  },
  structured: {
    value: "structured",
    label: "Structured",
    description: "Metadata, localized fields, and field-by-field editing stay front and center.",
    focus: "Field-system",
    shellContainerClass: "max-w-[1800px]",
    defaultCanvasWidthClass: "w-full max-w-6xl",
    defaultLeftRailOpen: true,
    defaultRightRailOpen: true,
    defaultPreviewOpen: false,
    defaultReviewSurfaceOpen: false,
    defaultReviewLayout: "stacked",
  },
  review: {
    value: "review",
    label: "Review",
    description: "Compare, blockers, and workflow context open by default for editorial decisions.",
    focus: "Decision-first",
    shellContainerClass: "max-w-[1800px]",
    defaultCanvasWidthClass: "w-full max-w-5xl",
    defaultLeftRailOpen: true,
    defaultRightRailOpen: true,
    defaultPreviewOpen: true,
    defaultReviewSurfaceOpen: true,
    defaultReviewLayout: "side-by-side",
  },
  fullscreen: {
    value: "fullscreen",
    label: "Fullscreen",
    description: "Minimal chrome for immersion, with side rails and review surfaces tucked away.",
    focus: "Immersive",
    shellContainerClass: "max-w-[1880px]",
    defaultCanvasWidthClass: "w-full max-w-5xl",
    defaultLeftRailOpen: false,
    defaultRightRailOpen: false,
    defaultPreviewOpen: false,
    defaultReviewSurfaceOpen: false,
    defaultReviewLayout: "side-by-side",
  },
};

const WORKSPACE_PRESET_ORDER: EntryEditorWorkspacePreset[] = [
  "write",
  "collaborate",
  "structured",
  "review",
  "fullscreen",
];

export function getEntryEditorWorkspaceDefinition(preset: EntryEditorWorkspacePreset) {
  return WORKSPACE_PRESET_DEFINITIONS[preset];
}

export function normalizeEntryEditorWorkspacePreset(
  value: string | null | undefined,
  fallback: EntryEditorWorkspacePreset = "write",
): EntryEditorWorkspacePreset {
  if (value && value in WORKSPACE_PRESET_DEFINITIONS) {
    return value as EntryEditorWorkspacePreset;
  }
  return fallback;
}

export function resolveEntryEditorWorkspacePolicy(policy: EntryEditorPolicyLike) {
  const allowedWorkspaceSet = new Set(
    (policy.allowed_workspaces ?? WORKSPACE_PRESET_ORDER).map((value) =>
      normalizeEntryEditorWorkspacePreset(value, "write"),
    ),
  );

  const availableWorkspacePresets = WORKSPACE_PRESET_ORDER
    .filter((preset) => allowedWorkspaceSet.has(preset))
    .map((preset) => WORKSPACE_PRESET_DEFINITIONS[preset]);

  const fallbackWorkspacePreset = availableWorkspacePresets[0]?.value ?? "write";
  const defaultWorkspacePreset = normalizeEntryEditorWorkspacePreset(
    policy.default_workspace,
    fallbackWorkspacePreset,
  );

  return {
    availableWorkspacePresets,
    defaultWorkspacePreset: availableWorkspacePresets.some((preset) => preset.value === defaultWorkspacePreset)
      ? defaultWorkspacePreset
      : fallbackWorkspacePreset,
  };
}

export function buildEntryEditorWorkspaceChromeState(params: {
  preset: EntryEditorWorkspacePreset;
  previewEnabled: boolean;
}): EntryEditorWorkspaceChromeState {
  const definition = getEntryEditorWorkspaceDefinition(params.preset);
  return {
    preset: definition.value,
    leftRailOpen: definition.defaultLeftRailOpen,
    rightRailOpen: definition.defaultRightRailOpen,
    previewOpen: params.previewEnabled ? definition.defaultPreviewOpen : false,
    reviewSurfaceOpen: definition.defaultReviewSurfaceOpen,
    reviewLayout: definition.defaultReviewLayout,
  };
}

export function buildEntryEditorCanvasWidthClass(params: {
  preset: EntryEditorWorkspacePreset;
  splitPreviewOpen: boolean;
  compactMode: boolean;
}) {
  if (params.compactMode) {
    return "w-full max-w-none";
  }
  if (params.splitPreviewOpen) {
    return "w-full max-w-none";
  }
  return getEntryEditorWorkspaceDefinition(params.preset).defaultCanvasWidthClass;
}

export function buildEntryEditorGridClass(params: {
  preset: EntryEditorWorkspacePreset;
  splitPreviewOpen: boolean;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
  compactMode: boolean;
}) {
  if (params.compactMode) {
    return "grid-cols-1";
  }
  if (params.preset === "fullscreen") {
    return params.splitPreviewOpen
      ? "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]"
      : "lg:grid-cols-[minmax(0,1fr)]";
  }
  if (params.leftRailOpen && params.splitPreviewOpen && params.rightRailOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
  }
  if (params.leftRailOpen && params.splitPreviewOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)]";
  }
  if (params.splitPreviewOpen && params.rightRailOpen) {
    return "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
  }
  if (params.splitPreviewOpen) {
    return "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]";
  }
  if (params.leftRailOpen && params.rightRailOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)_320px]";
  }
  if (params.leftRailOpen || params.rightRailOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)]";
  }
  return "lg:grid-cols-[minmax(0,1fr)]";
}
