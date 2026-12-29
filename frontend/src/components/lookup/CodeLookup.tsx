import { SearchOutlined } from '@ant-design/icons';
import { App, Button, Input, Modal, Pagination, Space, Spin } from 'antd';
import type { ColDef, GetRowIdParams, GridApi, RowDoubleClickedEvent } from 'ag-grid-community';
import { useCallback, useEffect, useRef, useState } from 'react';
import { api } from '../../api/client';
import { useLookupSearch } from '../../api/lookup';
import { useLookupFieldRegistration, useRegisterDbRecordOverlay } from '../../screen';
import { useDebouncedValue } from '../../hooks/useDebouncedValue';
import { AgGridContainer } from '../grid/AgGridContainer';
import { AgGridThemed } from '../grid/AgGridThemed';
import { useGridColumnVisibility } from '../grid/useGridColumnVisibility';
export interface CodeLookupProps<T> {
  value?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
  readOnly?: boolean;
  endpoint: string;
  getCode: (record: T) => string;
  maxLength: number;
  inputPlaceholder: string;
  modalTitle: string;
  searchPlaceholder: string;
  columnDefs: ColDef<T>[];
  notFoundMessage: string;
  emptyCodeMessage: string;
  upperCase?: boolean;
  searchDebounceMs?: number;
  listParams?: Record<string, string | undefined>;
  resolveGetUrl?: (code: string) => string | null;
  missingDependencyMessage?: string;
  onRecordResolved?: (record: T) => void;
  modalWidth?: number;
}

export function CodeLookup<T>({
  value,
  onChange,
  disabled,
  readOnly,
  endpoint,
  getCode,
  maxLength,
  inputPlaceholder,
  modalTitle,
  searchPlaceholder,
  columnDefs,
  notFoundMessage,
  emptyCodeMessage,
  upperCase = false,
  searchDebounceMs = 300,
  listParams,
  resolveGetUrl,
  missingDependencyMessage,
  onRecordResolved,
  modalWidth = 900,
}: CodeLookupProps<T>) {
  const { message } = App.useApp();
  const [gridApi, setGridApi] = useState<GridApi<T> | null>(null);
  const [codInput, setCodInput] = useState(value ?? '');
  const [open, setOpen] = useState(false);
  useRegisterDbRecordOverlay(open);
  const [search, setSearch] = useState('');
  const debouncedSearch = useDebouncedValue(search, searchDebounceMs);
  const [activeSearch, setActiveSearch] = useState('');
  const [page, setPage] = useState(1);
  const pageSize = 20;

  useEffect(() => {
    setCodInput(value ?? '');
  }, [value]);

  useEffect(() => {
    if (!open) return;
    if (search !== debouncedSearch) return;
    setActiveSearch(debouncedSearch);
    setPage(1);
  }, [debouncedSearch, search, open]);

  const searchSettled = !open || search === debouncedSearch;

  const { data, isLoading, isFetching } = useLookupSearch<T>(
    endpoint,
    activeSearch,
    page,
    pageSize,
    open && searchSettled,
    listParams,
  );

  const rowData = searchSettled ? (data?.items ?? []) : [];
  const positionedCod = codInput.trim();

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
    bindGridEvents,
    reloadColumnWidthsFromStorage,
    persistGridColumnWidths,
  } = useGridColumnVisibility({
    storageKey: `lookup:${endpoint}`,
    columns: columnDefs,
  });

  const gridEvents = bindGridEvents({
    onGridReady: (event) => setGridApi(event.api),
  });

  const getRowId = useCallback(
    (params: GetRowIdParams<T>) => getCode(params.data),
    [getCode],
  );

  useEffect(() => {
    if (!open || !positionedCod || rowData.length === 0 || !gridApi) return;

    const rowNode = gridApi.getRowNode(positionedCod);
    if (!rowNode) return;

    rowNode.setSelected(true);
    if (rowNode.rowIndex != null) {
      gridApi.ensureIndexVisible(rowNode.rowIndex, 'middle');
    }
  }, [open, positionedCod, rowData, gridApi, getCode]);

  useEffect(() => {
    if (!open) {
      setGridApi(null);
      setSearch('');
    }
  }, [open]);

  const applyCode = (code: string) => {
    setCodInput(code);
    onChange?.(code);
  };

  const openLookup = () => {
    if (disabled) return;
    const initial = codInput;
    setSearch(initial);
    setActiveSearch(initial);
    setPage(1);
    reloadColumnWidthsFromStorage();
    setOpen(true);
  };

  const openLookupRef = useRef(openLookup);
  openLookupRef.current = openLookup;

  const stableOpenLookup = useCallback(() => {
    openLookupRef.current();
  }, []);

  const lookupRegistration = useLookupFieldRegistration(stableOpenLookup, !disabled);

  const closeLookup = () => {
    persistGridColumnWidths(gridApi);
    setOpen(false);
  };

  const selectRecord = (record: T) => {
    onRecordResolved?.(record);
    if (!readOnly) {
      applyCode(getCode(record));
    }
    persistGridColumnWidths(gridApi);
    setOpen(false);
  };

  const loadByCode = async () => {
    if (readOnly) {
      openLookup();
      return;
    }
    const cod = codInput.trim();
    if (!cod) {
      message.warning(emptyCodeMessage);
      return;
    }
    const getUrl = resolveGetUrl ? resolveGetUrl(cod) : `/${endpoint}/${encodeURIComponent(cod)}`;
    if (!getUrl) {
      message.warning(missingDependencyMessage ?? emptyCodeMessage);
      return;
    }
    try {
      const { data } = await api.get<T>(getUrl);
      onRecordResolved?.(data);
      applyCode(cod);
    } catch {
      message.error(notFoundMessage);
    }
  };

  return (
    <>
      <Input
        value={codInput}
        placeholder={inputPlaceholder}
        maxLength={maxLength}
        disabled={disabled}
        readOnly={readOnly}
        onChange={(e) => {
          if (readOnly) return;
          const next = upperCase ? e.target.value.toUpperCase() : e.target.value;
          setCodInput(next);
          onChange?.(next);
        }}
        onPressEnter={loadByCode}
        onFocus={lookupRegistration.onFocus}
        onBlur={lookupRegistration.onBlur}
        addonAfter={(
          <Button
            type="text"
            size="small"
            icon={<SearchOutlined />}
            onMouseDown={(event) => {
              event.preventDefault();
            }}
            onClick={openLookup}
            disabled={disabled}
          />
        )}
      />

      <Modal
        title={modalTitle}
        open={open}
        onCancel={closeLookup}
        footer={null}
        width={modalWidth}
        destroyOnClose={false}
      >
        <Space style={{ marginBottom: 12 }}>
          <Input
            placeholder={searchPlaceholder}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ width: 280 }}
            allowClear
          />
          {columnChooserButton}
        </Space>

        <Spin spinning={(isLoading || isFetching || !searchSettled) && rowData.length === 0}>
          <AgGridContainer height={360}>
            <AgGridThemed<T>
              {...gridPersistenceProps}
              {...gridEvents}
              rowData={rowData}
              columnDefs={visibleColumnDefs}
              getRowId={getRowId}
              rowSelection={{ mode: 'singleRow', checkboxes: false }}
              onRowDoubleClicked={(event: RowDoubleClickedEvent<T>) => {
                if (event.data) selectRecord(event.data);
              }}
              defaultColDef={{ sortable: true, filter: false, resizable: true }}
            />
          </AgGridContainer>
        </Spin>

        <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
          <Pagination
            current={page}
            pageSize={pageSize}
            total={data?.total ?? 0}
            showSizeChanger={false}
            onChange={setPage}
          />
        </div>
      </Modal>

      {columnChooserDialog}
    </>
  );
}