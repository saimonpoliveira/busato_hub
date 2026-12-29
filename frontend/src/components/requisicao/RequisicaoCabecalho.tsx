import { AppstoreOutlined, EditOutlined, PlusOutlined, SettingOutlined, TableOutlined } from '@ant-design/icons';
import { App, Button, Checkbox, Col, ConfigProvider, Form, Input, InputNumber, Modal, Row, Segmented, Select, Space, Tabs, Typography } from 'antd';
import dayjs from 'dayjs';
import { useCallback, useMemo, useRef, useState } from 'react';
import { formatSilangitValue, SILANGIT_OBJ, useSilangitItems } from '../../api/silangit';
import type { PCadReq } from '../../types/requisicao';
import { decimalInputNumberProps, formatDecimal } from '../../utils/formatNumber';
import { FlexibleDatePicker } from '../grid/FlexibleDatePicker';
import { useDbNavigatorOptional, useRegisterDbRecordEditor } from '../../screen';
import { CodeDescriptionField, splitCodeDescription } from '../lookup/CodeDescriptionField';
import { PCadReqLookup } from '../lookup/PCadReqLookup';
import { SPessoasLookup } from '../lookup/SPessoasLookup';
import { SilangitSelect } from '../lookup/SilangitSelect';
import { PropertyGrid } from '../property-grid/PropertyGrid';
import { CabecalhoScrollArea, CABECALHO_FIELDS_COL_SELECTOR } from './CabecalhoScrollArea';
import { useRequisicaoCabecalhoEditor } from './useRequisicaoCabecalhoEditor';
import {
  CABECALHO_FIELD_COLS,
  CABECALHO_FIELD_OPTIONS,
  CABECALHO_FIELDS_MAX_LINES_OPTIONS,
  CABECALHO_MAX_LINES_LIMIT,
  clearHiddenFieldKeys,
  fieldsMaxLinesToGridRows,
  loadColumnCount,
  loadFieldsMaxLines,
  loadHiddenFieldKeys,
  loadPropertyMaxLines,
  loadViewMode,
  resolveVisibleFieldKeys,
  saveColumnCount,
  saveFieldsMaxLines,
  saveHiddenFieldKeys,
  savePropertyMaxLines,
  saveViewMode,
  type CabecalhoFieldKey,
  type CabecalhoViewMode,
} from './requisicaoCabecalhoConfig';

const indexInputNumberProps = {
  ...decimalInputNumberProps,
  precision: 8,
  formatter: (
    value: string | number | undefined,
    info?: { userTyping: boolean; input: string },
  ) => {
    if (value == null || value === '') {
      return '';
    }
    if (info?.userTyping) {
      return info.input;
    }
    return formatDecimal(value, 8);
  },
};

const COLUMN_OPTIONS = [1, 2, 3, 4].map((value) => ({ value, label: String(value) }));
const FIELDS_MAX_LINES_OPTIONS = CABECALHO_FIELDS_MAX_LINES_OPTIONS.map((value) => ({
  value,
  label: value === 0 ? 'Sem limite' : String(value),
}));
const LOCKED_FIELD_KEYS = CABECALHO_FIELD_OPTIONS.filter((option) => option.locked).map((option) => option.key);
const TOGGLEABLE_FIELD_OPTIONS = CABECALHO_FIELD_OPTIONS.filter((option) => !option.locked);

const { Text } = Typography;

function MaxLinesInput({
  value,
  onChange,
}: {
  value: number;
  onChange: (value: number) => void;
}) {
  return (
    <ConfigProvider
      theme={{
        components: {
          InputNumber: {
            handleVisible: true,
          },
        },
      }}
    >
      <InputNumber
        className="cabecalho-max-lines-input"
        min={0}
        max={CABECALHO_MAX_LINES_LIMIT}
        precision={0}
        controls
        value={value}
        onChange={(next) => onChange(next ?? 0)}
        placeholder="0 = sem limite"
      />
    </ConfigProvider>
  );
}

interface RequisicaoCabecalhoProps {
  selected: PCadReq | null;
  onSelect: (record: PCadReq | null) => void;
  storageScope: string;
  editable?: boolean;
  showRecordNavigator?: boolean;
}

export function RequisicaoCabecalho({
  selected,
  onSelect,
  storageScope,
  editable = false,
  showRecordNavigator = false,
}: RequisicaoCabecalhoProps) {
  const { message } = App.useApp();
  const navigator = useDbNavigatorOptional();
  const headerRef = useRef<HTMLDivElement>(null);
  const editor = useRequisicaoCabecalhoEditor({ selected, onSelect, enabled: editable });
  const { formMode, draft, saving, isEditing, canEditRecord, cannotEditMessage, startCreate, startEdit, cancel, save, updateDraft, loadPessoa } = editor;
  const [viewMode, setViewMode] = useState<CabecalhoViewMode>(() => loadViewMode(storageScope));
  const [columnCount, setColumnCount] = useState(() => loadColumnCount(storageScope));
  const [fieldsMaxLines, setFieldsMaxLines] = useState(() => loadFieldsMaxLines(storageScope));
  const [propertyMaxLines, setPropertyMaxLines] = useState(() => loadPropertyMaxLines(storageScope));
  const [hiddenFieldKeys, setHiddenFieldKeys] = useState<Set<CabecalhoFieldKey>>(() => loadHiddenFieldKeys(storageScope));
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [draftViewMode, setDraftViewMode] = useState<CabecalhoViewMode>(() => loadViewMode(storageScope));
  const [draftColumnCount, setDraftColumnCount] = useState(() => loadColumnCount(storageScope));
  const [draftFieldsMaxLines, setDraftFieldsMaxLines] = useState(() => loadFieldsMaxLines(storageScope));
  const [draftPropertyMaxLines, setDraftPropertyMaxLines] = useState(() => loadPropertyMaxLines(storageScope));
  const [draftVisibleFieldKeys, setDraftVisibleFieldKeys] = useState<CabecalhoFieldKey[]>(() =>
    resolveVisibleFieldKeys(loadHiddenFieldKeys(storageScope)),
  );
  const { data: statusItems } = useSilangitItems(SILANGIT_OBJ.PCADREQ_STATUS);

  useRegisterDbRecordEditor(
    editable && showRecordNavigator ? 'main' : null,
    editable && showRecordNavigator
      ? {
          canCreate: !isEditing,
          onCreate: startCreate,
          canEdit: !isEditing && canEditRecord,
          editMessage: cannotEditMessage,
          onEdit: startEdit,
          isEditing,
          showNavigatorSaveCancel: isEditing,
          saving,
          onSave: save,
          onCancel: cancel,
        }
      : null,
  );

  const handleHeaderFocusCapture = useCallback(() => {
    navigator?.activateMain(formMode, selected as Record<string, unknown> | null);
  }, [formMode, navigator, selected]);

  const visibleFieldKeys = useMemo(
    () => resolveVisibleFieldKeys(hiddenFieldKeys),
    [hiddenFieldKeys],
  );
  const visibleFieldKeySet = useMemo(() => new Set(visibleFieldKeys), [visibleFieldKeys]);
  const fieldsMaxGridRows = fieldsMaxLinesToGridRows(fieldsMaxLines);

  const persistViewMode = useCallback((value: CabecalhoViewMode) => {
    setViewMode(value);
    saveViewMode(storageScope, value);
  }, [storageScope]);

  const persistColumnCount = useCallback((value: number) => {
    setColumnCount(value);
    saveColumnCount(storageScope, value);
  }, [storageScope]);

  const persistFieldsMaxLines = useCallback((value: number) => {
    setFieldsMaxLines(value);
    saveFieldsMaxLines(storageScope, value);
  }, [storageScope]);

  const persistPropertyMaxLines = useCallback((value: number) => {
    setPropertyMaxLines(value);
    savePropertyMaxLines(storageScope, value);
  }, [storageScope]);

  const persistHiddenFieldKeys = useCallback((visibleKeys: CabecalhoFieldKey[]) => {
    const visibleSet = new Set(visibleKeys);
    const nextHidden = CABECALHO_FIELD_OPTIONS
      .map((option) => option.key)
      .filter((key) => !visibleSet.has(key));
    const nextHiddenSet = new Set(nextHidden);
    setHiddenFieldKeys(nextHiddenSet);
    saveHiddenFieldKeys(storageScope, nextHidden);
  }, [storageScope]);

  const openOptions = useCallback(() => {
    setDraftViewMode(viewMode);
    setDraftColumnCount(columnCount);
    setDraftFieldsMaxLines(fieldsMaxLines);
    setDraftPropertyMaxLines(propertyMaxLines);
    setDraftVisibleFieldKeys(visibleFieldKeys);
    setOptionsOpen(true);
  }, [columnCount, fieldsMaxLines, propertyMaxLines, viewMode, visibleFieldKeys]);

  const closeOptions = useCallback(() => {
    setOptionsOpen(false);
  }, []);

  const resetFieldChooser = useCallback(() => {
    clearHiddenFieldKeys(storageScope);
    setDraftVisibleFieldKeys(CABECALHO_FIELD_OPTIONS.map((option) => option.key));
  }, [storageScope]);

  const applyOptions = useCallback(() => {
    const visibleSet = new Set([...draftVisibleFieldKeys, ...LOCKED_FIELD_KEYS]);
    const visibleToggleable = TOGGLEABLE_FIELD_OPTIONS.filter((option) => visibleSet.has(option.key));
    if (TOGGLEABLE_FIELD_OPTIONS.length > 0 && visibleToggleable.length === 0) {
      message.warning('Selecione ao menos um campo');
      return;
    }

    const nextVisible = CABECALHO_FIELD_OPTIONS
      .map((option) => option.key)
      .filter((key) => visibleSet.has(key));
    persistHiddenFieldKeys(nextVisible);
    persistViewMode(draftViewMode);
    persistColumnCount(draftColumnCount);
    persistFieldsMaxLines(draftFieldsMaxLines);
    persistPropertyMaxLines(draftPropertyMaxLines);
    setOptionsOpen(false);
  }, [
    draftColumnCount,
    draftFieldsMaxLines,
    draftPropertyMaxLines,
    draftViewMode,
    draftVisibleFieldKeys,
    message,
    persistColumnCount,
    persistFieldsMaxLines,
    persistHiddenFieldKeys,
    persistPropertyMaxLines,
    persistViewMode,
  ]);

  const propertyItems = useMemo(
    () => {
      const moeda = splitCodeDescription(selected?.moeda);
      return [
      {
        key: 'pcadreq_cod',
        label: 'Cód. Requisição',
        children: isEditing ? (
          formMode === 'create' ? (
            <Input
              maxLength={8}
              value={draft.pcadreq_cod}
              onChange={(event) => updateDraft({ pcadreq_cod: event.target.value.toUpperCase() })}
              placeholder="Código"
            />
          ) : (
            <Input readOnly value={draft.pcadreq_cod} />
          )
        ) : (
          <PCadReqLookup
            value={selected?.pcadreq_cod}
            onSelect={onSelect}
          />
        ),
      },
      {
        key: 'pessoa_nome_fantasia',
        label: 'Pessoa (Nome fantasia)',
        children: isEditing ? (
          <CodeDescriptionField
            description={draft.nome_fantasia}
            codeEditor={(
              <SPessoasLookup
                value={draft.spessoas_cod}
                onChange={(cod) => void loadPessoa(cod)}
              />
            )}
          />
        ) : (
          <CodeDescriptionField
            code={selected?.spessoas_cod}
            description={selected?.nome_fantasia}
          />
        ),
      },
      {
        key: 'pessoa_razao_social',
        label: 'Pessoa (Razão social)',
        children: (
          <CodeDescriptionField
            code={isEditing ? draft.spessoas_cod : selected?.spessoas_cod}
            description={isEditing ? draft.razao_social : selected?.razao_social}
          />
        ),
      },
      {
        key: 'dt_emissao',
        label: 'Emissão',
        children: isEditing ? (
          <FlexibleDatePicker
            style={{ width: '100%' }}
            value={draft.dt_emissao}
            onChange={(value) => updateDraft({ dt_emissao: value })}
            allowClear
          />
        ) : (
          selected?.dt_emissao ? dayjs(selected.dt_emissao).format('DD/MM/YYYY') : '—'
        ),
      },
      {
        key: 'total',
        label: 'Total',
        children: isEditing ? (
          <InputNumber
            {...decimalInputNumberProps}
            style={{ width: '100%' }}
            value={draft.total}
            onChange={(value) => updateDraft({ total: typeof value === 'number' ? value : null })}
          />
        ) : (
          selected?.total != null ? formatDecimal(selected.total) : '—'
        ),
      },
      {
        key: 'moeda',
        label: 'Moeda',
        children: (
          <CodeDescriptionField
            code={moeda.code}
            description={moeda.description}
          />
        ),
      },
      {
        key: 'vlr_indice',
        label: 'Valor índice',
        children: selected?.vlr_indice != null ? formatDecimal(selected.vlr_indice, 8) : '—',
      },
      {
        key: 'status',
        label: 'Situação',
        children: isEditing ? (
          <SilangitSelect
            objKey={SILANGIT_OBJ.PCADREQ_STATUS}
            value={draft.status}
            onChange={(value) => updateDraft({ status: value })}
            allowClear
          />
        ) : (
          formatSilangitValue(statusItems, selected?.status) || '—'
        ),
      },
      {
        key: 'parcelas',
        label: 'Quantidade de parcelas',
        children: selected?.parcelas != null ? String(selected.parcelas) : '—',
      },
    ].filter((item) => visibleFieldKeySet.has(item.key as CabecalhoFieldKey));
    },
    [
      draft,
      formMode,
      isEditing,
      loadPessoa,
      onSelect,
      selected,
      statusItems,
      updateDraft,
      visibleFieldKeySet,
    ],
  );

  const renderField = (key: CabecalhoFieldKey) => {
    const col = CABECALHO_FIELD_COLS[key];

    switch (key) {
      case 'pcadreq_cod':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Cód. Requisição" required={isEditing}>
              {isEditing ? (
                formMode === 'create' ? (
                  <Input
                    maxLength={8}
                    value={draft.pcadreq_cod}
                    onChange={(event) => updateDraft({ pcadreq_cod: event.target.value.toUpperCase() })}
                    placeholder="Código"
                  />
                ) : (
                  <Input readOnly value={draft.pcadreq_cod} />
                )
              ) : (
                <PCadReqLookup
                  value={selected?.pcadreq_cod}
                  onSelect={onSelect}
                />
              )}
            </Form.Item>
          </Col>
        );
      case 'pessoa_nome_fantasia':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Pessoa (Nome fantasia)" required={isEditing}>
              {isEditing ? (
                <CodeDescriptionField
                  description={draft.nome_fantasia}
                  codeEditor={(
                    <SPessoasLookup
                      value={draft.spessoas_cod}
                      onChange={(cod) => void loadPessoa(cod)}
                    />
                  )}
                />
              ) : (
                <CodeDescriptionField
                  code={selected?.spessoas_cod}
                  description={selected?.nome_fantasia}
                />
              )}
            </Form.Item>
          </Col>
        );
      case 'pessoa_razao_social':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Pessoa (Razão social)">
              <CodeDescriptionField
                code={isEditing ? draft.spessoas_cod : selected?.spessoas_cod}
                description={isEditing ? draft.razao_social : selected?.razao_social}
              />
            </Form.Item>
          </Col>
        );
      case 'dt_emissao':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Emissão">
              {isEditing ? (
                <FlexibleDatePicker
                  style={{ width: '100%' }}
                  value={draft.dt_emissao}
                  onChange={(value) => updateDraft({ dt_emissao: value })}
                  allowClear
                />
              ) : (
                <FlexibleDatePicker
                  readOnly
                  style={{ width: '100%' }}
                  value={selected?.dt_emissao ? dayjs(selected.dt_emissao) : null}
                />
              )}
            </Form.Item>
          </Col>
        );
      case 'total':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Total">
              <InputNumber
                {...decimalInputNumberProps}
                readOnly={!isEditing}
                style={{ width: '100%' }}
                value={isEditing ? draft.total : (selected?.total ?? null)}
                onChange={isEditing ? (value) => updateDraft({ total: typeof value === 'number' ? value : null }) : undefined}
                placeholder="—"
              />
            </Form.Item>
          </Col>
        );
      case 'parcelas':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Quantidade de parcelas">
              <InputNumber
                readOnly
                precision={0}
                style={{ width: '100%' }}
                value={selected?.parcelas ?? null}
                placeholder="—"
              />
            </Form.Item>
          </Col>
        );
      case 'moeda': {
        const moeda = splitCodeDescription(selected?.moeda);
        return (
          <Col key={key} {...col}>
            <Form.Item label="Moeda">
              <CodeDescriptionField
                code={moeda.code}
                description={moeda.description}
              />
            </Form.Item>
          </Col>
        );
      }
      case 'vlr_indice':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Valor índice">
              <InputNumber
                {...indexInputNumberProps}
                readOnly
                value={selected?.vlr_indice ?? null}
                placeholder="—"
              />
            </Form.Item>
          </Col>
        );
      case 'status':
        return (
          <Col key={key} {...col}>
            <Form.Item label="Situação">
              <SilangitSelect
                objKey={SILANGIT_OBJ.PCADREQ_STATUS}
                value={isEditing ? draft.status : selected?.status}
                onChange={isEditing ? (value) => updateDraft({ status: value }) : undefined}
                readOnly={!isEditing}
                allowClear={isEditing}
              />
            </Form.Item>
          </Col>
        );
      default:
        return null;
    }
  };

  const optionsTabs = [
    {
      key: 'fields',
      label: 'Campos',
      children: (
        <>
          {TOGGLEABLE_FIELD_OPTIONS.length === 0 ? (
            <Text type="secondary">Não há campos configuráveis neste cabeçalho.</Text>
          ) : (
            <Checkbox.Group
              style={{ display: 'flex', flexDirection: 'column', gap: 8 }}
              value={draftVisibleFieldKeys}
              onChange={(values) => {
                setDraftVisibleFieldKeys([
                  ...new Set([...(values as CabecalhoFieldKey[]), ...LOCKED_FIELD_KEYS]),
                ]);
              }}
            >
              {CABECALHO_FIELD_OPTIONS.map((option) => (
                <Checkbox key={option.key} value={option.key} disabled={option.locked}>
                  {option.label}
                  {option.locked ? ' (fixo)' : ''}
                </Checkbox>
              ))}
            </Checkbox.Group>
          )}
          <Space style={{ marginTop: 16 }}>
            <Button size="small" onClick={resetFieldChooser}>
              Restaurar padrão
            </Button>
          </Space>
        </>
      ),
    },
    {
      key: 'display',
      label: 'Modo de exibição',
      children: (
        <Space direction="vertical" size={16} style={{ width: '100%' }}>
          <div>
            <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
              Layout
            </Text>
            <Segmented<CabecalhoViewMode>
              block
              value={draftViewMode}
              onChange={setDraftViewMode}
              options={[
                { label: 'Campos', value: 'fields', icon: <TableOutlined /> },
                { label: 'Propriedades', value: 'propertyGrid', icon: <AppstoreOutlined /> },
              ]}
            />
          </div>

          {draftViewMode === 'fields' ? (
            <div>
              <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
                Máximo de linhas
              </Text>
              <Select
                value={draftFieldsMaxLines}
                options={FIELDS_MAX_LINES_OPTIONS}
                onChange={setDraftFieldsMaxLines}
                style={{ width: '100%' }}
              />
              <Text type="secondary" style={{ display: 'block', marginTop: 8, fontSize: 12 }}>
                Valores pares até 10. Cada campo usa 2 linhas (rótulo + editor).
              </Text>
            </div>
          ) : (
            <>
              <div>
                <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
                  Colunas
                </Text>
                <Select
                  value={draftColumnCount}
                  options={COLUMN_OPTIONS}
                  onChange={setDraftColumnCount}
                  style={{ width: '100%' }}
                />
              </div>

              <div>
                <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
                  Máximo de linhas
                </Text>
                <MaxLinesInput
                  value={draftPropertyMaxLines}
                  onChange={setDraftPropertyMaxLines}
                />
              </div>
            </>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div
      ref={headerRef}
      onFocusCapture={handleHeaderFocusCapture}
      style={{ marginBottom: 16, flexShrink: 0 }}
    >
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 8, gap: 8 }}>
        {editable && !showRecordNavigator && !isEditing && (
          <>
            <Button size="small" icon={<PlusOutlined />} onClick={startCreate}>
              Nova requisição
            </Button>
            <Button
              size="small"
              icon={<EditOutlined />}
              onClick={startEdit}
              disabled={!selected || !canEditRecord}
              title={!canEditRecord ? cannotEditMessage : undefined}
            >
              Editar
            </Button>
          </>
        )}
        {editable && !showRecordNavigator && isEditing && (
          <>
            <Button size="small" type="primary" loading={saving} onClick={() => void save()}>
              Salvar
            </Button>
            <Button size="small" onClick={cancel} disabled={saving}>
              Cancelar
            </Button>
          </>
        )}
        {editable && showRecordNavigator && !isEditing && (
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={startEdit}
            disabled={!selected || !canEditRecord}
            title={!canEditRecord ? cannotEditMessage : undefined}
          >
            Editar
          </Button>
        )}
        <Button
          size="small"
          icon={<SettingOutlined />}
          onClick={openOptions}
          title="Visualização do cabeçalho"
        />
      </div>

      <Modal
        title="Visualização do cabeçalho"
        open={optionsOpen}
        onCancel={closeOptions}
        onOk={applyOptions}
        okText="Aplicar"
        cancelText="Cancelar"
        destroyOnClose
        width={480}
      >
        <Tabs items={optionsTabs} />
      </Modal>

      {viewMode === 'fields' ? (
        <CabecalhoScrollArea
          maxLines={fieldsMaxGridRows}
          rowSelector={CABECALHO_FIELDS_COL_SELECTOR}
          measureKey={`${visibleFieldKeys.join('|')}-${fieldsMaxLines}`}
        >
          <Form layout="vertical" className="requisicao-cabecalho-fields">
            <Row gutter={16}>
              {visibleFieldKeys.map((key) => renderField(key))}
            </Row>
          </Form>
        </CabecalhoScrollArea>
      ) : (
        <CabecalhoScrollArea
          maxLines={propertyMaxLines}
          rowSelector=".property-grid .ant-descriptions-row"
          measureKey={`${propertyItems.map((item) => item.key).join('|')}-${columnCount}-${propertyMaxLines}`}
        >
          <PropertyGrid items={propertyItems} columns={columnCount} />
        </CabecalhoScrollArea>
      )}
    </div>
  );
}
