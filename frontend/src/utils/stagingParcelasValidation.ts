import type { StagingPIReqPar } from '../api/staging';
import { formatDecimal } from './formatNumber';

function roundMoney(value: number): number {
  return Math.round(value * 100) / 100;
}

function amountsEqual(a: number, b: number): boolean {
  return roundMoney(a) === roundMoney(b);
}

export interface StagingApplyValidationResult {
  ok: boolean;
  messages: string[];
}

export function parcelaValorAsNumber(valor: StagingPIReqPar['valor']): number {
  if (valor == null) {
    return 0;
  }
  if (typeof valor === 'number' && Number.isFinite(valor)) {
    return valor;
  }
  const parsed = Number(String(valor).replace(',', '.'));
  return Number.isFinite(parsed) ? parsed : 0;
}

export function sumParcelasValor(items: StagingPIReqPar[]): number {
  return roundMoney(items.reduce((acc, row) => acc + parcelaValorAsNumber(row.valor), 0));
}

export function parcelasTotalDiffersFromRequisicao(
  parcelasTotal: number,
  requisicaoTotal: number | null | undefined,
): boolean {
  if (requisicaoTotal == null) {
    return false;
  }
  return !amountsEqual(parcelasTotal, requisicaoTotal);
}

export function getValorADistribuir(
  parcelasTotal: number,
  requisicaoTotal: number | null | undefined,
): number | null {
  if (requisicaoTotal == null) {
    return null;
  }
  return roundMoney(requisicaoTotal - parcelasTotal);
}

export function validateStagingBeforeApply(
  items: StagingPIReqPar[],
  requisicaoTotal: number | null | undefined,
): StagingApplyValidationResult {
  const messages: string[] = [];

  if (items.length === 0) {
    messages.push('Informe ao menos uma parcela.');
  }

  for (const row of items) {
    if (!row.dt_vencto) {
      messages.push(`Parcela ${row.parcela}: informe o vencimento.`);
    }
    if (row.valor == null) {
      messages.push(`Parcela ${row.parcela}: informe o valor do documento.`);
    }
    if (!String(row.documento ?? '').trim()) {
      messages.push(`Parcela ${row.parcela}: informe o documento.`);
    }
    const vinculado = row.valor_vinculado ?? 0;
    if (row.valor != null && row.valor < vinculado) {
      messages.push(
        `Parcela ${row.parcela}: Valor Doc. (${formatDecimal(row.valor)}) não pode ser menor que o Valor vinculado (${formatDecimal(vinculado)}).`,
      );
    }
  }

  if (requisicaoTotal == null) {
    messages.push('Total da requisição não disponível para validação.');
  } else if (items.length > 0 && items.every((row) => row.valor != null)) {
    const sum = sumParcelasValor(items);
    if (!amountsEqual(sum, requisicaoTotal)) {
      messages.push(
        `A soma dos valores das parcelas (${formatDecimal(sum)}) deve ser igual ao total da requisição (${formatDecimal(requisicaoTotal)}).`,
      );
    }
  }

  return { ok: messages.length === 0, messages };
}
