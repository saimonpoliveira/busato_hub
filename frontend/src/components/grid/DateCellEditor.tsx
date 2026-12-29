import type { ColDef, CellKeyDownEvent } from 'ag-grid-community';
import type { CustomCellEditorProps } from 'ag-grid-react';
import type { Dayjs } from 'dayjs';
import { useCallback } from 'react';
import {
  parseDateValue,
  parseTypedDate,
  toDateIsoValue,
} from './dateInputParsing';
import { FlexibleDatePicker } from './FlexibleDatePicker';

function isDateCellEditor(colDef: ColDef): boolean {
  return colDef.cellEditor === DateCellEditor;
}

export function handleDateEditorCellKeyDown(event: CellKeyDownEvent): boolean {
  if (!isDateCellEditor(event.colDef)) {
    return false;
  }

  const keyboardEvent = event.event;
  if (!keyboardEvent || !(keyboardEvent instanceof KeyboardEvent)) {
    return false;
  }
  if (keyboardEvent.key !== 'F4') {
    return false;
  }

  keyboardEvent.preventDefault();

  const colId = event.column?.getColId();
  if (event.rowIndex == null || !colId) {
    return true;
  }

  const isEditingThisCell = event.api
    .getEditingCells()
    .some((cell) => cell.rowIndex === event.rowIndex && cell.column.getColId() === colId);

  if (!isEditingThisCell) {
    event.api.startEditingCell({ rowIndex: event.rowIndex, colKey: colId });
  }

  return true;
}

export function DateCellEditor(props: CustomCellEditorProps) {
  const { value, onValueChange, stopEditing, eventKey, api, node, column, colDef, data } = props;
  const colKey = column.getColId();

  const finishEditing = useCallback(() => {
    queueMicrotask(() => {
      stopEditing();
    });
  }, [stopEditing]);

  const handleValueChange = useCallback(
    (next: Dayjs | null) => {
      onValueChange(toDateIsoValue(next));
    },
    [onValueChange],
  );

  const navigateRow = useCallback(
    (direction: 'up' | 'down', keyboardEvent: React.KeyboardEvent<HTMLElement>) => {
      const input = keyboardEvent.target as HTMLInputElement | null;
      const rawValue = input?.value ?? '';

      keyboardEvent.preventDefault();
      keyboardEvent.stopPropagation();

      onValueChange(toDateIsoValue(parseTypedDate(rawValue)));
      stopEditing();

      const currentIndex = node.rowIndex ?? -1;
      const rowCount = api.getDisplayedRowCount();
      const isLastRow = currentIndex === rowCount - 1;

      if (direction === 'down' && isLastRow) {
        const params = colDef.cellEditorParams as { onArrowDownLastRow?: (row: unknown) => void } | undefined;
        queueMicrotask(() => params?.onArrowDownLastRow?.(data));
        return;
      }

      const nextIndex = direction === 'down' ? currentIndex + 1 : currentIndex - 1;
      if (nextIndex < 0 || nextIndex >= rowCount) {
        queueMicrotask(() => {
          if (nextIndex >= 0 && nextIndex < rowCount) {
            api.setFocusedCell(nextIndex, colKey);
          }
        });
        return;
      }

      queueMicrotask(() => {
        api.setFocusedCell(nextIndex, colKey);
        api.startEditingCell({ rowIndex: nextIndex, colKey });
      });
    },
    [api, colDef.cellEditorParams, colKey, data, node.rowIndex, onValueChange, stopEditing],
  );

  const handleKeyDown = useCallback(
    (keyboardEvent: React.KeyboardEvent<HTMLElement>) => {
      if (keyboardEvent.key === 'ArrowDown') {
        navigateRow('down', keyboardEvent);
        return;
      }

      if (keyboardEvent.key === 'ArrowUp') {
        navigateRow('up', keyboardEvent);
      }
    },
    [navigateRow],
  );

  return (
    <FlexibleDatePicker
      value={parseDateValue(value)}
      onChange={handleValueChange}
      onAfterCommit={finishEditing}
      onBlurWithoutCommit={finishEditing}
      onKeyDown={handleKeyDown}
      initialOpen={eventKey === 'F4'}
      autoFocus
      allowClear
      style={{ width: '100%', minWidth: 140 }}
      popupClassName="ag-custom-component-popup"
      getPopupContainer={() => document.body}
    />
  );
}
