import type { CrudFieldOption, CrudPageConfig } from '../../types/requisicao';

export const SCRIPT_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'SQL', label: 'SQL' },
  { value: 'PYTHON', label: 'Python' },
];

export const scriptsConfig: CrudPageConfig = {
  title: 'Scripts',
  endpoint: 'scripts',
  idFields: ['id'],
  formModalWidth: 900,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.6, gridOnly: true },
    { name: 'code', label: 'Código', type: 'text', required: true, maxLength: 100, gridWidth: 1.4 },
    { name: 'description', label: 'Descrição', type: 'text', required: true, maxLength: 100, gridWidth: 2 },
    { name: 'type', label: 'Tipo', type: 'select', required: true, options: SCRIPT_TYPE_OPTIONS, defaultValue: 'SQL', gridWidth: 0.9 },
    { name: 'script_text', label: 'Script', type: 'textarea', required: true, rows: 14, monospace: true, gridWidth: 3 },
  ],
};
