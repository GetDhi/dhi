import { api } from "./client";

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  avatar_url?: string;
  email_verified: boolean;
  mfa_enabled: boolean;
  mfa_enforced?: boolean;
  created_at: string;
  last_login?: string;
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

export const authApi = {
  setupStatus: () => api.get<SetupStatus>("/auth/setup-status"),

  setup: (data: { name: string; email: string; password: string }) =>
    api.post<{ user: User }>("/auth/setup", data),

  login: (data: { email: string; password: string }) =>
    api.post<LoginResponse>("/auth/login", data),

  verifyMFA: (data: { challenge_token: string; code: string }) =>
    api.post<{ user: User }>("/auth/mfa/verify", data),

  logout: () => api.post<void>("/auth/logout"),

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

  enabledProviders: () =>
    api.get<{ providers: OAuthProviderConfig[] }>("/auth/oauth/enabled"),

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

  updateProfile: (data: Partial<{ name: string; email: string }>) =>
    api.patch<{ user: User }>("/auth/profile", data),

  forgotPassword: (email: string) =>
    api.post<void>("/auth/forgot-password", { email }),

  resetPassword: (data: { token: string; password: string }) =>
    api.post<void>("/auth/reset-password", data),
};
