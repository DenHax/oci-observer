const AUTH_KEY = 'oci_auth';

export interface StoredAuth {
  sessionId: string;
  username: string;
  registry: string;
  expiresAt: number;
}

export const authStorage = {
  get(): StoredAuth | null {
    try {
      const data = localStorage.getItem(AUTH_KEY);
      if (!data) return null;
      
      const parsed: StoredAuth = JSON.parse(data);
      if (parsed.expiresAt * 1000 < Date.now()) {
        localStorage.removeItem(AUTH_KEY);
        return null;
      }
      return parsed;
    } catch {
      return null;
    }
  },

  set(auth: StoredAuth): void {
    localStorage.setItem(AUTH_KEY, JSON.stringify(auth));
  },

  clear(): void {
    localStorage.removeItem(AUTH_KEY);
  },

  getSessionId(): string | null {
    return this.get()?.sessionId ?? null;
  }
};
