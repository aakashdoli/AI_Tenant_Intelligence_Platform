import { getApiClient } from "./api";
import type { AuthResponse, User } from "@/types";

export const authService = {
  async login(email: string, password: string): Promise<AuthResponse> {
    const { data } = await getApiClient().post<AuthResponse>("/auth/login", { email, password });
    localStorage.setItem("access_token", data.access_token);
    localStorage.setItem("refresh_token", data.refresh_token);
    return data;
  },

  async register(name: string, email: string, password: string, tenantId: string): Promise<AuthResponse> {
    const { data } = await getApiClient().post<AuthResponse>("/auth/register", {
      name,
      email,
      password,
      tenant_id: tenantId,
    });
    localStorage.setItem("access_token", data.access_token);
    localStorage.setItem("refresh_token", data.refresh_token);
    return data;
  },

  async me(): Promise<User> {
    const { data } = await getApiClient().get<User>("/auth/me");
    return data;
  },

  logout(): void {
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    window.location.href = "/login";
  },

  isAuthenticated(): boolean {
    return !!localStorage.getItem("access_token");
  },
};
