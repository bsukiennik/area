import Constants from 'expo-constants';
import { Platform } from 'react-native';

import { makeAuthHeader } from './auth';

const API_PORT = 8080;
const EMULATOR_HOST = Platform.OS === 'android' ? '10.0.2.2' : 'localhost';

function resolveApiBaseUrl(): string {
  const configured = Constants.expoConfig?.extra?.apiUrl as string | undefined;
  if (configured) {
    return configured.replace(/\/$/, '');
  }

  const host = Constants.expoConfig?.hostUri?.split(':')[0];
  if (host) {
    return `http://${host}:${API_PORT}`;
  }

  return `http://${EMULATOR_HOST}:${API_PORT}`;
}

export const API_BASE_URL = resolveApiBaseUrl();

export interface Credentials {
  email: string;
  password: string;
}

export interface AuthUser {
  id: number;
  email: string;
  role: string;
}

export interface AuthResponse {
  token: string;
  user: AuthUser;
}

export interface Workflow {
  id: number;
  name: string;
  description: string | null;
  trigger: string;
  condition: string | null;
  reaction: string | null;
  reaction_false: string | null;
  created_at: string;
}

export class ApiError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

function isAuthResponse(value: unknown): value is AuthResponse {
  if (typeof value !== 'object' || value === null) {
    return false;
  }

  const response = value as Partial<AuthResponse>;
  const user = response.user;

  return (
    typeof response.token === 'string' &&
    typeof user === 'object' &&
    user !== null &&
    typeof user.id === 'number' &&
    typeof user.email === 'string' &&
    typeof user.role === 'string'
  );
}

function errorMessage(value: unknown, status: number): string {
  if (typeof value === 'object' && value !== null && 'error' in value) {
    const error = (value as { error: unknown }).error;
    if (typeof error === 'string' && error.length > 0) {
      return error;
    }
  }
  return `Request failed (${status})`;
}

async function postCredentials(
  path: '/login' | '/register',
  credentials: Credentials,
): Promise<AuthResponse> {
  let response: Awaited<ReturnType<typeof fetch>>;

  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(credentials),
    });
  } catch {
    throw new ApiError('Could not reach the server. Check your connection.', 0);
  }

  let data: unknown = null;
  try {
    data = await response.json();
  } catch {
    data = null;
  }

  if (!response.ok) {
    throw new ApiError(errorMessage(data, response.status), response.status);
  }

  if (!isAuthResponse(data)) {
    throw new ApiError('Unexpected response from the server.', response.status);
  }

  return data;
}

export function login(credentials: Credentials): Promise<AuthResponse> {
  return postCredentials('/login', credentials);
}

export function register(credentials: Credentials): Promise<AuthResponse> {
  return postCredentials('/register', credentials);
}

async function authenticatedRequest<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Awaited<ReturnType<typeof fetch>>;

  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...init,
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
        ...makeAuthHeader(),
        ...init?.headers,
      },
    });
  } catch {
    throw new ApiError('Could not reach the server. Check your connection.', 0);
  }

  let data: unknown = null;
  try {
    data = await response.json();
  } catch {
    data = null;
  }

  if (!response.ok) {
    throw new ApiError(errorMessage(data, response.status), response.status);
  }

  return data as T;
}

function isWorkflow(value: unknown): value is Workflow {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const workflow = value as Partial<Workflow>;
  return (
    typeof workflow.id === 'number' &&
    typeof workflow.name === 'string' &&
    typeof workflow.trigger === 'string'
  );
}

export async function getWorkflows(): Promise<Workflow[]> {
  const data = await authenticatedRequest<unknown>('/workflows');
  if (!Array.isArray(data) || !data.every(isWorkflow)) {
    throw new ApiError('Unexpected response from the server.', 200);
  }
  return data;
}
