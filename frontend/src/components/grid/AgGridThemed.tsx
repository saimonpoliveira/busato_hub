import { AgGridReact, type AgGridReactProps } from 'ag-grid-react';
import { useTheme } from '../../theme/ThemeProvider';
import { AG_GRID_LOCALE_PT } from './agGridLocalePt';

const NO_ROWS_MESSAGE = 'Sem registros para exibir';

export function AgGridThemed<TData = unknown>({
  localeText,
  overlayNoRowsTemplate,
  ...props
}: AgGridReactProps<TData>) {
  const { agGridTheme } = useTheme();
  return (
    <AgGridReact<TData>
      {...props}
      alwaysShowHorizontalScroll
      localeText={{ ...AG_GRID_LOCALE_PT, noRowsToShow: NO_ROWS_MESSAGE, ...localeText }}
      overlayNoRowsTemplate={overlayNoRowsTemplate ?? NO_ROWS_MESSAGE}
      theme={agGridTheme}
    />
  );
}
