/** Prefixo em user_preferences: dashboard_widget_pivot:{widgetId} */
export const PREF_DASHBOARD_WIDGET_PIVOT_PREFIX = 'dashboard_widget_pivot:';

export function pivotPrefKey(widgetId: number): string {
  return `${PREF_DASHBOARD_WIDGET_PIVOT_PREFIX}${widgetId}`;
}

/** Fatia do relatório WebDataRocks persistida (sem dataSource). */
export interface PersistedPivotConfig {
  slice?: unknown;
  options?: unknown;
  formats?: unknown;
  conditions?: unknown;
  tableSizes?: unknown;
}

const PERSISTED_KEYS = ['slice', 'options', 'formats', 'conditions', 'tableSizes'] as const;

export function extractPersistedPivotConfig(report: Record<string, unknown> | null | undefined): PersistedPivotConfig | null {
  if (!report || typeof report !== 'object') {
    return null;
  }

  const out: PersistedPivotConfig = {};
  let hasAny = false;
  for (const key of PERSISTED_KEYS) {
    if (report[key] != null) {
      out[key] = report[key];
      hasAny = true;
    }
  }
  return hasAny ? out : null;
}

export function serializePivotConfig(config: PersistedPivotConfig): string {
  return JSON.stringify(config);
}

export function parsePivotConfig(raw: string | undefined | null): PersistedPivotConfig | null {
  if (!raw?.trim()) {
    return null;
  }
  try {
    const parsed = JSON.parse(raw) as unknown;
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return null;
    }
    return extractPersistedPivotConfig(parsed as Record<string, unknown>);
  } catch {
    return null;
  }
}

/** Junta a config salva com os dados frescos da visão. */
export function mergePivotReport(
  config: PersistedPivotConfig | null | undefined,
  dataSource: { data: Record<string, unknown>[] },
  localization: unknown,
): Record<string, unknown> {
  return {
    ...(config ?? {}),
    dataSource,
    localization,
  };
}
