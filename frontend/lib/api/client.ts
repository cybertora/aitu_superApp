'use client';

import axios, { AxiosError, AxiosInstance, AxiosRequestConfig } from 'axios';
import { ENDPOINTS } from './endpoints';

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE ||
  (typeof window !== 'undefined' ? `${window.location.protocol}//${window.location.hostname}:8080` : 'http://localhost:8080');

// ---- in-memory token storage (access only; refresh lives in httpOnly cookie) ----
let accessToken: string | null = null;
let refreshPromise: Promise<string> | null = null;

export function setAccessToken(t: string | null) {
  accessToken = t;
  if (typeof window !== 'undefined') {
    if (t) {
      window.localStorage.setItem('aitu_access', t);
    } else {
      window.localStorage.removeItem('aitu_access');
    }
  }
}

export function getAccessToken(): string | null {
  if (accessToken) return accessToken;
  if (typeof window !== 'undefined') {
    accessToken = window.localStorage.getItem('aitu_access');
  }
  return accessToken;
}

// ---- create axios instance ----
export const api: AxiosInstance = axios.create({
  baseURL: API_BASE,
  withCredentials: true, // send refresh_token httpOnly cookie
  headers: { 'Content-Type': 'application/json' },
  timeout: 20_000,
});

// Request interceptor — attach access token.
api.interceptors.request.use((config) => {
  const t = getAccessToken();
  if (t && config.headers) {
    config.headers.Authorization = `Bearer ${t}`;
  }
  return config;
});

// Response interceptor — auto-refresh on 401 once, then retry.
api.interceptors.response.use(
  (resp) => resp,
  async (error: AxiosError) => {
    const original = error.config as AxiosRequestConfig & { _retry?: boolean };
    const status = error.response?.status;

    if (
      status === 401 &&
      original &&
      !original._retry &&
      original.url &&
      !original.url.includes(ENDPOINTS.auth.refresh) &&
      !original.url.includes(ENDPOINTS.auth.login)
    ) {
      original._retry = true;
      try {
        const newToken = await refreshAccessToken();
        if (newToken && original.headers) {
          (original.headers as Record<string, string>).Authorization = `Bearer ${newToken}`;
        }
        return api(original);
      } catch (e) {
        // refresh failed → bubble up
        setAccessToken(null);
        if (typeof window !== 'undefined' && !window.location.pathname.startsWith('/login')) {
          window.location.href = '/login';
        }
        return Promise.reject(e);
      }
    }
    return Promise.reject(error);
  },
);

async function refreshAccessToken(): Promise<string> {
  if (refreshPromise) return refreshPromise;
  refreshPromise = (async () => {
    try {
      // The gateway accepts the refresh token either from the httpOnly cookie
      // or from the request body — we rely on the cookie here.
      const resp = await axios.post(
        `${API_BASE}${ENDPOINTS.auth.refresh}`,
        {},
        { withCredentials: true },
      );
      const token = resp.data?.access_token as string | undefined;
      if (!token) throw new Error('no access_token in refresh response');
      setAccessToken(token);
      return token;
    } finally {
      refreshPromise = null;
    }
  })();
  return refreshPromise;
}

export function extractApiError(e: unknown): { message: string; code?: string; status?: number } {
  if (axios.isAxiosError(e)) {
    const data = e.response?.data as { message?: string; code?: string; error?: string } | undefined;
    return {
      message: data?.message || data?.error || e.message || 'Что-то пошло не так',
      code: data?.code,
      status: e.response?.status,
    };
  }
  if (e instanceof Error) return { message: e.message };
  return { message: 'Неизвестная ошибка' };
}
