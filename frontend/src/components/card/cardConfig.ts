import type { CrudFieldDef, CrudFieldOption, CrudPageConfig } from '../../types/requisicao';

export const CARD_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'METRIC', label: 'Métrica' },
  { value: 'TABLE', label: 'Tabela' },
  { value: 'CHART', label: 'Gráfico' },
  { value: 'LIST', label: 'Lista' },
  { value: 'PIVOT', label: 'Pivot' },
];

export const CHART_KIND_OPTIONS: CrudFieldOption[] = [
  { value: 'BAR', label: 'Barras' },
  { value: 'BAR_STACKED', label: 'Barras empilhadas' },
  { value: 'LINE', label: 'Linha' },
  { value: 'PIE', label: 'Pizza (1 série)' },
];

export const CHART_AGGREGATION_OPTIONS: CrudFieldOption[] = [
  { value: 'SUM', label: 'Soma' },
  { value: 'COUNT', label: 'Contagem' },
  { value: 'AVG', label: 'Média' },
  { value: 'MAX', label: 'Máximo' },
  { value: 'MIN', label: 'Mínimo' },
];

/** Campos de gráfico: ficam no payload/grid, mas o form usa CardChartFormSection. */
export const CARD_CHART_FORM_FIELDS = [
  'chart_kind',
  'chart_aggregation',
  'category_field',
  'value_field',
  'value_fields',
];

export const CARD_WATCH_FIELDS = ['type'];

export function isCardFieldDisabled(field: CrudFieldDef, _row: Record<string, unknown> | null, watched: Record<string, unknown>) {
  if (!CARD_CHART_FORM_FIELDS.includes(field.name)) {
    return false;
  }
  return String(watched.type ?? '') !== 'CHART';
}

export const cardConfig: CrudPageConfig = {
  title: 'Cards',
  endpoint: 'cards',
  idFields: ['id'],
  formModalWidth: 900,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'name', label: 'Nome', type: 'text', required: true, maxLength: 200, gridWidth: 2 },
    { name: 'description', label: 'Descrição', type: 'textarea', maxLength: 500, rows: 3, gridWidth: 2.2 },
    { name: 'type', label: 'Tipo', type: 'select', required: true, options: CARD_TYPE_OPTIONS, gridWidth: 1.1 },
    { name: 'dataview_id', label: 'Visão de dados', type: 'select', optionsSource: 'dataviews', gridWidth: 1.6 },
    {
      name: 'chart_kind',
      label: 'Gráfico',
      type: 'select',
      options: CHART_KIND_OPTIONS,
      defaultValue: 'BAR',
      gridWidth: 1.1,
    },
    {
      name: 'chart_aggregation',
      label: 'Agregação',
      type: 'select',
      options: CHART_AGGREGATION_OPTIONS,
      defaultValue: 'SUM',
      gridWidth: 1,
    },
    {
      name: 'category_field',
      label: 'Categoria',
      type: 'text',
      maxLength: 100,
      gridWidth: 1,
    },
    {
      name: 'value_fields',
      label: 'Séries',
      type: 'text',
      gridWidth: 1.4,
    },
    {
      name: 'value_field',
      label: 'Valor',
      type: 'text',
      maxLength: 100,
      gridOnly: true,
    },
    { name: 'enabled', label: 'Ativo', type: 'boolean', defaultValue: true, gridWidth: 0.8 },
  ],
};
