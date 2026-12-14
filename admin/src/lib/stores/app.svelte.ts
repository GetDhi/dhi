import { spacesApi, type Space, type Collection } from "$lib/api/spaces";

interface AppState {
  spaces: Space[];
  currentSpace: Space | null;
  collections: Collection[];
  spacesLoading: boolean;
  collectionsLoading: boolean;
  collectionsError: string;
}

const state: AppState = $state({
  spaces: [],
  currentSpace: null,
  collections: [],
  spacesLoading: false,
  collectionsLoading: false,
  collectionsError: "",
});

let collectionsLoadToken = 0;
let pendingCollections: { slug: string; promise: Promise<Collection[]> } | null = null;

const SPACE_KEY = "dhi:currentSpace";

export const app = {
  get spaces() {
    return state.spaces;
  },
  get currentSpace() {
    return state.currentSpace;
  },
  get collections() {
    return state.collections;
  },
  get spacesLoading() {
    return state.spacesLoading;
  },
  get collectionsLoading() {
    return state.collectionsLoading;
  },

  get collectionsError() {
    return state.collectionsError;
  },

  async loadSpaces() {
    state.spacesLoading = true;
    try {
      const { spaces } = await spacesApi.list();
      state.spaces = spaces ?? [];

      if (state.spaces.length > 0 && !state.currentSpace) {
        const saved = localStorage.getItem(SPACE_KEY);
        const match = saved ? state.spaces.find((s) => s.slug === saved) : null;
        await this.switchSpace(match ?? state.spaces[0]);
      }
    } finally {
      state.spacesLoading = false;
    }
  },

  async switchSpace(space: Space) {
    const target =
      state.currentSpace?.slug === space.slug && state.currentSpace.capabilities
        ? state.currentSpace
        : (await spacesApi.get(space.slug)).space;
    if (state.currentSpace?.slug !== target.slug) {
      state.collections = [];
      state.collectionsError = "";
    }
    state.currentSpace = target;
    localStorage.setItem(SPACE_KEY, space.slug);
    // Collection failures have an inline retry in the sidebar and access editors.
    await this.loadCollections().catch(() => {});
  },

  loadCollections(): Promise<Collection[]> {
    const slug = state.currentSpace?.slug;
    if (!slug) return Promise.resolve([]);
    if (pendingCollections?.slug === slug) return pendingCollections.promise;
    const token = ++collectionsLoadToken;
    state.collectionsLoading = true;
    state.collectionsError = "";
    const promise: Promise<Collection[]> = spacesApi
      .getCollections(slug)
      .then(({ collections }) => {
        const items = collections ?? [];
        if (token === collectionsLoadToken && state.currentSpace?.slug === slug)
          state.collections = items;
        return items;
      })
      .catch((error) => {
        if (token === collectionsLoadToken && state.currentSpace?.slug === slug)
          state.collectionsError = "Collections could not be loaded.";
        throw error;
      })
      .finally(() => {
        if (token === collectionsLoadToken) state.collectionsLoading = false;
        if (pendingCollections?.promise === promise) pendingCollections = null;
      });
    pendingCollections = { slug, promise };
    return promise;
  },

  updateSpaceAccess(space: Space) {
    state.spaces = state.spaces.map((item) =>
      item.id === space.id
        ? {
            ...item,
            role: space.role,
            capabilities: space.capabilities,
            current_role_scopes: space.current_role_scopes,
          }
        : item,
    );
    if (state.currentSpace?.id === space.id)
      state.currentSpace = {
        ...state.currentSpace,
        role: space.role,
        capabilities: space.capabilities,
        current_role_scopes: space.current_role_scopes,
      };
  },

  async refreshWebsiteURL() {
    const slug = state.currentSpace?.slug;
    if (!slug) return;
    const { space } = await spacesApi.get(slug);
    if (state.currentSpace?.slug === slug) state.currentSpace.public_url = space.public_url;
    state.spaces = state.spaces.map((item) =>
      item.slug === slug ? { ...item, public_url: space.public_url } : item,
    );
  },

  updateSpaceSite(space: Space) {
    state.spaces = state.spaces.map((item) =>
      item.id === space.id
        ? { ...item, site: space.site, public_url: space.public_url, updated_at: space.updated_at }
        : item,
    );
    if (state.currentSpace?.id === space.id)
      state.currentSpace = {
        ...state.currentSpace,
        site: space.site,
        public_url: space.public_url,
        updated_at: space.updated_at,
      };
  },

  reset() {
    collectionsLoadToken++;
    pendingCollections = null;
    state.collectionsLoading = false;
    state.collectionsError = "";
    state.spaces = [];
    state.currentSpace = null;
    state.collections = [];
  },
};
