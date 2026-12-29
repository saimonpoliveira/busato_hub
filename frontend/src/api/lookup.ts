import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { PaginatedResponse } from '../types/pagination';

export function useLookupSearch<T>(
  endpoint: string,
  search: string,
  page: number,
  pageSize = 20,
  enabled = false,
  extraParams?: Record<string, string | undefined>,
) {
  return useQuery({
    queryKey: [endpoint, 'search', search, page, pageSize, extraParams],
    enabled,
    queryFn: async () => {
      const { data } = await api.get<PaginatedResponse<T>>(`/${endpoint}`, {
        params: {
          page,
          page_size: pageSize,
          search: search.trim() || undefined,
          ...extraParams,
        },
      });
      return data;
    },
  });
}
