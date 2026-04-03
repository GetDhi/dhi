const BASE = "/admin";

export function navigate(path: string) {
  const fullPath = path.startsWith(BASE) ? path : `${BASE}${path}`;
  window.history.pushState({}, "", fullPath);
  window.dispatchEvent(new PopStateEvent("popstate"));
}

export function getPath(): string {
  const pathname = window.location.pathname;
  if (pathname.startsWith(BASE)) {
    return pathname.slice(BASE.length) || "/";
  }
  return pathname;
}

// Make navigate available globally for command palette and other uses
(globalThis as unknown as { navigate: typeof navigate }).navigate = navigate;
