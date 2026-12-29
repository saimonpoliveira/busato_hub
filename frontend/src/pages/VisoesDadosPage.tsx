import { Divider, Typography } from 'antd';
import { useCallback, useState } from 'react';
import { CrudPage } from '../components/crud/CrudPage';
import {
  dataViewScriptType,
  dataViewStepScriptType,
  dataviewConfig,
  dataviewStepConditionConfig,
  dataviewStepConfig,
  dataviewStepFieldConfig,
  dataviewTypeLabel,
  isConditionFieldDisabled,
  isDataViewFieldDisabled,
  isDataViewStepFieldDisabled,
  isPipelineDataView,
  stepDetailKind,
  stepTypeLabel,
} from '../components/dataview/dataviewConfig';
import type { CrudFieldDef, CrudFieldOption } from '../types/requisicao';

function filterScriptsByType(options: CrudFieldOption[], scriptType: string | undefined) {
  return scriptType ? options.filter((option) => option.sourceType === scriptType) : options;
}

const DATAVIEW_WATCH_FIELDS = ['type'];
const DATAVIEW_STEP_WATCH_FIELDS = ['step_type'];
const CONDITION_WATCH_FIELDS = ['operator'];

// Colunas que só fazem sentido em um tipo de etapa e poluiriam a grade.
const STEP_GRID_OMITTED = [
  'dataview_id',
  'incremental_column',
  'lookback_days',
  'join_kind',
  'match_mode',
  'union_mode',
  'load_mode',
];

const { Title, Paragraph, Text } = Typography;

interface SelectedDataView {
  id: number;
  name: string;
  type: string;
}

interface SelectedStep {
  id: number;
  name: string;
  type: string;
}

export function VisoesDadosPage() {
  const [selected, setSelected] = useState<SelectedDataView | null>(null);
  const [selectedStep, setSelectedStep] = useState<SelectedStep | null>(null);

  const handleRowSelected = useCallback((row: Record<string, unknown> | null) => {
    if (!row) {
      setSelected(null);
      setSelectedStep(null);
      return;
    }
    const id = Number(row.id);
    if (!Number.isFinite(id)) {
      return;
    }
    setSelected({ id, name: String(row.name ?? ''), type: String(row.type ?? '') });
    setSelectedStep(null);
  }, []);

  const handleStepSelected = useCallback((row: Record<string, unknown> | null) => {
    if (!row) {
      setSelectedStep(null);
      return;
    }
    const id = Number(row.id);
    if (!Number.isFinite(id)) {
      return;
    }
    setSelectedStep({ id, name: String(row.name ?? ''), type: String(row.step_type ?? '') });
  }, []);

  const isConfigFieldDisabled = useCallback(
    (field: CrudFieldDef, _row: Record<string, unknown> | null, watched: Record<string, unknown>) =>
      isDataViewFieldDisabled(field.name, watched.type),
    [],
  );

  const filterConfigOptions = useCallback(
    (field: CrudFieldDef, options: CrudFieldOption[], watched: Record<string, unknown>) =>
      field.name === 'script_id' ? filterScriptsByType(options, dataViewScriptType(watched.type)) : options,
    [],
  );

  const filterStepOptions = useCallback(
    (field: CrudFieldDef, options: CrudFieldOption[], watched: Record<string, unknown>) =>
      field.name === 'script_id'
        ? filterScriptsByType(options, dataViewStepScriptType(watched.step_type))
        : options,
    [],
  );

  const isStepFieldDisabled = useCallback(
    (field: CrudFieldDef, _row: Record<string, unknown> | null, watched: Record<string, unknown>) =>
      isDataViewStepFieldDisabled(field.name, watched.step_type),
    [],
  );

  const isConditionDisabled = useCallback(
    (field: CrudFieldDef, _row: Record<string, unknown> | null, watched: Record<string, unknown>) =>
      isConditionFieldDisabled(field.name, watched.operator),
    [],
  );

  const isPipeline = isPipelineDataView(selected ? { type: selected.type } : null);
  const detailKind = isPipeline ? stepDetailKind(selectedStep?.type) : null;

  return (
    <div>
      <Title level={2} style={{ marginBottom: 4 }}>Visões de Dados</Title>
      <Paragraph type="secondary">
        Cadastre as visões que o Hub entrega ao usuário. Cada tipo usa uma configuração diferente:
        Consulta SQL e CSV usam a fonte de dados; Python usa o script; REST usa o endpoint e o
        método HTTP; e Pipeline se configura nas etapas abaixo.
      </Paragraph>

      <CrudPage
        config={dataviewConfig}
        compact
        onRowSelected={handleRowSelected}
        watchFields={DATAVIEW_WATCH_FIELDS}
        isFieldDisabled={isConfigFieldDisabled}
        filterFieldOptions={filterConfigOptions}
        clearDisabledFields
      />

      <Divider style={{ marginTop: 8, marginBottom: 16 }} />

      <Title level={4} style={{ marginBottom: 4 }}>
        Etapas{selected ? ` — ${selected.name}` : ''}
      </Title>
      <Paragraph type="secondary" style={{ marginBottom: 8 }}>
        {!selected && <Text type="secondary">Selecione uma visão de dados para ver suas etapas.</Text>}
        {selected && !isPipeline && (
          <Text type="secondary">
            Esta visão é do tipo {dataviewTypeLabel(selected.type)}: só visões do tipo Pipeline têm etapas.
          </Text>
        )}
        {selected && isPipeline && (
          <Text type="secondary">
            As etapas rodam na ordem informada. Deixe a ordem em branco para incluir a etapa no fim do
            pipeline. Cada tipo pede uma configuração diferente: Extrair e Carregar exigem fonte de dados
            e tabela, SQL exige fonte e script, Transformar, Filtrar, Juntar, Unir e Carregar exigem o conjunto
            de entrada, e Juntar e Unir também pedem o conjunto da direita.
          </Text>
        )}
      </Paragraph>

      <CrudPage
        config={dataviewStepConfig}
        compact
        readOnly={!isPipeline}
        onRowSelected={handleStepSelected}
        parentFilter={{ field: 'dataview_id', value: selected && isPipeline ? String(selected.id) : '' }}
        omitFromGrid={STEP_GRID_OMITTED}
        watchFields={DATAVIEW_STEP_WATCH_FIELDS}
        isFieldDisabled={isStepFieldDisabled}
        filterFieldOptions={filterStepOptions}
        clearDisabledFields
      />

      <Divider style={{ marginTop: 8, marginBottom: 16 }} />

      <Title level={4} style={{ marginBottom: 4 }}>
        {detailKind === 'conditions' ? 'Condições' : 'Colunas'}
        {selectedStep ? ` — ${selectedStep.name}` : ''}
      </Title>
      <Paragraph type="secondary" style={{ marginBottom: 8 }}>
        {!selectedStep && <Text type="secondary">Selecione uma etapa para detalhar a configuração dela.</Text>}
        {selectedStep && detailKind === 'fields' && (
          <Text type="secondary">
            Colunas manipuladas pela etapa {stepTypeLabel(selectedStep.type)}. Informe a coluna de origem
            ou uma expressão de cálculo; o nome resultante e a conversão são opcionais, e Chave marca as
            colunas que identificam o registro na gravação.
          </Text>
        )}
        {selectedStep && detailKind === 'conditions' && (
          <Text type="secondary">
            Comparações da etapa {stepTypeLabel(selectedStep.type)}. Em uma junção, compare a coluna da
            esquerda com a da direita usando Outra coluna.
          </Text>
        )}
        {selectedStep && detailKind === null && selectedStep.type === 'SQL' && (
          <Text type="secondary">
            A etapa SQL se configura pela fonte, pelo script e pelo conjunto de saída, sem colunas ou condições.
          </Text>
        )}
        {selectedStep && detailKind === null && selectedStep.type === 'UNION' && (
          <Text type="secondary">
            A etapa Unir empilha as linhas dos dois conjuntos de entrada. Os dois precisam ter a mesma
            estrutura de colunas; o modo define se as duplicatas entram (Todas as linhas) ou saem
            (Sem duplicatas).
          </Text>
        )}
        {selectedStep && detailKind === null && selectedStep.type !== 'SQL' && selectedStep.type !== 'UNION' && (
          <Text type="secondary">
            A etapa {stepTypeLabel(selectedStep.type)} não usa colunas nem condições adicionais.
          </Text>
        )}
      </Paragraph>

      {detailKind === 'conditions' ? (
        <CrudPage
          config={dataviewStepConditionConfig}
          compact
          parentFilter={{ field: 'step_id', value: String(selectedStep?.id ?? '') }}
          omitFromGrid={['step_id']}
          watchFields={CONDITION_WATCH_FIELDS}
          isFieldDisabled={isConditionDisabled}
          clearDisabledFields
        />
      ) : (
        <CrudPage
          config={dataviewStepFieldConfig}
          compact
          readOnly={detailKind !== 'fields'}
          parentFilter={{ field: 'step_id', value: detailKind === 'fields' ? String(selectedStep?.id ?? '') : '' }}
          omitFromGrid={['step_id']}
        />
      )}
    </div>
  );
}
