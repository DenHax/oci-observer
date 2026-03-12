import { API_BASE_URL } from "../config";
import type {
  AuthStatus,
  LoginRequest,
  LoginResponse,
  TreeResponse,
  LayersResponse,
  ManifestResponse,
  FilesystemResponse,
} from "./types";
import { authStorage } from "../lib/authStorage";

async function request<T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> {
  const sessionId = authStorage.getSessionId();
  const url = `${API_BASE_URL}${endpoint}`;

  const headers: HeadersInit = {
    "Content-Type": "application/json",
    ...options.headers,
  };

  if (sessionId) {
    (headers as Record<string, string>)["X-Session-ID"] = sessionId;
  }

  const response = await fetch(url, {
    ...options,
    headers,
  });

  if (!response.ok) {
    const error = await response
      .json()
      .catch(() => ({ message: "Request failed" }));
    throw new Error(error.message || `HTTP ${response.status}`);
  }

  if (response.status === 204) {
    return {} as T;
  }

  return response.json();
}

export const api = {
  auth: {
    login: (data: LoginRequest) =>
      request<LoginResponse>("/v1/auth/login", {
        method: "POST",
        body: JSON.stringify(data),
      }),

    logout: () =>
      request<void>("/v1/auth/logout", {
        method: "POST",
      }),

    status: () => request<AuthStatus>("/v1/auth/status"),
  },

  tree: {
    getRoot: (page = 1, pageSize = 20) =>
      request<TreeResponse>(`/v1/tree?page=${page}&page_size=${pageSize}`),

    getChildren: (path: string, page = 1, pageSize = 20) =>
      request<TreeResponse>(
        `/v1/tree/${encodeURIComponent(path)}?page=${page}&page_size=${pageSize}`,
      ),
  },

  layers: {
    get: (digest: string, platform?: string) => {
      const query = platform ? `?platform=${encodeURIComponent(platform)}` : "";
      return request<LayersResponse>(
        `/v1/layers/${encodeURIComponent(digest)}${query}`,
      );
    },
  },

  manifest: {
    get: (repo: string, tag: string) =>
      request<ManifestResponse>(
        `/v1/manifest/${encodeURIComponent(repo)}/${encodeURIComponent(tag)}`,
      ),
  },

  filesystem: {
    get: (repo: string, tag: string) =>
      request<FilesystemResponse>(
        `/v1/filesystem/${encodeURIComponent(repo)}/${encodeURIComponent(tag)}`,
      ),
  },
};
