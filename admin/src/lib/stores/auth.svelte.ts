import { app } from "./app.svelte";
import { authApi, type LoginResponse, type User, type RememberedAccount } from "$lib/api/auth";

import { demo } from "./demo.svelte";

interface AuthState {
 accounts: RememberedAccount[];
  user: User | null;
  loading: boolean;
  setupRequired: boolean;
  initialized: boolean;
}

const state: AuthState = $state({
  accounts: [],
  user: null,
  loading: true,
  setupRequired: false,
  initialized: false,
});

let accountsRequest = 0;

export const auth = {
  get accounts() {return state.accounts},
  setAccounts(accounts: RememberedAccount[]) {accountsRequest++; state.accounts = accounts;},
  async refreshAccounts() {const request = ++accountsRequest; const response=await authApi.accounts(); if (request === accountsRequest) state.accounts=response.accounts},
  async switchAccount(id: string) {
    const {user}=await authApi.switchAccount(id);
    const sameUser = state.user?.id === user.id;
    if (!sameUser) app.reset();
    state.user=user;
    if (sameUser && !app.spaces.length && !app.spacesLoading) await app.loadSpaces().catch(() => {});
    state.accounts = state.accounts.map(account => ({...account, current: account.id === id}));
    await auth.refreshAccounts().catch(() => {});
  },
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
    if (state.user?.id !== user?.id) app.reset();
    state.user = user;
    void auth.refreshAccounts().catch(() => {});
  },

  async initialize() {
    state.loading = true;
    try {
      const [{ setup_required }] = await Promise.all([authApi.setupStatus(), demo.initialize()]);
      state.setupRequired = setup_required;
      if (!setup_required) {
        try {
          const { user } = await authApi.me();
          if (state.user?.id !== user.id) app.reset();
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
      void auth.refreshAccounts().catch(() => {});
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
      if (state.user?.id !== response.user.id) app.reset();
      state.user = response.user;
      void auth.refreshAccounts().catch(() => {});
      state.setupRequired = false;
    }
    return response;
  },

  async completeMFALogin(challengeToken: string, code: string) {
    const { user } = await authApi.verifyMFA({
      challenge_token: challengeToken,
      code,
    });
    app.reset();
    state.user = user;
    void auth.refreshAccounts().catch(() => {});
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
    app.reset();
    state.user = user;
    void auth.refreshAccounts().catch(() => {});
    state.setupRequired = false;
  },

  async logout(all = false) {
    if (all) await authApi.logoutAll(); else await authApi.logout();
    const id = state.user?.id;
    app.reset(); state.user = null;
    state.accounts = all ? [] : state.accounts.filter(account => account.id !== id);
    await auth.refreshAccounts().catch(() => {});
  },
};
