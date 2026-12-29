import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { MenuProps } from 'antd';
import { api } from './client';
import { useAuth } from '../auth/AuthContext';
import { REGISTERED_SCREEN_CODES, screenCodeFromMenuKey } from '../components/layout/menuItems';

type MenuItem = Required<MenuProps>['items'][number];

function normalizePathname(pathname: string): string {
  return pathname === '/' ? '/' : pathname.replace(/\/+$/, '');
}

export const HOME_SCREEN_ID = 1;
export const HOME_SCREEN_CODE = '/';

export function isHomeScreen(screen: Pick<AppScreen, 'id' | 'code'>): boolean {
  return screen.id === HOME_SCREEN_ID || screen.code === HOME_SCREEN_CODE;
}

export function firstAvailableScreenPath(
  modules: AppModule[] | undefined,
  screenCodes: string[] | undefined,
  restricted: boolean | undefined,
): string | null {
  if (restricted === false) {
    return HOME_SCREEN_CODE;
  }

  const allowed = new Set(screenCodes ?? []);
  if (allowed.has(HOME_SCREEN_CODE)) {
    return HOME_SCREEN_CODE;
  }
  if (allowed.has('/dashboards')) {
    return '/dashboards';
  }

  const orderedModules = [
    ...(modules ?? []).filter((module) => module.code !== 'configuracoes' && module.code !== 'principal'),
    ...(modules ?? []).filter((module) => module.code === 'configuracoes'),
  ];
  for (const module of orderedModules) {
    for (const screen of module.screens) {
      if (allowed.has(screen.code)) {
        return screen.code;
      }
    }
  }

  for (const code of REGISTERED_SCREEN_CODES) {
    if (code !== HOME_SCREEN_CODE && allowed.has(code)) {
      return code;
    }
  }
  return null;
}

export interface AppScreen {
  id: number;
  code: string;
  modulo: number;
  nome: string;
}

export interface AppModuleScreen {
  id: number;
  code: string;
  nome: string;
}

export interface AppModule {
  id: number;
  code: string;
  nome: string;
  screens: AppModuleScreen[];
}

export interface UserScreenAccess {
  user_id: string;
  screen_ids: number[];
  screen_codes: string[];
  restricted: boolean;
}

export interface MyScreenAccess {
  screen_ids: number[];
  screen_codes: string[];
  restricted: boolean;
}

export function useAppScreens() {
  return useQuery({
    queryKey: ['access', 'screens'],
    queryFn: async () => {
      const { data } = await api.get<AppScreen[]>('/access/screens');
      return data;
    },
  });
}

export function useAppModules() {
  const { isAuthenticated } = useAuth();

  return useQuery({
    queryKey: ['access', 'modules'],
    enabled: isAuthenticated,
    queryFn: async () => {
      const { data } = await api.get<AppModule[]>('/access/modules');
      return data;
    },
  });
}

export function useMyScreenAccess() {
  const { userId, isAuthenticated } = useAuth();

  return useQuery({
    queryKey: ['access', 'me', userId],
    enabled: isAuthenticated && Boolean(userId),
    staleTime: 0,
    refetchOnMount: 'always',
    queryFn: async () => {
      const { data } = await api.get<MyScreenAccess>('/access/me');
      return data;
    },
  });
}

export function useUserScreenAccess(userId?: string) {
  return useQuery({
    queryKey: ['access', 'users', userId],
    enabled: Boolean(userId?.trim()),
    queryFn: async () => {
      const { data } = await api.get<UserScreenAccess>(`/access/users/${encodeURIComponent(userId!.trim())}`);
      return data;
    },
  });
}

export function useUpdateUserScreenAccess() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ userId, screenIds }: { userId: string; screenIds: number[] }) => {
      await api.put(`/access/users/${encodeURIComponent(userId.trim())}`, {
        screen_ids: screenIds,
      });
    },
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: ['access', 'users', variables.userId] });
      void queryClient.invalidateQueries({ queryKey: ['access', 'me'] });
    },
  });
}

export function canAccessMenuScreen(screenCode: string, screenCodes: string[] | undefined): boolean {
  if (!screenCodes?.length) {
    return false;
  }
  return screenCodes.includes(screenCode);
}

export function resolvePathToScreenCode(pathname: string): string {
  const normalized = normalizePathname(pathname);

  if ((REGISTERED_SCREEN_CODES as readonly string[]).includes(normalized)) {
    return normalized;
  }

  let matchedCode = '';
  for (const code of REGISTERED_SCREEN_CODES) {
    if (code === '/') {
      continue;
    }
    if (normalized === code || normalized.startsWith(`${code}/`)) {
      if (code.length > matchedCode.length) {
        matchedCode = code;
      }
    }
  }

  return matchedCode || normalized;
}

export function canAccessScreen(pathname: string, screenCodes: string[] | undefined, restricted: boolean | undefined): boolean {
  if (!restricted) {
    return true;
  }

  if (!screenCodes?.length) {
    return false;
  }

  const screenCode = resolvePathToScreenCode(pathname);
  return canAccessMenuScreen(screenCode, screenCodes);
}

export function filterMenuItemsByAccess(
  items: MenuItem[],
  screenCodes: string[] | undefined,
  restricted: boolean | undefined,
  accessReady = false,
): MenuItem[] {
  if (!accessReady) {
    return [];
  }

  if (restricted !== true) {
    if (restricted === false) {
      return items;
    }
    return [];
  }

  if (!screenCodes?.length) {
    return [];
  }

  return items
    .map((item) => {
      if (!item || typeof item !== 'object') {
        return item;
      }

      if ('children' in item && Array.isArray(item.children)) {
        const children = filterMenuItemsByAccess(item.children, screenCodes, restricted, accessReady);
        if (children.length === 0) {
          return null;
        }
        return { ...item, children };
      }

      const key = 'key' in item && typeof item.key === 'string' ? item.key : undefined;
      if (!key || key === 'config' || key.startsWith('module:')) {
        return item;
      }

      return canAccessMenuScreen(screenCodeFromMenuKey(key), screenCodes) ? item : null;
    })
    .filter((item): item is MenuItem => item != null);
}
