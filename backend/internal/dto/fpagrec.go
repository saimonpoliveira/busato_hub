package dto

import "time"

type FPagRecAdiantamento struct {
	PesCodigo     string     `json:"pes_codigo" db:"PES_CODIGO"`
	DprDocum      string     `json:"dpr_docum" db:"DPR_DOCUM"`
	DtEmissao     *time.Time `json:"dt_emissao" db:"DT_EMISSAO"`
	DtPagto       *time.Time `json:"dt_pagto" db:"DT_PAGTO"`
	Historico     string     `json:"historico" db:"HISTORICO"`
	Valor         *float64   `json:"valor" db:"VALOR"`
	VlrPagto      *float64   `json:"vlr_pagto" db:"VLR_PAGTO"`
	DescontoTotal *float64   `json:"desconto_total"`
}
