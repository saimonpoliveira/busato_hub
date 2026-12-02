package dto

import "time"

type DfeNota struct {
	Chave                 string     `json:"chave"`
	Numero                string     `json:"numero"`
	Serie                 string     `json:"serie"`
	Emissao               *time.Time `json:"emissao"`
	CNPJEmitente          string     `json:"cnpj_emitente"`
	Emitente              string     `json:"emitente"`
	DocumentoDestinatario string     `json:"documento_destinatario"`
	Destinatario          string     `json:"destinatario"`
	UF                    string     `json:"uf"`
	Valor                 *float64   `json:"valor"`
	Situacao              string     `json:"situacao"`
	Protocolo             string     `json:"protocolo"`
	Recebimento           *time.Time `json:"recebimento"`
}
