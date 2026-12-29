import { PlayCircleOutlined } from '@ant-design/icons';
import { useMutation } from '@tanstack/react-query';
import { Alert, App, Button, Select, Space, Splitter, Tag, Typography } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { executeSqlQuery, type SqlQueryResult } from '../../api/sqlQuery';
import { getApiErrorMessage } from '../../api/errors';
import { datasourceTypeLabel } from '../datasource/datasourceConfig';
import { SqlEditor, SQL_EDITOR_MAX_HEIGHT, type SqlEditorHandle } from './SqlEditor';
import { SqlQueryResultsGrid } from './SqlQueryResultsGrid';
import { SqlSchemaBrowser } from './SqlSchemaBrowser';
import type { SqlQueryTab } from './sqlQueryWorkspace';

const { Text } = Typography;

const MAX_ROWS_OPTIONS = [100, 1000, 5000, 10000].map((value) => ({
  value,
  label: `${value.toLocaleString('pt-BR')} linhas`,
}));

export interface SqlDatasourceOption {
  id: number;
  name: string;
  type: string;
}

interface SqlQueryTabPanelProps {
  tab: SqlQueryTab;
  datasources: SqlDatasourceOption[];
  active: boolean;
  onChange: (patch: Partial<SqlQueryTab>) => void;
}

export function SqlQueryTabPanel({ tab, datasources, active, onChange }: SqlQueryTabPanelProps) {
  const { message } = App.useApp();
  const [maxRows, setMaxRows] = useState(1000);
  const [result, setResult] = useState<SqlQueryResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const editorRef = useRef<SqlEditorHandle>(null);

  const { mutate, isPending } = useMutation({
    mutationFn: (sql: string) => executeSqlQuery({ datasource_id: tab.datasourceId as number, sql, max_rows: maxRows }),
    onSuccess: (data) => {
      setError(null);
      setResult(data);
    },
    onError: (mutationError) => {
      setResult(null);
      setError(getApiErrorMessage(mutationError, 'Não foi possível executar o comando.'));
    },
  });

  const runSql = useCallback(
    (sql: string) => {
      if (!tab.datasourceId) {
        message.warning('Selecione uma fonte de dados.');
        return;
      }
      const command = sql.trim();
      if (!command) {
        message.warning('Informe o comando SQL.');
        return;
      }
      mutate(command);
    },
    [message, mutate, tab.datasourceId],
  );

  const execute = useCallback(() => {
    runSql(editorRef.current?.getExecuteSql() ?? tab.sql);
  }, [runSql, tab.sql]);

  // Ctrl+Enter também fora do editor, só na aba visível.
  useEffect(() => {
    if (!active) {
      return;
    }

    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
        event.preventDefault();
        execute();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [active, execute]);

  const insertObject = useCallback(
    (qualifiedName: string) => {
      const command = `SELECT *\nFROM ${qualifiedName}`;
      const current = tab.sql.trim();
      onChange({ sql: current ? `${current}\n\n${command}` : command });
    },
    [onChange, tab.sql],
  );

  const editor = (
    <SqlEditor
      ref={editorRef}
      value={tab.sql}
      onChange={(sql) => onChange({ sql })}
      onExecute={active ? runSql : undefined}
    />
  );

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        gap: 12,
        height: '100%',
        minHeight: 0,
        overflow: 'hidden',
      }}
    >
      <Space wrap style={{ width: '100%', justifyContent: 'space-between', flexShrink: 0 }}>
        <Space wrap>
          <Select
            placeholder="Fonte de dados"
            style={{ width: 280 }}
            value={tab.datasourceId}
            onChange={(datasourceId) => onChange({ datasourceId })}
            options={datasources.map((item) => ({
              value: item.id,
              label: `${item.name} — ${datasourceTypeLabel(item.type)}`,
            }))}
            showSearch
            optionFilterProp="label"
          />
          <Select
            style={{ width: 150 }}
            value={maxRows}
            onChange={setMaxRows}
            options={MAX_ROWS_OPTIONS}
            title="Limite de linhas trazidas"
          />
          <Button type="primary" icon={<PlayCircleOutlined />} loading={isPending} onClick={execute}>
            Executar
          </Button>
          <Text type="secondary">Ctrl+Enter (seleção ou tudo)</Text>
        </Space>
        {result && (
          <Space size={8}>
            <Text type="secondary">
              {result.is_result_set
                ? `${result.row_count.toLocaleString('pt-BR')} registro(s) em ${result.elapsed_ms} ms`
                : `${(result.rows_affected ?? 0).toLocaleString('pt-BR')} linha(s) afetada(s) em ${result.elapsed_ms} ms`}
            </Text>
            {result.truncated && <Tag color="warning">Limite de {maxRows.toLocaleString('pt-BR')} linhas</Tag>}
          </Space>
        )}
      </Space>

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '260px minmax(0, 1fr)',
          // Linha definida: sem ela a altura da linha vira a do conteúdo e o grid de
          // resultados estica a página em vez de rolar internamente.
          gridTemplateRows: 'minmax(0, 1fr)',
          gap: 12,
          flex: 1,
          minHeight: 0,
          overflow: 'hidden',
        }}
      >
        <SqlSchemaBrowser datasourceId={tab.datasourceId} onSelect={insertObject} />

        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, minHeight: 0, minWidth: 0 }}>
          {error && <Alert type="error" showIcon message={error} />}

          {result ? (
            <Splitter layout="vertical" style={{ flex: 1, minHeight: 0 }}>
              {/* Editor com tamanho inicial modesto: o resultado é o que interessa ler. */}
              <Splitter.Panel defaultSize={260} min={120} max={SQL_EDITOR_MAX_HEIGHT}>
                {editor}
              </Splitter.Panel>
              <Splitter.Panel min={160}>
                <div
                  style={{
                    height: '100%',
                    minHeight: 0,
                    paddingTop: 8,
                    display: 'flex',
                    flexDirection: 'column',
                  }}
                >
                  {result.is_result_set ? (
                    <SqlQueryResultsGrid columns={result.columns} rows={result.rows} />
                  ) : (
                    <Alert
                      type="success"
                      showIcon
                      message={`Comando executado. ${(result.rows_affected ?? 0).toLocaleString('pt-BR')} linha(s) afetada(s).`}
                    />
                  )}
                </div>
              </Splitter.Panel>
            </Splitter>
          ) : (
            <div style={{ flex: 1, minHeight: 0 }}>{editor}</div>
          )}
        </div>
      </div>
    </div>
  );
}
