package dto

type PIReqParAdiant struct {
	Recnum                  int     `json:"recnum" db:"RECNUM"`
	PCadReqCod              string  `json:"pcadreq_cod" db:"PCADREQ_COD"`
	Parcela                 int     `json:"parcela" db:"PARCELA"`
	AdiantPesCodigo         string  `json:"adiant_pes_codigo" db:"ADIANT_PES_CODIGO"`
	AdiantPesNomeFantasia   string  `json:"adiant_pes_nome_fantasia" db:"ADIANT_PES_NOME_FANTASIA"`
	AdiantDprDocum          string  `json:"adiant_dpr_docum" db:"ADIANT_DPR_DOCUM"`
	AdiantValorVinculado    float64 `json:"adiant_valor_vinculado" db:"ADIANT_VALOR_VINCULADO"`
	AdiantDescontoVinculado float64 `json:"adiant_desconto_vinculado" db:"ADIANT_DESCONTO_VINCULADO"`
}

type PIReqParAdiantCreateRequest struct {
	PCadReqCod              string  `json:"pcadreq_cod" binding:"required,max=8"`
	Parcela                 int     `json:"parcela" binding:"required"`
	AdiantPesCodigo         string  `json:"adiant_pes_codigo" binding:"max=8"`
	AdiantDprDocum          string  `json:"adiant_dpr_docum" binding:"max=20"`
	AdiantValorVinculado    float64 `json:"adiant_valor_vinculado" binding:"required"`
	AdiantDescontoVinculado float64 `json:"adiant_desconto_vinculado"`
}

type PIReqParAdiantUpdateRequest struct {
	Parcela                 int     `json:"parcela" binding:"required"`
	AdiantPesCodigo         string  `json:"adiant_pes_codigo" binding:"max=8"`
	AdiantDprDocum          string  `json:"adiant_dpr_docum" binding:"max=20"`
	AdiantValorVinculado    float64 `json:"adiant_valor_vinculado" binding:"required"`
	AdiantDescontoVinculado float64 `json:"adiant_desconto_vinculado"`
}
