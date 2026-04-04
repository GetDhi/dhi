import { api } from "./client";

export interface Space {
  id: string;
  name: string;
  slug: string;
  description?: string;
  logo_url?: string;
  settings?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface Collection {
  id: string;
  space_id: string;
  name: string;
  label: string;
  icon?: string;
  schema: CollectionSchema;
  settings?: Record<string, unknown>;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface CollectionField {
  name: string;
  type: string;
  label: string;
  required?: boolean;
  unique?: boolean;
  default?: unknown;
  options?: unknown;
  localized?: boolean;
  target?: string;
  allowed_blocks?: string[];
  read_roles?: string[];
  write_roles?: string[];
}

export interface CollectionSchema {
  localized: boolean;
  fields: CollectionField[];
}

export interface CreateCollectionInput {
  name: string;
  label: string;
  schema: CollectionSchema;
}

export interface SiteSettings {
  site_name: string;
  tagline: string;
  posts_per_page: number;
  collections: {
    posts: string;
    pages: string;
    links: string;
  };
  navigation: NavigationItem[];
  seo: {
    title_suffix: string;
    description: string;
  };
  theme: {
    key: string;
    settings: Record<string, unknown>;
  };
  localization: {
    enabled: boolean;
    default_locale: string;
    locales: { code: string; label: string }[];
  };
}

export interface NavigationItem {
  label: string;
  url: string;
}

export interface Domain {
  id: string;
  space_id: string;
  domain: string;
  is_primary: boolean;
  verified_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Template {
  name: string;
  label: string;
  description: string;
  icon?: string;
  category?: string;
}

export const spacesApi = {
  list: () => api.get<{ spaces: Space[] }>("/spaces"),

  get: (slug: string) => api.get<{ space: Space }>(`/spaces/${slug}`),

  create: (data: { name: string; slug: string; template?: string }) =>
    api.post<{ space: Space }>("/spaces", data),

  createCollection: (spaceSlug: string, data: CreateCollectionInput) =>
    api.post<{ collection: Collection }>(
      `/spaces/${spaceSlug}/collections`,
      data,
    ),

  getCollections: (spaceSlug: string) =>
    api.get<{ collections: Collection[] }>(
      `/spaces/${spaceSlug}/collections`,
    ),

  getCollection: (spaceSlug: string, name: string) =>
    api.get<{ collection: Collection }>(
      `/spaces/${spaceSlug}/collections/${name}`,
    ),

  getTemplates: () => api.get<{ templates: Template[] }>("/templates"),

  // Site settings
  updateSite: (spaceSlug: string, site: Partial<SiteSettings>) =>
    api.patch<{ space: Space }>(`/spaces/${spaceSlug}/site`, { site }),

  // Domains
  listDomains: (spaceSlug: string) =>
    api.get<{ domains: Domain[] }>(`/spaces/${spaceSlug}/domains`),

  createDomain: (
    spaceSlug: string,
    data: { domain: string; is_primary: boolean },
  ) => api.post<{ domain: Domain }>(`/spaces/${spaceSlug}/domains`, data),

  // Export / Import
  exportSpace: (spaceSlug: string) =>
    api.get<unknown>(`/spaces/${spaceSlug}/export`),

  importSpace: (data: unknown) =>
    api.post<{ space: Space }>("/import/space", data),
};
