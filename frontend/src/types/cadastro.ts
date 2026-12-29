export interface SPessoas {
  spessoas_cod: string;
  nome_fantasia: string;
}

export interface SProduto {
  sproduto_cod: string;
  descricao: string;
}

export interface FPagRecAdiantamento {
  pes_codigo: string;
  dpr_docum: string;
  dt_emissao?: string | null;
  dt_pagto?: string | null;
  historico: string;
  valor?: number | null;
  vlr_pagto?: number | null;
  desconto_total?: number | null;
}
