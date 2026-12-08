import type { AuthResponse, AuthUser } from './api';

export interface Session {
  token: string;
  user: AuthUser;
}

let session: Session | null = null;

export function getSession(): Session | null {
  return session;
}

export function getToken(): string | null {
  return session?.token ?? null;
}

export function setSession(response: AuthResponse): Session {
  session = { token: response.token, user: response.user };
  return session;
}

export function clearSession(): void {
  session = null;
}

export function makeAuthHeader(): { Authorization: string } | Record<string, never> {
  const token = getToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}
