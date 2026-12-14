import { api } from "./client";
import type { Capabilities, CollectionScope } from "./permissions";
export interface Space {
  id: string;
  organization_id: string;
  name: string;
  slug: string;
  description?: string;
  role?: string;
  logo_url?: string;
  site?: SiteSettings;
  public_url?: string;
  capabilities?: Capabilities;
  current_role_scopes?: CollectionScope[];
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
    mode: "none" | "snapshot_latest" | "timeline" | "timeline_plus_live";
  };
  editor: CollectionEditorSettings;
  editor_layout?: CollectionEditorLayout;
  list_view: CollectionListViewSettings;
  form: {
    managed: boolean;
    enabled: boolean;
    success_message: string;
    redirect_url: string;
    email_notifications: boolean;
    notify_emails: string[];
    captcha: {
      enabled: boolean;
      provider: string;
      site_key: string;
      secret_key: string;
    };
  };
  comments: CollectionCommentSettings;
}
export interface CollectionListViewSettings {
  general?: CollectionViewGeneralSettings;
  table?: CollectionTableViewSettings;
  list?: CollectionLayoutViewSettings;
  grid?: CollectionLayoutViewSettings;
  kanban?: CollectionKanbanViewSettings;
  calendar?: CollectionCalendarViewSettings;
  primary_field?: string;
  visible_columns?: string[];
  default_view?: "table" | "list" | "grid" | "kanban" | "calendar";
  enabled_views?: Array<"table" | "list" | "grid" | "kanban" | "calendar">;
}
export interface CollectionViewGeneralSettings {
  primary_field?: string;
  default_view?: "table" | "list" | "grid" | "kanban" | "calendar";
  enabled_views?: Array<"table" | "list" | "grid" | "kanban" | "calendar">;
}
export interface CollectionTableViewSettings {
  visible_columns?: string[];
  pinned_columns?: string[];
  column_widths?: Record<string, number>;
  density?: "compact" | "default" | "comfortable";
}
export interface CollectionLayoutViewSettings {
  secondary_field?: string;
  visible_fields?: string[];
}
export interface CollectionKanbanViewSettings {
  secondary_field?: string;
  visible_fields?: string[];
  group_by?: string;
  date_field?: string;
}
export interface CollectionCalendarViewSettings {
  date_field?: string;
}
export interface UserCollectionViewPreference {
  general?: UserCollectionViewGeneralPreference;
  table?: CollectionTableViewSettings;
  list?: CollectionLayoutViewSettings;
  grid?: CollectionLayoutViewSettings;
  kanban?: CollectionKanbanViewSettings;
  calendar?: CollectionCalendarViewSettings;
  visible_columns?: string[];
  preferred_view?: "table" | "list" | "grid" | "kanban" | "calendar" | "";
  updated_at?: string;
}
export interface UserCollectionViewGeneralPreference {
  primary_field?: string;
  preferred_view?: "table" | "list" | "grid" | "kanban" | "calendar" | "";
}
export interface CollectionEditorSettings {
  source_modes: Array<"visual" | "source">;
  translation_completion_policy:
    "optional" | "require_all_locales_present" | "require_all_locales_live";
  node_whitelist?: string[];
}
export type CollectionEditorLayoutZone = "main" | "rail" | "advanced";
export type CollectionEditorLayoutWidth = "full" | "half";
export interface CollectionEditorLayoutField {
  name: string;
  width?: CollectionEditorLayoutWidth;
}
export interface CollectionEditorLayoutSection {
  label?: string;
  zone: CollectionEditorLayoutZone;
  fields: CollectionEditorLayoutField[];
}
export interface CollectionEditorLayout {
  sections?: CollectionEditorLayoutSection[];
}
export interface CommentPolicy {
  enabled: boolean;
  moderation_mode: "premoderated" | "auto_approve";
  replies_enabled: boolean;
  max_nesting_depth: number;
  anonymous_allowed: boolean;
  email_required: boolean;
  rate_limit: "relaxed" | "standard" | "strict";
  max_links: number;
  spam_check_enabled: boolean;
  close_after_days: number;
  require_login: boolean;
  published_only: boolean;
  emit_automation_events: boolean;
  notification_email_enabled: boolean;
}
export interface CollectionCommentSettings {
  mode: "inherit" | "custom";
  policy: CommentPolicy;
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
  placeholder?: string;
  options?: string[];
  localized?: boolean;
  target?: string;
  cardinality?: "one_to_one" | "one_to_many" | "many_to_one" | "many_to_many";
  allowed_nodes?: string[];
  read_roles?: string[];
  write_roles?: string[];
  config?: Record<string, unknown>;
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
export interface RegionalSettings {
  timezone: string;
  date_format: string;
  time_format: "12h" | "24h";
}
export interface SiteSettings {
 publication?: Record<string, unknown>;
 brand?: Record<string, unknown>;
 footer_navigation?: NavigationItem[];
 social_links?: NavigationItem[];
  regional?: RegionalSettings;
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
    settings_version?: number;
    preset_versions?: Record<string, number>;
    presets?: Record<string, Record<string, unknown>>;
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
    locales: {
      code: string;
      label: string;
      direction?: "ltr" | "rtl";
    }[];
  };
  comments: CommentPolicy;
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
  collections: {
    name: string;
    label: string;
    fields: string[];
  }[];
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
  space: {
    name: string;
    slug: string;
    description?: string;
  };
  site_settings: SiteSettings;
  extensions?: Array<{
    key: string;
    enabled: boolean;
    installed_version?: string;
    settings?: Record<string, unknown>;
  }>;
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
export interface SpaceTransferMemberMapping {
  source_user_id: string;
  email: string;
  name: string;
  role?: string;
  joined_at?: string;
  is_member: boolean;
  target_user_id?: string;
  target_name?: string;
  status: "ready" | "unresolved";
}
export interface SpaceTransferPreflight {
  source_organization_id: string;
  target_organization_id: string;
  target_organization_slug: string;
  target_organization_name: string;
  member_mappings: SpaceTransferMemberMapping[];
  unresolved_count: number;
}
export const spacesApi = {
  list: () =>
    api.get<{
      spaces: Space[];
    }>("/spaces"),
  get: (slug: string) =>
    api.get<{
      space: Space;
    }>(`/spaces/${slug}`),
  create: (data: { name: string; slug: string; template?: string }) =>
    api.post<{
      space: Space;
    }>("/spaces", data),
  createCollection: (spaceSlug: string, data: CreateCollectionInput) =>
    api.post<{
      collection: Collection;
    }>(`/spaces/${spaceSlug}/collections`, data),
  getCollections: (spaceSlug: string) =>
    api.get<{
      collections: Collection[];
    }>(`/spaces/${spaceSlug}/collections`),
  getCollection: (spaceSlug: string, name: string) =>
    api.get<{
      collection: Collection;
    }>(`/spaces/${spaceSlug}/collections/${name}`),
  updateCollection: (spaceSlug: string, name: string, data: UpdateCollectionInput) =>
    api.put<{
      collection: Collection;
    }>(`/spaces/${spaceSlug}/collections/${name}`, data),
  updateCollectionListView: (spaceSlug: string, name: string, data: CollectionListViewSettings) =>
    api.put<{
      list_view: CollectionListViewSettings;
      collection: Collection;
    }>(`/spaces/${spaceSlug}/collections/${name}/list-view`, data),
  getCollectionViewPreference: (spaceSlug: string, name: string) =>
    api.get<{
      preference: UserCollectionViewPreference;
    }>(`/spaces/${spaceSlug}/collections/${name}/view-preference`),
  updateCollectionViewPreference: (
    spaceSlug: string,
    name: string,
    data: UserCollectionViewPreference,
  ) =>
    api.put<{
      preference: UserCollectionViewPreference;
    }>(`/spaces/${spaceSlug}/collections/${name}/view-preference`, data),
  clearCollectionViewPreference: (spaceSlug: string, name: string) =>
    api.delete<void>(`/spaces/${spaceSlug}/collections/${name}/view-preference`),
  deleteCollection: (spaceSlug: string, name: string) =>
    api.delete<void>(`/spaces/${spaceSlug}/collections/${name}`),
  getTemplates: () =>
    api.get<{
      templates: Template[];
    }>("/templates"),
  // Site settings
  updateSite: (spaceSlug: string, site: Partial<SiteSettings>) =>
    api.patch<{
      space: Space;
    }>(`/spaces/${spaceSlug}/site`, { site }),
  // Domains
  listDomains: (spaceSlug: string) =>
    api.get<{
      domains: Domain[];
    }>(`/spaces/${spaceSlug}/domains`),
  createDomain: (
    spaceSlug: string,
    data: {
      domain: string;
      is_primary: boolean;
    },
  ) =>
    api.post<{
      domain: Domain;
    }>(`/spaces/${spaceSlug}/domains`, data),
  updateDomain: (
    spaceSlug: string,
    domainId: string,
    data: {
      domain: string;
      is_primary: boolean;
    },
  ) =>
    api.put<{
      domain: Domain;
    }>(`/spaces/${spaceSlug}/domains/${domainId}`, data),
  deleteDomain: (spaceSlug: string, domainId: string) =>
    api.delete<void>(`/spaces/${spaceSlug}/domains/${domainId}`),
  verifyDomain: (spaceSlug: string, domainId: string) =>
    api.post<{
      domain: Domain;
    }>(`/spaces/${spaceSlug}/domains/${domainId}/verify`, {}),
  refreshDomainHealth: (spaceSlug: string, domainId: string) =>
    api.post<{
      domain: Domain;
    }>(`/spaces/${spaceSlug}/domains/${domainId}/health`, {}),
  // Export / Import
  exportSpace: (spaceSlug: string) =>
    api.get<{
      export: SpaceExport;
    }>(`/spaces/${spaceSlug}/export`),
  validateImportSpace: (data: SpaceExport) =>
    api.post<{
      validation: ImportValidationResult;
    }>("/import/space/validate", data),
  importSpace: (data: SpaceExport) =>
    api.post<{
      space: Space;
    }>("/import/space", data),
  duplicate: (
    spaceSlug: string,
    data: {
      name: string;
      slug: string;
    },
  ) =>
    api.post<{
      space: Space;
    }>(`/spaces/${spaceSlug}/duplicate`, data),
  transferPreflight: (
    spaceSlug: string,
    data: {
      target_organization_slug: string;
    },
  ) =>
    api.post<{
      transfer: SpaceTransferPreflight;
    }>(`/spaces/${spaceSlug}/transfer/preflight`, data),
  transfer: (
    spaceSlug: string,
    data: {
      target_organization_slug: string;
    },
  ) =>
    api.post<{
      space: Space;
    }>(`/spaces/${spaceSlug}/transfer`, data),
};
