export type CabecalhoFieldKey =
  | 'pcadreq_cod'
  | 'pessoa_nome_fantasia'
  | 'pessoa_razao_social'
  | 'dt_emissao'
  | 'total'
  | 'parcelas'
  | 'moeda'
  | 'vlr_indice'
  | 'status';

export interface CabecalhoFieldOption {
  key: CabecalhoFieldKey;
  label: string;
  locked: boolean;
}

export const CABECALHO_FIELD_OPTIONS: CabecalhoFieldOption[] = [
  { key: 'pcadreq_cod', label: 'Cód. Requisição', locked: true },
  { key: 'pessoa_nome_fantasia', label: 'Pessoa (Nome fantasia)', locked: false },
  { key: 'pessoa_razao_social', label: 'Pessoa (Razão social)', locked: false },
  { key: 'dt_emissao', label: 'Emissão', locked: false },
  { key: 'total', label: 'Total', locked: false },
  { key: 'moeda', label: 'Moeda', locked: false },
  { key: 'vlr_indice', label: 'Valor índice', locked: false },
  { key: 'status', label: 'Situação', locked: false },
  { key: 'parcelas', label: 'Quantidade de parcelas', locked: false },
];

export const CABECALHO_FIELD_COLS: Record<
  CabecalhoFieldKey,
  { xs: number; sm: number; md: number; lg: number }
> = {
  pcadreq_cod: { xs: 24, sm: 12, md: 6, lg: 4 },
  pessoa_nome_fantasia: { xs: 24, sm: 12, md: 10, lg: 8 },
  pessoa_razao_social: { xs: 24, sm: 12, md: 10, lg: 8 },
  dt_emissao: { xs: 24, sm: 12, md: 6, lg: 4 },
  total: { xs: 24, sm: 12, md: 6, lg: 4 },
  parcelas: { xs: 24, sm: 12, md: 6, lg: 4 },
  moeda: { xs: 24, sm: 12, md: 10, lg: 8 },
  vlr_indice: { xs: 24, sm: 12, md: 6, lg: 4 },
  status: { xs: 24, sm: 12, md: 6, lg: 4 },
};

function cabecalhoStorageKey(scope: string, suffix: string): string {
  return `busato-hub-${scope}-cabecalho-${suffix}`;
}

export function loadHiddenFieldKeys(scope: string): Set<CabecalhoFieldKey> {
  const raw = localStorage.getItem(cabecalhoStorageKey(scope, 'hidden-fields'));
  if (!raw) return new Set();

  try {
    const parsed = JSON.parse(raw) as string[];
    const valid = new Set(CABECALHO_FIELD_OPTIONS.map((option) => option.key));
    return new Set(
      parsed.filter((key): key is CabecalhoFieldKey => valid.has(key as CabecalhoFieldKey)),
    );
  } catch {
    return new Set();
  }
}

export function saveHiddenFieldKeys(scope: string, hiddenKeys: CabecalhoFieldKey[]) {
  localStorage.setItem(cabecalhoStorageKey(scope, 'hidden-fields'), JSON.stringify(hiddenKeys));
}

export function clearHiddenFieldKeys(scope: string) {
  localStorage.removeItem(cabecalhoStorageKey(scope, 'hidden-fields'));
}

export function resolveVisibleFieldKeys(hiddenKeys: Set<CabecalhoFieldKey>): CabecalhoFieldKey[] {
  const locked = new Set(
    CABECALHO_FIELD_OPTIONS.filter((option) => option.locked).map((option) => option.key),
  );
  return CABECALHO_FIELD_OPTIONS
    .map((option) => option.key)
    .filter((key) => locked.has(key) || !hiddenKeys.has(key));
}

export type CabecalhoViewMode = 'fields' | 'propertyGrid';

export const CABECALHO_MAX_LINES_LIMIT = 20;
export const CABECALHO_FIELDS_MAX_LINES_LIMIT = 10;
export const CABECALHO_FIELDS_MAX_LINES_OPTIONS = [0, 2, 4, 6, 8, 10] as const;

export function normalizeFieldsMaxLines(value: number): number {
  if (!Number.isFinite(value) || value <= 0) return 0;
  const capped = Math.min(value, CABECALHO_FIELDS_MAX_LINES_LIMIT);
  if (capped % 2 === 0) return capped;
  return Math.min(capped + 1, CABECALHO_FIELDS_MAX_LINES_LIMIT);
}

/** Faixas horizontais do grid (rótulo + editor); cada faixa = 2 linhas da configuração. */
export function fieldsMaxLinesToGridRows(maxLines: number): number {
  if (maxLines <= 0) return 0;
  return normalizeFieldsMaxLines(maxLines) / 2;
}

export function loadViewMode(scope: string): CabecalhoViewMode {
  const stored = localStorage.getItem(cabecalhoStorageKey(scope, 'view'));
  return stored === 'propertyGrid' ? 'propertyGrid' : 'fields';
}

export function saveViewMode(scope: string, value: CabecalhoViewMode) {
  localStorage.setItem(cabecalhoStorageKey(scope, 'view'), value);
}

export function loadColumnCount(scope: string): number {
  const stored = Number(localStorage.getItem(cabecalhoStorageKey(scope, 'columns')));
  return stored >= 1 && stored <= 4 ? stored : 2;
}

export function saveColumnCount(scope: string, value: number) {
  localStorage.setItem(cabecalhoStorageKey(scope, 'columns'), String(value));
}

function loadMaxLines(storageKey: string): number {
  const stored = Number(localStorage.getItem(storageKey));
  if (!Number.isFinite(stored) || stored < 0) return 0;
  return Math.min(stored, CABECALHO_MAX_LINES_LIMIT);
}

export function loadFieldsMaxLines(scope: string): number {
  return normalizeFieldsMaxLines(loadMaxLines(cabecalhoStorageKey(scope, 'fields-max-lines')));
}

export function loadPropertyMaxLines(scope: string): number {
  return loadMaxLines(cabecalhoStorageKey(scope, 'property-max-lines'));
}

function saveMaxLines(storageKey: string, value: number) {
  localStorage.setItem(storageKey, String(Math.max(0, Math.min(value, CABECALHO_MAX_LINES_LIMIT))));
}

export function saveFieldsMaxLines(scope: string, value: number) {
  saveMaxLines(cabecalhoStorageKey(scope, 'fields-max-lines'), normalizeFieldsMaxLines(value));
}

export function savePropertyMaxLines(scope: string, value: number) {
  saveMaxLines(cabecalhoStorageKey(scope, 'property-max-lines'), value);
}

export function requisicaoGridStorageKey(scope: string, endpoint: string): string {
  return `${scope}:crud:${endpoint}`;
}
