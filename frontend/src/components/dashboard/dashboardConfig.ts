import type { CrudPageConfig } from '../../types/requisicao';

export const dashboardConfig: CrudPageConfig = {
  title: 'Dashboards',
  endpoint: 'dashboards',
  idFields: ['id'],
  formModalWidth: 640,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'name', label: 'Nome', type: 'text', required: true, maxLength: 200, gridWidth: 2 },
    { name: 'description', label: 'Descrição', type: 'textarea', maxLength: 500, rows: 3, gridWidth: 2.6 },
    { name: 'enabled', label: 'Ativo', type: 'boolean', defaultValue: true, gridWidth: 0.8 },
  ],
};

export const widgetConfig: CrudPageConfig = {
  title: 'Widgets',
  endpoint: 'widgets',
  idFields: ['id'],
  formModalWidth: 640,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'dashboard_id', label: 'Dashboard', type: 'number', required: true },
    { name: 'card_id', label: 'Card', type: 'select', required: true, optionsSource: 'cards', gridWidth: 1.8 },
    { name: 'title', label: 'Título', type: 'text', maxLength: 200, gridWidth: 1.8 },
    { name: 'ordinal', label: 'Ordem', type: 'number', gridWidth: 0.7 },
    { name: 'col', label: 'Coluna', type: 'number', gridWidth: 0.7 },
    { name: 'row', label: 'Linha', type: 'number', gridWidth: 0.7 },
    { name: 'col_span', label: 'Largura', type: 'number', defaultValue: 1, gridWidth: 0.7 },
    { name: 'row_span', label: 'Altura', type: 'number', defaultValue: 1, gridWidth: 0.7 },
    { name: 'enabled', label: 'Ativo', type: 'boolean', defaultValue: true, gridWidth: 0.8 },
  ],
};
