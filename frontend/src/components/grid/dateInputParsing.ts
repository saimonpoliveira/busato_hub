import dayjs, { type Dayjs } from 'dayjs';
import customParseFormat from 'dayjs/plugin/customParseFormat';

dayjs.extend(customParseFormat);

export const DATE_FORMAT = 'DD/MM/YYYY';
const DATE_COMMIT_FORMATS = [DATE_FORMAT, 'DDMMYYYY', 'DDMMYY', 'D/M/YYYY'] as const;

export function parseDateValue(value: unknown): Dayjs | null {
  if (value == null || value === '') {
    return null;
  }
  const parsed = dayjs(value as string);
  return parsed.isValid() ? parsed.startOf('day') : null;
}

function parsePartialWithCurrentYear(trimmed: string): Dayjs | null {
  const currentYear = dayjs().year();
  const normalized = trimmed.replace(/\/+$/, '');

  const slashMatch = normalized.match(/^(\d{1,2})\/(\d{1,2})$/);
  if (slashMatch) {
    const day = slashMatch[1].padStart(2, '0');
    const month = slashMatch[2].padStart(2, '0');
    const parsed = dayjs(`${day}/${month}/${currentYear}`, DATE_FORMAT, true);
    return parsed.isValid() ? parsed.startOf('day') : null;
  }

  const digitsOnly = normalized.replace(/\D/g, '');
  if (digitsOnly.length === normalized.length && digitsOnly.length === 4) {
    const parsed = dayjs(`${digitsOnly}${currentYear}`, 'DDMMYYYY', true);
    return parsed.isValid() ? parsed.startOf('day') : null;
  }

  return null;
}

export function parseTypedDate(value: string): Dayjs | null {
  const trimmed = value.trim();
  if (!trimmed) {
    return null;
  }

  const digitsOnly = trimmed.replace(/\D/g, '');
  if (digitsOnly.length === trimmed.length) {
    if (digitsOnly.length === 8) {
      const compact = dayjs(digitsOnly, 'DDMMYYYY', true);
      if (compact.isValid()) {
        return compact.startOf('day');
      }
    }
    if (digitsOnly.length === 6) {
      const compact = dayjs(digitsOnly, 'DDMMYY', true);
      if (compact.isValid()) {
        return compact.startOf('day');
      }
    }
    if (digitsOnly.length === 4) {
      return parsePartialWithCurrentYear(trimmed);
    }
    return null;
  }

  for (const format of DATE_COMMIT_FORMATS) {
    const parsed = dayjs(trimmed, format, true);
    if (parsed.isValid()) {
      return parsed.startOf('day');
    }
  }

  return parsePartialWithCurrentYear(trimmed);
}

export function formatTypedDate(value: string): string {
  const parsed = parseTypedDate(value);
  return parsed ? parsed.format(DATE_FORMAT) : value;
}

export function toDateIsoValue(date: Dayjs | null): string | null {
  return date?.isValid() ? date.startOf('day').toISOString() : null;
}
