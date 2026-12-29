export const PREF_SQL_QUERY_WORKSPACE = 'sql_query_workspace';

export const DEFAULT_SQL = 'SELECT 1';

/** Limites defensivos: o conteúdo vem de preferências gravadas em versões anteriores. */
const MAX_TABS = 30;
const MAX_SQL_LENGTH = 512 * 1024;

export interface SqlQueryTab {
  key: string;
  label: string;
  sql: string;
  datasourceId?: number;
}

export interface SqlQueryWorkspace {
  activeTabKey: string;
  tabs: SqlQueryTab[];
}

export function createSqlQueryTab(index: number, datasourceId?: number): SqlQueryTab {
  return {
    key: String(index),
    label: `Consulta ${index}`,
    sql: DEFAULT_SQL,
    datasourceId,
  };
}

export function defaultSqlQueryWorkspace(): SqlQueryWorkspace {
  const tab = createSqlQueryTab(1);
  return { activeTabKey: tab.key, tabs: [tab] };
}

/** nextTabIndex evita repetir chave de aba já usada na sessão gravada. */
export function nextTabIndex(tabs: SqlQueryTab[]): number {
  return tabs.reduce((max, tab) => {
    const parsed = Number.parseInt(tab.key, 10);
    return Number.isFinite(parsed) && parsed >= max ? parsed + 1 : max;
  }, 1);
}

export function serializeSqlQueryWorkspace(workspace: SqlQueryWorkspace): string {
  return JSON.stringify({
    active_tab_key: workspace.activeTabKey,
    tabs: workspace.tabs.map((tab) => ({
      key: tab.key,
      label: tab.label,
      sql: tab.sql,
      datasource_id: tab.datasourceId,
    })),
  });
}

export function parseSqlQueryWorkspace(raw: string | undefined): SqlQueryWorkspace {
  if (!raw) {
    return defaultSqlQueryWorkspace();
  }

  try {
    const parsed = JSON.parse(raw) as {
      active_tab_key?: unknown;
      tabs?: unknown;
    };
    const tabs = Array.isArray(parsed.tabs) ? parsed.tabs.slice(0, MAX_TABS).map(toTab).filter(isTab) : [];
    if (tabs.length === 0) {
      return defaultSqlQueryWorkspace();
    }

    const activeTabKey = String(parsed.active_tab_key ?? '');
    return {
      tabs,
      activeTabKey: tabs.some((tab) => tab.key === activeTabKey) ? activeTabKey : tabs[tabs.length - 1].key,
    };
  } catch {
    // Preferência corrompida não deve impedir o uso da tela.
    return defaultSqlQueryWorkspace();
  }
}

function toTab(value: unknown, index: number): SqlQueryTab | null {
  if (typeof value !== 'object' || value === null) {
    return null;
  }

  const source = value as Record<string, unknown>;
  const key = String(source.key ?? index + 1).trim() || String(index + 1);
  const datasourceId = Number(source.datasource_id);
  const sql = typeof source.sql === 'string' ? source.sql : DEFAULT_SQL;

  return {
    key,
    label: String(source.label ?? `Consulta ${key}`).trim() || `Consulta ${key}`,
    sql: sql.length > MAX_SQL_LENGTH ? sql.slice(0, MAX_SQL_LENGTH) : sql,
    datasourceId: Number.isInteger(datasourceId) && datasourceId > 0 ? datasourceId : undefined,
  };
}

function isTab(tab: SqlQueryTab | null): tab is SqlQueryTab {
  return tab !== null;
}
