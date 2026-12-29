import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { DashboardView } from '../types/dashboard';

export function useDashboardView(id: number | null) {
  return useQuery({
    queryKey: ['dashboards', id, 'view'],
    enabled: id != null && id > 0,
    refetchOnMount: 'always',
    queryFn: async () => {
      const { data } = await api.get<DashboardView>(`/dashboards/${id}/view`);
      return data;
    },
  });
}
