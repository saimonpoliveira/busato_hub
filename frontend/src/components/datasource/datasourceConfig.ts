import type { CrudFieldOption, CrudPageConfig } from '../../types/requisicao';

export const DATASOURCE_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'sqlite', label: 'SQLite' },
  { value: 'postgres', label: 'PostgreSQL' },
  { value: 'sqlserver', label: 'SQL Server' },
  { value: 'oracle', label: 'Oracle' },
  { value: 'firebird', label: 'Firebird' },
  { value: 'csv', label: 'Arquivo CSV' },
  { value: 'excel', label: 'Arquivo Excel' },
  { value: 'json', label: 'JSON' },
];

/** Tipos com driver SQL disponível no Hub para consulta ad hoc. */
export const SQL_DATASOURCE_TYPES = ['sqlite', 'postgres', 'sqlserver'];

export function isSqlDatasourceType(type: string): boolean {
  return SQL_DATASOURCE_TYPES.includes(type);
}

export function datasourceTypeLabel(type: string): string {
  return DATASOURCE_TYPE_OPTIONS.find((option) => option.value === type)?.label ?? type;
}

export const datasourceConfig: CrudPageConfig = {
  title: 'Fontes de Dados',
  endpoint: 'datasources',
  idFields: ['id'],
  formModalWidth: 560,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'name', label: 'Nome', type: 'text', required: true, maxLength: 200, gridWidth: 2.4 },
    { name: 'type', label: 'Tipo', type: 'select', required: true, options: DATASOURCE_TYPE_OPTIONS, gridWidth: 1.2 },
  ],
};

export const datasourcePropertyConfig: CrudPageConfig = {
  title: 'Propriedades',
  endpoint: 'datasource-properties',
  idFields: ['id'],
  formModalWidth: 560,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'datasource_id', label: 'Fonte de dados', type: 'number', required: true },
    { name: 'property', label: 'Propriedade', type: 'text', required: true, maxLength: 200, gridWidth: 1.6 },
    {
      name: 'value',
      label: 'Valor (em branco mantém o atual)',
      type: 'text',
      maxLength: 2000,
      gridWidth: 2.4,
      passwordWhen: 'encrypted',
    },
    { name: 'encrypted', label: 'Protegido', type: 'boolean', defaultValue: false, gridWidth: 0.9 },
    { name: 'has_value', label: 'Valor definido', type: 'boolean', gridWidth: 1, gridOnly: true },
    { name: 'from_template', label: 'Padrão do tipo', type: 'boolean', gridWidth: 1.1, gridOnly: true },
  ],
};

/** Propriedades criadas junto com a fonte de dados só aceitam alteração de valor. */
export function isDatasourcePropertyFromTemplate(row: Record<string, unknown> | null): boolean {
  return Boolean(row?.from_template);
}
