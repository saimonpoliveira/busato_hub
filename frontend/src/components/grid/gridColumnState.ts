import type { ColDef, ColumnState, GridApi, GridState, StateUpdatedEvent } from 'ag-grid-community';
import { colDefKey } from './gridColumnVisibility';

const STATE_STORAGE_PREFIX = 'busato-hub-grid-state:';
const LEGACY_WIDTH_STORAGE_PREFIX = 'busato-hub-grid-col-widths:';

export type ColumnWidthMap = Record<string, number>;

function readRawState(storageKey: string): GridState | null {
  const raw = localStorage.getItem(STATE_STORAGE_PREFIX + storageKey);
  if (!raw) return null;

  try {
    return JSON.parse(raw) as GridState;
  } catch {
    return null;
  }
}

function readLegacyWidths(storageKey: string): ColumnWidthMap {
  const raw = localStorage.getItem(LEGACY_WIDTH_STORAGE_PREFIX + storageKey);
  if (!raw) return {};

  try {
    const parsed = JSON.parse(raw) as Array<{ colId: string; width: number }>;
    return Object.fromEntries(
      parsed
        .filter((item) => item.colId && typeof item.width === 'number' && item.width > 0)
        .map((item) => [item.colId, item.width]),
    );
  } catch {
    return {};
  }
}

export function loadColumnWidthMap(storageKey: string): ColumnWidthMap {
  const state = readRawState(storageKey);
  const fromState = Object.fromEntries(
    (state?.columnSizing?.columnSizingModel ?? [])
      .filter((item) => item.colId && typeof item.width === 'number' && item.width > 0)
      .map((item) => [item.colId, item.width!]),
  );

  if (Object.keys(fromState).length > 0) {
    return fromState;
  }

  return readLegacyWidths(storageKey);
}

export function loadGridInitialState(storageKey: string): GridState | undefined {
  const widths = loadColumnWidthMap(storageKey);
  const entries = Object.entries(widths);
  if (entries.length === 0) return undefined;

  return {
    partialColumnState: true,
    columnSizing: {
      columnSizingModel: entries.map(([colId, width]) => ({ colId, width })),
    },
  };
}

function writeRawState(storageKey: string, state: GridState) {
  localStorage.setItem(STATE_STORAGE_PREFIX + storageKey, JSON.stringify(state));
  localStorage.removeItem(LEGACY_WIDTH_STORAGE_PREFIX + storageKey);
}

export function saveGridColumnSizingState(storageKey: string, columnSizing: GridState['columnSizing']) {
  if (!columnSizing?.columnSizingModel?.length) return;

  const current = readRawState(storageKey) ?? {};
  writeRawState(storageKey, {
    ...current,
    partialColumnState: true,
    columnSizing,
  });
}

export function loadColumnPinning(storageKey: string): GridState['columnPinning'] {
  return readRawState(storageKey)?.columnPinning;
}

export function saveColumnPinning(storageKey: string, api: GridApi) {
  const columnPinning = api.getState().columnPinning;
  if (!columnPinning) return;
  saveColumnPinningState(storageKey, columnPinning.leftColIds ?? [], columnPinning.rightColIds ?? []);
}

export function saveColumnPinningState(storageKey: string, leftColIds: string[], rightColIds: string[]) {
  const current = readRawState(storageKey) ?? {};
  writeRawState(storageKey, {
    ...current,
    partialColumnState: true,
    columnPinning: { leftColIds, rightColIds },
  });
}

export function applyColumnPinning(api: GridApi, storageKey: string) {
  const pinning = loadColumnPinning(storageKey);
  if (!pinning) return;

  const left = new Set(pinning.leftColIds ?? []);
  const right = new Set(pinning.rightColIds ?? []);
  api.applyColumnState({
    state: (api.getColumns() ?? []).map((col) => {
      const colId = col.getColId();
      const pinned = left.has(colId) ? 'left' : right.has(colId) ? 'right' : null;
      return { colId, pinned };
    }),
  });
}

export function clearGridColumnState(storageKey: string) {
  localStorage.removeItem(STATE_STORAGE_PREFIX + storageKey);
  localStorage.removeItem(LEGACY_WIDTH_STORAGE_PREFIX + storageKey);
}

export function saveColumnWidths(storageKey: string, api: GridApi) {
  const state = api.getState();
  if (state.columnSizing) {
    saveGridColumnSizingState(storageKey, state.columnSizing);
    return;
  }

  const widths = api
    .getColumnState()
    .filter((col): col is ColumnState & { width: number } => typeof col.width === 'number' && col.width > 0)
    .map((col) => ({ colId: col.colId, width: col.width }));

  if (widths.length === 0) return;

  saveGridColumnSizingState(storageKey, { columnSizingModel: widths });
}

export function buildDefaultWidthMap(columns: ColDef[]): ColumnWidthMap {
  const map: ColumnWidthMap = {};
  for (const col of columns) {
    const key = colDefKey(col);
    if (key && typeof col.width === 'number' && col.width > 0) {
      map[key] = col.width;
    }
  }
  return map;
}

export function applyColumnWidths(
  api: GridApi,
  storageKey: string,
  defaultWidths: ColumnWidthMap = {},
) {
  const saved = loadColumnWidthMap(storageKey);
  const merged = { ...defaultWidths, ...saved };
  const entries = Object.entries(merged).filter(([, width]) => width > 0);
  if (entries.length === 0) return;

  api.applyColumnState({
    state: entries.map(([colId, width]) => ({ colId, width })),
    applyOrder: false,
  });
}

export function shouldPersistColumnSizing(event: StateUpdatedEvent) {
  return event.sources.includes('columnSizing') && !event.sources.includes('gridInitializing');
}
