import { useQuery } from '@tanstack/react-query';
import { api } from './client';

export interface SilangitItem {
  obj_key: string;
  ordination: number;
  item_save: string;
  label: string;
  id_and_label: string;
}

export const SILANGIT_OBJ = {
  PCADREQ_STATUS: 'PCADREQ.STATUS',
} as const;

export async function listSilangitItems(objKey: string): Promise<SilangitItem[]> {
  const { data } = await api.get<{ items: SilangitItem[] }>('/silangit', {
    params: { obj: objKey },
  });
  return data.items;
}

export function useSilangitItems(objKey: string) {
  return useQuery({
    queryKey: ['silangit', objKey],
    queryFn: () => listSilangitItems(objKey),
    enabled: Boolean(objKey),
    staleTime: 5 * 60_000,
  });
}

export function formatSilangitValue(items: SilangitItem[] | undefined, itemSave: string | null | undefined): string {
  if (!itemSave) {
    return '';
  }
  const match = items?.find((item) => item.item_save === itemSave);
  return match?.id_and_label ?? itemSave;
}
