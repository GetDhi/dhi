import { api } from "./client";
export interface ExportRoute { path: string; kind: string }
export interface ExportOptions { site_url: string; include_assets: boolean; sitemap: boolean; routes: string[] }
export interface StaticBuild {
  id: string; status: "building" | "success" | "error"; options: ExportOptions;
  pages: number; assets: number; size: number; duration_ms: number; error: string;
  created_at: string; finished_at: string | null;
}
export interface DeployTarget {
  id: string; name: string; provider: "cloudflare" | "netlify" | "vercel";
  project: string; account: string; site_url: string; token?: string;
}
export interface Deployment {
  id: string; build_id: string; target_id: string | null; target_name: string;
  provider: string; status: "deploying" | "success" | "error"; provider_id: string;
  url: string; error: string; created_at: string; finished_at: string | null;
}
const root = (space: string) => `/spaces/${encodeURIComponent(space)}/static-export`;
export const staticExportApi = {
  routes: (s: string) => api.get<{ routes: ExportRoute[] }>(`${root(s)}/routes`),
  builds: (s: string, page = 1) => api.get<{ builds: StaticBuild[]; total: number }>(`${root(s)}/builds?page=${page}`),
  build: (s: string, o: ExportOptions) => api.post<{ build: StaticBuild }>(`${root(s)}/builds`, o),
  deleteBuild: (s: string, id: string) => api.delete(`${root(s)}/builds/${id}`),
  targets: (s: string) => api.get<{ targets: DeployTarget[] }>(`${root(s)}/targets`),
  saveTarget: (s: string, t: DeployTarget) => t.id
    ? api.put<{ target: DeployTarget }>(`${root(s)}/targets/${t.id}`, t)
    : api.post<{ target: DeployTarget }>(`${root(s)}/targets`, t),
  deleteTarget: (s: string, id: string) => api.delete(`${root(s)}/targets/${id}`),
  deployments: (s: string, page = 1) => api.get<{ deployments: Deployment[]; total: number }>(`${root(s)}/deployments?page=${page}`),
  deploy: (s: string, target: string, build: string) => api.post<{ deployment: Deployment }>(`${root(s)}/targets/${target}/deploy`, { build_id: build }),
  async download(s: string, id: string) {
    const res = await fetch(`/api/v1${root(s)}/builds/${id}/download`, { credentials: "same-origin" });
    if (!res.ok) { const body = await res.json().catch(() => null); throw new Error(body?.error || "Could not download this build"); }
    const url = URL.createObjectURL(await res.blob());
    const link = document.createElement("a"); link.href = url; link.download = `${s}-${id}.zip`; link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
};
