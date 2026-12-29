import { ArrowLeftOutlined, DeleteOutlined } from '@ant-design/icons';
import { App, Button, Spin, Typography } from 'antd';
import type {
  CellKeyDownEvent,
  CellValueChangedEvent,
  ColDef,
  GetRowIdParams,
  GridApi,
  GridReadyEvent,
  ICellRendererParams,
} from 'ag-grid-community';
import dayjs from 'dayjs';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import {
  useApplyStagingPIReqPar,
  useCreateStagingPIReqPar,
  useDeleteStagingPIReqPar,
  useStagingPIReqParList,
  useUpdateStagingPIReqPar,
  syncStagingPIReqParRows,
  type StagingPIReqPar,
} from '../api/staging';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { PIREQPAR_VALOR_VINCULADO_HEADER } from '../components/requisicao/requisicaoDetailConfig';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';
import { GRID_CANNOT_DELETE_MESSAGE, handleGridDeleteKeyDown } from '../components/grid/gridDeleteKeyboard';
import { suppressArrowVerticalNavigation } from '../components/grid/gridVerticalNavigation';
import { useGridColumnVisibility } from '../components/grid/useGridColumnVisibility';
import { DateCellEditor, handleDateEditorCellKeyDown } from '../components/grid/DateCellEditor';
import { formatDecimal } from '../utils/formatNumber';
import {
  getValorADistribuir,
  sumParcelasValor,
  validateStagingBeforeApply,
} from '../utils/stagingParcelasValidation';

const { Text } = Typography;
const FIRST_EDITABLE_COLUMN = 'dt_vencto';

interface ParcelasGridContext {
  onDelete: (row: StagingPIReqPar) => void;
}

function rowToPayload(row: StagingPIReqPar) {
  return {
    dt_vencto: row.dt_vencto ?? null,
    valor: row.valor ?? null,
    valor_vinculado: row.valor_vinculado ?? null,
    documento: row.documento ?? '',
  };
}

function isValorDocValid(row: StagingPIReqPar): boolean {
  if (row.valor == null) {
    return true;
  }
  const vinculado = row.valor_vinculado ?? 0;
  return row.valor >= vinculado;
}

function isRowReadyForNewParcel(row: StagingPIReqPar | undefined): boolean {
  if (!row) {
    return false;
  }
  if (!row.dt_vencto) {
    return false;
  }
  if (row.valor == null) {
    return false;
  }
  if (!String(row.documento ?? '').trim()) {
    return false;
  }
  if (!isValorDocValid(row)) {
    return false;
  }
  return true;
}

function focusRowForEdit(api: GridApi<StagingPIReqPar>, recnum: number) {
  let targetIndex = -1;
  api.forEachNode((node, index) => {
    if (node.data?.recnum === recnum) {
      targetIndex = index;
    }
  });
  if (targetIndex < 0) {
    return;
  }

  api.ensureIndexVisible(targetIndex, 'bottom');
  api.setFocusedCell(targetIndex, FIRST_EDITABLE_COLUMN);
  api.startEditingCell({ rowIndex: targetIndex, colKey: FIRST_EDITABLE_COLUMN });
}

function canDeleteParcela(row: StagingPIReqPar): boolean {
  return (row.valor_vinculado ?? 0) === 0;
}

function ParcelasActionsCellRenderer(
  props: ICellRendererParams<StagingPIReqPar, unknown, ParcelasGridContext>,
) {
  const { data, context } = props;
  if (!data || !context) {
    return null;
  }

  const deletable = canDeleteParcela(data);

  return (
    <Button
      size="small"
      danger
      icon={<DeleteOutlined />}
      disabled={!deletable}
      title={deletable ? 'Excluir parcela' : 'Não é possível excluir parcela com valor vinculado'}
      onClick={() => context.onDelete(data)}
    />
  );
}

export interface ParcelasAjustarPanelProps {
  pcadreqCod: string;
  requisicaoTotal?: number | null;
  onClose: () => void;
}

export function ParcelasAjustarPanel({ pcadreqCod, requisicaoTotal, onClose }: ParcelasAjustarPanelProps) {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const gridApiRef = useRef<GridApi<StagingPIReqPar> | null>(null);
  const addingRowRef = useRef(false);
  const pendingFocusRecnumRef = useRef<number | null>(null);
  const [totalsRevision, setTotalsRevision] = useState(0);

  const { data, isLoading, error } = useStagingPIReqParList(pcadreqCod);
  const updateMutation = useUpdateStagingPIReqPar(pcadreqCod);
  const createMutation = useCreateStagingPIReqPar(pcadreqCod);
  const deleteMutation = useDeleteStagingPIReqPar(pcadreqCod);
  const applyMutation = useApplyStagingPIReqPar(pcadreqCod);

  const getStagingRows = useCallback((): StagingPIReqPar[] => {
    const items = data?.items ?? [];
    const api = gridApiRef.current;
    if (!api || items.length === 0) {
      return items;
    }

    const rowsByRecnum = new Map(items.map((row) => [row.recnum, row]));
    api.forEachNode((node) => {
      if (node.data) {
        rowsByRecnum.set(node.data.recnum, node.data);
      }
    });

    return [...rowsByRecnum.values()].sort((a, b) => a.parcela - b.parcela);
  }, [data?.items]);

  const parcelasTotal = useMemo(() => {
    void totalsRevision;
    return sumParcelasValor(getStagingRows());
  }, [getStagingRows, totalsRevision, data?.items]);

  const valorADistribuir = useMemo(
    () => getValorADistribuir(parcelasTotal, requisicaoTotal),
    [parcelasTotal, requisicaoTotal],
  );

  const showValorADistribuir = requisicaoTotal != null;

  const bumpTotals = useCallback(() => {
    setTotalsRevision((value) => value + 1);
  }, []);

  useEffect(() => {
    bumpTotals();
  }, [data?.items, bumpTotals]);

  const handleAplicar = useCallback(async () => {
    gridApiRef.current?.stopEditing();

    await new Promise<void>((resolve) => {
      queueMicrotask(resolve);
    });

    const rows = getStagingRows();
    const validation = validateStagingBeforeApply(rows, requisicaoTotal);

    if (!validation.ok) {
      if (validation.messages.length === 1) {
        message.error(validation.messages[0]);
        return;
      }

      modal.error({
        title: 'Não foi possível aplicar os ajustes',
        content: (
          <ul style={{ margin: 0, paddingLeft: 20 }}>
            {validation.messages.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        ),
      });
      return;
    }

    try {
      await syncStagingPIReqParRows(rows);
      await applyMutation.mutateAsync();
      await queryClient.refetchQueries({ queryKey: ['pireqpar'] });
      await queryClient.refetchQueries({
        queryKey: ['pireqpar', 'sum-valor-vinculado', pcadreqCod],
      });
      message.success('Ajustes aplicados com sucesso');
      onClose();
    } catch (error) {
      const apiMessage =
        error && typeof error === 'object' && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message
          : undefined;
      message.error(apiMessage ?? 'Erro ao aplicar ajustes');
    }
  }, [applyMutation, getStagingRows, message, modal, onClose, pcadreqCod, queryClient, requisicaoTotal]);

  const addNewRow = useCallback(
    async (currentRow?: StagingPIReqPar) => {
      if (!pcadreqCod || addingRowRef.current) {
        return;
      }

      if (!isRowReadyForNewParcel(currentRow)) {
        if (currentRow && !isValorDocValid(currentRow)) {
          const vinculado = currentRow.valor_vinculado ?? 0;
          message.warning(
            `Valor Doc. não pode ser menor que o Valor vinculado (${formatDecimal(vinculado)}).`,
          );
          return;
        }
        message.warning('Preencha Vencimento, Valor Doc. e Documento antes de incluir nova parcela.');
        return;
      }

      addingRowRef.current = true;
      try {
        gridApiRef.current?.stopEditing();
        const created = await createMutation.mutateAsync();
        pendingFocusRecnumRef.current = created.recnum;
      } catch {
        message.error('Erro ao criar parcela no staging');
      } finally {
        addingRowRef.current = false;
      }
    },
    [createMutation, message, pcadreqCod],
  );

  const handleDelete = useCallback(
    (row: StagingPIReqPar) => {
      if (!canDeleteParcela(row)) {
        message.warning(GRID_CANNOT_DELETE_MESSAGE);
        return;
      }

      modal.confirm({
        title: 'Confirmar exclusão',
        content: `Deseja excluir a parcela ${row.parcela}?`,
        okText: 'Excluir',
        okType: 'danger',
        cancelText: 'Cancelar',
        onOk: async () => {
          try {
            await deleteMutation.mutateAsync(row.recnum);
            message.success('Parcela excluída');
          } catch {
            message.error('Erro ao excluir parcela');
          }
        },
      });
    },
    [deleteMutation, message, modal],
  );

  const gridContext = useMemo<ParcelasGridContext>(() => ({ onDelete: handleDelete }), [handleDelete]);

  useEffect(() => {
    const recnum = pendingFocusRecnumRef.current;
    const api = gridApiRef.current;
    if (!recnum || !api) {
      return;
    }

    const rowExists = api.getRowNode(String(recnum));
    if (!rowExists) {
      return;
    }

    pendingFocusRecnumRef.current = null;
    focusRowForEdit(api, recnum);
  }, [data?.items]);

  const handleArrowDownLastRow = useCallback(
    (row: StagingPIReqPar) => {
      void addNewRow(row);
    },
    [addNewRow],
  );

  const verticalNavigationOptions = useMemo(
    () => ({
      onArrowDownLastRow: handleArrowDownLastRow,
    }),
    [handleArrowDownLastRow],
  );

  const columnDefs = useMemo<ColDef<StagingPIReqPar>[]>(
    () => [
      { field: 'parcela', headerName: 'Parcela', width: 100, editable: false, cellClass: 'grid-cell-readonly' },
      {
        field: 'dt_vencto',
        headerName: 'Vencimento',
        width: gridColumnWidth(1, 140),
        minWidth: 140,
        editable: true,
        cellEditor: DateCellEditor,
        cellEditorPopup: true,
        cellEditorParams: {
          onArrowDownLastRow: handleArrowDownLastRow,
        },
        valueFormatter: (params) => (params.value ? dayjs(params.value).format('DD/MM/YYYY') : ''),
      },
      {
        field: 'valor',
        headerName: 'Valor Doc.',
        width: gridColumnWidth(1, 130),
        minWidth: 130,
        editable: true,
        type: 'rightAligned',
        valueFormatter: (params) => formatDecimal(params.value),
        valueParser: (params) => {
          const parsed = Number(String(params.newValue).replace(',', '.'));
          return Number.isFinite(parsed) ? parsed : null;
        },
        suppressKeyboardEvent: (params) => suppressArrowVerticalNavigation(params, verticalNavigationOptions),
      },
      {
        field: 'valor_vinculado',
        headerName: PIREQPAR_VALOR_VINCULADO_HEADER,
        headerTooltip: 'Campo somente leitura',
        headerClass: 'grid-header-multiline grid-header-readonly ag-right-aligned-header',
        cellClass: 'grid-cell-readonly ag-right-aligned-cell',
        width: gridColumnWidth(1, 140),
        minWidth: 140,
        editable: false,
        type: 'rightAligned',
        valueFormatter: (params) => formatDecimal(params.value ?? 0),
      },
      {
        field: 'documento',
        headerName: 'Documento',
        width: gridColumnWidth(1, 160),
        minWidth: 160,
        editable: true,
        suppressKeyboardEvent: (params) => suppressArrowVerticalNavigation(params, verticalNavigationOptions),
      },
      {
        colId: 'actions',
        headerName: 'Ações',
        width: 90,
        pinned: 'right',
        sortable: false,
        filter: false,
        editable: false,
        cellRenderer: ParcelasActionsCellRenderer,
      },
    ],
    [handleArrowDownLastRow, verticalNavigationOptions],
  );

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
    bindGridEvents,
  } = useGridColumnVisibility({
    storageKey: 'staging:pireqpar',
    columns: columnDefs,
  });

  const gridEvents = bindGridEvents({
    onGridReady: (event: GridReadyEvent<StagingPIReqPar>) => {
      gridApiRef.current = event.api;
    },
  });

  const handleCellValueChanged = useCallback(
    async (event: CellValueChangedEvent<StagingPIReqPar>) => {
      const row = event.data;
      if (!row) return;

      if (event.colDef.field === 'valor' && !isValorDocValid(row)) {
        const vinculado = row.valor_vinculado ?? 0;
        message.error(
          `Valor Doc. não pode ser menor que o Valor vinculado (${formatDecimal(vinculado)}).`,
        );
        row.valor = event.oldValue ?? null;
        event.api.refreshCells({ rowNodes: [event.node], columns: ['valor'], force: true });
        bumpTotals();
        return;
      }

      bumpTotals();

      try {
        await updateMutation.mutateAsync({
          recnum: row.recnum,
          payload: rowToPayload(row),
        });
      } catch {
        message.error('Erro ao salvar alteração');
        event.api.refreshCells({ rowNodes: [event.node], force: true });
      }
    },
    [bumpTotals, message, updateMutation],
  );

  const handleCellKeyDown = useCallback(
    (event: CellKeyDownEvent<StagingPIReqPar>) => {
      if (
        handleGridDeleteKeyDown(event, {
          canDelete: canDeleteParcela,
          onDelete: handleDelete,
          onCannotDelete: () => message.warning(GRID_CANNOT_DELETE_MESSAGE),
        })
      ) {
        return;
      }

      if (handleDateEditorCellKeyDown(event)) {
        return;
      }

      const keyboardEvent = event.event;
      if (!keyboardEvent || !(keyboardEvent instanceof KeyboardEvent)) {
        return;
      }
      if (keyboardEvent.key !== 'ArrowDown') {
        return;
      }

      const rowIndex = event.rowIndex ?? -1;
      const lastRowIndex = event.api.getDisplayedRowCount() - 1;
      if (rowIndex !== lastRowIndex) {
        return;
      }

      keyboardEvent.preventDefault();
      event.api.stopEditing();
      queueMicrotask(() => {
        void addNewRow(event.node.data);
      });
    },
    [addNewRow, handleDelete, message],
  );

  const getRowId = useCallback(
    (params: GetRowIdParams<StagingPIReqPar>) => String(params.data.recnum),
    [],
  );

  if (!pcadreqCod) {
    return <Text type="danger">Código da requisição não informado.</Text>;
  }

  const isBusy =
    isLoading ||
    updateMutation.isPending ||
    createMutation.isPending ||
    deleteMutation.isPending ||
    applyMutation.isPending;

  return (
    <div className="page-fill-height">
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 16,
          marginBottom: 8,
          flexShrink: 0,
          justifyContent: 'space-between',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, minWidth: 0 }}>
          <Button size="small" icon={<ArrowLeftOutlined />} onClick={onClose}>
            Voltar
          </Button>
          <Text type="secondary">Ajuste de parcelas</Text>
        </div>
        {columnChooserButton}
      </div>

      {error && <Text type="danger">Erro ao carregar staging: {(error as Error).message}</Text>}

      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={isBusy}>
          <AgGridContainer height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<StagingPIReqPar>
              {...gridPersistenceProps}
              {...gridEvents}
              rowData={data?.items ?? []}
              columnDefs={visibleColumnDefs}
              context={gridContext}
              getRowId={getRowId}
              enableCellTextSelection
              ensureDomOrder
              singleClickEdit
              enterNavigatesVertically
              stopEditingWhenCellsLoseFocus
              onCellValueChanged={handleCellValueChanged}
              onCellKeyDown={handleCellKeyDown}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
            />
          </AgGridContainer>
        </Spin>
      </div>

      <div
        style={{
          display: 'flex',
          justifyContent: 'flex-end',
          alignItems: 'center',
          gap: 16,
          marginTop: 8,
          flexShrink: 0,
        }}
      >
        <Text>
          Total de parcelas: {formatDecimal(parcelasTotal)}
          {showValorADistribuir && (
            <>
              {' '}
              · Valor a ser distribuído: {formatDecimal(valorADistribuir ?? 0)}
            </>
          )}
        </Text>
        <Button type="primary" size="small" onClick={handleAplicar} disabled={isBusy}>
          Aplicar
        </Button>
      </div>

      {columnChooserDialog}
    </div>
  );
}
