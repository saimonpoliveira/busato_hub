import type { CrudPageConfig } from '../../types/requisicao';

export const PIREQPAR_VALOR_VINCULADO_HEADER = 'Valor vinculado\n(Doc. Fiscal)';

export const pitenreqDetailConfig: CrudPageConfig = {
  title: 'Itens',
  endpoint: 'pitenreq',
  idFields: ['pcadreq_cod', 'seq'],
  fields: [
    { name: 'pcadreq_cod', label: 'Cód. Requisição', type: 'text', required: true, maxLength: 8 },
    { name: 'seq', label: 'Seq', type: 'number', required: true, gridWidth: 0.7 },
    { name: 'sproduto_cod', label: 'Produto', type: 'text', lookup: 'sproduto', required: true, maxLength: 25, gridWidth: 1 },
    { name: 'sproduto_descricao', label: 'Descrição', type: 'text', gridWidth: 2, gridOnly: true },
    { name: 'qtde', label: 'Quantidade', type: 'decimal', gridWidth: 1 },
    { name: 'total', label: 'Total', type: 'decimal', gridWidth: 1 },
  ],
};

export const pireqparDetailConfig: CrudPageConfig = {
  title: 'Parcelas',
  endpoint: 'pireqpar',
  idFields: ['pcadreq_cod', 'parcela'],
  fields: [
    { name: 'pcadreq_cod', label: 'Cód. Requisição', type: 'text', required: true, maxLength: 8 },
    { name: 'parcela', label: 'Parcela', type: 'number', required: true, gridWidth: 0.8 },
    { name: 'dt_vencto', label: 'Vencimento', type: 'date', gridWidth: 1 },
    { name: 'valor', label: 'Valor Doc.', type: 'decimal', gridWidth: 1 },
    { name: 'valor_vinculado', label: PIREQPAR_VALOR_VINCULADO_HEADER, type: 'decimal', gridWidth: 1, gridOnly: true },
    { name: 'documento', label: 'Documento', type: 'text', maxLength: 20, gridWidth: 1 },
  ],
};

export const pireqparAdiantDetailConfig: CrudPageConfig = {
  title: 'Adiantamentos x Parcelas',
  endpoint: 'pireqpar-adiant',
  idFields: ['recnum'],
  formModalWidth: 820,
  fields: [
    { name: 'pcadreq_cod', label: 'Cód. Requisição', type: 'text', required: true, maxLength: 8 },
    { name: 'parcela', label: 'Parcela', type: 'number', required: true, lookup: 'pireqpar_parcela', gridWidth: 0.8 },
    { name: 'adiant_pes_codigo', label: 'Pessoa', type: 'text', lookup: 'spessoas_adiantamento', maxLength: 8, gridWidth: 1 },
    { name: 'adiant_pes_nome_fantasia', label: 'Nome fantasia', type: 'text', gridWidth: 1.5, gridOnly: true },
    { name: 'adiant_dpr_docum', label: 'Adiantamento', type: 'text', lookup: 'fpagrec_adiantamento', maxLength: 20, gridWidth: 1.2 },
    { name: 'adiant_valor_vinculado', label: 'Valor vinculado', type: 'decimal', required: true, gridWidth: 1 },
    { name: 'adiant_desconto_vinculado', label: 'Desconto vinculado', type: 'decimal', gridWidth: 1 },
  ],
};
