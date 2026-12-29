import { api } from '../api/client';
import type { PaginatedResponse } from '../types/pagination';
import { evaluateDeleteRule } from './deleteRules';
import { resolveParentFilter } from './parentLink';
import type { DictionaryDefinition, ScreenDefinition, ScreenRules } from './types';

const LIST_PAGE_SIZE = 200;

async function listAllChildRows(
  child: DictionaryDefinition,
  mainRecord: Record<string, unknown>,
): Promise<Record<string, unknown>[]> {
  const filter = resolveParentFilter(child, mainRecord);
  if (!filter?.value) {
    return [];
  }

  const rows: Record<string, unknown>[] = [];
  let page = 1;

  while (true) {
    const { data } = await api.get<PaginatedResponse<Record<string, unknown>>>(`/${child.endpoint}`, {
      params: {
        page,
        page_size: LIST_PAGE_SIZE,
        [filter.field]: filter.value,
      },
    });

    rows.push(...(data.items ?? []));
    const total = data.total ?? 0;
    if (page * LIST_PAGE_SIZE >= total || (data.items?.length ?? 0) === 0) {
      break;
    }
    page += 1;
  }

  return rows;
}

function orderedChildren(definition: ScreenDefinition): DictionaryDefinition[] {
  if (!definition.deleteOrder?.length) {
    return definition.children;
  }

  const byKey = new Map(
    definition.children
      .filter((child) => child.childKey)
      .map((child) => [child.childKey!, child]),
  );

  const ordered: DictionaryDefinition[] = [];
  for (const key of definition.deleteOrder) {
    const child = byKey.get(key);
    if (child) {
      ordered.push(child);
      byKey.delete(key);
    }
  }

  for (const child of byKey.values()) {
    ordered.push(child);
  }

  return ordered;
}

export async function validateChildrenDeletable(
  definition: ScreenDefinition,
  mainRecord: Record<string, unknown>,
  rules?: ScreenRules,
): Promise<string | null> {
  const evaluateChild = (childKey: string, record: Record<string, unknown>) =>
    evaluateDeleteRule((rules?.canDeleteChild ?? (() => true))(childKey, record, mainRecord));

  for (const child of orderedChildren(definition)) {
    if (!child.childKey || !child.parentLink) {
      continue;
    }

    const rows = await listAllChildRows(child, mainRecord);
    for (const row of rows) {
      const check = evaluateChild(child.childKey, row);
      if (!check.allowed) {
        return check.message;
      }
    }
  }

  return null;
}
