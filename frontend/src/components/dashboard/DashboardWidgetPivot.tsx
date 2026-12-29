import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Pivot } from '@webdatarocks/react-webdatarocks';
import type { DataViewResult } from '../../api/dataviewExecute';
import { getPreferences, updatePreferences } from '../../api/preferences';
import webDataRocksPtBR from '../../i18n/webdatarocks-pt-BR.json';
import {
  extractPersistedPivotConfig,
  mergePivotReport,
  parsePivotConfig,
  pivotPrefKey,
  serializePivotConfig,
  type PersistedPivotConfig,
} from './pivotPreferences';

interface DashboardWidgetPivotProps {
  widgetId: number;
  result: DataViewResult;
}

type PivotInstance = InstanceType<typeof Pivot>;

const HIDDEN_TOOLBAR_TABS = new Set(['wdr-tab-connect', 'wdr-tab-open', 'wdr-tab-save']);
const SAVE_DEBOUNCE_MS = 800;

/** Remove Conectar / Abrir / Salvar da toolbar (dados vêm só da visão). */
function customizePivotToolbar(toolbar: { getTabs: () => Array<{ id?: string }> }) {
  const tabs = toolbar.getTabs();
  toolbar.getTabs = () => tabs.filter((tab) => !HIDDEN_TOOLBAR_TABS.has(tab.id ?? ''));
}

/** Converte o resultado colunas/linhas da visão em objetos JSON do WebDataRocks. */
export function toPivotRecords(result: DataViewResult): Record<string, unknown>[] {
  const columns = result.columns.map((column, index) => column?.trim() || `Coluna ${index + 1}`);
  return result.rows.map((row) => {
    const record: Record<string, unknown> = {};
    columns.forEach((column, index) => {
      record[column] = row[index] ?? null;
    });
    return record;
  });
}

function configsEqual(a: PersistedPivotConfig | null, b: PersistedPivotConfig | null): boolean {
  return JSON.stringify(a ?? null) === JSON.stringify(b ?? null);
}

function isPivotFullscreenActive(container: HTMLElement | null): boolean {
  if (!container) {
    return false;
  }
  if (document.fullscreenElement) {
    return container.contains(document.fullscreenElement) || document.fullscreenElement === container;
  }
  const pivotRoot = container.firstElementChild as HTMLElement | null;
  return Boolean(pivotRoot && getComputedStyle(pivotRoot).position === 'fixed');
}

/**
 * Pivot interativo: preenche a área do card; arranjo por usuário fica em
 * user_preferences (chave dashboard_widget_pivot:{widgetId}).
 */
export function DashboardWidgetPivot({ widgetId, result }: DashboardWidgetPivotProps) {
  const queryClient = useQueryClient();
  const containerRef = useRef<HTMLDivElement>(null);
  const pivotRef = useRef<PivotInstance | null>(null);
  const lastSavedRef = useRef<PersistedPivotConfig | null>(null);
  const skipNextChangeRef = useRef(true);
  const saveTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const [prefsReady, setPrefsReady] = useState(false);

  const prefKey = pivotPrefKey(widgetId);
  const records = useMemo(() => toPivotRecords(result), [result]);
  const dataKey = `${result.row_count}-${result.columns.join('|')}`;
  const dataSource = useMemo(() => ({ data: records }), [records]);

  const { data: preferences, isFetched: prefsFetched } = useQuery({
    queryKey: ['preferences'],
    queryFn: getPreferences,
    staleTime: 5 * 60_000,
  });

  const storedConfig = useMemo(
    () => parsePivotConfig(preferences?.[prefKey]),
    [preferences, prefKey],
  );

  useEffect(() => {
    if (!prefsFetched || prefsReady) {
      return;
    }
    lastSavedRef.current = storedConfig;
    skipNextChangeRef.current = true;
    setPrefsReady(true);
  }, [prefsFetched, prefsReady, storedConfig, widgetId]);

  useEffect(() => {
    if (!prefsReady) {
      return;
    }
    skipNextChangeRef.current = true;
  }, [dataKey, prefsReady]);

  const { mutate: savePref } = useMutation({
    mutationFn: (config: PersistedPivotConfig) =>
      updatePreferences({ [prefKey]: serializePivotConfig(config) }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
  });

  const queueSave = useCallback(
    (report: Record<string, unknown>) => {
      const config = extractPersistedPivotConfig(report);
      if (!config || configsEqual(config, lastSavedRef.current)) {
        return;
      }
      if (saveTimerRef.current) {
        clearTimeout(saveTimerRef.current);
      }
      saveTimerRef.current = setTimeout(() => {
        lastSavedRef.current = config;
        savePref(config);
        saveTimerRef.current = null;
      }, SAVE_DEBOUNCE_MS);
    },
    [savePref],
  );

  useEffect(
    () => () => {
      if (saveTimerRef.current) {
        clearTimeout(saveTimerRef.current);
        saveTimerRef.current = null;
      }
      try {
        const current = pivotRef.current?.webdatarocks?.getReport?.();
        const config = extractPersistedPivotConfig(current as Record<string, unknown> | undefined);
        if (config && !configsEqual(config, lastSavedRef.current)) {
          lastSavedRef.current = config;
          void updatePreferences({ [prefKey]: serializePivotConfig(config) });
        }
      } catch {
        // ignore
      }
    },
    [prefKey],
  );

  const captureCurrentReport = useCallback((): Record<string, unknown> | null => {
    try {
      const current = pivotRef.current?.webdatarocks?.getReport?.();
      if (current && typeof current === 'object') {
        return {
          ...current,
          dataSource,
          localization: webDataRocksPtBR,
        };
      }
    } catch {
      // ignore
    }
    return null;
  }, [dataSource]);

  // Redesenha ao redimensionar o card, sem remontar (preserva tela cheia do WDR).
  useEffect(() => {
    const el = containerRef.current;
    if (!el || !prefsReady) {
      return;
    }

    let frame = 0;
    const refreshLayout = () => {
      if (isPivotFullscreenActive(el)) {
        return;
      }
      try {
        pivotRef.current?.webdatarocks?.refresh?.();
      } catch {
        // ignore
      }
    };

    const observer = new ResizeObserver(() => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(refreshLayout);
    });
    observer.observe(el);

    const onFullscreenChange = () => {
      // Ao sair da tela cheia, redesenha no tamanho do card.
      if (!document.fullscreenElement) {
        requestAnimationFrame(refreshLayout);
      }
    };
    document.addEventListener('fullscreenchange', onFullscreenChange);

    return () => {
      cancelAnimationFrame(frame);
      observer.disconnect();
      document.removeEventListener('fullscreenchange', onFullscreenChange);
    };
  }, [prefsReady, dataKey]);

  const handleReportChange = useCallback(() => {
    if (skipNextChangeRef.current) {
      skipNextChangeRef.current = false;
      return;
    }
    const captured = captureCurrentReport();
    if (captured) {
      queueSave(captured);
    }
  }, [captureCurrentReport, queueSave]);

  const handleReportComplete = useCallback(() => {
    if (skipNextChangeRef.current) {
      skipNextChangeRef.current = false;
    }
  }, []);

  if (records.length === 0) {
    return null;
  }

  if (!prefsReady) {
    return <div style={{ width: '100%', height: '100%', minHeight: 0 }} />;
  }

  const report = mergePivotReport(storedConfig, dataSource, webDataRocksPtBR);

  return (
    <div
      ref={containerRef}
      style={{ width: '100%', height: '100%', minHeight: 0, position: 'relative' }}
    >
      <div style={{ position: 'absolute', inset: 0 }}>
        <Pivot
          ref={pivotRef}
          key={`${widgetId}-${dataKey}`}
          toolbar
          height="100%"
          width="100%"
          report={report}
          global={{ localization: webDataRocksPtBR }}
          beforetoolbarcreated={customizePivotToolbar}
          reportchange={handleReportChange}
          reportcomplete={handleReportComplete}
        />
      </div>
    </div>
  );
}
