export interface PCadReq {
  pcadreq_cod: string;
  spessoas_cod: string;
  nome_fantasia?: string;
  razao_social?: string;
  dt_emissao?: string | null;
  total?: number | null;
  parcelas?: number | null;
  moeda?: string;
  vlr_indice?: number | null;
  status: string;
}

export interface PItenReq {
  pcadreq_cod: string;
  seq: number;
  sproduto_cod: string;
  sproduto_descricao?: string;
  qtde?: number | null;
  total?: number | null;
}

export interface PIReqPar {
  pcadreq_cod: string;
  parcela: number;
  dt_vencto?: string | null;
  valor?: number | null;
  valor_vinculado?: number | null;
  documento: string;
}

export interface PIReqParAdiant {
  recnum: number;
  pcadreq_cod: string;
  parcela: number;
  adiant_pes_codigo: string;
  adiant_pes_nome_fantasia?: string;
  adiant_dpr_docum: string;
  adiant_valor_vinculado: number;
  adiant_desconto_vinculado?: number | null;
}

export type CrudFieldType = 'text' | 'textarea' | 'password' | 'file' | 'select' | 'boolean' | 'number' | 'decimal' | 'date';

export type CrudLookupType = 'spessoas' | 'spessoas_adiantamento' | 'sproduto' | 'pireqpar_parcela' | 'fpagrec_adiantamento';

/** Cadastros do Hub que podem alimentar uma lista de seleção por referência. */
export type CrudReferenceSource = 'datasources' | 'scripts' | 'dataviews' | 'cards';

export interface CrudFieldOption {
  value: string | number;
  label: string;
  /** Tipo do registro de origem, usado para filtrar listas por referência. */
  sourceType?: string;
}

export interface CrudFieldDef {
  name: string;
  label: string;
  type: CrudFieldType;
  required?: boolean;
  maxLength?: number;
  gridWidth?: number;
  gridOnly?: boolean;
  /** Campo só do formulário, oculto na grade. */
  formOnly?: boolean;
  lookup?: CrudLookupType;
  /** Linhas visíveis do editor multilinha (type: 'textarea'). */
  rows?: number;
  /** Fonte monoespaçada no editor multilinha (type: 'textarea'). */
  monospace?: boolean;
  /** Opções da lista de seleção (type: 'select'). */
  options?: CrudFieldOption[];
  /** Cadastro que alimenta a lista de seleção; o valor gravado é o id (type: 'select'). */
  optionsSource?: CrudReferenceSource;
  /** Nome do campo booleano que faz este editor de texto virar campo de senha. */
  passwordWhen?: string;
  /** Valor sugerido ao incluir um novo registro. */
  defaultValue?: string | number | boolean;
}

export interface CrudPageConfig {
  title: string;
  endpoint: string;
  fields: CrudFieldDef[];
  idFields: string[];
  formModalWidth?: number;
}
