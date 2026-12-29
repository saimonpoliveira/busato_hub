import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { ColDef } from 'ag-grid-community';
import { Form } from 'antd';
import dayjs from 'dayjs';
import { useCallback, useMemo } from 'react';
import { api } from '../../api/client';
import type { FPagRecAdiantamento } from '../../types/cadastro';
import { formatDecimal } from '../../utils/formatNumber';
import { gridColumnWidth } from '../grid/gridColumnUtils';
import { CodeDescriptionField } from './CodeDescriptionField';
import { CodeLookup } from './CodeLookup';

const columnDefs: ColDef<FPagRecAdiantamento>[] = [
  { field: 'dpr_docum', headerName: 'Documento', width: gridColumnWidth(1.1, 140), minWidth: 140 },
  {
    field: 'dt_emissao',
    headerName: 'Emissão',
    width: gridColumnWidth(0.9, 110),
    minWidth: 110,
    valueFormatter: (params) => (params.value ? dayjs(params.value).format('DD/MM/YYYY') : ''),
  },
  {
    field: 'dt_pagto',
    headerName: 'Pagamento',
    width: gridColumnWidth(0.9, 110),
    minWidth: 110,
    valueFormatter: (params) => (params.value ? dayjs(params.value).format('DD/MM/YYYY') : ''),
  },
  { field: 'historico', headerName: 'Histórico', width: gridColumnWidth(1.6, 200), minWidth: 160 },
  {
    field: 'valor',
    headerName: 'Valor',
    width: gridColumnWidth(0.9, 110),
    minWidth: 110,
    type: 'rightAligned',
    valueFormatter: (params) => formatDecimal(params.value),
  },
  {
    field: 'vlr_pagto',
    headerName: 'Valor pago',
    width: gridColumnWidth(0.9, 110),
    minWidth: 110,
    type: 'rightAligned',
    valueFormatter: (params) => formatDecimal(params.value),
  },
  {
    field: 'desconto_total',
    headerName: 'Desconto total',
    width: gridColumnWidth(0.9, 110),
    minWidth: 110,
    type: 'rightAligned',
    valueFormatter: (params) => formatDecimal(params.value),
  },
];

interface FPagRecAdiantamentoLookupProps {
  pessoaCod?: string;
  value?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
  readOnly?: boolean;
  placeholder?: string;
}

function adiantamentoQueryKey(pessoaCod: string, docum: string) {
  return ['fpagrec', 'adiantamento', pessoaCod, docum] as const;
}

function formatAdiantamentoSummary(adiantamento?: FPagRecAdiantamento | null): string {
  if (!adiantamento) {
    return '';
  }

  const valor = adiantamento.vlr_pagto != null ? formatDecimal(adiantamento.vlr_pagto) : '';
  const desconto = formatDecimal(adiantamento.desconto_total ?? 0);
  return `Valor: ${valor} — Desconto: ${desconto}`;
}

async function fetchAdiantamento(pessoaCod: string, docum: string): Promise<FPagRecAdiantamento> {
  const { data } = await api.get<FPagRecAdiantamento>('/fpagrec/adiantamentos/item', {
    params: { pes_codigo: pessoaCod, dpr_docum: docum },
  });
  return data;
}

export function FPagRecAdiantamentoLookup({
  pessoaCod: pessoaCodProp,
  value,
  onChange,
  disabled,
  readOnly,
  placeholder,
}: FPagRecAdiantamentoLookupProps) {
  const form = Form.useFormInstance();
  const watchedPessoa = Form.useWatch('adiant_pes_codigo', form);
  const trimmedPessoa = String(pessoaCodProp ?? watchedPessoa ?? '').trim();
  const trimmedDocum = (value ?? '').trim();
  const queryClient = useQueryClient();

  const canFetch = Boolean(trimmedPessoa && trimmedDocum);
  const { data: adiantamento, isPending, isFetching } = useQuery({
    queryKey: adiantamentoQueryKey(trimmedPessoa, trimmedDocum),
    queryFn: () => fetchAdiantamento(trimmedPessoa, trimmedDocum),
    enabled: canFetch,
    staleTime: 60_000,
    retry: false,
  });
  const loadingAdiantamento = canFetch && (isPending || isFetching);

  const getCode = useMemo(() => (record: FPagRecAdiantamento) => record.dpr_docum?.trim() ?? '', []);
  const resolveGetUrl = useMemo(
    () => (docum: string) =>
      trimmedPessoa
        ? `/fpagrec/adiantamentos/item?pes_codigo=${encodeURIComponent(trimmedPessoa)}&dpr_docum=${encodeURIComponent(docum.trim())}`
        : null,
    [trimmedPessoa],
  );

  const cacheAdiantamento = useCallback(
    (record: FPagRecAdiantamento) => {
      const docum = record.dpr_docum?.trim() ?? '';
      const pessoa = record.pes_codigo?.trim() || trimmedPessoa;
      if (!pessoa || !docum) {
        return;
      }
      queryClient.setQueryData(adiantamentoQueryKey(pessoa, docum), record);
    },
    [queryClient, trimmedPessoa],
  );

  const handleRecordResolved = useCallback(
    (record: FPagRecAdiantamento) => {
      cacheAdiantamento(record);
    },
    [cacheAdiantamento],
  );

  const adiantamentoSummary = loadingAdiantamento ? '' : formatAdiantamentoSummary(adiantamento);

  return (
    <CodeDescriptionField
      codeMaxWidth={220}
      description={adiantamentoSummary}
      descriptionPlaceholder={loadingAdiantamento ? 'Carregando…' : 'Valor: — Desconto: —'}
      codeEditor={(
        <CodeLookup<FPagRecAdiantamento>
          value={value}
          onChange={onChange}
          disabled={disabled || !trimmedPessoa}
          readOnly={readOnly}
          endpoint="fpagrec/adiantamentos"
          listParams={{ pes_codigo: trimmedPessoa || undefined }}
          resolveGetUrl={resolveGetUrl}
          getCode={getCode}
          maxLength={20}
          upperCase
          onRecordResolved={handleRecordResolved}
          modalWidth={1100}
          inputPlaceholder={trimmedPessoa ? (placeholder ?? 'Documento') : 'Informe a pessoa'}
          modalTitle="Pesquisar Adiantamento"
          searchPlaceholder="Documento ou histórico"
          columnDefs={columnDefs}
          notFoundMessage="Adiantamento não encontrado para a pessoa informada"
          emptyCodeMessage="Informe o documento do adiantamento"
          missingDependencyMessage="Informe a pessoa antes do adiantamento"
        />
      )}
    />
  );
}
