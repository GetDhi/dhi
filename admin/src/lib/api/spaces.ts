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

  exportSpace: (spaceSlug: string) =>
    api.get<unknown>(`/spaces/${spaceSlug}/export`),
};
