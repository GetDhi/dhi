import { spacesApi, type Space, type Collection } from "$lib/api/spaces";

interface AppState {
  spaces: Space[];
  currentSpace: Space | null;
  collections: Collection[];
  spacesLoading: boolean;
  collectionsLoading: boolean;
}

const state: AppState = $state({
  spaces: [],
  currentSpace: null,
  collections: [],
  spacesLoading: false,
  collectionsLoading: false,
});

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
    state.currentSpace = target;
    localStorage.setItem(SPACE_KEY, space.slug);
    await this.loadCollections();
  },

  async loadCollections() {
    if (!state.currentSpace) return;
    state.collectionsLoading = true;
    try {
      const { collections } = await spacesApi.getCollections(state.currentSpace.slug);
      state.collections = collections ?? [];
    } finally {
      state.collectionsLoading = false;
    }
  },

  updateSpaceSite(space: Space) {
    state.spaces = state.spaces.map((item) =>
      item.id === space.id ? { ...item, site: space.site, updated_at: space.updated_at } : item,
    );
    if (state.currentSpace?.id === space.id)
      state.currentSpace = {
        ...state.currentSpace,
        site: space.site,
        updated_at: space.updated_at,
      };
  },

  reset() {
    state.spaces = [];
    state.currentSpace = null;
    state.collections = [];
  },
};
