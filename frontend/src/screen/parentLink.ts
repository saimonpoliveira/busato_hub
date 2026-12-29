import type { DictionaryDefinition, ParentFilter } from './types';

export function resolveParentFilter(
  child: DictionaryDefinition,
  mainRecord: Record<string, unknown> | null,
): ParentFilter | undefined {
  const link = child.parentLink;
  if (!link) {
    return undefined;
  }

  const raw = mainRecord?.[link.mainField];
  const value = raw === null || raw === undefined ? '' : String(raw).trim();

  return {
    field: link.childField,
    value,
  };
}

export function resolveParentFilterValue(
  child: DictionaryDefinition,
  mainRecord: Record<string, unknown> | null,
): string {
  return resolveParentFilter(child, mainRecord)?.value ?? '';
}
