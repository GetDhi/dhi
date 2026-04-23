export type EntryEditorWorkspacePreset = "write" | "fullscreen";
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
};

type EntryEditorPolicyLike = {
  default_workspace?: string;
  allowed_workspaces?: string[];
};

type EntryEditorWorkspaceChromeState = {
  preset: EntryEditorWorkspacePreset;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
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
  },
  fullscreen: {
    value: "fullscreen",
    label: "Fullscreen",
    description: "Minimal chrome for immersion, with side rails tucked away.",
    focus: "Immersive",
    shellContainerClass: "max-w-[1880px]",
    defaultCanvasWidthClass: "w-full max-w-5xl",
    defaultLeftRailOpen: false,
    defaultRightRailOpen: false,
  },
};

const WORKSPACE_PRESET_ORDER: EntryEditorWorkspacePreset[] = [
  "write",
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
}): EntryEditorWorkspaceChromeState {
  const definition = getEntryEditorWorkspaceDefinition(params.preset);
  return {
    preset: definition.value,
    leftRailOpen: definition.defaultLeftRailOpen,
    rightRailOpen: definition.defaultRightRailOpen,
  };
}

export function buildEntryEditorCanvasWidthClass(params: {
  preset: EntryEditorWorkspacePreset;
  compactMode: boolean;
}) {
  if (params.compactMode) {
    return "w-full max-w-none";
  }
  return getEntryEditorWorkspaceDefinition(params.preset).defaultCanvasWidthClass;
}

export function buildEntryEditorGridClass(params: {
  preset: EntryEditorWorkspacePreset;
  leftRailOpen: boolean;
  rightRailOpen: boolean;
  compactMode: boolean;
}) {
  if (params.compactMode) {
    return "grid-cols-1";
  }
  if (params.preset === "fullscreen") {
    return "lg:grid-cols-[minmax(0,1fr)]";
  }
  if (params.leftRailOpen && params.rightRailOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)_320px]";
  }
  if (params.leftRailOpen || params.rightRailOpen) {
    return "lg:grid-cols-[260px_minmax(0,1fr)]";
  }
  return "lg:grid-cols-[minmax(0,1fr)]";
}
