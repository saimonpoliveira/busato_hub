import { useQuery } from '@tanstack/react-query';
import { api } from './client';
import type { SqlQueryResult } from './sqlQuery';

export type DataViewResult = SqlQueryResult;

export async function executeDataView(id: number, maxRows?: number): Promise<DataViewResult> {
  const { data } = await api.post<DataViewResult>(`/dataviews/${id}/execute`, {
    max_rows: maxRows,
  });
  return data;
}

/** Limite de linhas por tipo de card na tela de Painéis. */
export function maxRowsForCardType(cardType: string): number {
  switch (cardType) {
    case 'METRIC':
      return 1;
    case 'LIST':
      return 20;
    case 'TABLE':
      return 50;
    case 'CHART':
      return 100;
    case 'PIVOT':
      return 1000;
    default:
      return 50;
  }
}

/** Amostra a visão para listar colunas e pré-visualizar o gráfico no cadastro do card. */
export function useDataViewSample(dataviewId: number | null | undefined) {
  const id = dataviewId != null && dataviewId > 0 ? dataviewId : null;

  return useQuery({
    queryKey: ['dataviews', id, 'sample'],
    enabled: id != null,
    staleTime: 60_000,
    queryFn: () => executeDataView(id as number, 100),
  });
}

export function useDataViewExecute(dataviewId: number | null | undefined, cardType: string) {
  const id = dataviewId != null && dataviewId > 0 ? dataviewId : null;
  const maxRows = maxRowsForCardType(cardType);

  return useQuery({
    queryKey: ['dataviews', id, 'execute', maxRows],
    enabled: id != null,
    staleTime: 30_000,
    queryFn: () => executeDataView(id as number, maxRows),
  });
}
