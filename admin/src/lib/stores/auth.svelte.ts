import { authApi, type User } from "$lib/api/auth";

interface AuthState {
  user: User | null;
  loading: boolean;
  setupRequired: boolean;
  initialized: boolean;
}

const state: AuthState = $state({
  user: null,
  loading: true,
  setupRequired: false,
  initialized: false,
});

export const auth = {
  get user() {
    return state.user;
  },
  get loading() {
    return state.loading;
  },
  get setupRequired() {
    return state.setupRequired;
  },
  get initialized() {
    return state.initialized;
  },
  get isAuthenticated() {
    return state.user !== null;
  },

  async initialize() {
    state.loading = true;
    try {
      const { setup_required } = await authApi.setupStatus();
      state.setupRequired = setup_required;
      if (!setup_required) {
        try {
          const { user } = await authApi.me();
          state.user = user;
        } catch {
          state.user = null;
        }
      }
    } catch {
      state.setupRequired = false;
      state.user = null;
    } finally {
      state.loading = false;
      state.initialized = true;
    }
  },

  async login(email: string, password: string) {
    const { user } = await authApi.login({ email, password });
    state.user = user;
    state.setupRequired = false;
  },

  async setup(name: string, email: string, password: string) {
    const { user } = await authApi.setup({ name, email, password });
    state.user = user;
    state.setupRequired = false;
  },

  async logout() {
    try {
      await authApi.logout();
    } finally {
      state.user = null;
    }
  },
};
