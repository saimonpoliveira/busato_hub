import { SearchOutlined } from '@ant-design/icons';
import { App, Button, Input, Modal, Pagination, Space, Spin } from 'antd';
import type { ColDef, GetRowIdParams, GridApi, RowDoubleClickedEvent } from 'ag-grid-community';
import dayjs from 'dayjs';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { api } from '../../api/client';
import { usePCadReqSearch } from '../../api/requisicao';
import { useLookupFieldRegistration, useRegisterDbRecordOverlay } from '../../screen';
import { formatSilangitValue, SILANGIT_OBJ, useSilangitItems } from '../../api/silangit';
import type { PCadReq } from '../../types/requisicao';
import { useDebouncedValue } from '../../hooks/useDebouncedValue';
import { formatDecimal } from '../../utils/formatNumber';
import { AgGridContainer } from '../grid/AgGridContainer';
import { AgGridThemed } from '../grid/AgGridThemed';
import { gridColumnWidth } from '../grid/gridColumnUtils';
import { useGridColumnVisibility } from '../grid/useGridColumnVisibility';

interface PCadReqLookupProps {
  value?: string;
  onSelect: (record: PCadReq | null) => void;
}

function formatDate(value?: string | null) {
  return value ? dayjs(value).format('DD/MM/YYYY') : '';
}

export function PCadReqLookup({ value, onSelect }: PCadReqLookupProps) {
  const { message } = App.useApp();
  const [gridApi, setGridApi] = useState<GridApi<PCadReq> | null>(null);
  const [codInput, setCodInput] = useState(value ?? '');
  const [open, setOpen] = useState(false);
  useRegisterDbRecordOverlay(open);
  const [search, setSearch] = useState('');
  const debouncedSearch = useDebouncedValue(search, 300);
  const [page, setPage] = useState(1);
  const pageSize = 20;

  const skipBlurLoadRef = useRef(false);
  const positionedCodRef = useRef((value ?? '').trim().toUpperCase());

  useEffect(() => {
    setCodInput(value ?? '');
    positionedCodRef.current = (value ?? '').trim().toUpperCase();
  }, [value]);

  useEffect(() => {
    if (!open) return;
    if (search !== debouncedSearch) return;
    setPage(1);
  }, [debouncedSearch, open, search]);

  const searchSettled = !open || search === debouncedSearch;

  const { data, isLoading, isFetching } = usePCadReqSearch({
    search: debouncedSearch,
    page,
    pageSize,
    enabled: open && searchSettled,
  });
  const { data: statusItems } = useSilangitItems(SILANGIT_OBJ.PCADREQ_STATUS);
  const statusItemsRef = useRef(statusItems);
  statusItemsRef.current = statusItems;

  const rowData = searchSettled ? (data?.items ?? []) : [];
  const positionedCod = codInput.trim();

  const columnDefs = useMemo<ColDef<PCadReq>[]>(
    () => [
      { colId: 'pcadreq_cod', field: 'pcadreq_cod', headerName: 'Cód. Requisição', width: gridColumnWidth(1, 120), minWidth: 120 },
      { colId: 'spessoas_cod', field: 'spessoas_cod', headerName: 'Cód. Pessoa', width: gridColumnWidth(0.8, 100), minWidth: 100 },
      { colId: 'nome_fantasia', field: 'nome_fantasia', headerName: 'Nome Fantasia', width: gridColumnWidth(1.4, 160), minWidth: 160 },
      {
        colId: 'dt_emissao',
        field: 'dt_emissao',
        headerName: 'Emissão',
        width: gridColumnWidth(1, 120),
        minWidth: 120,
        valueFormatter: (params) => formatDate(params.value),
      },
      {
        colId: 'total',
        field: 'total',
        headerName: 'Total',
        width: gridColumnWidth(1, 120),
        minWidth: 120,
        type: 'rightAligned',
        valueFormatter: (params) => formatDecimal(params.value),
      },
      {
        colId: 'status',
        field: 'status',
        headerName: 'Situação',
        width: gridColumnWidth(1, 140),
        minWidth: 140,
        valueFormatter: (params) => formatSilangitValue(statusItemsRef.current, params.value),
      },
    ],
    [],
  );

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
    bindGridEvents,
    reloadColumnWidthsFromStorage,
    persistGridColumnWidths,
  } = useGridColumnVisibility({
    storageKey: 'lookup:pcadreq',
    columns: columnDefs,
  });

  const gridEvents = bindGridEvents({
    onGridReady: (event) => setGridApi(event.api),
  });

  const getRowId = useCallback(
    (params: GetRowIdParams<PCadReq>) => params.data.pcadreq_cod,
    [],
  );

  const defaultColDef = useMemo(
    () => ({ sortable: true, filter: false, resizable: true }),
    [],
  );

  useEffect(() => {
    if (!open || !positionedCod || rowData.length === 0 || !gridApi) return;

    const rowNode = gridApi.getRowNode(positionedCod);
    if (!rowNode) return;

    rowNode.setSelected(true);
    if (rowNode.rowIndex != null) {
      gridApi.ensureIndexVisible(rowNode.rowIndex, 'middle');
    }
  }, [open, positionedCod, rowData, gridApi]);

  useEffect(() => {
    if (!open) {
      setGridApi(null);
      setSearch('');
      setPage(1);
    }
  }, [open]);

  const openLookup = () => {
    setSearch(codInput);
    setPage(1);
    reloadColumnWidthsFromStorage();
    setOpen(true);
  };

  const openLookupRef = useRef(openLookup);
  openLookupRef.current = openLookup;

  const stableOpenLookup = useCallback(() => {
    openLookupRef.current();
  }, []);

  const lookupRegistration = useLookupFieldRegistration(stableOpenLookup, true);

  const closeLookup = () => {
    persistGridColumnWidths(gridApi);
    setOpen(false);
  };

  const selectRecord = (record: PCadReq) => {
    setCodInput(record.pcadreq_cod);
    onSelect(record);
    persistGridColumnWidths(gridApi);
    setOpen(false);
  };

  const loadByCode = useCallback(async (options?: { silentEmpty?: boolean }) => {
    const cod = codInput.trim();
    if (!cod) {
      if (!options?.silentEmpty) {
        message.warning('Informe o código da requisição');
      }
      return;
    }
    try {
      const { data: record } = await api.get<PCadReq>(`/pcadreq/${encodeURIComponent(cod)}`);
      onSelect(record);
    } catch {
      message.error('Requisição não encontrada');
    }
  }, [codInput, message, onSelect]);

  const handleBlur = useCallback(() => {
    queueMicrotask(() => {
      if (skipBlurLoadRef.current) {
        skipBlurLoadRef.current = false;
        return;
      }

      const cod = codInput.trim().toUpperCase();
      if (!cod || cod === positionedCodRef.current) {
        return;
      }

      void loadByCode({ silentEmpty: true });
    });
  }, [codInput, loadByCode]);

  const loading = isLoading || isFetching || !searchSettled;

  return (
    <>
      <Input
        value={codInput}
        placeholder="Cód. requisição"
        maxLength={8}
        onChange={(e) => {
          const next = e.target.value.toUpperCase();
          setCodInput(next);
          if (!next.trim()) onSelect(null);
        }}
        onPressEnter={() => void loadByCode()}
        onFocus={lookupRegistration.onFocus}
        onBlur={() => {
          lookupRegistration.onBlur();
          handleBlur();
        }}
        addonAfter={(
          <Button
            type="text"
            size="small"
            icon={<SearchOutlined />}
            onMouseDown={(event) => {
              skipBlurLoadRef.current = true;
              event.preventDefault();
            }}
            onClick={openLookup}
          />
        )}
      />

      <Modal
        title="Pesquisar Requisição (F4)"
        open={open}
        onCancel={closeLookup}
        footer={null}
        width={900}
        destroyOnClose={false}
      >
        <Space style={{ marginBottom: 12 }}>
          <Input
            placeholder="Código, pessoa ou nome"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ width: 280 }}
            allowClear
          />
          {columnChooserButton}
        </Space>

        <Spin spinning={loading}>
          <AgGridContainer height={360}>
            <AgGridThemed<PCadReq>
              {...gridPersistenceProps}
              {...gridEvents}
              rowData={rowData}
              columnDefs={visibleColumnDefs}
              getRowId={getRowId}
              rowSelection={{ mode: 'singleRow', checkboxes: false }}
              onRowDoubleClicked={(event: RowDoubleClickedEvent<PCadReq>) => {
                if (event.data) selectRecord(event.data);
              }}
              defaultColDef={defaultColDef}
            />
          </AgGridContainer>
        </Spin>

        <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
          <Pagination
            current={page}
            pageSize={pageSize}
            total={data?.total ?? 0}
            showSizeChanger={false}
            disabled={loading}
            onChange={setPage}
          />
        </div>
      </Modal>

      {columnChooserDialog}
    </>
  );
}
