import type { SuppressKeyboardEventParams } from 'ag-grid-community';

export interface GridVerticalNavigationOptions<T> {
  onArrowDownLastRow?: (row: T) => void;
}

export function suppressArrowVerticalNavigation<T>(
  params: SuppressKeyboardEventParams<T>,
  options?: GridVerticalNavigationOptions<T>,
): boolean {
  if (!params.editing) {
    return false;
  }

  const key = params.event.key;
  if (key !== 'ArrowUp' && key !== 'ArrowDown') {
    return false;
  }

  const rowIndex = params.node.rowIndex ?? -1;
  const rowCount = params.api.getDisplayedRowCount();
  const colKey = params.column.getColId();
  const rowData = params.node.data;

  if (key === 'ArrowDown' && rowIndex === rowCount - 1 && options?.onArrowDownLastRow && rowData) {
    params.event.preventDefault();
    params.api.stopEditing();
    queueMicrotask(() => options.onArrowDownLastRow?.(rowData));
    return true;
  }

  const nextRow = key === 'ArrowDown' ? rowIndex + 1 : rowIndex - 1;
  if (nextRow < 0 || nextRow >= rowCount) {
    params.event.preventDefault();
    params.api.stopEditing();
    return true;
  }

  params.event.preventDefault();
  params.api.stopEditing();
  queueMicrotask(() => {
    params.api.setFocusedCell(nextRow, colKey);
    params.api.startEditingCell({ rowIndex: nextRow, colKey });
  });

  return true;
}
