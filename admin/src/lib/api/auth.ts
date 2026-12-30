import { api } from "./client";

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  is_owner: boolean;
  organization: Organization;
  avatar_url?: string;
  email_verified: boolean;
  mfa_enabled: boolean;
  mfa_enforced?: boolean;
  preferences?: UserPreferences;
  created_at: string;
  last_login?: string;
}

export interface UserPreferences {
  admin?: {
    table_density?: "compact" | "default" | "comfortable";
  };
}

export interface Organization {
  id: string;
  name: string;
  slug: string;
  description?: string;
  created_at: string;
  updated_at: string;
}

export interface OrganizationCreationResponse {user: User; mfa_enrollment_required?: boolean; enrollment_token?: string}
export interface RememberedAccount {
 id: string; email: string; name: string; organization: Organization; current: boolean;
}
export interface AdminAddressSettings {url: string; pending_url: string; verification_host: string; verification_value: string}
export interface PendingInvitation {user_id: string; email: string; name: string; is_owner: boolean; spaces: string[]; expires_at?: string}
export interface OrganizationTemplate {
  id: string;
  name: string;
  slug: string;
  description?: string;
  space_count: number;
  provider_count: number;
  created_at: string;
  updated_at: string;
}

export interface SetupStatus {
  setup_required: boolean;
}

export interface LoginResponse {
  user?: User;
  mfa_required?: boolean;
  challenge_token?: string;
  mfa_enrollment_required?: boolean;
  enrollment_token?: string;
}

export interface AuthSession {
  id: string;
  current: boolean;
  ip_address: string;
  location?: string;
  user_agent?: string;
  device: string;
  browser: string;
  created_at: string;
  last_used_at: string;
  expires_at: string;
}

export interface MFAStatus {
  enabled: boolean;
  backup_codes_remaining: number;
}

export interface MFASetup {
  setup_token: string;
  secret: string;
  secret_display: string;
  otpauth_url: string;
  backup_codes: string[];
  expires_at: string;
}

export interface OAuthProviderConfig {
  provider: string;
  label: string;
  enabled: boolean;
  client_id: string;
  client_secret_set: boolean;
  callback_url: string;
  issuer_url?: string;
  discovery_url?: string;
  supports_oidc: boolean;
  updated_at: string;
}

export interface LinkedOAuthAccount {
  provider: string;
  label: string;
  email: string;
  created_at: string;
  last_used_at?: string;
}

export interface SecurityPolicy {
  session_ttl_hours: number;
  password_min_length: number;
  require_uppercase: boolean;
  require_numbers: boolean;
  require_special: boolean;
  updated_at: string;
}

export interface OrganizationDirectory {
 organizations: Organization[];
 accounts: RememberedAccount[];
 page: number;
 page_size: number;
 total: number;
}

export const authApi = {
  searchOrganizations: (query: string, page = 1) => api.get<OrganizationDirectory>(`/auth/organizations/search?q=${encodeURIComponent(query)}&page=${page}`),
  loginOrganization: (slug: string) => api.get<{organization: Organization}>(`/auth/organizations/resolve?org=${encodeURIComponent(slug)}`),
  organizations: () =>
    api.get<{ organizations: Organization[] }>("/auth/organizations"),

  updateOrganization: (data: { name: string; description?: string }) =>
    api.patch<{ organization: Organization }>("/auth/organization", data),

  createOrganization: (data: {
    password: string;
    name: string;
    slug?: string;
    description?: string;
  }) => api.post<OrganizationCreationResponse>("/auth/organizations", data),

  organizationTemplates: () =>
    api.get<{ templates: OrganizationTemplate[] }>("/auth/organization-templates"),

  createOrganizationTemplate: (data: {
    name: string;
    slug?: string;
    description?: string;
    include_spaces: boolean;
    include_providers: boolean;
  }) =>
    api.post<{ template: OrganizationTemplate }>("/auth/organization-templates", data),

  createOrganizationFromTemplate: (
    templateId: string,
    data: { name: string; slug?: string; description?: string; password: string },
  ) =>
    api.post<OrganizationCreationResponse>(`/auth/organization-templates/${templateId}/organizations`, data),

  duplicateOrganization: (data: {
    password: string;
    name: string;
    slug?: string;
    description?: string;
    include_spaces: boolean;
    include_members: boolean;
    include_providers: boolean;
  }) => api.post<OrganizationCreationResponse>("/auth/organization/duplicate", data),

  tryDemo: () => api.post<{ user: User }>("/auth/demo"),

  setupStatus: () => api.get<SetupStatus>("/auth/setup-status"),

  setup: (data: {
    name: string;
    email: string;
    password: string;
    organization_name: string;
    organization_slug?: string;
  }) =>
    api.post<{ user: User }>("/auth/setup", data),

  login: (data: { email: string; password: string; organization_slug?: string }) =>
    api.post<LoginResponse>("/auth/login", data),

  verifyMFA: (data: { challenge_token: string; code: string }) =>
    api.post<{ user: User }>("/auth/mfa/verify", data),

  logout: () => api.post<void>("/auth/logout"),
  logoutAll: () => api.post<void>("/auth/logout-all"),
  accounts: () => api.get<{accounts: RememberedAccount[]}>("/auth/accounts"),
  switchAccount: (account_id: string) => api.post<{user: User}>("/auth/accounts/switch", {account_id}),
  adminAddress: () => api.get<AdminAddressSettings>("/auth/admin-address"),
  saveAdminAddress: (url: string) => api.put<AdminAddressSettings>("/auth/admin-address", {url}),
  verifyAdminAddress: () => api.post<AdminAddressSettings>("/auth/admin-address/verify"),
  cancelPendingAdminAddress: () => api.delete<AdminAddressSettings>("/auth/admin-address?pending=1"),
  clearAdminAddress: () => api.delete<AdminAddressSettings>("/auth/admin-address"),
  invitations: () => api.get<{invitations: PendingInvitation[]}>("/auth/invitations"),
  sendInvitation: (id: string) => api.post<{link: string; sent: boolean; error?: string}>(`/auth/invitations/${id}/send`),
  revokeInvitation: (id: string) => api.delete<void>(`/auth/invitations/${id}`),
  invitation: (token: string) => api.get<{organization: Organization; email: string; name: string; policy: SecurityPolicy}>(`/auth/invitation?token=${encodeURIComponent(token)}`),
  acceptInvitation: (token: string, password: string) => api.post<void>("/auth/invitation/accept", {token, password}),

  me: () => api.get<{ user: User }>("/auth/me"),

  mfaStatus: () => api.get<{ mfa: MFAStatus }>("/auth/mfa"),

  beginMFASetup: () => api.post<{ setup: MFASetup }>("/auth/mfa/setup"),
  beginMFAEnrollmentSetup: (enrollmentToken: string) =>
    api.post<{ setup: MFASetup }>(
      `/auth/mfa/setup?enrollment_token=${encodeURIComponent(enrollmentToken)}`,
      {},
    ),

  enableMFA: (data: { setup_token: string; code: string; enrollment_token?: string }) =>
    api.post<{ user: User; redirect_path?: string }>("/auth/mfa/enable", data),

  disableMFA: (data: { password: string; code: string }) =>
    api.post<{ user: User }>("/auth/mfa/disable", data),

  providers: () => api.get<{ providers: OAuthProviderConfig[] }>("/auth/providers"),

  updateProvider: (
    provider: string,
    data: {
      enabled: boolean;
      client_id: string;
      client_secret: string;
      issuer_url?: string;
      discovery_url?: string;
    },
  ) => api.put<{ provider: OAuthProviderConfig }>(`/auth/providers/${provider}`, data),

  enabledProviders: (query = "") =>
    api.get<{ providers: OAuthProviderConfig[] }>(`/auth/oauth/enabled${query}`),

  linkedAccounts: () =>
    api.get<{ accounts: LinkedOAuthAccount[] }>("/auth/linked-accounts"),

  unlinkAccount: (provider: string) =>
    api.delete<{ status: string }>(`/auth/linked-accounts/${provider}`),

  policy: () => api.get<{ policy: SecurityPolicy }>("/auth/policy"),

  updatePolicy: (data: {
    session_ttl_hours: number;
    password_min_length: number;
    require_uppercase: boolean;
    require_numbers: boolean;
    require_special: boolean;
  }) => api.put<{ policy: SecurityPolicy }>("/auth/policy", data),

  sessions: () => api.get<{ sessions: AuthSession[] }>("/auth/sessions"),

  revokeSession: (sessionId: string) =>
    api.delete<{ status: string }>(`/auth/sessions/${sessionId}`),

  revokeOtherSessions: () =>
    api.post<{ status: string; revoked: number }>("/auth/sessions/revoke-others"),

  updateProfile: (data: Partial<{ name: string; email: string; preferences: UserPreferences }>) =>
    api.patch<{ user: User }>("/auth/profile", data),

  forgotPassword: (email: string, organizationSlug: string) =>
    api.post<{debug_url?: string}>("/auth/forgot-password", { email, organization_slug: organizationSlug }),

  passwordResetDetails: (token: string) => api.get<{organization: Organization; email: string; policy: SecurityPolicy}>(`/auth/reset-password/details?token=${encodeURIComponent(token)}`),
  resetPassword: (data: { token: string; password: string }) =>
    api.post<void>("/auth/reset-password", {token: data.token, new_password: data.password}),
};
