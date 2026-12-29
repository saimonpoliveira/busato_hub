/** Status em que o cabeçalho não pode ser editado (ITEM_SAVE em SILANGIT PCADREQ.STATUS). */
export const PCADREQ_READONLY_STATUS = new Set(['F', 'C', 'E']);

export const PCADREQ_EDIT_BLOCKED_MESSAGE = 'Requisição não pode ser alterada nesta situação.';

export function pcadreqStatusBlocksEdit(status: string | null | undefined): boolean {
  const code = status?.trim().toUpperCase();
  return code ? PCADREQ_READONLY_STATUS.has(code) : false;
}

export function isPcAdReqRecordReadOnly(record: Record<string, unknown> | null): boolean {
  if (!record) {
    return false;
  }
  return pcadreqStatusBlocksEdit(String(record.status ?? ''));
}
