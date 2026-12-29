import type { ColDef } from 'ag-grid-community';
import { useMemo } from 'react';
import type { SProduto } from '../../types/cadastro';
import { gridColumnWidth } from '../grid/gridColumnUtils';
import { CodeLookup } from './CodeLookup';

const columnDefs: ColDef<SProduto>[] = [
  { field: 'sproduto_cod', headerName: 'Cód. Produto', width: gridColumnWidth(1, 140), minWidth: 140 },
  { field: 'descricao', headerName: 'Descrição', width: gridColumnWidth(1.6, 200), minWidth: 200 },
];

interface SProdutoLookupProps {
  value?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
}

export function SProdutoLookup({ value, onChange, disabled }: SProdutoLookupProps) {
  const getCode = useMemo(() => (record: SProduto) => record.sproduto_cod, []);

  return (
    <CodeLookup<SProduto>
      value={value}
      onChange={onChange}
      disabled={disabled}
      endpoint="sproduto"
      getCode={getCode}
      maxLength={25}
      upperCase
      inputPlaceholder="Cód. produto"
      modalTitle="Pesquisar Produto"
      searchPlaceholder="Código ou descrição"
      columnDefs={columnDefs}
      notFoundMessage="Produto não encontrado"
      emptyCodeMessage="Informe o código do produto"
    />
  );
}
