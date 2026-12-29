import type { ColDef } from 'ag-grid-community';
import { useMemo } from 'react';
import type { SPessoas } from '../../types/cadastro';
import { gridColumnWidth } from '../grid/gridColumnUtils';
import { CodeLookup } from './CodeLookup';

const columnDefs: ColDef<SPessoas>[] = [
  { field: 'spessoas_cod', headerName: 'Cód. Pessoa', width: gridColumnWidth(0.8, 100), minWidth: 100 },
  { field: 'nome_fantasia', headerName: 'Nome Fantasia', width: gridColumnWidth(1.6, 200), minWidth: 200 },
];

interface SPessoasLookupProps {
  value?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
  readOnly?: boolean;
  placeholder?: string;
  comAdiantamento?: boolean;
}

export function SPessoasLookup({
  value,
  onChange,
  disabled,
  readOnly,
  placeholder,
  comAdiantamento = false,
}: SPessoasLookupProps) {
  const getCode = useMemo(() => (record: SPessoas) => record.spessoas_cod, []);
  const listParams = useMemo(
    () => (comAdiantamento ? { com_adiantamento: '1' } : undefined),
    [comAdiantamento],
  );
  const resolveGetUrl = useMemo(
    () =>
      comAdiantamento
        ? (cod: string) => `/spessoas/${encodeURIComponent(cod)}?com_adiantamento=1`
        : undefined,
    [comAdiantamento],
  );

  return (
    <CodeLookup<SPessoas>
      value={value}
      onChange={onChange}
      disabled={disabled}
      readOnly={readOnly}
      endpoint="spessoas"
      listParams={listParams}
      resolveGetUrl={resolveGetUrl}
      getCode={getCode}
      maxLength={8}
      upperCase
      inputPlaceholder={placeholder ?? 'Cód. pessoa'}
      modalTitle={comAdiantamento ? 'Pesquisar Pessoa com Adiantamento' : 'Pesquisar Pessoa'}
      searchPlaceholder="Código ou nome fantasia"
      columnDefs={columnDefs}
      notFoundMessage={
        comAdiantamento
          ? 'Pessoa não encontrada ou sem adiantamento ativo'
          : 'Pessoa não encontrada'
      }
      emptyCodeMessage="Informe o código da pessoa"
    />
  );
}
