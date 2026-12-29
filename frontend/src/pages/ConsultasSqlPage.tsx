import { useMutation, useQuery } from '@tanstack/react-query';
import { App, Spin, Tabs, Typography } from 'antd';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useCrudList } from '../api/crud';
import { getPreferences, updatePreferences } from '../api/preferences';
import { isSqlDatasourceType } from '../components/datasource/datasourceConfig';
import { SqlQueryTabPanel, type SqlDatasourceOption } from '../components/sqlquery/SqlQueryTabPanel';
import {
  createSqlQueryTab,
  defaultSqlQueryWorkspace,
  nextTabIndex,
  parseSqlQueryWorkspace,
  serializeSqlQueryWorkspace,
  PREF_SQL_QUERY_WORKSPACE,
  type SqlQueryTab,
} from '../components/sqlquery/sqlQueryWorkspace';

const { Title, Paragraph } = Typography;

const SAVE_DEBOUNCE_MS = 800;

export function ConsultasSqlPage() {
  const { message } = App.useApp();
  const [workspace, setWorkspace] = useState(defaultSqlQueryWorkspace);
  const [hydrated, setHydrated] = useState(false);
  // Evita gravar a mesma coisa que acabou de ser lida das preferências.
  const skipSaveRef = useRef(true);

  const { data: datasourceData } = useCrudList<{ id: number; name: string; type: string }>(
    'datasources',
    1,
    200,
  );

  const datasources = useMemo<SqlDatasourceOption[]>(
    () => (datasourceData?.items ?? []).filter((item) => isSqlDatasourceType(item.type)),
    [datasourceData],
  );

  const { data: preferences, isLoading: loadingPreferences } = useQuery({
    queryKey: ['preferences'],
    queryFn: getPreferences,
    staleTime: 5 * 60_000,
  });

  useEffect(() => {
    if (!preferences || hydrated) {
      return;
    }
    setWorkspace(parseSqlQueryWorkspace(preferences[PREF_SQL_QUERY_WORKSPACE]));
    skipSaveRef.current = true;
    setHydrated(true);
  }, [hydrated, preferences]);

  const { mutate: saveWorkspace } = useMutation({
    mutationFn: (value: string) => updatePreferences({ [PREF_SQL_QUERY_WORKSPACE]: value }),
    onError: () => message.warning('Não foi possível salvar as consultas abertas.'),
  });

  useEffect(() => {
    if (!hydrated) {
      return;
    }
    if (skipSaveRef.current) {
      skipSaveRef.current = false;
      return;
    }

    const timer = setTimeout(() => saveWorkspace(serializeSqlQueryWorkspace(workspace)), SAVE_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [hydrated, saveWorkspace, workspace]);

  const updateTab = useCallback((key: string, patch: Partial<SqlQueryTab>) => {
    setWorkspace((current) => ({
      ...current,
      tabs: current.tabs.map((tab) => (tab.key === key ? { ...tab, ...patch } : tab)),
    }));
  }, []);

  const addTab = useCallback(() => {
    setWorkspace((current) => {
      const active = current.tabs.find((tab) => tab.key === current.activeTabKey);
      const created = createSqlQueryTab(nextTabIndex(current.tabs), active?.datasourceId);
      return { activeTabKey: created.key, tabs: [...current.tabs, created] };
    });
  }, []);

  const removeTab = useCallback(
    (key: string) => {
      setWorkspace((current) => {
        if (current.tabs.length === 1) {
          message.info('Mantenha pelo menos uma consulta aberta.');
          return current;
        }

        const tabs = current.tabs.filter((tab) => tab.key !== key);
        return {
          tabs,
          activeTabKey: current.activeTabKey === key ? tabs[tabs.length - 1].key : current.activeTabKey,
        };
      });
    },
    [message],
  );

  if (loadingPreferences && !hydrated) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', padding: 48 }}>
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div className="page-fill-height">
      <Title level={2} style={{ marginBottom: 4 }}>Consultas SQL</Title>
      <Paragraph type="secondary" style={{ marginBottom: 8 }}>
        Execute comandos SQL nas fontes de dados cadastradas em Fontes de Dados. Cada aba guarda a
        fonte escolhida e o texto do comando, e volta como você deixou no próximo acesso.
      </Paragraph>

      <Tabs
        type="editable-card"
        activeKey={workspace.activeTabKey}
        onChange={(activeTabKey) => setWorkspace((current) => ({ ...current, activeTabKey }))}
        onEdit={(targetKey, action) => {
          if (action === 'add') {
            addTab();
            return;
          }
          removeTab(String(targetKey));
        }}
        className="tabs-fill-height"
        items={workspace.tabs.map((tab) => ({
          key: tab.key,
          label: tab.label,
          children: (
            <SqlQueryTabPanel
              tab={tab}
              datasources={datasources}
              active={workspace.activeTabKey === tab.key}
              onChange={(patch) => updateTab(tab.key, patch)}
            />
          ),
        }))}
      />
    </div>
  );
}
