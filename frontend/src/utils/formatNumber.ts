import type { InputNumberProps } from 'antd';

export function formatDecimal(value: unknown, fractionDigits = 2): string {
  if (value == null || value === '') return '';
  const num = Number(value);
  if (Number.isNaN(num)) return '';
  return num.toLocaleString('pt-BR', {
    minimumFractionDigits: fractionDigits,
    maximumFractionDigits: fractionDigits,
  });
}

export function parseDecimalDisplay(displayValue: string | undefined): number | string {
  if (!displayValue) return '';

  const cleaned = displayValue.trim().replace(/\./g, '').replace(',', '.');
  if (!cleaned || cleaned === '.') {
    return '';
  }

  if (cleaned.endsWith('.')) {
    const integerPart = cleaned.slice(0, -1);
    if (!integerPart) {
      return '';
    }
    const num = Number(integerPart);
    return Number.isNaN(num) ? '' : num;
  }

  const num = Number(cleaned);
  return Number.isNaN(num) ? '' : num;
}

function formatDecimalInput(
  value: string | number | undefined,
  info?: { userTyping: boolean; input: string },
): string {
  if (value == null || value === '') {
    return '';
  }

  if (info?.userTyping) {
    return info.input;
  }

  return formatDecimal(value);
}

export const decimalInputNumberProps: Pick<
  InputNumberProps,
  'precision' | 'decimalSeparator' | 'formatter' | 'parser' | 'style' | 'controls'
> = {
  style: { width: '100%' },
  precision: 2,
  decimalSeparator: ',',
  formatter: formatDecimalInput,
  parser: parseDecimalDisplay,
  controls: false,
};
