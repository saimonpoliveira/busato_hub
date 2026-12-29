import type { CrudFieldOption, CrudPageConfig } from '../../types/requisicao';

export const DATAVIEW_PIPELINE_TYPE = 'PIPELINE';

export const DATAVIEW_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'SQL_QUERY', label: 'Consulta SQL' },
  { value: DATAVIEW_PIPELINE_TYPE, label: 'Pipeline' },
  { value: 'PYTHON', label: 'Python' },
  { value: 'REST', label: 'REST' },
  { value: 'CSV', label: 'CSV' },
];

export const DATAVIEW_STEP_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'EXTRACT', label: 'Extrair' },
  { value: 'SQL', label: 'SQL' },
  { value: 'TRANSFORM', label: 'Transformar' },
  { value: 'FILTER', label: 'Filtrar' },
  { value: 'JOIN', label: 'Juntar' },
  { value: 'UNION', label: 'Unir' },
  { value: 'LOAD', label: 'Carregar' },
];

export const HTTP_METHOD_OPTIONS: CrudFieldOption[] = [
  { value: 'GET', label: 'GET' },
  { value: 'POST', label: 'POST' },
  { value: 'PUT', label: 'PUT' },
  { value: 'PATCH', label: 'PATCH' },
  { value: 'DELETE', label: 'DELETE' },
];

export function dataviewTypeLabel(type: string): string {
  return DATAVIEW_TYPE_OPTIONS.find((option) => option.value === type)?.label ?? type;
}

/** Só visões do tipo PIPELINE têm etapas. */
export function isPipelineDataView(row: Record<string, unknown> | null): boolean {
  return row?.type === DATAVIEW_PIPELINE_TYPE;
}

/** Campos de configuração que valem para cada tipo. PIPELINE se configura nas etapas. */
const DATAVIEW_FIELDS_BY_TYPE: Record<string, string[]> = {
  SQL_QUERY: ['datasource_id', 'script_id'],
  [DATAVIEW_PIPELINE_TYPE]: [],
  PYTHON: ['script_id'],
  REST: ['endpoint', 'http_method'],
  CSV: ['datasource_id'],
};

const DATAVIEW_TYPE_DEPENDENT_FIELDS = ['datasource_id', 'script_id', 'endpoint', 'http_method'];

/** Enquanto o tipo não é escolhido, nenhum campo de configuração fica liberado. */
export function isDataViewFieldDisabled(fieldName: string, type: unknown): boolean {
  if (!DATAVIEW_TYPE_DEPENDENT_FIELDS.includes(fieldName)) {
    return false;
  }
  const allowed = DATAVIEW_FIELDS_BY_TYPE[String(type ?? '')];
  return allowed ? !allowed.includes(fieldName) : true;
}

/** Linguagem do script exigida por cada tipo de visão. */
const SCRIPT_TYPE_BY_DATAVIEW_TYPE: Record<string, string> = {
  SQL_QUERY: 'SQL',
  PYTHON: 'PYTHON',
};

export function dataViewScriptType(type: unknown): string | undefined {
  return SCRIPT_TYPE_BY_DATAVIEW_TYPE[String(type ?? '')];
}

export const JOIN_KIND_OPTIONS: CrudFieldOption[] = [
  { value: 'INNER', label: 'Interna' },
  { value: 'LEFT', label: 'Esquerda' },
  { value: 'RIGHT', label: 'Direita' },
  { value: 'FULL', label: 'Completa' },
];

export const MATCH_MODE_OPTIONS: CrudFieldOption[] = [
  { value: 'ALL', label: 'Todas as condições' },
  { value: 'ANY', label: 'Qualquer condição' },
];

export const LOAD_MODE_OPTIONS: CrudFieldOption[] = [
  { value: 'APPEND', label: 'Acrescentar' },
  { value: 'REPLACE', label: 'Substituir' },
  { value: 'UPSERT', label: 'Atualizar ou inserir' },
];

export const UNION_MODE_OPTIONS: CrudFieldOption[] = [
  { value: 'ALL', label: 'Todas as linhas' },
  { value: 'DISTINCT', label: 'Sem duplicatas' },
];

export const DATA_TYPE_OPTIONS: CrudFieldOption[] = [
  { value: 'TEXT', label: 'Texto' },
  { value: 'INTEGER', label: 'Inteiro' },
  { value: 'DECIMAL', label: 'Decimal' },
  { value: 'DATE', label: 'Data' },
  { value: 'DATETIME', label: 'Data e hora' },
  { value: 'BOOLEAN', label: 'Booleano' },
];

export const OPERATOR_OPTIONS: CrudFieldOption[] = [
  { value: 'EQ', label: 'Igual a' },
  { value: 'NE', label: 'Diferente de' },
  { value: 'GT', label: 'Maior que' },
  { value: 'GE', label: 'Maior ou igual a' },
  { value: 'LT', label: 'Menor que' },
  { value: 'LE', label: 'Menor ou igual a' },
  { value: 'IN', label: 'Está na lista' },
  { value: 'NOT_IN', label: 'Não está na lista' },
  { value: 'LIKE', label: 'Contém' },
  { value: 'IS_NULL', label: 'É nulo' },
  { value: 'IS_NOT_NULL', label: 'Não é nulo' },
];

/** Operadores que comparam a coluna com nada, e por isso dispensam valor. */
const VALUELESS_OPERATORS = ['IS_NULL', 'IS_NOT_NULL'];

export const VALUE_KIND_OPTIONS: CrudFieldOption[] = [
  { value: 'LITERAL', label: 'Valor digitado' },
  { value: 'FIELD', label: 'Outra coluna' },
];

/** Cada tipo de etapa usa um subconjunto das colunas de configuração. */
const DATAVIEW_STEP_FIELDS_BY_TYPE: Record<string, string[]> = {
  EXTRACT: ['datasource_id', 'table_name', 'incremental_column', 'lookback_days', 'output_name'],
  SQL: ['datasource_id', 'script_id', 'output_name'],
  TRANSFORM: ['input_name', 'output_name'],
  FILTER: ['input_name', 'match_mode', 'output_name'],
  JOIN: ['input_name', 'right_input', 'join_kind', 'output_name'],
  UNION: ['input_name', 'right_input', 'union_mode', 'output_name'],
  LOAD: ['datasource_id', 'table_name', 'input_name', 'load_mode'],
};

const DATAVIEW_STEP_TYPE_DEPENDENT_FIELDS = [
  'datasource_id',
  'script_id',
  'input_name',
  'right_input',
  'output_name',
  'table_name',
  'incremental_column',
  'lookback_days',
  'join_kind',
  'match_mode',
  'union_mode',
  'load_mode',
];

/** Etapas que detalham sua configuração em colunas. */
const FIELD_STEP_TYPES = ['EXTRACT', 'TRANSFORM', 'LOAD'];

/** Etapas que detalham sua configuração em comparações. */
const CONDITION_STEP_TYPES = ['FILTER', 'JOIN'];

export type StepDetailKind = 'fields' | 'conditions' | null;

/** Qual tabela filha a etapa usa para o resto da configuração. */
export function stepDetailKind(stepType: unknown): StepDetailKind {
  const type = String(stepType ?? '');
  if (FIELD_STEP_TYPES.includes(type)) {
    return 'fields';
  }
  if (CONDITION_STEP_TYPES.includes(type)) {
    return 'conditions';
  }
  return null;
}

export function stepTypeLabel(stepType: string): string {
  return DATAVIEW_STEP_TYPE_OPTIONS.find((option) => option.value === stepType)?.label ?? stepType;
}

/** O valor da condição não se aplica quando o operador testa apenas nulidade. */
export function isConditionFieldDisabled(fieldName: string, operator: unknown): boolean {
  if (fieldName !== 'value' && fieldName !== 'value_kind') {
    return false;
  }
  return VALUELESS_OPERATORS.includes(String(operator ?? ''));
}

export function isDataViewStepFieldDisabled(fieldName: string, stepType: unknown): boolean {
  if (!DATAVIEW_STEP_TYPE_DEPENDENT_FIELDS.includes(fieldName)) {
    return false;
  }
  const allowed = DATAVIEW_STEP_FIELDS_BY_TYPE[String(stepType ?? '')];
  return allowed ? !allowed.includes(fieldName) : true;
}

/** A única etapa que roda script é a SQL. */
export function dataViewStepScriptType(stepType: unknown): string | undefined {
  return String(stepType ?? '') === 'SQL' ? 'SQL' : undefined;
}

export const dataviewConfig: CrudPageConfig = {
  title: 'Visões de Dados',
  endpoint: 'dataviews',
  idFields: ['id'],
  formModalWidth: 640,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'name', label: 'Nome', type: 'text', required: true, maxLength: 200, gridWidth: 2 },
    { name: 'description', label: 'Descrição', type: 'textarea', maxLength: 500, rows: 3, gridWidth: 2.6 },
    { name: 'type', label: 'Tipo', type: 'select', required: true, options: DATAVIEW_TYPE_OPTIONS, gridWidth: 1.2 },
    { name: 'datasource_id', label: 'Fonte de dados', type: 'select', optionsSource: 'datasources', gridWidth: 1.6 },
    { name: 'script_id', label: 'Script', type: 'select', optionsSource: 'scripts', gridWidth: 1.6 },
    { name: 'endpoint', label: 'Endpoint', type: 'text', maxLength: 500, gridWidth: 2 },
    { name: 'http_method', label: 'Método HTTP', type: 'select', options: HTTP_METHOD_OPTIONS, gridWidth: 1 },
  ],
};

export const dataviewStepConfig: CrudPageConfig = {
  title: 'Etapas',
  endpoint: 'dataview-steps',
  idFields: ['id'],
  formModalWidth: 720,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'dataview_id', label: 'Visão de dados', type: 'number', required: true },
    { name: 'step_order', label: 'Ordem', type: 'number', gridWidth: 0.7 },
    { name: 'name', label: 'Nome', type: 'text', required: true, maxLength: 200, gridWidth: 2 },
    {
      name: 'step_type',
      label: 'Tipo da etapa',
      type: 'select',
      required: true,
      options: DATAVIEW_STEP_TYPE_OPTIONS,
      gridWidth: 1.3,
    },
    { name: 'datasource_id', label: 'Fonte de dados', type: 'select', optionsSource: 'datasources', gridWidth: 1.6 },
    { name: 'script_id', label: 'Script', type: 'select', optionsSource: 'scripts', gridWidth: 1.6 },
    { name: 'table_name', label: 'Tabela', type: 'text', maxLength: 200, gridWidth: 1.4 },
    { name: 'input_name', label: 'Conjunto de entrada', type: 'text', maxLength: 200, gridWidth: 1.4 },
    { name: 'right_input', label: 'Conjunto da direita', type: 'text', maxLength: 200, gridWidth: 1.4 },
    { name: 'output_name', label: 'Conjunto de saída', type: 'text', maxLength: 200, gridWidth: 1.4 },
    { name: 'join_kind', label: 'Tipo de junção', type: 'select', options: JOIN_KIND_OPTIONS, gridWidth: 1.1 },
    { name: 'match_mode', label: 'Combinação', type: 'select', options: MATCH_MODE_OPTIONS, gridWidth: 1.3 },
    { name: 'union_mode', label: 'Modo de união', type: 'select', options: UNION_MODE_OPTIONS, gridWidth: 1.3 },
    { name: 'load_mode', label: 'Modo de gravação', type: 'select', options: LOAD_MODE_OPTIONS, gridWidth: 1.3 },
    { name: 'incremental_column', label: 'Coluna incremental', type: 'text', maxLength: 100, gridWidth: 1.3 },
    { name: 'lookback_days', label: 'Janela (dias)', type: 'number', gridWidth: 0.9 },
    { name: 'enabled', label: 'Ativa', type: 'boolean', defaultValue: true, gridWidth: 0.8 },
  ],
};

export const dataviewStepFieldConfig: CrudPageConfig = {
  title: 'Colunas',
  endpoint: 'dataview-step-fields',
  idFields: ['id'],
  formModalWidth: 640,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'step_id', label: 'Etapa', type: 'number', required: true },
    { name: 'ordinal', label: 'Ordem', type: 'number', gridWidth: 0.7 },
    { name: 'source_field', label: 'Coluna de origem', type: 'text', maxLength: 100, gridWidth: 1.6 },
    { name: 'target_field', label: 'Nome resultante', type: 'text', maxLength: 100, gridWidth: 1.6 },
    { name: 'data_type', label: 'Converter para', type: 'select', options: DATA_TYPE_OPTIONS, gridWidth: 1.2 },
    { name: 'expression', label: 'Expressão', type: 'text', maxLength: 500, gridWidth: 2.2 },
    { name: 'is_key', label: 'Chave', type: 'boolean', gridWidth: 0.8 },
  ],
};

export const dataviewStepConditionConfig: CrudPageConfig = {
  title: 'Condições',
  endpoint: 'dataview-step-conditions',
  idFields: ['id'],
  formModalWidth: 640,
  fields: [
    { name: 'id', label: 'ID', type: 'number', gridWidth: 0.5, gridOnly: true },
    { name: 'step_id', label: 'Etapa', type: 'number', required: true },
    { name: 'ordinal', label: 'Ordem', type: 'number', gridWidth: 0.7 },
    { name: 'field', label: 'Campo', type: 'text', required: true, maxLength: 100, gridWidth: 1.6 },
    {
      name: 'operator',
      label: 'Operador',
      type: 'select',
      required: true,
      options: OPERATOR_OPTIONS,
      defaultValue: 'EQ',
      gridWidth: 1.4,
    },
    {
      name: 'value_kind',
      label: 'Comparar com',
      type: 'select',
      options: VALUE_KIND_OPTIONS,
      defaultValue: 'LITERAL',
      gridWidth: 1.3,
    },
    { name: 'value', label: 'Valor', type: 'text', maxLength: 500, gridWidth: 1.8 },
  ],
};
