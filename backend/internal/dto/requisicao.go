package dto

import "time"

type PCadReq struct {
	PCadReqCod   string     `json:"pcadreq_cod" db:"PCADREQ_COD"`
	SPessoasCod  string     `json:"spessoas_cod" db:"SPESSOAS_COD"`
	NomeFantasia string     `json:"nome_fantasia" db:"NOME_FANTASIA"`
	RazaoSocial  string     `json:"razao_social" db:"RAZAO_SOCIAL"`
	DtEmissao    *time.Time `json:"dt_emissao" db:"DT_EMISSAO"`
	Total        *float64   `json:"total" db:"TOTAL"`
	Parcelas     *int       `json:"parcelas" db:"PARCELAS"`
	Moeda        string     `json:"moeda" db:"MOEDA"`
	VlrIndice    *float64   `json:"vlr_indice" db:"VLR_INDICE"`
	Status       string     `json:"status" db:"STATUS"`
}

type PCadReqCreateRequest struct {
	PCadReqCod  string     `json:"pcadreq_cod" binding:"required,max=8"`
	SPessoasCod string     `json:"spessoas_cod" binding:"required,max=8"`
	DtEmissao   *time.Time `json:"dt_emissao"`
	Total       *float64   `json:"total"`
	Status      string     `json:"status" binding:"max=1"`
}

type PCadReqUpdateRequest struct {
	SPessoasCod string     `json:"spessoas_cod" binding:"required,max=8"`
	DtEmissao   *time.Time `json:"dt_emissao"`
	Total       *float64   `json:"total"`
	Status      string     `json:"status" binding:"max=1"`
}

type PItenReq struct {
	PCadReqCod        string   `json:"pcadreq_cod" db:"PCADREQ_COD"`
	Seq               int      `json:"seq" db:"SEQ"`
	SProdutoCod       string   `json:"sproduto_cod" db:"SPRODUTO_COD"`
	SProdutoDescricao string   `json:"sproduto_descricao" db:"SPRODUTO_DESCRICAO"`
	Qtde              *float64 `json:"qtde" db:"QTDE"`
	Total             *float64 `json:"total" db:"TOTAL"`
}

type PItenReqCreateRequest struct {
	PCadReqCod  string   `json:"pcadreq_cod" binding:"required,max=8"`
	Seq         int      `json:"seq" binding:"required"`
	SProdutoCod string   `json:"sproduto_cod" binding:"required,max=25"`
	Qtde        *float64 `json:"qtde"`
	Total       *float64 `json:"total"`
}

type PItenReqUpdateRequest struct {
	SProdutoCod string   `json:"sproduto_cod" binding:"required,max=25"`
	Qtde        *float64 `json:"qtde"`
	Total       *float64 `json:"total"`
}

type PIReqPar struct {
	PCadReqCod     string     `json:"pcadreq_cod" db:"PCADREQ_COD"`
	Parcela        int        `json:"parcela" db:"PARCELA"`
	DtVencto       *time.Time `json:"dt_vencto" db:"DT_VENCTO"`
	Valor          *float64   `json:"valor" db:"VALOR"`
	ValorVinculado *float64   `json:"valor_vinculado" db:"VALOR_VINCULADO"`
	Documento      string     `json:"documento" db:"DOCUMENTO"`
}

type PIReqParCreateRequest struct {
	PCadReqCod string     `json:"pcadreq_cod" binding:"required,max=8"`
	Parcela    int        `json:"parcela" binding:"required"`
	DtVencto   *time.Time `json:"dt_vencto"`
	Valor      *float64   `json:"valor"`
	Documento  string     `json:"documento" binding:"max=20"`
}

type PIReqParUpdateRequest struct {
	DtVencto  *time.Time `json:"dt_vencto"`
	Valor     *float64   `json:"valor"`
	Documento string     `json:"documento" binding:"max=20"`
}

type PIReqParSumValorVinculado struct {
	SumValorVinculado float64 `json:"sum_valor_vinculado"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type PaginatedResponse[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
