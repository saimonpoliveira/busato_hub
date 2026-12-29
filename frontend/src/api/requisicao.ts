import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { PaginatedResponse } from '../types/pagination';
import type { PCadReq } from '../types/requisicao';

export interface PCadReqSearchParams {
  search: string;
  page: number;
  pageSize?: number;
  enabled?: boolean;
  skipCount?: boolean;
  afterCod?: string;
  beforeCod?: string;
  lastPage?: boolean;
}

export function usePCadReq(cod?: string) {
  return useQuery({
    queryKey: ['pcadreq', cod],
    enabled: Boolean(cod?.trim()),
    queryFn: async () => {
      const { data } = await api.get<PCadReq>(`/pcadreq/${encodeURIComponent(cod!.trim())}`);
      return data;
    },
    retry: false,
  });
}

export function usePCadReqSearch({
  search,
  page,
  pageSize = 20,
  enabled = false,
  skipCount = false,
  afterCod,
  beforeCod,
  lastPage = false,
}: PCadReqSearchParams) {
  return useQuery({
    queryKey: ['pcadreq', 'search', search, page, pageSize, skipCount, afterCod, beforeCod, lastPage],
    enabled,
    queryFn: async () => {
      const { data } = await api.get<PaginatedResponse<PCadReq>>('/pcadreq', {
        params: {
          page,
          page_size: pageSize,
          search: search.trim() || undefined,
          skip_count: skipCount ? 1 : undefined,
          after_cod: afterCod || undefined,
          before_cod: beforeCod || undefined,
          last: lastPage ? 1 : undefined,
        },
      });
      return data;
    },
  });
}

export function usePIReqParSumValorVinculado(pcadreqCod?: string) {
  return useQuery({
    queryKey: ['pireqpar', 'sum-valor-vinculado', pcadreqCod],
    enabled: Boolean(pcadreqCod?.trim()),
    queryFn: async () => {
      const { data } = await api.get<{ sum_valor_vinculado: number }>('/pireqpar/sum-valor-vinculado', {
        params: { pcadreq_cod: pcadreqCod!.trim() },
      });
      return data.sum_valor_vinculado;
    },
  });
}
