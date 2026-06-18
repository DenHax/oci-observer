import { API_BASE_URL } from "../config";
import type {
  AuthStatus,
  LoginRequest,
  LoginResponse,
  TreeResponse,
  LayersResponse,
  ManifestResponse,
  ArtifactResponse,
  FilesystemLayerResponse,
  LayerStatsResponse,
  LayersUsageResponse,
  TagsResponse,
  ApiErrorResponse,
} from "./types";
import { authStorage } from "../lib/authStorage";

export class ApiError extends Error {
  code: string | null;
  status: number;

  constructor(code: string | null, status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
  }
}

const inflightMap = new Map<string, Promise<unknown>>();
const MAX_RETRIES = 3;
const REQUEST_TIMEOUT_MS = 30_000;

function getCacheKey(endpoint: string, options: RequestInit): string {
  return endpoint + JSON.stringify({ method: options.method, body: options.body });
}

async function fetchWithRetry(url: string, options: RequestInit, attempt = 0): Promise<Response> {
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);

  const externalSignal = options.signal as AbortSignal | undefined;
  const abortHandler = externalSignal
    ? () => { controller.abort(externalSignal.reason); }
    : null;
  if (abortHandler) {
    externalSignal!.addEventListener("abort", abortHandler, { once: true });
  }

  const combinedOptions = { ...options, signal: controller.signal };

  try {
    const response = await fetch(url, combinedOptions);
    return response;
  } catch (err) {
    if (attempt >= MAX_RETRIES - 1) throw err;
    if ((err as Error)?.name === "AbortError") throw err;
    await new Promise(r => setTimeout(r, Math.pow(2, attempt) * 1000));
    return fetchWithRetry(url, options, attempt + 1);
  } finally {
    clearTimeout(timeoutId);
    if (abortHandler) {
      externalSignal?.removeEventListener("abort", abortHandler);
    }
  }
}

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

  const key = getCacheKey(endpoint, options);
  if (inflightMap.has(key)) {
    return inflightMap.get(key) as Promise<T>;
  }

  const promise = (async () => {
    try {
      const response = await fetchWithRetry(url, { ...options, headers });

      if (!response.ok) {
        const errorBody: ApiErrorResponse = await response
          .json()
          .catch(() => ({ message: "Request failed" }));
        throw new ApiError(
          errorBody.code ?? null,
          response.status,
          errorBody.message || `HTTP ${response.status}`,
        );
      }

      if (response.status === 204) {
        return {} as T;
      }

      const result = await response.json();
      if (result === null || result === undefined) {
        throw new ApiError(null, response.status, "Empty response");
      }
      return result;
    } finally {
      inflightMap.delete(key);
    }
  })();

  inflightMap.set(key, promise);
  return promise;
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
    getRoot: (page = 1, pageSize = 20, search?: string) => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("page_size", String(pageSize));
      if (search) params.set("search", search);
      return request<TreeResponse>(`/v1/tree?${params}`);
    },

    getChildren: (path: string, page = 1, pageSize = 20, search?: string) => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("page_size", String(pageSize));
      if (search) params.set("search", search);
      return request<TreeResponse>(
        `/v1/tree/${encodeURIComponent(path)}?${params}`,
      );
    },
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

  artifact: {
    get: (repo: string, tag: string, platform?: string) => {
      const query = platform ? `?platform=${encodeURIComponent(platform)}` : "";
      return request<ArtifactResponse>(
        `/v1/artifact/${encodeURIComponent(repo)}/${encodeURIComponent(tag)}${query}`,
      );
    },

    getFs: (
      repo: string,
      tag: string,
      layer?: number,
      filter?: string,
      type?: string,
      mode?: 'full' | 'diff',
      page = 1,
      pageSize = 50,
      signal?: AbortSignal,
      changeType?: string,
    ) => {
      const params = new URLSearchParams();
      if (layer) params.set("layer", String(layer));
      if (filter) params.set("filter", filter);
      if (type) params.set("type", type);
      if (mode) params.set("mode", mode);
      if (changeType) params.set("change_type", changeType);
      params.set("page", String(page));
      params.set("page_size", String(pageSize));
      return request<FilesystemLayerResponse>(
        `/v1/artifact/${encodeURIComponent(repo)}/${encodeURIComponent(tag)}/fs?${params}`,
        signal ? { signal } : undefined,
      );
    },

    getLayerStats: (repo: string, tag: string, signal?: AbortSignal) =>
      request<LayerStatsResponse>(
        `/v1/artifact/${encodeURIComponent(repo)}/${encodeURIComponent(tag)}/layer-stats`,
        signal ? { signal } : undefined,
      ),

    getLayersUsage: (repo: string) =>
      request<LayersUsageResponse>(
        `/v1/artifact/${encodeURIComponent(repo)}/layers-usage`,
      ),

    getTags: (repo: string) =>
      request<TagsResponse>(
        `/v1/artifact/${encodeURIComponent(repo)}/tags`,
      ),
  },
};
