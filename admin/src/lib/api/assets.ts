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
  created_by: string;
  created_at: string;
}

export const assetsApi = {
  list: (space: string) =>
    api.get<{ assets: Asset[] }>(`/spaces/${space}/assets`),

  get: (space: string, assetId: string) =>
    api.get<{ asset: Asset }>(`/spaces/${space}/assets/${assetId}`),

  upload: (space: string, file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    return api.upload<{ asset: Asset }>(
      `/spaces/${space}/assets`,
      formData,
    );
  },
};
