import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { DashboardResponse, HealthResponse } from '../types/api';

export function useHealth() {
  return useQuery({
    queryKey: ['health'],
    queryFn: async () => {
      const { data } = await api.get<HealthResponse>('/health');
      return data;
    },
    retry: 1,
    refetchInterval: 30_000,
  });
}

export function useDashboard() {
  return useQuery({
    queryKey: ['dashboard'],
    queryFn: async () => {
      const { data } = await api.get<DashboardResponse>('/dashboard');
      return data;
    },
  });
}
