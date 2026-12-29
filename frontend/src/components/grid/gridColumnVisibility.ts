import type { ColDef, GridApi } from 'ag-grid-community';

export interface GridColumnOption {
  key: string;
  label: string;
  locked: boolean;
}

const STORAGE_PREFIX = 'busato-hub-grid-cols:';

export function colDefKey(col: ColDef): string {
  if (col.colId) return col.colId;
  if (col.field) return String(col.field);
  if (col.headerName) return col.headerName;
  return '';
}

export function isLockedColumn(col: ColDef): boolean {
  if (col.lockVisible) return true;
  if (col.pinned) return true;
  const key = colDefKey(col);
  return key === 'actions' || col.headerName === 'Ações';
}

export function buildColumnOptions(columns: ColDef[]): GridColumnOption[] {
  return columns
    .map((col) => {
      const key = colDefKey(col);
      if (!key) return null;
      return {
        key,
        label: col.headerName || key,
        locked: isLockedColumn(col),
      };
    })
    .filter((option): option is GridColumnOption => option !== null);
}

export function hasStoredColumnVisibility(storageKey: string): boolean {
  return localStorage.getItem(STORAGE_PREFIX + storageKey) != null;
}

export function loadHiddenColumnKeys(storageKey: string): Set<string> {
  const raw = localStorage.getItem(STORAGE_PREFIX + storageKey);
  if (!raw) return new Set();

  try {
    const parsed = JSON.parse(raw) as string[];
    return new Set(parsed);
  } catch {
    return new Set();
  }
}

export function saveHiddenColumnKeys(storageKey: string, hiddenKeys: string[]) {
  localStorage.setItem(STORAGE_PREFIX + storageKey, JSON.stringify(hiddenKeys));
}

export function clearHiddenColumnKeys(storageKey: string) {
  localStorage.removeItem(STORAGE_PREFIX + storageKey);
}

export function resolveVisibleColumnKeys(
  allKeys: string[],
  lockedKeys: string[],
  hiddenKeys: Set<string>,
): string[] {
  const lockedSet = new Set(lockedKeys);
  return allKeys.filter((key) => lockedSet.has(key) || !hiddenKeys.has(key));
}

export function filterVisibleColumnDefs<T>(columns: ColDef<T>[], visibleKeys: Set<string>): ColDef<T>[] {
  return columns.filter((col) => {
    const key = colDefKey(col);
    if (!key) return true;
    return visibleKeys.has(key);
  });
}

export function mergeHiddenKeysForNewColumns(
  hiddenKeys: Set<string>,
  allKeys: string[],
  lockedKeys: string[],
): Set<string> {
  const lockedSet = new Set(lockedKeys);
  const next = new Set([...hiddenKeys].filter((key) => allKeys.includes(key)));
  for (const key of lockedSet) {
    next.delete(key);
  }
  return next;
}

export function isUserColumnVisibilitySource(source: string): boolean {
  return (
    source === 'uiColumnDragged' ||
    source === 'uiColumnMoved' ||
    source === 'columnMenu' ||
    source === 'contextMenu' ||
    source === 'toolPanelDragAndDrop' ||
    source === 'toolPanelUi'
  );
}

export function readHiddenColumnKeysFromGrid(
  api: GridApi,
  allKeys: string[],
  lockedKeys: string[],
): string[] {
  const lockedSet = new Set(lockedKeys);
  const visibleInGrid = new Set(
    (api.getColumns() ?? [])
      .filter((col) => col.isVisible())
      .map((col) => col.getColId()),
  );
  return allKeys.filter((key) => !lockedSet.has(key) && !visibleInGrid.has(key));
}

export function hiddenColumnKeySetsEqual(a: Set<string>, b: Set<string>): boolean {
  if (a.size !== b.size) return false;
  for (const key of a) {
    if (!b.has(key)) return false;
  }
  return true;
}
