import { Select } from 'antd';
import dayjs from 'dayjs';
import { useEffect, useMemo } from 'react';
import { useCrudList } from '../../api/crud';
import { formatDecimal } from '../../utils/formatNumber';
import type { PIReqPar } from '../../types/requisicao';

interface PIReqParParcelaSelectProps {
  pcadreqCod: string;
  value?: number | null;
  onChange?: (value: number) => void;
  disabled?: boolean;
  readOnly?: boolean;
  placeholder?: string;
  recommendSingle?: boolean;
}

function formatParcelaLabel(parcela: PIReqPar): string {
  const valor = parcela.valor != null ? formatDecimal(parcela.valor) : '—';
  const vencimento = parcela.dt_vencto ? dayjs(parcela.dt_vencto).format('DD/MM/YYYY') : '—';
  return `Parcela ${parcela.parcela} - Valor: ${valor} — Vencimento: ${vencimento}`;
}

export function PIReqParParcelaSelect({
  pcadreqCod,
  value,
  onChange,
  disabled,
  readOnly,
  placeholder = 'Selecione a parcela',
  recommendSingle = false,
}: PIReqParParcelaSelectProps) {
  const trimmedCod = pcadreqCod.trim();
  const { data, isLoading } = useCrudList<PIReqPar>(
    'pireqpar',
    1,
    200,
    trimmedCod ? { pcadreq_cod: trimmedCod } : undefined,
    Boolean(trimmedCod),
  );

  const options = useMemo(
    () =>
      (data?.items ?? []).map((parcela) => ({
        value: parcela.parcela,
        label: formatParcelaLabel(parcela),
      })),
    [data?.items],
  );

  const singleParcelaItem =
    data?.total === 1 && data.items.length === 1 ? data.items[0] : null;
  const singleParcela = singleParcelaItem?.parcela ?? null;
  const resolvedPlaceholder =
    recommendSingle && singleParcelaItem
      ? `${formatParcelaLabel(singleParcelaItem)} (única)`
      : trimmedCod
        ? placeholder
        : 'Posicione uma requisição';

  useEffect(() => {
    if (!recommendSingle || readOnly || disabled || isLoading || value != null || singleParcela == null) {
      return;
    }

    onChange?.(singleParcela);
  }, [disabled, isLoading, onChange, readOnly, recommendSingle, singleParcela, value]);

  return (
    <Select
      value={value ?? undefined}
      onChange={onChange}
      options={options}
      loading={isLoading}
      disabled={disabled || readOnly || !trimmedCod}
      placeholder={resolvedPlaceholder}
      showSearch
      optionFilterProp="label"
      style={{ width: '100%' }}
    />
  );
}
