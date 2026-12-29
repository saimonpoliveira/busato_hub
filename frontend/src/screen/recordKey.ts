export function buildRecordKey(record: Record<string, unknown>, idFields: string[]): string {
  return idFields.map((field) => String(record[field] ?? '').trim()).join('|');
}

export function buildItemUrl(endpoint: string, record: Record<string, unknown>, idFields: string[]): string {
  const parts = idFields.map((field) => encodeURIComponent(String(record[field])));
  return `/${endpoint}/${parts.join('/')}`;
}

export function getMainRecordKey(
  record: Record<string, unknown> | null,
  idFields: string[],
): string | null {
  if (!record) {
    return null;
  }

  const hasAllKeys = idFields.every((field) => {
    const value = record[field];
    return value !== null && value !== undefined && String(value).trim() !== '';
  });

  if (!hasAllKeys) {
    return null;
  }

  return buildRecordKey(record, idFields);
}
