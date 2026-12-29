import type { ColDef } from 'ag-grid-community';
import dayjs from 'dayjs';
import type { CrudFieldDef } from '../../types/requisicao';
import { formatDecimal } from '../../utils/formatNumber';
import { colDefKey } from './gridColumnVisibility';
import type { ColumnWidthMap } from './gridColumnState';

const GRID_COL_WIDTH_BASE = 130;

/** Largura fixa para permitir rolagem horizontal (flex estica colunas ao container). */
export function gridColumnWidth(flex = 1, minWidth = 120): number {
  return Math.max(minWidth, Math.round(flex * GRID_COL_WIDTH_BASE));
}

export function applySavedWidthsToColDefs<T>(columns: ColDef<T>[], savedWidths: ColumnWidthMap): ColDef<T>[] {
  return columns.map((col) => {
    const key = colDefKey(col);
    const savedWidth = key ? savedWidths[key] : undefined;
    if (!savedWidth) return col;

    return {
      ...col,
      colId: col.colId ?? key,
      width: savedWidth,
      flex: undefined,
    };
  });
}

export function crudFieldToColDef(field: CrudFieldDef): ColDef {
  const minWidth = 120;
  const colDef: ColDef = {
    colId: field.name,
    field: field.name,
    headerName: field.label,
    width: gridColumnWidth(field.gridWidth ?? 1, minWidth),
    minWidth,
  };

  if (field.type === 'date') {
    colDef.valueFormatter = (params) =>
      params.value ? dayjs(params.value).format('DD/MM/YYYY') : '';
  }

  if (field.type === 'number' || field.type === 'decimal') {
    colDef.type = 'rightAligned';
  }

  if (field.type === 'decimal') {
    colDef.valueFormatter = (params) => formatDecimal(params.value);
  }

  // Texto multilinha em uma única linha, para a altura da linha do grid não variar.
  if (field.type === 'textarea') {
    colDef.valueFormatter = (params) =>
      typeof params.value === 'string' ? params.value.replace(/\s+/g, ' ').trim() : '';
  }

  if (field.type === 'boolean') {
    colDef.valueFormatter = (params) => (params.value ? 'Sim' : 'Não');
  }

  if (field.type === 'select' && field.options) {
    const labels = new Map(field.options.map((option) => [String(option.value), option.label]));
    colDef.valueFormatter = (params) => {
      const value = params.value == null ? '' : String(params.value);
      return labels.get(value) ?? value;
    };
  }

  if (field.label.includes('\n')) {
    colDef.headerClass = 'grid-header-multiline';
  }

  return colDef;
}
