import { adminPath } from "$lib/router";
import { api } from "$lib/api/client";
import { toast } from "./toast.svelte";

interface DemoStatus {
  enabled: boolean;
  next_reset_at?: string;
}

const state = $state({ enabled: false, nextResetAt: "", refreshing: false, resetSoon: false });

export const demo = {
  get enabled() { return state.enabled; },
  get nextResetAt() { return state.nextResetAt; },
  get refreshing() { return state.refreshing; },
  get resetSoon() { return state.resetSoon; },
  async initialize() {
    try {
      const status = await api.get<DemoStatus>("/demo");
      state.enabled = status.enabled;
      state.nextResetAt = status.next_reset_at ?? "";
    } catch { /* Regular installations may not expose demo metadata yet. */ }
  },
  async poll(authenticated: boolean) {
    if (!state.enabled) return;
    try {
      const response = await fetch("/api/v1/demo", { cache: "no-store", credentials: "same-origin" });
      if (response.status === 503) {
        state.refreshing = true;
        return;
      }
      if (!response.ok) return;
      const status: DemoStatus = await response.json();
      // Check sessions even if a short reset completed between polling intervals.
      if (authenticated) {
        const me = await fetch("/api/v1/auth/me", { cache: "no-store", credentials: "same-origin" });
        if (me.status === 401) {
          window.location.assign(adminPath("/login"));
          return;
        }
      }
      if (state.refreshing) {
        window.location.assign(adminPath("/login"));
        return;
      }
      state.nextResetAt = status.next_reset_at ?? "";
      const resetSoon = !!state.nextResetAt && Date.parse(state.nextResetAt) - Date.now() <= 5 * 60_000;
      if (authenticated && resetSoon && !state.resetSoon) {
        toast.info("Demo resets in less than 5 minutes. Your changes will be cleared.");
      }
      state.resetSoon = resetSoon;
    } catch { /* Keep the notice mounted while the server reconnects. */ }
  },
};
