import { api } from "./client";

import type { Capabilities } from "./permissions";

export interface Space {
  id: string;
  name: string;
  slug: string;
  description?: string;
  role?: string;
  logo_url?: string;
  site?: SiteSettings;
  capabilities?: Capabilities;
  created_at: string;
  updated_at: string;
}

export interface Collection {
  id: string;
  space_id: string;
  name: string;
  label: string;
  schema: CollectionSchema;
  settings: CollectionSettings;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface CollectionSettings {
  additional_statuses: CollectionStatus[];
  versioning: {
    mode: "full" | "latest";
  };
}

export interface CollectionStatus {
  value: string;
  label: string;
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
  cardinality?: "one_to_one" | "one_to_many" | "many_to_one" | "many_to_many";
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
  settings?: CollectionSettings;
}

export interface UpdateCollectionInput {
  label: string;
  schema: CollectionSchema;
  settings: CollectionSettings;
}

export interface SiteSettings {
  site_name: string;
  tagline: string;
  logo_url?: string;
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
  email: {
    from_name: string;
    from_email: string;
    reply_to_email: string;
    footer_text: string;
    footer_html: string;
  };
  localization: {
    enabled: boolean;
    default_locale: string;
    locales: { code: string; label: string; direction?: "ltr" | "rtl" }[];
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
  verification_host?: string;
  verification_value?: string;
  health_status: "pending" | "healthy" | "misconfigured" | "degraded";
  health_message?: string;
  last_checked_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Template {
  key: string;
  label: string;
  description: string;
  site_name: string;
  navigation: NavigationItem[];
  collections: { name: string; label: string; fields: string[] }[];
  sample_routes: string[];
  entry_count: number;
}

export interface SpaceTransferMeta {
  schema_version: number;
  exported_at: string;
  source_space?: string;
}

export interface SpaceExport {
  meta: SpaceTransferMeta;
  space: { name: string; slug: string; description?: string };
  site_settings: SiteSettings;
  collections: Collection[];
  entries: Array<{
    collection: string;
    data: Record<string, unknown>;
    status: string;
    locale: string;
    translation_key: string;
    slug: string;
  }>;
}

export interface ImportValidationResult {
  valid: boolean;
  errors?: string[];
  warnings?: string[];
  collections: number;
  entries: number;
  locales?: string[];
  suggested: {
    name: string;
    slug: string;
  };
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

  updateCollection: (
    spaceSlug: string,
    name: string,
    data: UpdateCollectionInput,
  ) =>
    api.put<{ collection: Collection }>(
      `/spaces/${spaceSlug}/collections/${name}`,
      data,
    ),

  deleteCollection: (spaceSlug: string, name: string) =>
    api.delete<void>(`/spaces/${spaceSlug}/collections/${name}`),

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

  updateDomain: (
    spaceSlug: string,
    domainId: string,
    data: { domain: string; is_primary: boolean },
  ) => api.put<{ domain: Domain }>(`/spaces/${spaceSlug}/domains/${domainId}`, data),

  deleteDomain: (spaceSlug: string, domainId: string) =>
    api.delete<void>(`/spaces/${spaceSlug}/domains/${domainId}`),

  verifyDomain: (spaceSlug: string, domainId: string) =>
    api.post<{ domain: Domain }>(`/spaces/${spaceSlug}/domains/${domainId}/verify`, {}),

  refreshDomainHealth: (spaceSlug: string, domainId: string) =>
    api.post<{ domain: Domain }>(`/spaces/${spaceSlug}/domains/${domainId}/health`, {}),

  // Export / Import
  exportSpace: (spaceSlug: string) =>
    api.get<{ export: SpaceExport }>(`/spaces/${spaceSlug}/export`),

  validateImportSpace: (data: SpaceExport) =>
    api.post<{ validation: ImportValidationResult }>("/import/space/validate", data),

  importSpace: (data: SpaceExport) =>
    api.post<{ space: Space }>("/import/space", data),
};
