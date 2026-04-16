import type { Extension, ExtensionBlockType } from "$lib/api/extensions";
import {
  extensionBlockSupportLevel,
  extensionBlockSupportMode,
  extensionBlockSupportModeLabel,
  type ExtensionBlockSupportLevel,
  type ExtensionBlockSupportMode,
  type ExtensionBlockSupportSurface,
} from "./extension-blocks";

export interface ExtensionSupportSurfaceDescriptor {
  key: ExtensionBlockSupportSurface;
  label: string;
  group: "authoring" | "governance" | "delivery" | "source";
}

export const EXTENSION_SUPPORT_SURFACES: ExtensionSupportSurfaceDescriptor[] = [
  { key: "editor_node_view", label: "Editor node", group: "authoring" },
  { key: "inspector_config", label: "Inspector", group: "authoring" },
  { key: "read_only", label: "Read-only", group: "authoring" },
  { key: "public_render", label: "Public render", group: "delivery" },
  { key: "diff", label: "Diff", group: "governance" },
  { key: "review", label: "Review", group: "governance" },
  { key: "restore", label: "Restore", group: "governance" },
  { key: "export", label: "Export", group: "delivery" },
  { key: "localization", label: "Localization", group: "governance" },
  { key: "plain_text", label: "Plain text", group: "delivery" },
  { key: "source_mode", label: "Source mode", group: "source" },
  { key: "canonical_schema", label: "Canonical schema", group: "source" },
];

export interface ExtensionSurfaceModeCounts {
  native: number;
  fallback: number;
  summary: number;
  raw_json: number;
  none: number;
}

export interface ExtensionBlockAuditStats {
  total: number;
  complete: number;
  partial: number;
  unsupported: number;
  fallbackSurfaceCount: number;
  missingSurfaceCount: number;
  surfaceCounts: Record<ExtensionBlockSupportSurface, ExtensionSurfaceModeCounts>;
}

function emptySurfaceModeCounts(): ExtensionSurfaceModeCounts {
  return {
    native: 0,
    fallback: 0,
    summary: 0,
    raw_json: 0,
    none: 0,
  };
}

function createEmptySurfaceCounts(): Record<ExtensionBlockSupportSurface, ExtensionSurfaceModeCounts> {
  return Object.fromEntries(
    EXTENSION_SUPPORT_SURFACES.map((surface) => [surface.key, emptySurfaceModeCounts()]),
  ) as Record<ExtensionBlockSupportSurface, ExtensionSurfaceModeCounts>;
}

export function auditExtensionBlocks(blocks: ExtensionBlockType[] = []): ExtensionBlockAuditStats {
  const stats: ExtensionBlockAuditStats = {
    total: blocks.length,
    complete: 0,
    partial: 0,
    unsupported: 0,
    fallbackSurfaceCount: 0,
    missingSurfaceCount: 0,
    surfaceCounts: createEmptySurfaceCounts(),
  };

  for (const block of blocks) {
    const level = extensionBlockSupportLevel(block);
    if (level === "complete") stats.complete += 1;
    else if (level === "partial") stats.partial += 1;
    else stats.unsupported += 1;

    for (const surface of EXTENSION_SUPPORT_SURFACES) {
      const mode = extensionBlockSupportMode(block, surface.key);
      stats.surfaceCounts[surface.key][mode] += 1;
      if (mode === "none") {
        stats.missingSurfaceCount += 1;
      } else if (mode !== "native") {
        stats.fallbackSurfaceCount += 1;
      }
    }
  }

  return stats;
}

export function auditExtension(extension: Extension): ExtensionBlockAuditStats {
  return auditExtensionBlocks(extension.block_types ?? []);
}

export function extensionLevelSummary(
  stats: ExtensionBlockAuditStats,
  prefix = "Editor compatibility",
): string | null {
  if (!stats.total) return null;
  const parts: string[] = [];
  if (stats.complete) parts.push(`${stats.complete} complete`);
  if (stats.partial) parts.push(`${stats.partial} partial`);
  if (stats.unsupported) parts.push(`${stats.unsupported} unsupported`);
  return parts.length ? `${prefix}: ${parts.join(" • ")}` : null;
}

export function extensionSurfaceAuditSummary(
  stats: ExtensionBlockAuditStats,
  prefix = "Support audit",
): string | null {
  if (!stats.total) return null;
  const parts: string[] = [];
  if (stats.fallbackSurfaceCount) {
    parts.push(
      `${stats.fallbackSurfaceCount} fallback surface${stats.fallbackSurfaceCount === 1 ? "" : "s"}`,
    );
  }
  if (stats.missingSurfaceCount) {
    parts.push(
      `${stats.missingSurfaceCount} missing surface${stats.missingSurfaceCount === 1 ? "" : "s"}`,
    );
  }
  return parts.length ? `${prefix}: ${parts.join(" • ")}` : `${prefix}: all declared surfaces are native`;
}

export function extensionSurfaceModeCount(
  stats: ExtensionBlockAuditStats,
  surface: ExtensionBlockSupportSurface,
  mode: ExtensionBlockSupportMode,
): number {
  return stats.surfaceCounts[surface][mode];
}

export function extensionSurfaceSummary(
  stats: ExtensionBlockAuditStats,
  surface: ExtensionBlockSupportSurface,
  prefix?: string,
): string | null {
  if (!stats.total) return null;
  const counts = stats.surfaceCounts[surface];
  const parts: string[] = [];
  for (const mode of ["native", "fallback", "summary", "raw_json", "none"] as ExtensionBlockSupportMode[]) {
    const count = counts[mode];
    if (!count) continue;
    parts.push(`${count} ${extensionBlockSupportModeLabel(mode).toLowerCase()}`);
  }
  if (!parts.length) return null;
  const label = prefix ?? surfaceDescriptor(surface)?.label ?? surface;
  return `${label}: ${parts.join(" • ")}`;
}

export function extensionSupportLevelBadgeVariant(
  level: ExtensionBlockSupportLevel,
): "default" | "secondary" | "destructive" | "outline" {
  switch (level) {
    case "complete":
      return "default";
    case "partial":
      return "secondary";
    default:
      return "destructive";
  }
}

export function extensionSupportModeBadgeVariant(
  mode: ExtensionBlockSupportMode,
): "default" | "secondary" | "destructive" | "outline" {
  switch (mode) {
    case "native":
      return "default";
    case "fallback":
    case "summary":
    case "raw_json":
      return "secondary";
    default:
      return "outline";
  }
}

export function surfaceDescriptor(
  surface: ExtensionBlockSupportSurface,
): ExtensionSupportSurfaceDescriptor | undefined {
  return EXTENSION_SUPPORT_SURFACES.find((entry) => entry.key === surface);
}

export function groupedSupportSurfaces(): Array<{
  key: ExtensionSupportSurfaceDescriptor["group"];
  label: string;
  surfaces: ExtensionSupportSurfaceDescriptor[];
}> {
  const groups: Array<{
    key: ExtensionSupportSurfaceDescriptor["group"];
    label: string;
    surfaces: ExtensionSupportSurfaceDescriptor[];
  }> = [
    { key: "authoring", label: "Authoring", surfaces: [] },
    { key: "governance", label: "Governance", surfaces: [] },
    { key: "delivery", label: "Delivery", surfaces: [] },
    { key: "source", label: "Source", surfaces: [] },
  ];

  for (const surface of EXTENSION_SUPPORT_SURFACES) {
    groups.find((group) => group.key === surface.group)?.surfaces.push(surface);
  }

  return groups;
}
