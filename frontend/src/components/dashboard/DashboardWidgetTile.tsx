import {
  BarChartOutlined,
  DatabaseOutlined,
  OrderedListOutlined,
  TableOutlined,
} from '@ant-design/icons';
import { Alert, Empty, Spin, Statistic, Table, Tag, Typography, theme } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useMemo } from 'react';
import { useDataViewExecute, type DataViewResult } from '../../api/dataviewExecute';
import { getApiErrorMessage } from '../../api/errors';
import type { DashboardWidgetView } from '../../types/dashboard';
import { DashboardWidgetChart } from './DashboardWidgetChart';
import { DashboardWidgetPivot } from './DashboardWidgetPivot';

const { Text, Paragraph } = Typography;

const TYPE_LABEL: Record<string, string> = {
  METRIC: 'Métrica',
  TABLE: 'Tabela',
  CHART: 'Gráfico',
  LIST: 'Lista',
  PIVOT: 'Pivot',
};

function typeIcon(type: string) {
  switch (type) {
    case 'TABLE':
      return <TableOutlined />;
    case 'CHART':
      return <BarChartOutlined />;
    case 'LIST':
      return <OrderedListOutlined />;
    case 'PIVOT':
      return <TableOutlined />;
    default:
      return <DatabaseOutlined />;
  }
}

function formatCell(value: unknown): string {
  if (value == null) {
    return '';
  }
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  return String(value);
}

function metricValue(result: DataViewResult): string | number {
  const first = result.rows[0]?.[0];
  if (first == null) {
    return 0;
  }
  if (typeof first === 'number') {
    return first;
  }
  const asNumber = Number(first);
  return Number.isFinite(asNumber) && String(first).trim() !== '' ? asNumber : formatCell(first);
}

interface DashboardWidgetTileProps {
  widget: DashboardWidgetView;
}

export function DashboardWidgetTile({ widget }: DashboardWidgetTileProps) {
  const { token } = theme.useToken();
  const typeLabel = TYPE_LABEL[widget.card_type] ?? widget.card_type;
  const canExecute = widget.dataview_id != null && widget.dataview_id > 0;
  const query = useDataViewExecute(canExecute ? widget.dataview_id : null, widget.card_type);
  const isPivot = widget.card_type === 'PIVOT';

  const tableColumns = useMemo<ColumnsType<Record<string, unknown>>>(() => {
    if (!query.data) {
      return [];
    }
    return query.data.columns.map((column, index) => ({
      title: column || `Coluna ${index + 1}`,
      dataIndex: `c${index}`,
      key: `c${index}`,
      ellipsis: true,
    }));
  }, [query.data]);

  const tableRows = useMemo(() => {
    if (!query.data) {
      return [];
    }
    return query.data.rows.map((row, rowIndex) => {
      const record: Record<string, unknown> = { key: rowIndex };
      row.forEach((cell, cellIndex) => {
        record[`c${cellIndex}`] = formatCell(cell);
      });
      return record;
    });
  }, [query.data]);

  const source = widget.dataview_name
    ? `Visão: ${widget.dataview_name}`
    : 'Sem visão de dados vinculada';

  return (
    <section
      style={{
        height: '100%',
        minHeight: isPivot ? 420 : 140,
        display: 'flex',
        flexDirection: 'column',
        padding: '16px 18px',
        border: `1px solid ${token.colorBorderSecondary}`,
        background: token.colorBgContainer,
        boxSizing: 'border-box',
      }}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', gap: 12, marginBottom: 8, flexShrink: 0 }}>
        <Text strong style={{ fontSize: 15 }}>{widget.title}</Text>
        <Text type="secondary" style={{ fontSize: 12 }}>{typeLabel}</Text>
      </div>

      <div
        className="theme-scrollbar"
        style={{
          flex: 1,
          minHeight: isPivot ? 280 : 0,
          overflow: isPivot ? 'hidden' : 'auto',
          display: 'flex',
          flexDirection: 'column',
        }}
      >
        {!canExecute && (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="Vincule uma visão de dados ao card para exibir dados."
          />
        )}

        {canExecute && query.isLoading && (
          <div style={{ textAlign: 'center', padding: 24 }}>
            <Spin />
          </div>
        )}

        {canExecute && query.isError && (
          <Alert
            type="error"
            showIcon
            message="Falha ao executar a visão"
            description={getApiErrorMessage(query.error, 'Erro desconhecido')}
          />
        )}

        {canExecute && query.data && widget.card_type === 'METRIC' && (
          <div style={{ display: 'flex', justifyContent: 'center', paddingTop: 8 }}>
            <Statistic
              title={widget.card_description || widget.card_name}
              value={metricValue(query.data)}
            />
          </div>
        )}

        {canExecute && query.data && widget.card_type === 'TABLE' && (
          <Table
            size="small"
            pagination={false}
            columns={tableColumns}
            dataSource={tableRows}
            scroll={{ x: true }}
          />
        )}

        {canExecute && query.data && widget.card_type === 'LIST' && (
          <ul style={{ margin: 0, paddingLeft: 18 }}>
            {query.data.rows.map((row, index) => (
              <li key={index}>{formatCell(row[0])}</li>
            ))}
          </ul>
        )}

        {canExecute && query.data && widget.card_type === 'CHART' && (
          <DashboardWidgetChart
            result={query.data}
            chartKind={widget.chart_kind}
            aggregation={widget.chart_aggregation}
            categoryField={widget.category_field}
            valueField={widget.value_field}
            valueFields={widget.value_fields}
          />
        )}

        {canExecute && query.data && isPivot && (
          query.data.row_count === 0 ? (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="A visão não retornou linhas." />
          ) : (
            <div style={{ flex: 1, minHeight: 0, width: '100%' }}>
              <DashboardWidgetPivot widgetId={widget.id} result={query.data} />
            </div>
          )
        )}

        {canExecute && query.data && !TYPE_LABEL[widget.card_type] && (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={
              <span>
                {typeIcon(widget.card_type)} Exibição de {typeLabel.toLowerCase()} ainda não implementada
                ({query.data.row_count} linha{query.data.row_count === 1 ? '' : 's'} carregada
                {query.data.row_count === 1 ? '' : 's'}).
              </span>
            }
          />
        )}
      </div>

      <Paragraph type="secondary" style={{ margin: '8px 0 0', fontSize: 12, flexShrink: 0 }}>
        {source}
        {isPivot && ' · arranjo salvo por usuário'}
        {query.data?.truncated && (
          <>
            {' '}
            <Tag color="orange">resultado truncado</Tag>
          </>
        )}
        {query.data != null && query.data.elapsed_ms >= 0 && (
          <> · {query.data.elapsed_ms} ms</>
        )}
      </Paragraph>
    </section>
  );
}
