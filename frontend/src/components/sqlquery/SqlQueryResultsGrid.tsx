import type { ColDef, ValueGetterParams } from 'ag-grid-community';
import { useMemo } from 'react';
import { AgGridThemed } from '../grid/AgGridThemed';

interface SqlQueryResultsGridProps {
  columns: string[];
  rows: unknown[][];
}

const NULL_TEXT = '(nulo)';

export function SqlQueryResultsGrid({ columns, rows }: SqlQueryResultsGridProps) {
  // Colunas de consulta ad hoc não têm nome garantido nem único, então cada coluna é lida
  // pela posição na linha.
  const columnDefs = useMemo<ColDef<unknown[]>[]>(
    () =>
      columns.map((name, index) => ({
        colId: `c${index}`,
        headerName: name,
        valueGetter: (params: ValueGetterParams<unknown[]>) => params.data?.[index] ?? null,
        valueFormatter: (params) => (params.value == null ? NULL_TEXT : String(params.value)),
        minWidth: 120,
        flex: 1,
      })),
    [columns],
  );

  return (
    <div className="ag-grid-container" style={{ flex: 1, minHeight: 0, width: '100%' }}>
      <AgGridThemed<unknown[]>
        rowData={rows}
        columnDefs={columnDefs}
        defaultColDef={{ sortable: true, filter: true, resizable: true }}
        pagination
        paginationPageSize={50}
        paginationPageSizeSelector={[25, 50, 100, 500]}
        animateRows={false}
      />
    </div>
  );
}
