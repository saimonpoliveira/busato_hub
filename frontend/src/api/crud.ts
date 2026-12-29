import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from './client';
import type { PaginatedResponse } from '../types/pagination';

export function useCrudList<T>(
  endpoint: string,
  page: number,
  pageSize = 50,
  filters?: Record<string, string>,
  enabled = true,
) {
  return useQuery({
    queryKey: [endpoint, page, pageSize, filters],
    enabled,
    refetchOnMount: 'always',
    queryFn: async () => {
      const { data } = await api.get<PaginatedResponse<T>>(`/${endpoint}`, {
        params: { page, page_size: pageSize, ...filters },
      });
      return data;
    },
  });
}

export function useCrudMutations(endpoint: string) {
  const queryClient = useQueryClient();

  const invalidate = () => queryClient.invalidateQueries({ queryKey: [endpoint] });

  const create = useMutation({
    mutationFn: async (payload: unknown) => {
      await api.post(`/${endpoint}`, payload);
    },
    onSuccess: invalidate,
  });

  const update = useMutation({
    mutationFn: async ({ url, payload }: { url: string; payload: unknown }) => {
      await api.put(url, payload);
    },
    onSuccess: invalidate,
  });

  const remove = useMutation({
    mutationFn: async (url: string) => {
      await api.delete(url);
    },
    onSuccess: invalidate,
  });

  return { create, update, remove };
}
