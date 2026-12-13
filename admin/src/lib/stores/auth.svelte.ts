import { authApi, type LoginResponse, type User } from "$lib/api/auth";

import { demo } from "./demo.svelte";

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

  setUser(user: User | null) {
    state.user = user;
  },

  async initialize() {
    state.loading = true;
    try {
      const [{ setup_required }] = await Promise.all([authApi.setupStatus(), demo.initialize()]);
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

  async login(
    email: string,
    password: string,
    organizationSlug?: string,
  ): Promise<LoginResponse> {
    const response = await authApi.login({
      email,
      password,
      organization_slug: organizationSlug,
    });
    if (response.user) {
      state.user = response.user;
      state.setupRequired = false;
    }
    return response;
  },

  async completeMFALogin(challengeToken: string, code: string) {
    const { user } = await authApi.verifyMFA({
      challenge_token: challengeToken,
      code,
    });
    state.user = user;
    state.setupRequired = false;
    return user;
  },

  async setup(
    name: string,
    email: string,
    password: string,
    organizationName: string,
    organizationSlug?: string,
  ) {
    const { user } = await authApi.setup({
      name,
      email,
      password,
      organization_name: organizationName,
      organization_slug: organizationSlug,
    });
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
