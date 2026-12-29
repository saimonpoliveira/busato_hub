import { useMemo } from 'react';
import { useCrudList } from '../../api/crud';
import type { CrudFieldDef, CrudFieldOption, CrudReferenceSource } from '../../types/requisicao';

/** Listas de referência são curtas; uma página cobre o cadastro inteiro. */
const REFERENCE_PAGE_SIZE = 200;

export type ReferenceOptions = Record<CrudReferenceSource, CrudFieldOption[]>;

export type FilterFieldOptions = (
  field: CrudFieldDef,
  options: CrudFieldOption[],
  watched: Record<string, unknown>,
) => CrudFieldOption[];

interface DatasourceRow {
  id: number;
  name: string;
  type: string;
}

interface ScriptRow {
  id: number;
  code: string;
  description: string;
  type: string;
}

interface NamedRow {
  id: number;
  name: string;
  type?: string;
}

function usesSource(fields: CrudFieldDef[], source: CrudReferenceSource): boolean {
  return fields.some((field) => field.optionsSource === source);
}

/**
 * Carrega os cadastros que alimentam campos com optionsSource. As consultas são
 * sempre declaradas para manter a ordem dos hooks, e só são disparadas quando
 * algum campo precisa delas.
 */
export function useReferenceOptions(fields: CrudFieldDef[]): ReferenceOptions {
  const datasources = useCrudList<DatasourceRow>(
    'datasources',
    1,
    REFERENCE_PAGE_SIZE,
    undefined,
    usesSource(fields, 'datasources'),
  );
  const scripts = useCrudList<ScriptRow>(
    'scripts',
    1,
    REFERENCE_PAGE_SIZE,
    undefined,
    usesSource(fields, 'scripts'),
  );
  const dataviews = useCrudList<NamedRow>(
    'dataviews',
    1,
    REFERENCE_PAGE_SIZE,
    undefined,
    usesSource(fields, 'dataviews'),
  );
  const cards = useCrudList<NamedRow>(
    'cards',
    1,
    REFERENCE_PAGE_SIZE,
    undefined,
    usesSource(fields, 'cards'),
  );

  return useMemo(
    () => ({
      datasources: (datasources.data?.items ?? []).map((item) => ({
        value: item.id,
        label: item.name,
        sourceType: item.type,
      })),
      scripts: (scripts.data?.items ?? []).map((item) => ({
        value: item.id,
        label: item.description ? `${item.code} — ${item.description}` : item.code,
        sourceType: item.type,
      })),
      dataviews: (dataviews.data?.items ?? []).map((item) => ({
        value: item.id,
        label: item.name,
        sourceType: item.type,
      })),
      cards: (cards.data?.items ?? []).map((item) => ({
        value: item.id,
        label: item.type ? `${item.name} (${item.type})` : item.name,
        sourceType: item.type,
      })),
    }),
    [datasources.data, scripts.data, dataviews.data, cards.data],
  );
}

export function resolveFieldOptions(
  field: CrudFieldDef,
  references: ReferenceOptions,
): CrudFieldOption[] | undefined {
  return field.optionsSource ? references[field.optionsSource] : field.options;
}
