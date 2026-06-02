import { client } from "./client";

export interface User {
  id: string;
  email: string;
  display_name: string;
  role: "user" | "admin";
  storage_quota_bytes: number;
  storage_used_bytes: number;
  created_at: string;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  expires_at: string;
  user: User;
}

export const authApi = {
  register: (email: string, password: string, display_name: string) =>
    client.post<AuthResponse>("/auth/register", { email, password, display_name }),

  login: (email: string, password: string) =>
    client.post<AuthResponse>("/auth/login", { email, password }),

  logout: (refresh_token: string) =>
    client.post("/auth/logout", { refresh_token }),

  me: () => client.get<User>("/me"),
};
