import { api } from "./client";

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  avatar_url?: string;
  email_verified: boolean;
  mfa_enabled: boolean;
  created_at: string;
  last_login?: string;
}

export interface SetupStatus {
  setup_required: boolean;
}

export const authApi = {
  setupStatus: () => api.get<SetupStatus>("/auth/setup-status"),

  setup: (data: { name: string; email: string; password: string }) =>
    api.post<{ user: User }>("/auth/setup", data),

  login: (data: { email: string; password: string }) =>
    api.post<{ user: User }>("/auth/login", data),

  logout: () => api.post<void>("/auth/logout"),

  me: () => api.get<{ user: User }>("/auth/me"),

  updateProfile: (data: Partial<{ name: string; email: string }>) =>
    api.patch<{ user: User }>("/auth/profile", data),

  forgotPassword: (email: string) =>
    api.post<void>("/auth/forgot-password", { email }),

  resetPassword: (data: { token: string; password: string }) =>
    api.post<void>("/auth/reset-password", data),
};
