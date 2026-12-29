import {
  REQUISICAO_AJUSTE_FINANCEIRO_PATH,
  REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE,
  REQUISICAO_BETA_PATH,
  REQUISICAO_BETA_STORAGE_SCOPE,
  REQUISICAO_PATH,
  REQUISICAO_STORAGE_SCOPE,
} from '../layout/menuItems';

const STORAGE_KEY_PREFIX = 'busato-hub-requisicao-navigation:';

export const REQUISICAO_PATHS = new Set([
  REQUISICAO_PATH,
  REQUISICAO_BETA_PATH,
  REQUISICAO_AJUSTE_FINANCEIRO_PATH,
]);

const PATH_TO_SCOPE: Record<string, string> = {
  [REQUISICAO_PATH]: REQUISICAO_STORAGE_SCOPE,
  [REQUISICAO_BETA_PATH]: REQUISICAO_BETA_STORAGE_SCOPE,
  [REQUISICAO_AJUSTE_FINANCEIRO_PATH]: REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE,
};

export type RequisicaoTab = 'itens' | 'parcelas' | 'adiantamentos';

export interface RequisicaoNavigationState {
  pcadreq_cod?: string;
  tab: RequisicaoTab;
  ajustar?: boolean;
}

function storageKey(scope: string): string {
  return STORAGE_KEY_PREFIX + scope;
}

function normalizeTab(tab: unknown, options: { allowAdiantamentos?: boolean } = {}): RequisicaoTab {
  if (tab === 'parcelas') return 'parcelas';
  if (options.allowAdiantamentos && tab === 'adiantamentos') return 'adiantamentos';
  return 'itens';
}

function normalizeState(
  parsed: Partial<RequisicaoNavigationState>,
  options: { allowAdiantamentos?: boolean } = {},
): RequisicaoNavigationState {
  return {
    pcadreq_cod: parsed.pcadreq_cod?.trim() || undefined,
    tab: normalizeTab(parsed.tab, options),
    ajustar: parsed.ajustar || undefined,
  };
}

export function isRequisicaoPath(pathname: string): boolean {
  return REQUISICAO_PATHS.has(pathname);
}

export function getRequisicaoStorageScope(pathname: string): string | undefined {
  return PATH_TO_SCOPE[pathname];
}

export function loadRequisicaoNavigation(
  scope: string,
  options: { allowAdiantamentos?: boolean } = {},
): RequisicaoNavigationState {
  const allowAdiantamentos =
    options.allowAdiantamentos ?? scope === REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE;
  const raw = sessionStorage.getItem(storageKey(scope));
  if (!raw) {
    return { tab: 'itens' };
  }

  try {
    return normalizeState(JSON.parse(raw) as Partial<RequisicaoNavigationState>, { allowAdiantamentos });
  } catch {
    return { tab: 'itens' };
  }
}

export function saveRequisicaoNavigation(
  scope: string,
  state: RequisicaoNavigationState,
  options: { allowAdiantamentos?: boolean } = {},
) {
  const allowAdiantamentos =
    options.allowAdiantamentos ?? scope === REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE;
  const normalized = normalizeState(state, { allowAdiantamentos });
  sessionStorage.setItem(storageKey(scope), JSON.stringify(normalized));
}

export function clearRequisicaoCod(scope: string, options: { allowAdiantamentos?: boolean } = {}) {
  const current = loadRequisicaoNavigation(scope, options);
  saveRequisicaoNavigation(
    scope,
    {
      tab: current.tab,
      ajustar: undefined,
    },
    options,
  );
}

export function buildRequisicaoSearchParams(
  state: RequisicaoNavigationState,
  options: { enableAjuste?: boolean } = {},
): URLSearchParams {
  const allowAdiantamentos = Boolean(options.enableAjuste);
  const normalized = normalizeState(state, { allowAdiantamentos });
  const params = new URLSearchParams();

  if (normalized.pcadreq_cod) {
    params.set('pcadreq_cod', normalized.pcadreq_cod);
  }
  if (normalized.tab === 'parcelas') {
    params.set('tab', 'parcelas');
  } else if (normalized.tab === 'adiantamentos') {
    params.set('tab', 'adiantamentos');
  }
  if (options.enableAjuste && normalized.ajustar) {
    params.set('ajustar', '1');
    params.set('tab', 'parcelas');
  }

  return params;
}

export function readRequisicaoNavigationFromSearch(
  search: string,
  options: { enableAjuste?: boolean } = {},
): RequisicaoNavigationState {
  const params = new URLSearchParams(search);
  const tabParam = params.get('tab');
  return normalizeState(
    {
      pcadreq_cod: params.get('pcadreq_cod') ?? undefined,
      tab:
        tabParam === 'parcelas'
          ? 'parcelas'
          : tabParam === 'adiantamentos'
            ? 'adiantamentos'
            : 'itens',
      ajustar: options.enableAjuste && params.get('ajustar') === '1' ? true : undefined,
    },
    { allowAdiantamentos: Boolean(options.enableAjuste) },
  );
}

export function navigationStatesEqual(
  a: RequisicaoNavigationState,
  b: RequisicaoNavigationState,
  options: { enableAjuste?: boolean } = {},
): boolean {
  const allowAdiantamentos = Boolean(options.enableAjuste);
  const left = normalizeState(a, { allowAdiantamentos });
  const right = normalizeState(b, { allowAdiantamentos });
  if (left.pcadreq_cod !== right.pcadreq_cod) return false;
  if (left.tab !== right.tab) return false;
  if (options.enableAjuste && Boolean(left.ajustar) !== Boolean(right.ajustar)) return false;
  return true;
}

export function buildRequisicaoPath(pathname: string): string {
  const scope = getRequisicaoStorageScope(pathname);
  if (!scope) return pathname;

  const enableAjuste =
    pathname === REQUISICAO_AJUSTE_FINANCEIRO_PATH || pathname === REQUISICAO_BETA_PATH;
  const stored = loadRequisicaoNavigation(scope, { allowAdiantamentos: enableAjuste });
  const params = buildRequisicaoSearchParams(stored, { enableAjuste });
  const query = params.toString();
  return query ? `${pathname}?${query}` : pathname;
}

export function parseRequisicaoTabKey(key: string): RequisicaoTab {
  if (key === 'parcelas') return 'parcelas';
  if (key === 'adiantamentos') return 'adiantamentos';
  return 'itens';
}

export function requisicaoTabToSearchParam(tab: RequisicaoTab): string | undefined {
  if (tab === 'itens') return undefined;
  return tab;
}
