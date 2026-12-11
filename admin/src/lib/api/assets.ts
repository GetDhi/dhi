import { api } from "./client";

export interface Asset {
  id: string;
  space_id: string;
  filename: string;
  original_name: string;
  url: string;
  content_type: string;
  size_bytes: number;
  width?: number;
  height?: number;
  alt_text?: string;
  folder_path?: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface MediaFolder {
  id: string;
  space_id: string;
  path: string;
  created_at: string;
  updated_at: string;
}

export interface UpdateAssetInput {
  original_name?: string;
  alt_text?: string;
  folder_path?: string;
}

export interface AssetTransformOptions {
  preset?: AssetTransformPresetKey;
  width?: number;
  format?: "original" | "jpeg" | "png";
  quality?: number;
}

export type AssetTransformPresetKey = "thumb" | "card" | "detail" | "hero";

export const ASSET_TRANSFORM_PRESETS: Array<{
  key: AssetTransformPresetKey;
  label: string;
  width: number;
}> = [
  { key: "thumb", label: "Thumb", width: 320 },
  { key: "card", label: "Card", width: 640 },
  { key: "detail", label: "Detail", width: 1280 },
  { key: "hero", label: "Hero", width: 1920 },
];

export function assetUrl(asset: Asset, options?: AssetTransformOptions): string {
  const base = asset.url.startsWith("/") ? asset.url : `/${asset.url}`;
  if (!options) return base;

  const params = new URLSearchParams();
  if (options.preset) params.set("preset", options.preset);
  if (options.width && options.width > 0) params.set("width", String(options.width));
  if (options.format && options.format !== "original") params.set("format", options.format);
  if (options.quality && options.quality !== 82) params.set("quality", String(options.quality));

  const query = params.toString();
  return query ? `${base}?${query}` : base;
}

export function assetSupportsTransforms(asset: Asset): boolean {
  return asset.content_type === "image/jpeg" || asset.content_type === "image/png";
}

export const assetsApi = {
  folders: (space: string) =>
    api.get<{ folders: MediaFolder[] }>(`/spaces/${space}/assets/folders`),
  createFolder: (space: string, name: string, parentPath: string) =>
    api.post<{ folder: MediaFolder }>(`/spaces/${space}/assets/folders`, {
      name,
      parent_path: parentPath,
    }),
  updateFolder: (space: string, id: string, name: string, parentPath: string) =>
    api.patch<{ folder: MediaFolder }>(`/spaces/${space}/assets/folders/${id}`, {
      name,
      parent_path: parentPath,
    }),
  deleteFolder: (space: string, id: string) =>
    api.delete<void>(`/spaces/${space}/assets/folders/${id}`),
  move: (space: string, ids: string[], folderPath: string) =>
    api.post<void>(`/spaces/${space}/assets/move`, { asset_ids: ids, folder_path: folderPath }),
  list: (space: string) => api.get<{ assets: Asset[] }>(`/spaces/${space}/assets`),

  get: (space: string, assetId: string) =>
    api.get<{ asset: Asset }>(`/spaces/${space}/assets/${assetId}`),

  upload: (
    space: string,
    file: File,
    options?: {
      folderPath?: string;
      originalName?: string;
    },
  ) => {
    const formData = new FormData();
    formData.append("file", file);
    if (options?.folderPath) {
      formData.append("folder_path", options.folderPath);
    }
    if (options?.originalName) {
      formData.append("original_name", options.originalName);
    }
    return api.upload<{ asset: Asset }>(`/spaces/${space}/assets`, formData);
  },

  update: (space: string, assetId: string, data: UpdateAssetInput) =>
    api.patch<{ asset: Asset }>(`/spaces/${space}/assets/${assetId}`, data),

  delete: (space: string, assetId: string) =>
    api.delete<void>(`/spaces/${space}/assets/${assetId}`),
};
