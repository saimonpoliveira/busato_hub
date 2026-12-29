import { TableOutlined } from '@ant-design/icons';
import { App, Button, Checkbox, Modal, Select, Space, Typography } from 'antd';
import type {
  ColDef,
  ColumnResizedEvent,
  ColumnVisibleEvent,
  GridReadyEvent,
  StateUpdatedEvent,
} from 'ag-grid-community';
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import {
  applyColumnPinning,
  applyColumnWidths,
  buildDefaultWidthMap,
  clearGridColumnState,
  saveColumnPinning,
  saveColumnPinningState,
  saveColumnWidths,
  loadColumnPinning,
} from './gridColumnState';
import {
  buildColumnOptions,
  clearHiddenColumnKeys,
  colDefKey,
  filterVisibleColumnDefs,
  hasStoredColumnVisibility,
  hiddenColumnKeySetsEqual,
  isUserColumnVisibilitySource,
  loadHiddenColumnKeys,
  mergeHiddenKeysForNewColumns,
  readHiddenColumnKeysFromGrid,
  resolveVisibleColumnKeys,
  saveHiddenColumnKeys,
} from './gridColumnVisibility';
import { chainHandler } from './gridHandlers';

const { Text } = Typography;

const NO_DEFAULT_HIDDEN_KEYS: string[] = [];

type PinSide = 'left' | 'right' | null;

function pinFromValue(value: unknown): PinSide {
  if (value === 'left' || value === true) return 'left';
  if (value === 'right') return 'right';
  return null;
}

function pinnedMapFromGrid(api: GridReadyEvent['api'], columns: ColDef[]): Record<string, PinSide> {
  const next: Record<string, PinSide> = {};
  for (const col of columns) {
    const key = colDefKey(col);
    if (key) next[key] = pinFromValue(col.pinned ?? col.initialPinned);
  }
  for (const col of api.getColumnState()) {
    if (col.colId) next[col.colId] = pinFromValue(col.pinned);
  }
  return next;
}

function pinnedMapFromStorage(storageKey: string, columns: ColDef[]): Record<string, PinSide> {
  const next: Record<string, PinSide> = {};
  for (const col of columns) {
    const key = colDefKey(col);
    if (key) next[key] = pinFromValue(col.pinned ?? col.initialPinned);
  }
  const saved = loadColumnPinning(storageKey);
  if (!saved) return next;
  for (const key of Object.keys(next)) next[key] = null;
  for (const key of saved.leftColIds ?? []) next[key] = 'left';
  for (const key of saved.rightColIds ?? []) next[key] = 'right';
  return next;
}

function limiteFixacaoEsquerda(order: string[], pinned: Record<string, PinSide>): string {
  let limite = '';
  for (const key of order) {
    if (pinned[key] !== 'left') break;
    limite = key;
  }
  return limite;
}

function limiteFixacaoDireita(order: string[], pinned: Record<string, PinSide>): string {
  let limite = '';
  for (let index = order.length - 1; index >= 0; index -= 1) {
    const key = order[index];
    if (pinned[key] !== 'right') break;
    limite = key;
  }
  return limite;
}

function colunasDaFixacao(order: string[], esquerdaAte: string, direitaAPartir: string) {
  const esquerdaIndex = esquerdaAte ? order.indexOf(esquerdaAte) : -1;
  const direitaIndex = direitaAPartir ? order.indexOf(direitaAPartir) : -1;
  return {
    leftColIds: esquerdaIndex >= 0 ? order.slice(0, esquerdaIndex + 1) : [],
    rightColIds: direitaIndex >= 0 ? order.slice(direitaIndex) : [],
  };
}

function withoutDefWidth<T>(col: ColDef<T>): ColDef<T> {
  if (col.flex != null) {
    const { flex, ...rest } = col;
    return rest;
  }
  if (col.width == null) return col;

  const { width, ...rest } = col;
  return {
    ...rest,
    minWidth: col.minWidth ?? width,
  };
}

export interface UseGridColumnVisibilityOptions {
  storageKey: string;
  columns: ColDef[];
  buttonSize?: 'small' | 'middle' | 'large';
  defaultHiddenKeys?: string[];
  forcedHiddenKeys?: string[];
}

export function useGridColumnVisibility({
  storageKey,
  columns,
  buttonSize = 'small',
  defaultHiddenKeys = NO_DEFAULT_HIDDEN_KEYS,
  forcedHiddenKeys = NO_DEFAULT_HIDDEN_KEYS,
}: UseGridColumnVisibilityOptions) {
  const { message } = App.useApp();
  const options = useMemo(() => buildColumnOptions(columns), [columns]);
  const allKeys = useMemo(() => options.map((option) => option.key), [options]);
  const lockedKeys = useMemo(
    () => options.filter((option) => option.locked).map((option) => option.key),
    [options],
  );
  const toggleableOptions = useMemo(
    () => options.filter((option) => !option.locked),
    [options],
  );

  const defaultHidden = useMemo(
    () => defaultHiddenKeys.filter((key) => allKeys.includes(key) && !lockedKeys.includes(key)),
    [allKeys, defaultHiddenKeys, lockedKeys],
  );
  const [hiddenKeys, setHiddenKeys] = useState<Set<string>>(() => {
    const stored = hasStoredColumnVisibility(storageKey)
      ? loadHiddenColumnKeys(storageKey)
      : new Set(defaultHiddenKeys);
    return mergeHiddenKeysForNewColumns(stored, allKeys, lockedKeys);
  });
  const [open, setOpen] = useState(false);
  const [draftVisibleKeys, setDraftVisibleKeys] = useState<string[]>([]);
  const [draftPinLeft, setDraftPinLeft] = useState('');
  const [draftPinRight, setDraftPinRight] = useState('');
  const gridApiRef = useRef<GridReadyEvent | null>(null);
  const isResizingRef = useRef(false);
  const hiddenKeysRef = useRef(hiddenKeys);
  hiddenKeysRef.current = hiddenKeys;
  const forcedHiddenSet = useMemo(() => new Set(forcedHiddenKeys), [forcedHiddenKeys]);
  const forcedHiddenRef = useRef(forcedHiddenSet);
  forcedHiddenRef.current = forcedHiddenSet;

  const defaultWidthMap = useMemo(() => buildDefaultWidthMap(columns), [columns]);

  const persistWidths = useCallback((api: GridReadyEvent['api']) => {
    saveColumnWidths(storageKey, api);
  }, [storageKey]);

  const applyStoredWidths = useCallback((api?: GridReadyEvent['api'] | null) => {
    const target = api ?? gridApiRef.current?.api;
    if (!target || isResizingRef.current) return;
    applyColumnWidths(target, storageKey, defaultWidthMap);
    applyColumnPinning(target, storageKey);
  }, [defaultWidthMap, storageKey]);

  const reloadColumnWidthsFromStorage = useCallback(() => {
    applyStoredWidths();
  }, [applyStoredWidths]);

  const persistGridColumnWidths = useCallback((api?: GridReadyEvent['api'] | null) => {
    const target = api ?? gridApiRef.current?.api;
    if (!target) return;
    persistWidths(target);
  }, [persistWidths]);

  const syncHiddenKeysFromGrid = useCallback((api: GridReadyEvent['api']) => {
    const nextHidden = readHiddenColumnKeysFromGrid(api, allKeys, lockedKeys);
    const nextHiddenSet = new Set(nextHidden);
    for (const key of forcedHiddenRef.current) {
      if (hiddenKeysRef.current.has(key)) nextHiddenSet.add(key);
      else nextHiddenSet.delete(key);
    }
    const persistedHidden = [...nextHiddenSet];
    saveHiddenColumnKeys(storageKey, persistedHidden);
    hiddenKeysRef.current = nextHiddenSet;
    setHiddenKeys((prev) => (hiddenColumnKeySetsEqual(prev, nextHiddenSet) ? prev : nextHiddenSet));
    const displayHidden = new Set(nextHiddenSet);
    for (const key of forcedHiddenRef.current) displayHidden.add(key);
    return resolveVisibleColumnKeys(allKeys, lockedKeys, displayHidden);
  }, [allKeys, lockedKeys, storageKey]);

  const onGridReady = useCallback((event: GridReadyEvent) => {
    gridApiRef.current = event;
    window.requestAnimationFrame(() => {
      applyStoredWidths(event.api);
    });
  }, [applyStoredWidths]);

  const onColumnResized = useCallback((event: ColumnResizedEvent) => {
    if (!event.finished) {
      isResizingRef.current = true;
      return;
    }

    isResizingRef.current = false;
    persistWidths(event.api);
  }, [persistWidths]);

  const onColumnVisible = useCallback((event: ColumnVisibleEvent) => {
    if (!isUserColumnVisibilitySource(event.source)) return;
    syncHiddenKeysFromGrid(event.api);
  }, [syncHiddenKeysFromGrid]);

  const onStateUpdated = useCallback((event: StateUpdatedEvent) => {
    if (event.sources.includes('gridInitializing')) return;
    if (event.sources.includes('columnPinning')) {
      saveColumnPinning(storageKey, event.api);
    }
    if (!event.sources.includes('columnVisibility')) return;
    syncHiddenKeysFromGrid(event.api);
  }, [storageKey, syncHiddenKeysFromGrid]);

  useEffect(() => {
    setHiddenKeys((prev) => mergeHiddenKeysForNewColumns(prev, allKeys, lockedKeys));
  }, [allKeys, lockedKeys]);

  const displayHiddenKeys = useMemo(() => {
    const next = new Set(hiddenKeys);
    for (const key of forcedHiddenSet) next.add(key);
    return next;
  }, [forcedHiddenSet, hiddenKeys]);

  const visibleKeys = useMemo(
    () => resolveVisibleColumnKeys(allKeys, lockedKeys, displayHiddenKeys),
    [allKeys, displayHiddenKeys, lockedKeys],
  );

  const visibleColumnDefs = useMemo(
    () => filterVisibleColumnDefs(columns, new Set(visibleKeys)).map(withoutDefWidth),
    [columns, visibleKeys],
  );

  const visibleKeysKey = useMemo(() => visibleKeys.join('|'), [visibleKeys]);

  useEffect(() => {
    const api = gridApiRef.current?.api;
    if (!api) return;
    const frame = window.requestAnimationFrame(() => {
      applyStoredWidths(api);
    });
    return () => window.cancelAnimationFrame(frame);
  }, [applyStoredWidths, visibleKeysKey]);

  const bindGridEvents = useCallback(
    (handlers?: {
      onGridReady?: (event: GridReadyEvent) => void;
      onColumnResized?: (event: ColumnResizedEvent) => void;
      onColumnVisible?: (event: ColumnVisibleEvent) => void;
      onStateUpdated?: (event: StateUpdatedEvent) => void;
    }) => ({
      onGridReady: chainHandler(onGridReady, handlers?.onGridReady),
      onColumnResized: chainHandler(onColumnResized, handlers?.onColumnResized),
      onColumnVisible: chainHandler(onColumnVisible, handlers?.onColumnVisible),
      onStateUpdated: chainHandler(onStateUpdated, handlers?.onStateUpdated),
    }),
    [onColumnResized, onColumnVisible, onGridReady, onStateUpdated],
  );

  const openChooser = useCallback(() => {
    const api = gridApiRef.current?.api;
    if (api) syncHiddenKeysFromGrid(api);
    setDraftVisibleKeys(resolveVisibleColumnKeys(allKeys, lockedKeys, hiddenKeysRef.current));
    const pinned = api ? pinnedMapFromGrid(api, columns) : pinnedMapFromStorage(storageKey, columns);
    setDraftPinLeft(limiteFixacaoEsquerda(allKeys, pinned));
    setDraftPinRight(limiteFixacaoDireita(allKeys, pinned));
    setOpen(true);
  }, [allKeys, columns, lockedKeys, storageKey, syncHiddenKeysFromGrid]);

  const closeChooser = useCallback(() => {
    setOpen(false);
  }, []);

  const applyChooser = useCallback(() => {
    const visibleSet = new Set([...draftVisibleKeys, ...lockedKeys]);
    const visibleToggleable = toggleableOptions.filter((option) => visibleSet.has(option.key));
    if (toggleableOptions.length > 0 && visibleToggleable.length === 0) {
      message.warning('Selecione ao menos uma coluna');
      return;
    }

    const nextHidden = allKeys.filter((key) => !visibleSet.has(key));
    const nextHiddenSet = new Set(nextHidden);
    hiddenKeysRef.current = nextHiddenSet;
    setHiddenKeys(nextHiddenSet);
    saveHiddenColumnKeys(storageKey, nextHidden);

    const { leftColIds, rightColIds } = colunasDaFixacao(allKeys, draftPinLeft, draftPinRight);
    saveColumnPinningState(storageKey, leftColIds, rightColIds);
    const api = gridApiRef.current?.api;
    if (api) {
      const left = new Set(leftColIds);
      const right = new Set(rightColIds);
      api.applyColumnState({
        state: allKeys.map((key) => ({
          colId: key,
          pinned: left.has(key) ? 'left' : right.has(key) ? 'right' : null,
        })),
      });
      saveColumnPinning(storageKey, api);
    }
    setOpen(false);
  }, [allKeys, draftPinLeft, draftPinRight, draftVisibleKeys, lockedKeys, message, storageKey, toggleableOptions]);

  const resetChooser = useCallback(() => {
    clearGridColumnState(storageKey);
    if (defaultHidden.length === 0) {
      clearHiddenColumnKeys(storageKey);
      setHiddenKeys(new Set());
      setDraftVisibleKeys(allKeys);
    } else {
      saveHiddenColumnKeys(storageKey, defaultHidden);
      setHiddenKeys(new Set(defaultHidden));
      setDraftVisibleKeys(allKeys.filter((key) => lockedKeys.includes(key) || !defaultHidden.includes(key)));
    }
    const pinnedPadrao: Record<string, PinSide> = {};
    for (const col of columns) {
      const key = colDefKey(col);
      if (key) pinnedPadrao[key] = pinFromValue(col.pinned ?? col.initialPinned);
    }
    setDraftPinLeft(limiteFixacaoEsquerda(allKeys, pinnedPadrao));
    setDraftPinRight(limiteFixacaoDireita(allKeys, pinnedPadrao));
    gridApiRef.current?.api.resetColumnState();
  }, [allKeys, columns, defaultHidden, lockedKeys, storageKey]);

  const columnChooserButton = (
    <Button
      size={buttonSize}
      icon={<TableOutlined />}
      onClick={openChooser}
      title="Escolher colunas"
    >
      Colunas
    </Button>
  );

  const columnChooserDialog = (
    <Modal
      title="Colunas exibidas"
      open={open}
      onCancel={closeChooser}
      onOk={applyChooser}
      okText="Aplicar"
      cancelText="Cancelar"
      destroyOnClose
    >
      {toggleableOptions.length === 0 ? (
        <Text type="secondary">Não há colunas configuráveis neste grid.</Text>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div>
            <Text>Fixar à esquerda até</Text>
            <Select
              style={{ width: '100%', marginTop: 4 }}
              value={draftPinLeft}
              options={[
                { value: '', label: 'Não fixar' },
                ...options
                  .filter((option) => {
                    if (!draftVisibleKeys.includes(option.key) && !option.locked) return false;
                    if (!draftPinRight) return true;
                    return allKeys.indexOf(option.key) < allKeys.indexOf(draftPinRight);
                  })
                  .map((option) => ({ value: option.key, label: option.label })),
              ]}
              onChange={(value) => setDraftPinLeft(value)}
            />
          </div>
          <div>
            <Text>Fixar à direita a partir de</Text>
            <Select
              style={{ width: '100%', marginTop: 4 }}
              value={draftPinRight}
              options={[
                { value: '', label: 'Não fixar' },
                ...options
                  .filter((option) => {
                    if (!draftVisibleKeys.includes(option.key) && !option.locked) return false;
                    if (!draftPinLeft) return true;
                    return allKeys.indexOf(option.key) > allKeys.indexOf(draftPinLeft);
                  })
                  .map((option) => ({ value: option.key, label: option.label })),
              ]}
              onChange={(value) => setDraftPinRight(value)}
            />
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {options.map((option) => (
              <Checkbox
                key={option.key}
                checked={draftVisibleKeys.includes(option.key) || option.locked}
                disabled={option.locked}
                onChange={(event) => {
                  const marcada = event.target.checked;
                  setDraftVisibleKeys((atuais) => (
                    marcada
                      ? [...atuais.filter((key) => key !== option.key), option.key]
                      : atuais.filter((key) => key !== option.key)
                  ));
                  if (!marcada && draftPinLeft === option.key) setDraftPinLeft('');
                  if (!marcada && draftPinRight === option.key) setDraftPinRight('');
                }}
              >
                {option.label}
                {option.locked ? ' (fixa)' : ''}
              </Checkbox>
            ))}
          </div>
        </div>
      )}
      <Space style={{ marginTop: 16 }}>
        <Button size="small" onClick={resetChooser}>
          Restaurar padrão
        </Button>
      </Space>
    </Modal>
  );

  const gridPersistenceProps = useMemo(
    () => ({
      onGridReady,
      onColumnResized,
      onColumnVisible,
      onStateUpdated,
    }),
    [onColumnResized, onColumnVisible, onGridReady, onStateUpdated],
  );

  return {
    visibleColumnDefs,
    visibleKeys,
    columnChooserButton,
    columnChooserDialog,
    openChooser,
    colDefKey,
    bindGridEvents,
    gridPersistenceProps,
    reloadColumnWidthsFromStorage,
    persistGridColumnWidths,
    onGridReady,
    onColumnResized,
    onColumnVisible,
    onStateUpdated,
  };
}

export function GridColumnChooserToolbar({ children }: { children: ReactNode }) {
  return <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 8 }}>{children}</div>;
}
