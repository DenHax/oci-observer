/* eslint-disable react-refresh/only-export-components */
import { createContext, useContext, useState, useEffect } from 'react';
import type { ReactNode } from 'react';
import { authStorage, type StoredAuth } from '../shared/lib/authStorage';
import { api } from '../shared/api/client';

interface AuthContextType {
  isAuthenticated: boolean;
  username: string | null;
  registry: string | null;
  isLoading: boolean;
  login: (registry: string, username: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [username, setUsername] = useState<string | null>(null);
  const [registry, setRegistry] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const stored = authStorage.get();
    if (stored) {
      setUsername(stored.username);
      setRegistry(stored.registry);
      setIsAuthenticated(true);
    }
    setIsLoading(false);
  }, []);

  const login = async (reg: string, user: string, pass: string) => {
    const response = await api.auth.login({
      registry: reg,
      username: user,
      password: pass,
    });

    const authData: StoredAuth = {
      sessionId: response.session_id,
      username: response.username,
      registry: response.registry,
      expiresAt: response.expires_at,
    };

    authStorage.set(authData);
    setUsername(response.username);
    setRegistry(response.registry);
    setIsAuthenticated(true);
  };

  const logout = async () => {
    try {
      await api.auth.logout();
    } finally {
      authStorage.clear();
      setIsAuthenticated(false);
      setUsername(null);
      setRegistry(null);
    }
  };

  return (
    <AuthContext.Provider value={{ isAuthenticated, username, registry, isLoading, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
};
