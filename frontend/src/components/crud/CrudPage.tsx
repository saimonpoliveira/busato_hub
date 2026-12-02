import { PlusOutlined, UploadOutlined } from '@ant-design/icons';
import { App, Button, Col, Form, Input, InputNumber, Modal, Pagination, Row, Select, Spin, Switch, Typography, Upload } from 'antd';
import type {
  CellClickedEvent,
  CellFocusedEvent,
  CellKeyDownEvent,
  ColDef,
  GetRowIdParams,
  GridApi,
  RowClickedEvent,
} from 'ag-grid-community';
import dayjs, { type Dayjs } from 'dayjs';
import { useCallback, useEffect, useMemo, useRef, useState, type MouseEvent, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { getApiErrorMessage } from '../../api/errors';
import { api } from '../../api/client';
import { useCrudList, useCrudMutations } from '../../api/crud';
import type { CrudFieldDef, CrudPageConfig, PIReqPar } from '../../types/requisicao';
import type { FPagRecAdiantamento } from '../../types/cadastro';
import { ActionsCellRenderer, type CrudGridContext } from './ActionsCellRenderer';
import { AgGridContainer } from '../grid/AgGridContainer';
import { AgGridThemed } from '../grid/AgGridThemed';
import { crudFieldToColDef } from '../grid/gridColumnUtils';
import { FlexibleDatePicker } from '../grid/FlexibleDatePicker';
import { GRID_CANNOT_DELETE_MESSAGE, handleGridDeleteKeyDown } from '../grid/gridDeleteKeyboard';
import { DEFAULT_CANNOT_CREATE_MESSAGE, DEFAULT_CANNOT_EDIT_MESSAGE } from '../../screen/screenRules';
import { useGridColumnVisibility } from '../grid/useGridColumnVisibility';
import { buildItemUrl, buildRecordKey } from '../../screen/recordKey';
import { resolveFieldOptions, useReferenceOptions, type FilterFieldOptions } from './useReferenceOptions';
import { useDbNavigatorOptional, useRegisterChildGridNavigator, useRegisterDbRecordEditor, useRegisterDbRecordOverlay } from '../../screen';
import { decimalInputNumberProps, formatDecimal } from '../../utils/formatNumber';
import { SPessoasLookup } from '../lookup/SPessoasLookup';
import { SPessoasCodeDescriptionLookup } from '../lookup/SPessoasCodeDescriptionLookup';
import { SProdutoLookup } from '../lookup/SProdutoLookup';
import { PIReqParParcelaSelect } from '../lookup/PIReqParParcelaSelect';
import { FPagRecAdiantamentoLookup } from '../lookup/FPagRecAdiantamentoLookup';
import { fetchPireqparAdiantCreateDefaults, getCachedPireqparList } from '../requisicao/pireqparAdiantCreateDefaults';

const { Title, Text } = Typography;

type FormValues = Record<string, string | number | boolean | Dayjs | null | undefined>;

interface CrudPageProps {
  config: CrudPageConfig;
  parentFilter?: { field: string; value: string };
  /** Notifica a linha clicada no grid (null quando a linha selecionada é excluída). */
  onRowSelected?: (row: Record<string, unknown> | null) => void;
  compact?: boolean;
  fillHeight?: boolean;
  omitFromGrid?: string[];
  /** Campos omitidos do formulário (continuam no grid, se não omitidos lá). */
  omitFromForm?: string[];
  /** Conteúdo extra dentro do Form do modal (ex.: config de gráfico). */
  formExtra?: ReactNode;
  headerActions?: ReactNode;
  readOnly?: boolean;
  gridStorageKey?: string;
  canDeleteRow?: (row: Record<string, unknown>) => boolean;
  /** Motivo exibido quando canDeleteRow bloqueia a exclusão. */
  deleteBlockMessage?: string;
  /** Bloqueia campos do formulário conforme o registro em edição e os campos observados. */
  isFieldDisabled?: (
    field: CrudFieldDef,
    row: Record<string, unknown> | null,
    watched: Record<string, unknown>,
  ) => boolean;
  /** Campos cujo valor, ao mudar, reavalia isFieldDisabled e filterFieldOptions. */
  watchFields?: string[];
  /** Restringe as opções de uma lista de seleção conforme os campos observados. */
  filterFieldOptions?: FilterFieldOptions;
  /** Grava nulo nos campos que isFieldDisabled bloqueia, em vez do valor antigo. */
  clearDisabledFields?: boolean;
  childKey?: string;
  suppressHeaderCreate?: boolean;
  /** Copia o registro da linha. Quando informado, a coluna de ações ganha o botão. */
  onDuplicate?: (row: Record<string, unknown>) => void;
}

const NO_WATCH_FIELDS: string[] = [];

function toFormValues(row: Record<string, unknown> | undefined, fields: CrudFieldDef[]): FormValues {
  const values: FormValues = {};
  for (const field of fields) {
    const raw = row?.[field.name];
    if (field.type === 'date') {
      values[field.name] = raw ? dayjs(String(raw)) : null;
    } else if (field.type === 'boolean') {
      values[field.name] = Boolean(raw);
    } else if (field.type === 'file' || field.type === 'password') {
      values[field.name] = undefined;
    } else {
      values[field.name] = raw as string | number | null | undefined;
    }
  }
  return values;
}

function fromFormValues(values: FormValues, fields: CrudFieldDef[]): Record<string, unknown> {
  const payload: Record<string, unknown> = {};
  for (const field of fields) {
    if (field.gridOnly || field.type === 'file') continue;
    const value = values[field.name];
    if (field.type === 'date') {
      payload[field.name] = value ? (value as Dayjs).toISOString() : null;
    } else if (field.type === 'boolean') {
      payload[field.name] = Boolean(value);
    } else {
      payload[field.name] = value ?? null;
    }
  }
  return payload;
}

const MAX_UPLOAD_BYTES = 2 * 1024 * 1024;

function bytesToBase64(bytes: Uint8Array): string {
  let binary = '';
  const chunkSize = 0x8000;
  for (let index = 0; index < bytes.length; index += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(index, index + chunkSize));
  }
  return btoa(binary);
}

async function readUploadedFile(value: unknown): Promise<{ name: string; content: string } | null> {
  if (!Array.isArray(value) || value.length === 0) {
    return null;
  }
  const upload = value[0] as { originFileObj?: File; name?: string };
  const file = upload.originFileObj;
  if (!file) {
    return null;
  }
  if (file.size > MAX_UPLOAD_BYTES) {
    throw new Error('O arquivo deve ter no máximo 2 MB');
  }
  const bytes = new Uint8Array(await file.arrayBuffer());
  return { name: file.name || upload.name || 'arquivo', content: bytesToBase64(bytes) };
}

export function CrudPage({
  config,
  parentFilter,
  onRowSelected,
  compact,
  fillHeight,
  omitFromGrid = [],
  omitFromForm = [],
  formExtra,
  headerActions,
  readOnly = false,
  gridStorageKey,
  canDeleteRow,
  deleteBlockMessage,
  isFieldDisabled,
  watchFields = NO_WATCH_FIELDS,
  filterFieldOptions,
  clearDisabledFields = false,
  childKey,
  suppressHeaderCreate = false,
  onDuplicate,
}: CrudPageProps) {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const navigator = useDbNavigatorOptional();
  const resolvedParentFilter =
    childKey && navigator ? navigator.getParentFilter(childKey) : parentFilter;
  const [form] = Form.useForm<FormValues>();
  const selectedParcela = Form.useWatch('parcela', form);
  const adiantValorVinculadoWatch = Form.useWatch('adiant_valor_vinculado', form);
  const adiantPesCodigo = Form.useWatch('adiant_pes_codigo', form);
  const adiantDprDocum = Form.useWatch('adiant_dpr_docum', form);
  const isPireqparAdiant = config.endpoint === 'pireqpar-adiant';
  const trimmedAdiantPessoa = String(adiantPesCodigo ?? '').trim();
  const trimmedAdiantDocum = String(adiantDprDocum ?? '').trim();
  const pcadreqCodForParcelas = resolvedParentFilter?.value ?? '';
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Record<string, unknown> | null>(null);
  const canFetchAdiantamento = open && isPireqparAdiant && Boolean(trimmedAdiantPessoa && trimmedAdiantDocum);
  const {
    data: adiantamentoSelecionado,
    isFetching: fetchingAdiantamento,
    isPending: pendingAdiantamento,
    isError: adiantamentoFetchError,
  } = useQuery({
    queryKey: ['fpagrec', 'adiantamento', trimmedAdiantPessoa, trimmedAdiantDocum],
    queryFn: async () => {
      const { data } = await api.get<FPagRecAdiantamento>('/fpagrec/adiantamentos/item', {
        params: {
          pes_codigo: trimmedAdiantPessoa,
          dpr_docum: trimmedAdiantDocum,
        },
      });
      return data;
    },
    enabled: canFetchAdiantamento,
    staleTime: 60_000,
    retry: false,
  });
  // isPending fica true no 1º render após enabled=true mesmo com isFetching ainda false.
  const loadingAdiantamento = canFetchAdiantamento && (pendingAdiantamento || fetchingAdiantamento);
  const adiantamentoResolvido = canFetchAdiantamento && !loadingAdiantamento;
  const adiantamentoPermiteDesconto = useMemo(() => {
    if (!adiantamentoSelecionado) {
      return false;
    }
    const desconto = adiantamentoSelecionado.desconto_total;
    return desconto != null && Number(desconto) > 0;
  }, [adiantamentoSelecionado]);
  useRegisterDbRecordOverlay(open);
  const { data: parcelasData } = useCrudList<PIReqPar>(
    'pireqpar',
    1,
    200,
    pcadreqCodForParcelas ? { pcadreq_cod: pcadreqCodForParcelas } : undefined,
    open && isPireqparAdiant && Boolean(pcadreqCodForParcelas),
  );
  const parcelaValorMax = useMemo(() => {
    if (!isPireqparAdiant || selectedParcela == null) {
      return null;
    }

    const parcela = parcelasData?.items.find((item) => item.parcela === selectedParcela);
    if (!parcela) {
      return null;
    }

    return parcela.valor ?? 0;
  }, [isPireqparAdiant, parcelasData?.items, selectedParcela]);

  const vlrVinculadoMaxMessage = useMemo(() => {
    if (parcelaValorMax == null) {
      return null;
    }
    return `Valor vinculado não pode ser maior que o valor da parcela (${formatDecimal(parcelaValorMax)}).`;
  }, [parcelaValorMax]);

  const warnAdiantValorVinculadoExcedido = useCallback(
    (value: number | null | undefined) => {
      if (value == null || parcelaValorMax == null || !vlrVinculadoMaxMessage) {
        return;
      }
      if (Number(value) > Number(parcelaValorMax)) {
        message.warning({
          key: 'vlr-vinculado-max',
          content: vlrVinculadoMaxMessage,
        });
      }
    },
    [message, parcelaValorMax, vlrVinculadoMaxMessage],
  );

  const descontoVinculadoMaxMessage = useMemo(() => {
    if (adiantValorVinculadoWatch == null || adiantValorVinculadoWatch === '') {
      return null;
    }
    return `Desconto vinculado não pode ser maior que o valor vinculado (${formatDecimal(adiantValorVinculadoWatch)}).`;
  }, [adiantValorVinculadoWatch]);

  const warnAdiantDescontoVinculadoExcedido = useCallback(
    (desconto: number | null | undefined, valorVinculado?: unknown) => {
      const valor = valorVinculado ?? adiantValorVinculadoWatch;
      if (desconto == null || valor == null || valor === '' || !descontoVinculadoMaxMessage) {
        return;
      }
      if (Number(desconto) > Number(valor)) {
        message.warning({
          key: 'desconto-vinculado-max',
          content: descontoVinculadoMaxMessage,
        });
      }
    },
    [adiantValorVinculadoWatch, descontoVinculadoMaxMessage, message],
  );

  useEffect(() => {
    if (!open || !isPireqparAdiant) {
      return;
    }

    warnAdiantValorVinculadoExcedido(form.getFieldValue('adiant_valor_vinculado'));
    warnAdiantDescontoVinculadoExcedido(
      form.getFieldValue('adiant_desconto_vinculado'),
      form.getFieldValue('adiant_valor_vinculado'),
    );
  }, [
    form,
    isPireqparAdiant,
    open,
    parcelaValorMax,
    selectedParcela,
    adiantValorVinculadoWatch,
    warnAdiantValorVinculadoExcedido,
    warnAdiantDescontoVinculadoExcedido,
  ]);

  useEffect(() => {
    if (!open || !isPireqparAdiant) {
      return;
    }

    // useWatch pode atrasar na abertura; confia no store do form para não zerar cedo demais.
    if (!canFetchAdiantamento) {
      const pessoa = String(form.getFieldValue('adiant_pes_codigo') ?? '').trim();
      const docum = String(form.getFieldValue('adiant_dpr_docum') ?? '').trim();
      if (!pessoa || !docum) {
        form.setFieldValue('adiant_desconto_vinculado', 0);
      }
      return;
    }

    if (loadingAdiantamento) {
      return;
    }

    if (adiantamentoPermiteDesconto) {
      if (editing) {
        const savedDesconto = Number(editing.adiant_desconto_vinculado ?? 0);
        const currentDesconto = Number(form.getFieldValue('adiant_desconto_vinculado') ?? 0);
        if (savedDesconto > 0 && currentDesconto === 0) {
          form.setFieldValue('adiant_desconto_vinculado', savedDesconto);
        }
      }
      return;
    }

    // GET falhou ou não retornou o adiantamento: na edição preserva o valor salvo.
    if (editing && (adiantamentoFetchError || !adiantamentoSelecionado)) {
      return;
    }

    form.setFieldValue('adiant_desconto_vinculado', 0);
  }, [
    adiantamentoFetchError,
    adiantamentoPermiteDesconto,
    adiantamentoSelecionado,
    canFetchAdiantamento,
    editing,
    form,
    isPireqparAdiant,
    loadingAdiantamento,
    open,
  ]);

  const referenceOptions = useReferenceOptions(config.fields);

  const [page, setPage] = useState(1);
  const pageSize = 50;
  const gridApiRef = useRef<GridApi<Record<string, unknown>> | null>(null);
  const pendingFocusRowIdRef = useRef<string | null>(null);
  const selectedRowKeyRef = useRef<string | null>(null);

  const hasParent = !resolvedParentFilter || Boolean(resolvedParentFilter.value);

  const filters = resolvedParentFilter?.value
    ? { [resolvedParentFilter.field]: resolvedParentFilter.value }
    : undefined;

  const { data, isLoading, error, isFetching } = useCrudList<Record<string, unknown>>(
    config.endpoint,
    page,
    pageSize,
    filters,
    resolvedParentFilter ? Boolean(resolvedParentFilter.value) : true,
  );
  const { create, update, remove } = useCrudMutations(config.endpoint);

  const sumDescontoVinculadoMesmoAdiantamento = useCallback(
    (pesCodigo: string, dprDocum: string, excludeRecnum?: number | null) => {
      return (data?.items ?? []).reduce((sum, row) => {
        if (String(row.adiant_pes_codigo ?? '').trim() !== pesCodigo) {
          return sum;
        }
        if (String(row.adiant_dpr_docum ?? '').trim() !== dprDocum) {
          return sum;
        }
        if (excludeRecnum != null && Number(row.recnum) === excludeRecnum) {
          return sum;
        }
        return sum + Number(row.adiant_desconto_vinculado ?? 0);
      }, 0);
    },
    [data?.items],
  );

  const buildDescontoAdiantamentoMaxMessage = useCallback((descontoTotal: number, sumAtual: number) => {
    const disponivel = Math.max(0, descontoTotal - sumAtual);
    return `A soma dos descontos vinculados do adiantamento não pode superar ${formatDecimal(descontoTotal)} (disponível: ${formatDecimal(disponivel)}).`;
  }, []);

  useEffect(() => {
    setPage(1);
  }, [resolvedParentFilter?.value]);

  const resolveCanDeleteRow = useCallback(
    (row: Record<string, unknown>) => {
      if (childKey && navigator) {
        return navigator.canDeleteChild(childKey, row);
      }
      if (canDeleteRow) {
        return canDeleteRow(row);
      }
      return true;
    },
    [canDeleteRow, childKey, navigator],
  );

  const resolveDeleteBlockMessage = useCallback(
    (row: Record<string, unknown>) => {
      if (childKey && navigator) {
        return navigator.evaluateChildDelete(childKey, row).message;
      }
      return deleteBlockMessage ?? GRID_CANNOT_DELETE_MESSAGE;
    },
    [childKey, deleteBlockMessage, navigator],
  );

  const resolveCanEditRow = useCallback(
    (row: Record<string, unknown>) => {
      if (childKey && navigator) {
        return navigator.canEditChild(childKey, row);
      }
      return true;
    },
    [childKey, navigator],
  );

  const resolveEditBlockMessage = useCallback(
    (row: Record<string, unknown>) => {
      if (childKey && navigator) {
        return navigator.evaluateChildEdit(childKey, row).message;
      }
      return DEFAULT_CANNOT_EDIT_MESSAGE;
    },
    [childKey, navigator],
  );

  const canCreateRow = useMemo(() => {
    if (!hasParent) {
      return false;
    }
    if (childKey && navigator) {
      return navigator.canCreateChild(childKey);
    }
    return true;
  }, [childKey, hasParent, navigator]);

  const createBlockMessage = useMemo(() => {
    if (childKey && navigator) {
      return navigator.evaluateChildCreate(childKey).message;
    }
    return DEFAULT_CANNOT_CREATE_MESSAGE;
  }, [childKey, navigator]);

  const handleEdit = useCallback((row: Record<string, unknown>) => {
    if (!resolveCanEditRow(row)) {
      message.warning(resolveEditBlockMessage(row));
      return;
    }

    setEditing(row);
    form.setFieldsValue(toFormValues(row, config.fields));
    setOpen(true);
  }, [config.fields, form, message, resolveCanEditRow, resolveEditBlockMessage]);

  const handleDelete = useCallback((row: Record<string, unknown>) => {
    if (childKey && navigator) {
      navigator.requestDeleteChild(childKey, row);
      return;
    }

    if (!resolveCanDeleteRow(row)) {
      message.warning(resolveDeleteBlockMessage(row));
      return;
    }

    modal.confirm({
      title: 'Confirmar exclusão',
      content: 'Deseja excluir este registro?',
      okText: 'Excluir',
      okType: 'danger',
      cancelText: 'Cancelar',
      onOk: async () => {
        try {
          await remove.mutateAsync(buildItemUrl(config.endpoint, row, config.idFields));
          message.success('Registro excluído');
          const deletedKey = buildRecordKey(row, config.idFields);
          if (selectedRowKeyRef.current === deletedKey) {
            selectedRowKeyRef.current = null;
            onRowSelected?.(null);
          }
        } catch (error: unknown) {
          const status = (error as { response?: { status?: number } })?.response?.status;
          if (status === 400 || status === 404 || status === 409) {
            message.warning(getApiErrorMessage(error, GRID_CANNOT_DELETE_MESSAGE));
            return;
          }
          message.error(getApiErrorMessage(error, 'Erro ao excluir registro'));
        }
      },
    });
  }, [
    childKey,
    config.endpoint,
    config.idFields,
    message,
    modal,
    onRowSelected,
    remove,
    resolveCanDeleteRow,
    resolveDeleteBlockMessage,
    navigator,
  ]);

  const handleCellKeyDown = useCallback(
    (event: CellKeyDownEvent<Record<string, unknown>>) => {
      if (readOnly) {
        return;
      }

      handleGridDeleteKeyDown(event, {
        canDelete: resolveCanDeleteRow,
        onDelete: handleDelete,
        onCannotDelete: (row) => {
          message.warning(row ? resolveDeleteBlockMessage(row) : GRID_CANNOT_DELETE_MESSAGE);
        },
      });
    },
    [handleDelete, message, readOnly, resolveCanDeleteRow, resolveDeleteBlockMessage],
  );

  const activateChildGridContext = useCallback(
    (row: Record<string, unknown> | null) => {
      if (!childKey || !navigator) {
        return;
      }
      navigator.activateChild(childKey, row);
    },
    [childKey, navigator],
  );

  const handleCellFocused = useCallback(
    (event: CellFocusedEvent<Record<string, unknown>>) => {
      if (!childKey) {
        return;
      }

      if (event.rowIndex == null) {
        activateChildGridContext(null);
        return;
      }

      const row = event.api.getDisplayedRowAtIndex(event.rowIndex)?.data;
      activateChildGridContext(row ?? null);
    },
    [activateChildGridContext, childKey],
  );

  const handleRowClicked = useCallback(
    (event: RowClickedEvent<Record<string, unknown>>) => {
      activateChildGridContext(event.data ?? null);
      if (event.data) {
        selectedRowKeyRef.current = buildRecordKey(event.data, config.idFields);
        onRowSelected?.(event.data);
      }
    },
    [activateChildGridContext, config.idFields, onRowSelected],
  );

  const handleCellClicked = useCallback(
    (event: CellClickedEvent<Record<string, unknown>>) => {
      activateChildGridContext(event.data ?? null);
    },
    [activateChildGridContext],
  );

  const handleColumnHeaderClicked = useCallback(() => {
    activateChildGridContext(null);
  }, [activateChildGridContext]);

  const handleGridAreaMouseDown = useCallback(
    (event: MouseEvent<HTMLDivElement>) => {
      if (!childKey) {
        return;
      }

      const target = event.target;
      if (!(target instanceof Element)) {
        return;
      }

      if (target.closest('.ag-row')) {
        return;
      }

      if (target.closest('button, a, input, textarea, select, [role="button"]')) {
        return;
      }

      activateChildGridContext(null);
    },
    [activateChildGridContext, childKey],
  );

  const gridContext = useMemo<CrudGridContext>(
    () => ({
      onEdit: handleEdit,
      onDelete: handleDelete,
      canDeleteRow: resolveCanDeleteRow,
      getDeleteBlockMessage: resolveDeleteBlockMessage,
      canEditRow: resolveCanEditRow,
      getEditBlockMessage: resolveEditBlockMessage,
      onDuplicate,
    }),
    [
      handleDelete,
      handleEdit,
      onDuplicate,
      resolveCanDeleteRow,
      resolveCanEditRow,
      resolveDeleteBlockMessage,
      resolveEditBlockMessage,
    ],
  );

  const gridFields = useMemo(
    () => config.fields.filter((field) => !field.formOnly && !omitFromGrid.includes(field.name)),
    [config.fields, omitFromGrid],
  );

  const columnDefs = useMemo<ColDef[]>(
    () => [
      ...gridFields.map((field: CrudFieldDef) =>
        crudFieldToColDef(
          field.optionsSource
            ? { ...field, options: resolveFieldOptions(field, referenceOptions) }
            : field,
        ),
      ),
      ...(readOnly
        ? []
        : [
            {
              colId: 'actions',
              headerName: 'Ações',
              width: onDuplicate ? 148 : 110,
              pinned: 'right' as const,
              sortable: false,
              filter: false,
              cellRenderer: ActionsCellRenderer,
            },
          ]),
    ],
    [gridFields, onDuplicate, readOnly, referenceOptions],
  );

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
  } = useGridColumnVisibility({
    storageKey: gridStorageKey ?? `crud:${config.endpoint}`,
    columns: columnDefs,
    buttonSize: compact ? 'small' : 'middle',
  });

  const getRowId = useCallback(
    (params: GetRowIdParams<Record<string, unknown>>) =>
      buildRecordKey(params.data, config.idFields),
    [config.idFields],
  );

  const focusColumn = useMemo(() => {
    const field = gridFields.find((item) => !config.idFields.includes(item.name))?.name;
    return field ?? config.idFields[config.idFields.length - 1] ?? 'seq';
  }, [config.idFields, gridFields]);

  const focusRowById = useCallback((rowId: string) => {
    const api = gridApiRef.current;
    if (!api) {
      return false;
    }

    const node = api.getRowNode(rowId);
    if (node?.rowIndex == null) {
      return false;
    }

    api.ensureIndexVisible(node.rowIndex, 'middle');
    api.setFocusedCell(node.rowIndex, focusColumn);
    return true;
  }, [focusColumn]);

  const focusRecord = useCallback(async (record: Record<string, unknown>) => {
    const rowId = buildRecordKey(record, config.idFields);
    if (focusRowById(rowId)) {
      return;
    }

    if (!resolvedParentFilter?.value) {
      return;
    }

    const { data: listData } = await api.get<{ items?: Record<string, unknown>[] }>(`/${config.endpoint}`, {
      params: {
        page: 1,
        page_size: 200,
        skip_count: 1,
        [resolvedParentFilter.field]: resolvedParentFilter.value,
      },
    });

    const items = listData.items ?? [];
    const index = items.findIndex((item) => buildRecordKey(item, config.idFields) === rowId);
    if (index < 0) {
      return;
    }

    const targetPage = Math.floor(index / pageSize) + 1;
    pendingFocusRowIdRef.current = rowId;
    if (targetPage !== page) {
      setPage(targetPage);
      return;
    }

    focusRowById(rowId);
  }, [config.endpoint, config.idFields, focusRowById, page, pageSize, resolvedParentFilter]);

  useEffect(() => {
    const rowId = pendingFocusRowIdRef.current;
    if (!rowId) {
      return;
    }
    if (focusRowById(rowId)) {
      pendingFocusRowIdRef.current = null;
    }
  }, [data, focusRowById, page]);

  useRegisterChildGridNavigator(
    childKey && suppressHeaderCreate ? childKey : null,
    childKey && suppressHeaderCreate
      ? { focusRecord: (record) => void focusRecord(record) }
      : null,
  );

  const openCreate = useCallback(async () => {
    if (!hasParent) {
      return;
    }
    if (!canCreateRow) {
      message.warning(createBlockMessage);
      return;
    }

    setEditing(null);
    form.resetFields();

    const fieldDefaults: FormValues = {};
    for (const field of config.fields) {
      if (field.defaultValue !== undefined) {
        fieldDefaults[field.name] = field.defaultValue;
      }
    }
    if (Object.keys(fieldDefaults).length > 0) {
      form.setFieldsValue(fieldDefaults);
    }

    const pcadreqCod = resolvedParentFilter?.value ?? '';
    if (resolvedParentFilter?.value) {
      form.setFieldValue(resolvedParentFilter.field, resolvedParentFilter.value);
    }

    if (config.endpoint === 'pireqpar-adiant' && pcadreqCod) {
      try {
        const spessoasCod = String(navigator?.mainRecord?.spessoas_cod ?? '').trim();
        const cached = getCachedPireqparList(queryClient, pcadreqCod);
        const defaults = await fetchPireqparAdiantCreateDefaults(pcadreqCod, spessoasCod, cached);
        const formDefaults: FormValues = {};
        if (defaults.parcela != null) {
          formDefaults.parcela = defaults.parcela;
        }
        if (defaults.adiantPesCodigo) {
          formDefaults.adiant_pes_codigo = defaults.adiantPesCodigo;
        }
        if (Object.keys(formDefaults).length > 0) {
          form.setFieldsValue(formDefaults);
        }
      } catch {
        // Falha ao sugerir valores não impede a inclusão.
      }
    }

    setOpen(true);
  }, [
    canCreateRow,
    config.endpoint,
    config.fields,
    createBlockMessage,
    form,
    hasParent,
    message,
    queryClient,
    navigator?.mainRecord?.spessoas_cod,
    resolvedParentFilter,
  ]);

  const handleSubmit = async () => {
    if (isPireqparAdiant && parcelaValorMax != null && vlrVinculadoMaxMessage) {
      const adiantValorVinculado = form.getFieldValue('adiant_valor_vinculado');
      if (adiantValorVinculado != null && Number(adiantValorVinculado) > Number(parcelaValorMax)) {
        message.warning({
          key: 'vlr-vinculado-max',
          content: vlrVinculadoMaxMessage,
        });
        return;
      }
    }

    if (isPireqparAdiant && descontoVinculadoMaxMessage) {
      const adiantValorVinculado = form.getFieldValue('adiant_valor_vinculado');
      const adiantDescontoVinculado = form.getFieldValue('adiant_desconto_vinculado');
      if (
        adiantDescontoVinculado != null
        && adiantValorVinculado != null
        && Number(adiantDescontoVinculado) > Number(adiantValorVinculado)
      ) {
        message.warning({
          key: 'desconto-vinculado-max',
          content: descontoVinculadoMaxMessage,
        });
        return;
      }
    }

    if (isPireqparAdiant && adiantamentoSelecionado?.desconto_total != null) {
      const adiantPessoa = String(form.getFieldValue('adiant_pes_codigo') ?? '').trim();
      const adiantDocum = String(form.getFieldValue('adiant_dpr_docum') ?? '').trim();
      const adiantDescontoVinculado = Number(form.getFieldValue('adiant_desconto_vinculado') ?? 0);
      const descontoTotal = Number(adiantamentoSelecionado.desconto_total);
      if (adiantPessoa && adiantDocum && adiantDescontoVinculado > 0) {
        const sumAtual = sumDescontoVinculadoMesmoAdiantamento(
          adiantPessoa,
          adiantDocum,
          editing?.recnum != null ? Number(editing.recnum) : null,
        );
        if (sumAtual + adiantDescontoVinculado > descontoTotal) {
          message.warning({
            key: 'desconto-adiantamento-max',
            content: buildDescontoAdiantamentoMaxMessage(descontoTotal, sumAtual),
          });
          return;
        }
      }
    }

    const values = await form.validateFields();
    const payload = fromFormValues(values, config.fields);
    try {
      for (const field of config.fields) {
        if (field.type !== 'file') {
          continue;
        }
        const file = await readUploadedFile(values[field.name]);
        if (!file && field.required && !editing) {
          message.warning('Selecione o arquivo');
          return;
        }
        if (file) {
          payload.file_name = file.name;
          payload.file_content = file.content;
        }
      }
    } catch (error: unknown) {
      message.warning(error instanceof Error ? error.message : 'Arquivo inválido');
      return;
    }
    if (clearDisabledFields && isFieldDisabled) {
      for (const field of config.fields) {
        if (!field.gridOnly && !config.idFields.includes(field.name) && isDisabledByRule(field)) {
          payload[field.name] = null;
        }
      }
    }
    if (resolvedParentFilter?.value && !editing) {
      const parentField = config.fields.find((field) => field.name === resolvedParentFilter.field);
      payload[resolvedParentFilter.field] = parentField?.type === 'number'
        ? Number(resolvedParentFilter.value)
        : resolvedParentFilter.value;
    }

    try {
      if (editing) {
        const idPayload = { ...payload };
        for (const idField of config.idFields) {
          delete idPayload[idField];
        }
        await update.mutateAsync({
          url: buildItemUrl(config.endpoint, editing, config.idFields),
          payload: idPayload,
        });
        message.success('Registro atualizado');
      } else {
        await create.mutateAsync(payload);
        message.success('Registro criado');
        setPage(1);
      }
      setOpen(false);
      form.resetFields();
    } catch (error: unknown) {
      const status = (error as { response?: { status?: number } })?.response?.status;
      if (status === 400 || status === 404 || status === 409) {
        message.warning(getApiErrorMessage(error, DEFAULT_CANNOT_EDIT_MESSAGE));
        return;
      }
      message.error(getApiErrorMessage(error, 'Erro ao salvar registro'));
    }
  };

  const closeModal = useCallback(() => {
    setOpen(false);
    form.resetFields();
    setEditing(null);
    if (childKey && navigator) {
      navigator.activateChild(childKey, navigator.activeChildRecord, 'view');
    }
  }, [childKey, form, navigator]);

  useEffect(() => {
    if (!childKey || !navigator || !suppressHeaderCreate) {
      return;
    }
    if (!open) {
      if (navigator.activeChildKey === childKey && navigator.active.mode !== 'view') {
        navigator.activateChild(childKey, navigator.activeChildRecord, 'view');
      }
      return;
    }
    navigator.activateChild(childKey, editing, editing ? 'edit' : 'create');
  }, [childKey, editing, navigator, open, suppressHeaderCreate]);

  const editActiveRow = useCallback(() => {
    const record = navigator?.activeChildRecord;
    if (!record) {
      message.warning('Selecione um registro para editar.');
      return;
    }
    handleEdit(record);
  }, [handleEdit, message, navigator?.activeChildRecord]);

  const canEditActiveRow = Boolean(
    childKey &&
      navigator?.activeChildKey === childKey &&
      navigator.activeChildRecord &&
      !open &&
      resolveCanEditRow(navigator.activeChildRecord),
  );

  const editActiveRowMessage = useMemo(() => {
    if (!navigator?.activeChildRecord) {
      return 'Selecione um registro para editar.';
    }
    return resolveEditBlockMessage(navigator.activeChildRecord);
  }, [navigator?.activeChildRecord, resolveEditBlockMessage]);

  useRegisterDbRecordEditor(
    childKey && suppressHeaderCreate && !readOnly ? childKey : null,
    childKey && suppressHeaderCreate && !readOnly
      ? {
          canCreate: canCreateRow && !open,
          createMessage: createBlockMessage,
          onCreate: openCreate,
          canEdit: canEditActiveRow,
          editMessage: editActiveRowMessage,
          onEdit: editActiveRow,
          isEditing: open,
          saving: create.isPending || update.isPending,
        }
      : null,
  );

  const watchedValues = () => {
    const values: Record<string, unknown> = {};
    for (const name of watchFields) {
      values[name] = form.getFieldValue(name);
    }
    return values;
  };

  const isDisabledByRule = (field: CrudFieldDef) =>
    Boolean(isFieldDisabled?.(field, editing, watchedValues()));

  // O valor já gravado continua na lista mesmo fora do filtro, para o editor não
  // exibir o id cru de um registro escolhido antes da regra existir.
  const visibleFieldOptions = (field: CrudFieldDef) => {
    const options = resolveFieldOptions(field, referenceOptions);
    if (!filterFieldOptions || !options) {
      return options;
    }

    const filtered = filterFieldOptions(field, options, watchedValues());
    const current = form.getFieldValue(field.name);
    if (current == null || filtered.some((option) => option.value === current)) {
      return filtered;
    }

    const currentOption = options.find((option) => option.value === current);
    return currentOption ? [...filtered, currentOption] : filtered;
  };

  // Reavalia o bloqueio a cada mudança nos campos observados; sem eles o campo é
  // renderizado direto, para não criar um Form.Item extra em toda tela.
  const renderField = (field: CrudFieldDef) => {
    if (watchFields.length === 0) {
      return renderFieldControl(field);
    }
    return (
      <Form.Item key={field.name} noStyle dependencies={watchFields}>
        {() => renderFieldControl(field)}
      </Form.Item>
    );
  };

  const renderFieldControl = (field: CrudFieldDef) => {
    const isPk = config.idFields.includes(field.name);
    const isParent = resolvedParentFilter?.field === field.name;
    const disabled = Boolean(editing && isPk) || Boolean(isParent) || isDisabledByRule(field);

    if (field.lookup === 'spessoas') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <SPessoasLookup disabled={disabled} />
        </Form.Item>
      );
    }

    if (field.lookup === 'spessoas_adiantamento') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <SPessoasCodeDescriptionLookup disabled={disabled} comAdiantamento />
        </Form.Item>
      );
    }

    if (field.lookup === 'sproduto') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <SProdutoLookup disabled={disabled} />
        </Form.Item>
      );
    }

    if (field.lookup === 'pireqpar_parcela') {
      const pcadreqCod = resolvedParentFilter?.value ?? '';
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <PIReqParParcelaSelect
            pcadreqCod={pcadreqCod}
            disabled={disabled}
            recommendSingle={config.endpoint === 'pireqpar-adiant' && !editing}
          />
        </Form.Item>
      );
    }

    if (field.lookup === 'fpagrec_adiantamento') {
      return (
        <Form.Item key={field.name} noStyle dependencies={['adiant_pes_codigo']}>
          {() => (
            <Form.Item
              name={field.name}
              label={field.label}
              rules={field.required ? [{ required: true }] : []}
            >
              <FPagRecAdiantamentoLookup
                pessoaCod={String(form.getFieldValue('adiant_pes_codigo') ?? '').trim()}
                disabled={disabled}
              />
            </Form.Item>
          )}
        </Form.Item>
      );
    }

    if (field.type === 'decimal') {
      const isAdiantValorVinculado = isPireqparAdiant && field.name === 'adiant_valor_vinculado';
      const isAdiantDescontoVinculado = isPireqparAdiant && field.name === 'adiant_desconto_vinculado';
      const descontoBloqueado = isAdiantDescontoVinculado
        && adiantamentoResolvido
        && Boolean(adiantamentoSelecionado)
        && !adiantamentoPermiteDesconto;

      return (
        <Form.Item
          key={field.name}
          name={field.name}
          label={field.label}
          validateTrigger={['onBlur']}
          rules={field.required ? [{ required: true }] : []}
        >
          <InputNumber
            {...decimalInputNumberProps}
            disabled={disabled || descontoBloqueado}
            onBlur={() => {
              if (isAdiantValorVinculado) {
                const valorVinculado = form.getFieldValue('adiant_valor_vinculado');
                warnAdiantValorVinculadoExcedido(valorVinculado);
                warnAdiantDescontoVinculadoExcedido(
                  form.getFieldValue('adiant_desconto_vinculado'),
                  valorVinculado,
                );
                return;
              }
              if (isAdiantDescontoVinculado) {
                warnAdiantDescontoVinculadoExcedido(form.getFieldValue('adiant_desconto_vinculado'));
              }
            }}
          />
        </Form.Item>
      );
    }

    if (field.type === 'number') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <InputNumber style={{ width: '100%' }} precision={0} controls={false} disabled={disabled} />
        </Form.Item>
      );
    }

    if (field.type === 'date') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <FlexibleDatePicker style={{ width: '100%' }} disabled={disabled} allowClear={!disabled} />
        </Form.Item>
      );
    }

    if (field.type === 'select') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <Select
            options={visibleFieldOptions(field)}
            disabled={disabled}
            allowClear={!field.required}
            placeholder="Selecione"
            showSearch={Boolean(field.optionsSource)}
            optionFilterProp="label"
          />
        </Form.Item>
      );
    }

    if (field.type === 'boolean') {
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} valuePropName="checked">
          <Switch disabled={disabled} checkedChildren="Sim" unCheckedChildren="Não" />
        </Form.Item>
      );
    }

    if (field.type === 'file') {
      const currentName = editing && typeof editing.file_name === 'string' ? editing.file_name : '';
      return (
        <Form.Item
          key={field.name}
          name={field.name}
          label={field.label}
          extra={editing ? 'Em branco, mantém o arquivo atual.' : undefined}
          valuePropName="fileList"
          getValueFromEvent={(event) => (Array.isArray(event) ? event : event?.fileList)?.slice(-1)}
          rules={field.required && !editing ? [{ required: true, message: 'Selecione o arquivo' }] : []}
        >
          <Upload maxCount={1} beforeUpload={() => false} disabled={disabled}>
            <Button icon={<UploadOutlined />} disabled={disabled}>
              {currentName ? currentName : 'Selecionar arquivo'}
            </Button>
          </Upload>
        </Form.Item>
      );
    }

    if (field.type === 'password') {
      return (
        <Form.Item
          key={field.name}
          name={field.name}
          label={field.label}
          extra={editing ? 'Em branco, mantém a senha atual.' : undefined}
          rules={field.required && !editing ? [{ required: true }] : []}
        >
          <Input.Password maxLength={field.maxLength} disabled={disabled} autoComplete="new-password" />
        </Form.Item>
      );
    }

    if (field.passwordWhen) {
      const trigger = field.passwordWhen;
      return (
        <Form.Item key={field.name} noStyle dependencies={[trigger]}>
          {() => (
            <Form.Item
              name={field.name}
              label={field.label}
              rules={field.required ? [{ required: true }] : []}
            >
              {form.getFieldValue(trigger) ? (
                <Input.Password maxLength={field.maxLength} disabled={disabled} autoComplete="new-password" />
              ) : (
                <Input maxLength={field.maxLength} disabled={disabled} />
              )}
            </Form.Item>
          )}
        </Form.Item>
      );
    }

    if (field.type === 'textarea') {
      const rows = field.rows ?? 8;
      return (
        <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
          <Input.TextArea
            maxLength={field.maxLength}
            disabled={disabled}
            spellCheck={false}
            autoSize={{ minRows: rows, maxRows: Math.max(rows, 24) }}
            style={field.monospace ? { fontFamily: 'Consolas, "Courier New", monospace' } : undefined}
          />
        </Form.Item>
      );
    }

    return (
      <Form.Item key={field.name} name={field.name} label={field.label} rules={field.required ? [{ required: true }] : []}>
        <Input maxLength={field.maxLength} disabled={disabled} />
      </Form.Item>
    );
  };

  const getModalFields = () => {
    const fields = config.fields
      .filter((field) => !field.gridOnly)
      .filter((field) => !omitFromForm.includes(field.name))
      .filter((field) => !resolvedParentFilter || field.name !== resolvedParentFilter.field || editing);

    const nodes: ReactNode[] = [];
    const rendered = new Set<string>();

    for (const field of fields) {
      if (rendered.has(field.name)) {
        continue;
      }

      if (
        isPireqparAdiant
        && field.name === 'adiant_valor_vinculado'
        && fields.some((item) => item.name === 'adiant_desconto_vinculado')
      ) {
        const descontoField = fields.find((item) => item.name === 'adiant_desconto_vinculado');
        rendered.add('adiant_valor_vinculado');
        rendered.add('adiant_desconto_vinculado');
        nodes.push(
          <Row key="adiant-valor-desconto" gutter={16}>
            <Col span={12}>{renderField(field)}</Col>
            <Col span={12}>{renderField(descontoField!)}</Col>
          </Row>,
        );
        continue;
      }

      nodes.push(renderField(field));
    }

    return nodes;
  };

  if (error && hasParent) {
    return <Text type="danger">Erro ao carregar dados: {(error as Error).message}</Text>;
  }

  const rowData = hasParent ? (data?.items ?? []) : [];
  const total = hasParent ? (data?.total ?? 0) : 0;
  const gridHeight = fillHeight ? '100%' : compact ? 320 : 480;

  const grid = (
    <AgGridContainer
      height={gridHeight}
      style={fillHeight ? { flex: 1, minHeight: 0 } : undefined}
      onMouseDown={childKey ? handleGridAreaMouseDown : undefined}
    >
      <AgGridThemed
        {...gridPersistenceProps}
        rowData={rowData}
        columnDefs={visibleColumnDefs}
        context={gridContext}
        getRowId={getRowId}
        onGridReady={(event) => {
          gridApiRef.current = event.api;
        }}
        onCellFocused={childKey ? handleCellFocused : undefined}
        onCellClicked={childKey ? handleCellClicked : undefined}
        onRowClicked={childKey || onRowSelected ? handleRowClicked : undefined}
        onColumnHeaderClicked={childKey ? handleColumnHeaderClicked : undefined}
        onCellKeyDown={readOnly ? undefined : handleCellKeyDown}
        defaultColDef={{ sortable: true, filter: true, resizable: true }}
        animateRows={false}
      />
    </AgGridContainer>
  );

  return (
    <div
      className={fillHeight ? 'crud-page-fill' : undefined}
      style={fillHeight ? { display: 'flex', flexDirection: 'column', flex: 1, minHeight: 0, height: '100%' } : undefined}
    >
      {!compact && (
        <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
          <div>
            <Title level={3} style={{ margin: 0 }}>{config.title}</Title>
            {hasParent && data && (
              <Text type="secondary">{data.total.toLocaleString('pt-BR')} registro(s)</Text>
            )}
          </div>
          <div style={{ display: 'flex', gap: 8 }}>
            {headerActions}
            {columnChooserButton}
            {!readOnly && !suppressHeaderCreate && (
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={openCreate}
                disabled={!canCreateRow}
                title={!canCreateRow ? createBlockMessage : undefined}
              >
                Novo
              </Button>
            )}
          </div>
        </div>
      )}

      {compact && (
        <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12, flexShrink: 0 }}>
          <div style={{ display: 'flex', gap: 8 }}>
            {headerActions}
            {columnChooserButton}
            {!readOnly && !suppressHeaderCreate && (
              <Button
                type="primary"
                size="small"
                icon={<PlusOutlined />}
                onClick={openCreate}
                disabled={!canCreateRow}
                title={!canCreateRow ? createBlockMessage : undefined}
              >
                Novo
              </Button>
            )}
          </div>
        </div>
      )}

      {fillHeight ? (
        <div className="crud-grid-fill">
          <Spin spinning={hasParent && (isLoading || isFetching)}>{grid}</Spin>
        </div>
      ) : (
        <Spin spinning={hasParent && (isLoading || isFetching)}>{grid}</Spin>
      )}

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 16, flexShrink: 0 }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={total}
          showSizeChanger={false}
          showTotal={(total) => `${total} registro(s)`}
          onChange={setPage}
        />
      </div>

      <Modal
        title={editing ? 'Editar' : 'Novo'}
        open={open}
        onCancel={closeModal}
        onOk={handleSubmit}
        confirmLoading={create.isPending || update.isPending}
        destroyOnClose
        width={config.formModalWidth}
      >
        <Form form={form} layout="vertical">
          {getModalFields()}
          {formExtra}
        </Form>
      </Modal>

      {columnChooserDialog}
    </div>
  );
}
