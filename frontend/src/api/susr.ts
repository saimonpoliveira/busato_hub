import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { PaginatedResponse } from '../types/pagination';

export interface SusrUser {
  id: string;
  name: string;
}

export function useSusrList(page: number, pageSize = 50, search = '') {
  return useQuery({
    queryKey: ['susr', page, pageSize, search],
    queryFn: async () => {
      const { data } = await api.get<PaginatedResponse<SusrUser>>('/susr', {
        params: {
          page,
          page_size: pageSize,
          search: search.trim() || undefined,
        },
      });
      return data;
    },
  });
}
