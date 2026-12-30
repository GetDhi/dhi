import type { Organization } from "./api/auth";

declare global {
  interface Window { __DHI_ADMIN__?: {base_path: string; shared: boolean; organization?: Organization} }
}
export const adminAddress = window.__DHI_ADMIN__ ?? {base_path: "/admin", shared: true};
const BASE = adminAddress.base_path;
export function adminPath(path: string): string { return `${BASE}/${path.replace(/^\//, "")}`; }
export function stripAdminPath(path: string): string {
  if (BASE && (path === BASE || path.startsWith(BASE + "/"))) return path.slice(BASE.length) || "/";
  return path;
}
export function navigate(path: string) {
  window.history.pushState({}, "", adminPath(path));
  window.dispatchEvent(new PopStateEvent("popstate"));
}
export function getPath(): string { return stripAdminPath(window.location.pathname); }
(globalThis as unknown as { navigate: typeof navigate }).navigate = navigate;
