import { Alert, Col, Form, Row, Select, Spin, Typography } from 'antd';
import { useEffect, useMemo } from 'react';
import { useDataViewSample } from '../../api/dataviewExecute';
import { getApiErrorMessage } from '../../api/errors';
import { DashboardWidgetChart } from '../dashboard/DashboardWidgetChart';
import { CHART_AGGREGATION_OPTIONS, CHART_KIND_OPTIONS } from './cardConfig';

const { Text } = Typography;

function normalizeSeriesList(value: unknown, legacy?: unknown): string[] {
  if (Array.isArray(value)) {
    return value.map((item) => String(item).trim()).filter(Boolean);
  }
  const single = String(legacy ?? value ?? '').trim();
  return single ? [single] : [];
}

/**
 * Bloco do formulário de card quando o tipo é CHART:
 * tipo, agregação, selects de coluna (multi-série) e preview.
 */
export function CardChartFormSection() {
  const form = Form.useFormInstance();
  const cardType = Form.useWatch('type', form);
  const dataviewId = Form.useWatch('dataview_id', form);
  const chartKind = Form.useWatch('chart_kind', form);
  const aggregation = Form.useWatch('chart_aggregation', form);
  const categoryField = Form.useWatch('category_field', form);
  const valueFieldsWatch = Form.useWatch('value_fields', form);
  const valueFieldLegacy = Form.useWatch('value_field', form);

  const isChart = String(cardType ?? '') === 'CHART';
  const isCount = String(aggregation ?? '').toUpperCase() === 'COUNT';
  const isPie = String(chartKind ?? '').toUpperCase() === 'PIE';
  const sampleId = isChart && dataviewId != null && Number(dataviewId) > 0
    ? Number(dataviewId)
    : null;
  const sample = useDataViewSample(sampleId);

  const valueFields = useMemo(
    () => normalizeSeriesList(valueFieldsWatch, valueFieldLegacy),
    [valueFieldsWatch, valueFieldLegacy],
  );

  const columnOptions = useMemo(() => {
    const columns = sample.data?.columns ?? [];
    return columns.map((column) => ({
      value: column,
      label: column || '(sem nome)',
    }));
  }, [sample.data?.columns]);

  useEffect(() => {
    if (!isChart) {
      return;
    }
    if (!form.getFieldValue('chart_kind')) {
      form.setFieldValue('chart_kind', 'BAR');
    }
    if (!form.getFieldValue('chart_aggregation')) {
      form.setFieldValue('chart_aggregation', 'SUM');
    }
    const current = form.getFieldValue('value_fields');
    if ((!Array.isArray(current) || current.length === 0) && form.getFieldValue('value_field')) {
      form.setFieldValue('value_fields', [String(form.getFieldValue('value_field'))]);
    }
  }, [form, isChart]);

  useEffect(() => {
    if (!isChart || !sample.data) {
      return;
    }
    const columns = new Set(sample.data.columns.map((column) => column.toLowerCase()));
    const category = String(form.getFieldValue('category_field') ?? '').trim();
    if (category && !columns.has(category.toLowerCase())) {
      form.setFieldValue('category_field', undefined);
    }

    const series = normalizeSeriesList(form.getFieldValue('value_fields'), form.getFieldValue('value_field'))
      .filter((name) => columns.has(name.toLowerCase()));
    form.setFieldValue('value_fields', series);
    form.setFieldValue('value_field', series[0] ?? undefined);
  }, [form, isChart, sample.data]);

  useEffect(() => {
    if (!isChart || isCount) {
      return;
    }
    if (isPie && valueFields.length > 1) {
      form.setFieldValue('value_fields', valueFields.slice(0, 1));
      form.setFieldValue('value_field', valueFields[0]);
    }
  }, [form, isChart, isCount, isPie, valueFields]);

  if (!isChart) {
    return null;
  }

  const autoDetect = valueFields.length === 0 && !String(categoryField ?? '').trim();

  return (
    <div
      style={{
        marginTop: 8,
        paddingTop: 12,
        borderTop: '1px solid var(--ant-color-border-secondary, #f0f0f0)',
      }}
    >
      <Text strong style={{ display: 'block', marginBottom: 12 }}>
        Configuração do gráfico
      </Text>

      <Row gutter={12}>
        <Col span={6}>
          <Form.Item
            name="chart_kind"
            label="Tipo de gráfico"
            rules={[{ required: true, message: 'Informe o tipo de gráfico' }]}
          >
            <Select options={CHART_KIND_OPTIONS} />
          </Form.Item>
        </Col>
        <Col span={6}>
          <Form.Item
            name="chart_aggregation"
            label="Agregação"
            rules={[{ required: true, message: 'Informe a agregação' }]}
          >
            <Select options={CHART_AGGREGATION_OPTIONS} />
          </Form.Item>
        </Col>
        <Col span={6}>
          <Form.Item name="category_field" label="Coluna categoria">
            <Select
              allowClear
              showSearch
              placeholder="Automático"
              options={columnOptions}
              disabled={!sampleId || sample.isLoading || columnOptions.length === 0}
              optionFilterProp="label"
            />
          </Form.Item>
        </Col>
        <Col span={6}>
          <Form.Item
            name="value_fields"
            label="Colunas de valor"
            tooltip={
              isCount
                ? 'Na contagem as colunas de valor são ignoradas'
                : isPie
                  ? 'Pizza usa apenas a primeira série'
                  : 'Selecione uma ou mais colunas (até 8)'
            }
          >
            <Select
              mode="multiple"
              allowClear
              showSearch
              maxCount={isPie ? 1 : 8}
              placeholder={isCount ? 'Ignorada na contagem' : isPie ? 'Automático (1 série)' : 'Automático / várias séries'}
              options={columnOptions}
              disabled={isCount || !sampleId || sample.isLoading || columnOptions.length === 0}
              optionFilterProp="label"
              onChange={(next) => {
                const list = normalizeSeriesList(next);
                form.setFieldValue('value_fields', list);
                form.setFieldValue('value_field', list[0] ?? undefined);
              }}
            />
          </Form.Item>
          <Form.Item name="value_field" hidden>
            <input type="hidden" />
          </Form.Item>
        </Col>
      </Row>

      {!sampleId && (
        <Alert
          type="info"
          showIcon
          message="Selecione uma visão de dados para listar as colunas e pré-visualizar o gráfico."
          style={{ marginBottom: 12 }}
        />
      )}

      {sampleId && sample.isLoading && (
        <div style={{ textAlign: 'center', padding: 24 }}>
          <Spin tip="Carregando amostra da visão..." />
        </div>
      )}

      {sampleId && sample.isError && (
        <Alert
          type="error"
          showIcon
          message="Não foi possível amostrar a visão"
          description={getApiErrorMessage(sample.error, 'Erro desconhecido')}
          style={{ marginBottom: 12 }}
        />
      )}

      {sample.data && (
        <>
          <Text type="secondary" style={{ display: 'block', marginBottom: 8, fontSize: 12 }}>
            Pré-visualização · {sample.data.row_count} linha
            {sample.data.row_count === 1 ? '' : 's'}
            {sample.data.truncated ? ' (truncado)' : ''}
            {autoDetect ? ' · colunas detectadas automaticamente' : ''}
            {valueFields.length > 1 ? ` · ${valueFields.length} séries` : ''}
          </Text>
          <div
            style={{
              border: '1px solid var(--ant-color-border-secondary, #f0f0f0)',
              padding: '8px 8px 0',
              background: 'var(--ant-color-bg-container, #fff)',
            }}
          >
            <DashboardWidgetChart
              result={sample.data}
              chartKind={chartKind || 'BAR'}
              aggregation={aggregation || 'SUM'}
              categoryField={categoryField ? String(categoryField) : undefined}
              valueFields={valueFields}
              height={200}
            />
          </div>
        </>
      )}
    </div>
  );
}
