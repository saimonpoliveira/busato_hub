import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from './client';

export interface StagingPIReqPar {
  recnum: number;
  pcadreq_cod: string;
  parcela: number;
  dt_vencto?: string | null;
  valor?: number | null;
  valor_vinculado?: number | null;
  documento: string;
}

export interface StagingPIReqParListResponse {
  items: StagingPIReqPar[];
  total: number;
}

export interface StagingPIReqParUpdatePayload {
  dt_vencto?: string | null;
  valor?: number | null;
  valor_vinculado?: number | null;
  documento?: string | null;
}

const endpoint = '/staging/pireqpar';

export const stagingPIReqParQueryKey = (pcadreqCod: string) => [endpoint, pcadreqCod] as const;

export async function loadStagingPIReqPar(pcadreqCod: string): Promise<void> {
  await api.post(`${endpoint}/load`, { pcadreq_cod: pcadreqCod });
}

export async function listStagingPIReqPar(pcadreqCod: string): Promise<StagingPIReqParListResponse> {
  const { data } = await api.get<StagingPIReqParListResponse>(endpoint, {
    params: { pcadreq_cod: pcadreqCod },
  });
  return data;
}

export async function updateStagingPIReqPar(
  recnum: number,
  payload: StagingPIReqParUpdatePayload,
): Promise<void> {
  await api.put(`${endpoint}/${recnum}`, payload);
}

export async function createStagingPIReqPar(pcadreqCod: string): Promise<StagingPIReqPar> {
  const { data } = await api.post<StagingPIReqPar>(endpoint, { pcadreq_cod: pcadreqCod });
  return data;
}

export async function deleteStagingPIReqPar(recnum: number): Promise<void> {
  await api.delete(`${endpoint}/${recnum}`);
}

export interface StagingPIReqParApplyResponse {
  updated: number;
  inserted: number;
  deleted: number;
  message: string;
}

export async function applyStagingPIReqPar(pcadreqCod: string): Promise<StagingPIReqParApplyResponse> {
  const { data } = await api.post<StagingPIReqParApplyResponse>(`${endpoint}/apply`, {
    pcadreq_cod: pcadreqCod,
  });
  return data;
}

export async function syncStagingPIReqParRows(
  rows: StagingPIReqPar[],
): Promise<void> {
  await Promise.all(
    rows.map((row) =>
      updateStagingPIReqPar(row.recnum, {
        dt_vencto: row.dt_vencto ?? null,
        valor: row.valor ?? null,
        valor_vinculado: row.valor_vinculado ?? null,
        documento: row.documento ?? '',
      }),
    ),
  );
}

export function useStagingPIReqParList(pcadreqCod: string) {
  return useQuery({
    queryKey: stagingPIReqParQueryKey(pcadreqCod),
    queryFn: () => listStagingPIReqPar(pcadreqCod),
    enabled: Boolean(pcadreqCod),
    refetchOnMount: 'always',
  });
}

export function useCreateStagingPIReqPar(pcadreqCod: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => createStagingPIReqPar(pcadreqCod),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [endpoint, pcadreqCod] });
    },
  });
}

export function useUpdateStagingPIReqPar(pcadreqCod: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ recnum, payload }: { recnum: number; payload: StagingPIReqParUpdatePayload }) =>
      updateStagingPIReqPar(recnum, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [endpoint, pcadreqCod] });
    },
  });
}

export function useDeleteStagingPIReqPar(pcadreqCod: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (recnum: number) => deleteStagingPIReqPar(recnum),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [endpoint, pcadreqCod] });
    },
  });
}

export function useApplyStagingPIReqPar(pcadreqCod: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => applyStagingPIReqPar(pcadreqCod),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [endpoint, pcadreqCod] });
      queryClient.invalidateQueries({ queryKey: ['pireqpar'] });
      queryClient.invalidateQueries({ queryKey: ['pireqpar', 'sum-valor-vinculado', pcadreqCod] });
    },
  });
}
