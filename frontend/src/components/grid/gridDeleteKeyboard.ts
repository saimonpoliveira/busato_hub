import type { CellKeyDownEvent } from 'ag-grid-community';

export const GRID_CANNOT_DELETE_MESSAGE = 'Registro não pode ser excluído.';

export function isGridDeleteShortcut(event: KeyboardEvent): boolean {
  return event.ctrlKey && event.key === 'Delete';
}

export function isBlockingModalOpen(): boolean {
  return Boolean(document.querySelector('.ant-modal-root .ant-modal-wrap'));
}

export interface RecordDeleteShortcutOptions {
  canDelete?: () => boolean;
  onDelete: () => void;
  onCannotDelete?: () => void;
}

export function handleRecordDeleteShortcut(
  event: KeyboardEvent,
  options: RecordDeleteShortcutOptions,
): boolean {
  if (!isGridDeleteShortcut(event)) {
    return false;
  }

  event.preventDefault();
  event.stopPropagation();

  const canDelete = options.canDelete ?? (() => true);
  if (!canDelete()) {
    options.onCannotDelete?.();
    return true;
  }

  options.onDelete();
  return true;
}

export interface GridDeleteKeyDownOptions<T> {
  canDelete?: (row: T) => boolean;
  onDelete: (row: T) => void;
  onCannotDelete?: (row: T) => void;
}

export function handleGridDeleteKeyDown<T>(
  event: CellKeyDownEvent<T>,
  options: GridDeleteKeyDownOptions<T>,
): boolean {
  const keyboardEvent = event.event;
  if (!keyboardEvent || !(keyboardEvent instanceof KeyboardEvent)) {
    return false;
  }
  if (!isGridDeleteShortcut(keyboardEvent)) {
    return false;
  }

  keyboardEvent.preventDefault();
  keyboardEvent.stopPropagation();

  const row = event.node.data;
  if (!row) {
    return true;
  }

  const canDelete = options.canDelete ?? (() => true);
  if (!canDelete(row)) {
    options.onCannotDelete?.(row);
    return true;
  }

  if (event.api.getEditingCells().length > 0) {
    event.api.stopEditing();
  }

  options.onDelete(row);
  return true;
}
