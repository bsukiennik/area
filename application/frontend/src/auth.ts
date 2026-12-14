const TOKEN_KEY = 'area-jwt'
export const API_URL = (import.meta.env.VITE_API_URL || 'http://localhost:8080').replace(/\/$/, '')

export type AuthUser = {
  id: number
  email: string
  role: string
}

export type AuthResponse = {
  token: string
  user: AuthUser
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

export async function authenticate(
  path: 'login' | 'register',
  email: string,
  password: string,
): Promise<AuthResponse> {
  let response: Response
  try {
    response = await fetch(`${API_URL}/${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    })
  } catch {
    throw new Error('Unable to reach the server')
  }

  const data = (await response.json().catch(() => null)) as
    | { token?: string; error?: string }
    | null

  if (!response.ok || !data?.token) {
    throw new Error(data?.error ?? 'Request failed')
  }

  const result = data as AuthResponse
  setToken(result.token)
  return result
}
