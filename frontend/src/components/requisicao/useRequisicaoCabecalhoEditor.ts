import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import dayjs, { type Dayjs } from 'dayjs';
import { useCallback, useState } from 'react';
import { api } from '../../api/client';
import { getApiErrorMessage } from '../../api/errors';
import { useDbNavigatorOptional } from '../../screen';
import { DEFAULT_CANNOT_EDIT_MESSAGE } from '../../screen/screenRules';
import { GRID_CANNOT_DELETE_MESSAGE } from '../grid/gridDeleteKeyboard';
import { PCADREQ_EDIT_BLOCKED_MESSAGE } from './requisicaoStatus';
import type { PCadReq } from '../../types/requisicao';
import type { SPessoas } from '../../types/cadastro';

export type CabecalhoFormMode = 'view' | 'create' | 'edit';

export interface CabecalhoDraft {
  pcadreq_cod: string;
  spessoas_cod: string;
  nome_fantasia: string;
  razao_social: string;
  dt_emissao: Dayjs | null;
  total: number | null;
  status: string;
}

export function draftFromRecord(record: PCadReq | null): CabecalhoDraft {
  return {
    pcadreq_cod: record?.pcadreq_cod?.trim() ?? '',
    spessoas_cod: record?.spessoas_cod?.trim() ?? '',
    nome_fantasia: record?.nome_fantasia?.trim() ?? '',
    razao_social: record?.razao_social?.trim() ?? '',
    dt_emissao: record?.dt_emissao ? dayjs(record.dt_emissao) : null,
    total: record?.total ?? null,
    status: record?.status?.trim() ?? '',
  };
}

function buildPayload(draft: CabecalhoDraft) {
  return {
    spessoas_cod: draft.spessoas_cod.trim(),
    dt_emissao: draft.dt_emissao?.isValid() ? draft.dt_emissao.startOf('day').toISOString() : null,
    total: draft.total,
    status: draft.status.trim(),
  };
}

async function fetchPCadReq(cod: string): Promise<PCadReq> {
  const { data } = await api.get<PCadReq>(`/pcadreq/${encodeURIComponent(cod.trim())}`);
  return data;
}

async function fetchSPessoas(cod: string): Promise<SPessoas | null> {
  const trimmed = cod.trim();
  if (!trimmed) return null;
  try {
    const { data } = await api.get<SPessoas>(`/spessoas/${encodeURIComponent(trimmed)}`);
    return data;
  } catch {
    return null;
  }
}

interface UseRequisicaoCabecalhoEditorOptions {
  selected: PCadReq | null;
  onSelect: (record: PCadReq | null) => void;
  enabled: boolean;
}

export function useRequisicaoCabecalhoEditor({
  selected,
  onSelect,
  enabled,
}: UseRequisicaoCabecalhoEditorOptions) {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const navigator = useDbNavigatorOptional();
  const [formMode, setFormMode] = useState<CabecalhoFormMode>('view');
  const [draft, setDraft] = useState<CabecalhoDraft>(() => draftFromRecord(selected));
  const [saving, setSaving] = useState(false);

  const isEditing = enabled && formMode !== 'view';

  const syncMainContext = useCallback(
    (mode: CabecalhoFormMode, record: PCadReq | null = selected) => {
      navigator?.activateMain(mode, record as Record<string, unknown> | null);
    },
    [navigator, selected],
  );

  const startCreate = useCallback(() => {
    setDraft(draftFromRecord(null));
    setFormMode('create');
    syncMainContext('create', null);
  }, [syncMainContext]);

  const startEdit = useCallback(() => {
    if (!selected) return;

    const editCheck = navigator?.evaluateMainEdit('view');
    if (editCheck && !editCheck.allowed) {
      message.warning(editCheck.message);
      return;
    }

    setDraft(draftFromRecord(selected));
    setFormMode('edit');
    syncMainContext('edit', selected);
  }, [message, navigator, selected, syncMainContext]);

  const cancel = useCallback(() => {
    setFormMode('view');
    setDraft(draftFromRecord(selected));
    syncMainContext('view', selected);
  }, [selected, syncMainContext]);

  const updateDraft = useCallback((patch: Partial<CabecalhoDraft>) => {
    setDraft((prev) => ({ ...prev, ...patch }));
  }, []);

  const loadPessoa = useCallback(async (cod: string) => {
    const pessoa = await fetchSPessoas(cod);
    updateDraft({
      spessoas_cod: cod.trim(),
      nome_fantasia: pessoa?.nome_fantasia?.trim() ?? '',
    });
  }, [updateDraft]);

  const save = useCallback(async () => {
    const cod = draft.pcadreq_cod.trim();
    const spessoasCod = draft.spessoas_cod.trim();

    if (formMode === 'create' && !cod) {
      message.warning('Informe o código da requisição');
      return;
    }
    if (!spessoasCod) {
      message.warning('Informe o código da pessoa');
      return;
    }

    setSaving(true);
    try {
      const payload = buildPayload(draft);
      const targetCod = formMode === 'create' ? cod : selected!.pcadreq_cod;

      if (formMode === 'create') {
        await api.post('/pcadreq', { pcadreq_cod: cod, ...payload });
        message.success('Requisição criada');
      } else {
        await api.put(`/pcadreq/${encodeURIComponent(targetCod)}`, payload);
        message.success('Requisição atualizada');
      }

      await queryClient.invalidateQueries({ queryKey: ['pcadreq'] });
      const record = await fetchPCadReq(targetCod);
      setFormMode('view');
      setDraft(draftFromRecord(record));
      syncMainContext('view', record);
      onSelect(record);
    } catch (error: unknown) {
      const status = (error as { response?: { status?: number } })?.response?.status;
      if (status === 409) {
        message.warning(getApiErrorMessage(error, PCADREQ_EDIT_BLOCKED_MESSAGE));
        return;
      }
      message.error(formMode === 'create' ? 'Erro ao criar requisição' : 'Erro ao atualizar requisição');
    } finally {
      setSaving(false);
    }
  }, [draft, formMode, message, onSelect, queryClient, selected, syncMainContext]);

  const mainDeleteCheck = navigator?.evaluateMainDelete(formMode);
  const canDeleteRecord = enabled && (mainDeleteCheck?.allowed ?? false);
  const cannotDeleteMessage = mainDeleteCheck?.message ?? GRID_CANNOT_DELETE_MESSAGE;

  const mainEditCheck = navigator?.evaluateMainEdit(formMode);
  const canEditRecord = enabled && Boolean(selected) && (mainEditCheck?.allowed ?? true);
  const cannotEditMessage = mainEditCheck?.message ?? DEFAULT_CANNOT_EDIT_MESSAGE;

  const requestDelete = useCallback(() => {
    navigator?.requestDeleteMain({
      mode: formMode,
      onDeleted: () => {
        setFormMode('view');
        setDraft(draftFromRecord(null));
      },
    });
  }, [formMode, navigator]);

  return {
    formMode,
    draft,
    saving,
    isEditing,
    canDeleteRecord,
    cannotDeleteMessage,
    canEditRecord,
    cannotEditMessage,
    startCreate,
    startEdit,
    cancel,
    save,
    requestDelete,
    updateDraft,
    loadPessoa,
  };
}
