import { api } from '../api/client';
import type { PaginatedResponse } from '../types/pagination';
import type { DbNavigateDirection, DictionaryDefinition, ParentFilter } from './types';
import { buildItemUrl, getMainRecordKey } from './recordKey';

const CHILD_NEIGHBOR_ENDPOINTS = new Set(['pitenreq', 'pireqpar']);

export const NAVIGABLE_CHILD_KEYS = new Set(['itens', 'parcelas']);

const CHILD_NEIGHBOR_QUERY_PARAMS: Record<string, { after: string; before: string }> = {
  pitenreq: { after: 'after_seq', before: 'before_seq' },
  pireqpar: { after: 'after_parcela', before: 'before_parcela' },
};

export async function fetchMainRecordByKey(
  dictionary: DictionaryDefinition,
  cod: string,
): Promise<Record<string, unknown>> {
  const trimmed = cod.trim();
  const { data } = await api.get<Record<string, unknown>>(
    `/${dictionary.endpoint}/${encodeURIComponent(trimmed)}`,
  );
  return data;
}

export async function fetchMainRecordNeighbor(
  dictionary: DictionaryDefinition,
  direction: DbNavigateDirection,
  current: Record<string, unknown> | null,
): Promise<Record<string, unknown> | null> {
  if (dictionary.idFields.length !== 1) {
    return null;
  }

  const idField = dictionary.idFields[0]!;
  const currentKey = current ? String(current[idField] ?? '').trim() : '';

  const params: Record<string, string | number> = {
    page: 1,
    page_size: 1,
    skip_count: 1,
  };

  switch (direction) {
    case 'first':
      break;
    case 'last':
      params.last = 1;
      break;
    case 'next':
      if (!currentKey) {
        break;
      }
      if (dictionary.endpoint === 'pcadreq') {
        params.after_cod = currentKey;
      } else {
        return null;
      }
      break;
    case 'prev':
      if (!currentKey) {
        params.last = 1;
        break;
      }
      if (dictionary.endpoint === 'pcadreq') {
        params.before_cod = currentKey;
      } else {
        return null;
      }
      break;
  }

  const { data } = await api.get<PaginatedResponse<Record<string, unknown>>>(`/${dictionary.endpoint}`, {
    params,
  });

  const items = data.items ?? [];
  if (items.length === 0) {
    return null;
  }

  const neighbor = items[0] ?? null;
  if (!neighbor) {
    return null;
  }

  const cod = String(neighbor[idField] ?? '').trim();
  if (!cod) {
    return neighbor;
  }

  try {
    return await fetchMainRecordByKey(dictionary, cod);
  } catch {
    return neighbor;
  }
}

export async function fetchChildRecordNeighbor(
  dictionary: DictionaryDefinition,
  direction: DbNavigateDirection,
  current: Record<string, unknown> | null,
  parentFilter?: ParentFilter,
): Promise<Record<string, unknown> | null> {
  if (!CHILD_NEIGHBOR_ENDPOINTS.has(dictionary.endpoint) || !parentFilter?.value) {
    return null;
  }

  if (dictionary.idFields.length < 2) {
    return null;
  }

  const sortField = dictionary.idFields[1]!;
  const neighborParams = CHILD_NEIGHBOR_QUERY_PARAMS[dictionary.endpoint];
  const params: Record<string, string | number> = {
    page: 1,
    page_size: 1,
    skip_count: 1,
    [parentFilter.field]: parentFilter.value,
  };

  switch (direction) {
    case 'first':
      break;
    case 'last':
      params.last = 1;
      break;
    case 'next': {
      const sortValue = current?.[sortField];
      if (sortValue === null || sortValue === undefined || sortValue === '') {
        break;
      }
      if (neighborParams) {
        params[neighborParams.after] = Number(sortValue);
      }
      break;
    }
    case 'prev': {
      const sortValue = current?.[sortField];
      if (sortValue === null || sortValue === undefined || sortValue === '') {
        params.last = 1;
        break;
      }
      if (neighborParams) {
        params[neighborParams.before] = Number(sortValue);
      }
      break;
    }
  }

  const { data } = await api.get<PaginatedResponse<Record<string, unknown>>>(`/${dictionary.endpoint}`, {
    params,
  });

  const items = data.items ?? [];
  if (items.length === 0) {
    return null;
  }

  const neighbor = items[0] ?? null;
  if (!neighbor) {
    return null;
  }

  const neighborKey = getMainRecordKey(neighbor, dictionary.idFields);
  if (!neighborKey) {
    return neighbor;
  }

  try {
    const url = buildItemUrl(dictionary.endpoint, neighbor, dictionary.idFields);
    const { data: fullRecord } = await api.get<Record<string, unknown>>(url);
    return fullRecord;
  } catch {
    return neighbor;
  }
}
