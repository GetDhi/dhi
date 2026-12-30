import { api } from "./client";
// Members
export interface Member {
  invitation_pending?: boolean;
  user_id: string;
  email: string;
  name: string;
  role: string;
  joined_at: string;
  is_current: boolean;
  mfa_enabled: boolean;
  mfa_required: boolean;
  mfa_compliant: boolean;
  mfa_requirement_source?: string;
  mfa_override: "inherit" | "required" | "not_required";
}
export interface MFAPolicy {
  mode: "optional" | "admins_and_above" | "selected_roles" | "all_members";
  required_roles: string[];
  updated_at: string;
}
// Roles
export interface Capabilities {
  manage_site: boolean;
  manage_domains: boolean;
  manage_members: boolean;
  manage_collections: boolean;
  manage_api_keys: boolean;
  manage_roles: boolean;
  manage_assets: boolean;
  manage_entries: boolean;
  publish_entries: boolean;
  schedule_entries: boolean;
  restore_versions: boolean;
  moderate_comments: boolean;
  manage_subscribers: boolean;
  send_newsletters: boolean;
  manage_automation: boolean;
  view_audit_logs: boolean;
  export_data: boolean;
  read_admin: boolean;
}
export interface Role {
  name: string;
  label: string;
  description: string;
  capabilities: Capabilities;
  collection_scopes?: CollectionScope[];
  is_system: boolean;
}
export interface CollectionPermissions {
  create: boolean;
  read: boolean;
  update: boolean;
  delete: boolean;
}
export type FieldAccessLevel = "hidden" | "read" | "write";
export interface CollectionScope {
  collection: string;
  permissions: CollectionPermissions;
  field_access?: Record<string, FieldAccessLevel>;
}
// API Keys
export interface ApiKey {
  id: string;
  space_id: string;
  name: string;
  role: string;
  read_only: boolean;
  allowed_collections: string[];
  created_by: string;
  last_used_at?: string;
  expires_at?: string;
  created_at: string;
  token?: string; // only returned on creation
}
export const permissionsApi = {
  // Members
  listMembers: (space: string) =>
    api.get<{
      members: Member[];
    }>(`/spaces/${space}/members`),
  mfaPolicy: (space: string) =>
    api.get<{
      policy: MFAPolicy;
    }>(`/spaces/${space}/mfa-policy`),
  updateMFAPolicy: (
    space: string,
    data: {
      mode: MFAPolicy["mode"];
      required_roles: string[];
    },
  ) =>
    api.put<{
      policy: MFAPolicy;
    }>(`/spaces/${space}/mfa-policy`, data),
  addMember: (
    space: string,
    data: {
      email: string;
      role: string;
    },
  ) =>
    api.post<{
      member: Member;
    }>(`/spaces/${space}/members`, data),
  updateMemberRole: (
    space: string,
    userId: string,
    data: {
      role: string;
    },
  ) => api.patch<void>(`/spaces/${space}/members/${userId}`, data),
  updateMemberMFAOverride: (
    space: string,
    userId: string,
    data: {
      override: Member["mfa_override"];
    },
  ) => api.patch<void>(`/spaces/${space}/members/${userId}/mfa-override`, data),
  removeMember: (space: string, userId: string) =>
    api.delete<void>(`/spaces/${space}/members/${userId}`),
  // Roles
  listRoles: (space: string) =>
    api.get<{
      roles: Role[];
      assignable_roles: string[];
    }>(`/spaces/${space}/roles`),
  createRole: (
    space: string,
    data: {
      name: string;
      label: string;
      description: string;
      capabilities: Capabilities;
      collection_scopes?: CollectionScope[];
    },
  ) =>
    api.post<{
      role: Role;
    }>(`/spaces/${space}/roles`, data),
  updateRole: (
    space: string,
    roleName: string,
    data: {
      label: string;
      description: string;
      capabilities: Capabilities;
      collection_scopes?: CollectionScope[];
    },
  ) =>
    api.put<{
      role: Role;
    }>(`/spaces/${space}/roles/${roleName}`, data),
  updateRoleScopes: (
    space: string,
    roleName: string,
    data: {
      collection_scopes: CollectionScope[];
    },
  ) =>
    api.put<{
      role: Role;
    }>(`/spaces/${space}/roles/${roleName}/scopes`, data),
  deleteRole: (space: string, roleName: string) =>
    api.delete<void>(`/spaces/${space}/roles/${roleName}`),
  // API Keys
  listApiKeys: (space: string) =>
    api.get<{
      api_keys: ApiKey[];
    }>(`/spaces/${space}/api-keys`),
  createApiKey: (
    space: string,
    data: {
      name: string;
      role: string;
      read_only: boolean;
      allowed_collections?: string[];
      expires_at?: string;
    },
  ) =>
    api.post<{
      api_key: ApiKey;
    }>(`/spaces/${space}/api-keys`, data),
  revokeApiKey: (space: string, keyId: string) =>
    api.delete<void>(`/spaces/${space}/api-keys/${keyId}`),
};
