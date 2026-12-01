package dto

type DfeEmpresa struct {
	ID                int    `json:"id" db:"id"`
	Tipo              string `json:"tipo" db:"tipo"`
	Nome              string `json:"nome" db:"nome"`
	NomeFantasia      string `json:"nome_fantasia" db:"nome_fantasia"`
	CNPJ              string `json:"cnpj" db:"cnpj"`
	UF                string `json:"uf" db:"uf"`
	InscricaoEstadual string `json:"inscricao_estadual"`
	Ativo             bool   `json:"ativo"`
}

type DfeEmpresaWriteRequest struct {
	Tipo              string `json:"tipo"`
	Nome              string `json:"nome"`
	NomeFantasia      string `json:"nome_fantasia"`
	CNPJ              string `json:"cnpj"`
	UF                string `json:"uf"`
	InscricaoEstadual string `json:"inscricao_estadual"`
	Ativo             bool   `json:"ativo"`
}
