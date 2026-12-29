import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { getCurrentUser, login as loginRequest, type LoginRequest } from '../api/auth';
import { clearAuthToken, getAuthToken, setAuthToken } from '../api/client';

interface AuthContextValue {
  userId: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (payload: LoginRequest) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [userId, setUserId] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const logout = useCallback(() => {
    clearAuthToken();
    queryClient.removeQueries({ queryKey: ['access'] });
    setUserId(null);
  }, [queryClient]);

  const login = useCallback(async (payload: LoginRequest) => {
    const response = await loginRequest(payload);
    setAuthToken(response.token);
    queryClient.removeQueries({ queryKey: ['access'] });
    setUserId(response.user_id);
  }, [queryClient]);

  useEffect(() => {
    const token = getAuthToken();
    if (!token) {
      setIsLoading(false);
      return;
    }

    getCurrentUser()
      .then((user) => setUserId(user.user_id))
      .catch(() => logout())
      .finally(() => setIsLoading(false));
  }, [logout]);

  const value = useMemo<AuthContextValue>(
    () => ({
      userId,
      isAuthenticated: userId !== null,
      isLoading,
      login,
      logout,
    }),
    [userId, isLoading, login, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth deve ser usado dentro de AuthProvider');
  }
  return context;
}
