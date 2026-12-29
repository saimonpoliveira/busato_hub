import type { RecordMode, ScreenDefinition, ScreenRules } from '../../screen/types';
import {
  isPcAdReqRecordReadOnly,
  PCADREQ_EDIT_BLOCKED_MESSAGE,
  pcadreqStatusBlocksEdit,
} from './requisicaoStatus';

export const REQUISICAO_SCREEN_DEFINITION: ScreenDefinition = {
  main: {
    table: 'PCADREQ',
    endpoint: 'pcadreq',
    idFields: ['pcadreq_cod'],
    queryKey: ['pcadreq'],
  },
  deleteOrder: ['parcelas', 'itens'],
  children: [
    {
      childKey: 'itens',
      table: 'PITENREQ',
      endpoint: 'pitenreq',
      idFields: ['pcadreq_cod', 'seq'],
      parentLink: { childField: 'pcadreq_cod', mainField: 'pcadreq_cod' },
      queryKey: ['pitenreq'],
    },
    {
      childKey: 'parcelas',
      table: 'PIREQPAR',
      endpoint: 'pireqpar',
      idFields: ['pcadreq_cod', 'parcela'],
      parentLink: { childField: 'pcadreq_cod', mainField: 'pcadreq_cod' },
      queryKey: ['pireqpar'],
    },
  ],
};

export const REQUISICAO_AJUSTE_SCREEN_DEFINITION: ScreenDefinition = {
  ...REQUISICAO_SCREEN_DEFINITION,
  deleteOrder: ['adiantamentos', 'parcelas', 'itens'],
  children: [
    ...REQUISICAO_SCREEN_DEFINITION.children,
    {
      childKey: 'adiantamentos',
      table: 'BUSATO_PIREQPAR_ADIANT',
      endpoint: 'pireqpar-adiant',
      idFields: ['recnum'],
      parentLink: { childField: 'pcadreq_cod', mainField: 'pcadreq_cod' },
      queryKey: ['pireqpar-adiant'],
    },
  ],
};

function parcelaComValorVinculado(record: Record<string, unknown>): boolean {
  return (Number(record.valor_vinculado) || 0) > 0;
}

function mainReadonlyRule(mainRecord: Record<string, unknown> | null) {
  if (isPcAdReqRecordReadOnly(mainRecord)) {
    return {
      allowed: false as const,
      message: PCADREQ_EDIT_BLOCKED_MESSAGE,
    };
  }
  return true;
}

export const REQUISICAO_SCREEN_RULES: ScreenRules = {
  canDeleteMain: (record, mode: RecordMode) => {
    if (!record || mode === 'create') {
      return false;
    }
    return mainReadonlyRule(record);
  },
  canEditMain: (record, mode: RecordMode) => {
    if (mode === 'create') {
      return true;
    }
    return mainReadonlyRule(record);
  },
  canDeleteChild: (childKey, record, mainRecord) => {
    const mainBlock = mainReadonlyRule(mainRecord);
    if (mainBlock !== true) {
      return mainBlock;
    }
    if (childKey === 'parcelas' && parcelaComValorVinculado(record)) {
      return {
        allowed: false,
        message: 'Não é possível excluir parcela com valor vinculado.',
      };
    }
    return true;
  },
  canCreateChild: (_childKey, mainRecord) => {
    const mainBlock = mainReadonlyRule(mainRecord);
    if (mainBlock !== true) {
      return mainBlock;
    }
    if (!mainRecord?.pcadreq_cod) {
      return {
        allowed: false,
        message: 'Salve a requisição antes de incluir registros nos detalhes.',
      };
    }
    return true;
  },
  canEditChild: (childKey, record, mainRecord) => {
    const mainBlock = mainReadonlyRule(mainRecord);
    if (mainBlock !== true) {
      return mainBlock;
    }
    if (childKey === 'parcelas' && parcelaComValorVinculado(record)) {
      return {
        allowed: false,
        message: 'Não é possível alterar parcela com valor vinculado.',
      };
    }
    return true;
  },
};

// Exportado para testes e reuso.
export { pcadreqStatusBlocksEdit };
