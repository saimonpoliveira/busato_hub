package dto

import "time"

type StagingPIReqPar struct {
	Recnum         int        `json:"recnum" db:"RECNUM"`
	PCadReqCod     string     `json:"pcadreq_cod" db:"PCADREQ_COD"`
	Parcela        int        `json:"parcela" db:"PARCELA"`
	DtVencto       *time.Time `json:"dt_vencto" db:"DT_VENCTO"`
	Valor          *float64   `json:"valor" db:"VALOR"`
	ValorVinculado *float64   `json:"valor_vinculado" db:"VALOR_VINCULADO"`
	Documento      string     `json:"documento" db:"DOCUMENTO"`
}

type StagingPIReqParLoadRequest struct {
	PCadReqCod string `json:"pcadreq_cod" binding:"required,max=8"`
}

type StagingPIReqParCreateRequest struct {
	PCadReqCod string `json:"pcadreq_cod" binding:"required,max=8"`
}

type StagingPIReqParUpdateRequest struct {
	DtVencto       *time.Time `json:"dt_vencto"`
	Valor          *float64   `json:"valor"`
	ValorVinculado *float64   `json:"valor_vinculado"`
	Documento      *string    `json:"documento"`
}

type StagingPIReqParListResponse struct {
	Items []StagingPIReqPar `json:"items"`
	Total int               `json:"total"`
}

type StagingPIReqParApplyRequest struct {
	PCadReqCod string `json:"pcadreq_cod" binding:"required,max=8"`
}

type StagingPIReqParApplyResponse struct {
	Updated  int    `json:"updated"`
	Inserted int    `json:"inserted"`
	Deleted  int    `json:"deleted"`
	Message  string `json:"message"`
}
