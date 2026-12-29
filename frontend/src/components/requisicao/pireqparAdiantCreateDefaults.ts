import type { QueryClient } from '@tanstack/react-query';
import { api } from '../../api/client';
import type { PaginatedResponse } from '../../types/pagination';
import type { PIReqPar } from '../../types/requisicao';
import type { SPessoas } from '../../types/cadastro';

function isSingleParcelaList(
  pcadreqCod: string,
  data: PaginatedResponse<PIReqPar> | undefined,
): data is PaginatedResponse<PIReqPar> & { items: [PIReqPar] } {
  if (!data || data.total !== 1 || data.items.length !== 1) {
    return false;
  }

  return data.items[0].pcadreq_cod.trim() === pcadreqCod.trim();
}

export function getCachedPireqparList(
  queryClient: QueryClient,
  pcadreqCod: string,
): PaginatedResponse<PIReqPar> | undefined {
  const trimmed = pcadreqCod.trim();
  if (!trimmed) {
    return undefined;
  }

  for (const [queryKey, data] of queryClient.getQueriesData<PaginatedResponse<PIReqPar>>({
    queryKey: ['pireqpar'],
  })) {
    const filters = queryKey[3];
    if (
      data &&
      filters &&
      typeof filters === 'object' &&
      'pcadreq_cod' in filters &&
      String((filters as Record<string, string>).pcadreq_cod).trim() === trimmed
    ) {
      return data;
    }
  }

  return undefined;
}

/** Retorna a parcela quando a requisição possui exatamente uma. */
export async function fetchRecommendedParcelaForAdiant(
  pcadreqCod: string,
  cached?: PaginatedResponse<PIReqPar>,
): Promise<number | null> {
  const trimmed = pcadreqCod.trim();
  if (!trimmed) {
    return null;
  }

  if (cached) {
    if (cached.total > 1) {
      return null;
    }
    if (isSingleParcelaList(trimmed, cached)) {
      return cached.items[0].parcela;
    }
  }

  // page_size=1 ativa o modo de navegação do backend e retorna total=0.
  const { data } = await api.get<PaginatedResponse<PIReqPar>>('/pireqpar', {
    params: {
      page: 1,
      page_size: 2,
      pcadreq_cod: trimmed,
    },
  });

  if (data.total > 1 || !isSingleParcelaList(trimmed, data)) {
    return null;
  }

  return data.items[0].parcela;
}

/** Retorna a pessoa da requisição quando ela possui adiantamento ativo. */
export async function fetchRecommendedPessoaForAdiant(spessoasCod: string): Promise<string | null> {
  const trimmed = spessoasCod.trim();
  if (!trimmed) {
    return null;
  }

  try {
    const { data } = await api.get<SPessoas>(`/spessoas/${encodeURIComponent(trimmed)}`, {
      params: { com_adiantamento: '1' },
    });
    return data.spessoas_cod?.trim() || trimmed;
  } catch {
    return null;
  }
}

export interface PireqparAdiantCreateDefaults {
  parcela: number | null;
  adiantPesCodigo: string | null;
}

export async function fetchPireqparAdiantCreateDefaults(
  pcadreqCod: string,
  spessoasCod: string,
  cachedParcelas?: PaginatedResponse<PIReqPar>,
): Promise<PireqparAdiantCreateDefaults> {
  const [parcela, adiantPesCodigo] = await Promise.all([
    fetchRecommendedParcelaForAdiant(pcadreqCod, cachedParcelas),
    fetchRecommendedPessoaForAdiant(spessoasCod),
  ]);

  return { parcela, adiantPesCodigo };
}
