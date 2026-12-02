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
	DatasourceID      *int   `json:"datasource_id"`
	DatasourceName    string `json:"datasource_name"`
}

type DfeProdutor struct {
	ID                int    `json:"id"`
	EmpresaID         int    `json:"empresa_id"`
	Nome              string `json:"nome"`
	Documento         string `json:"documento"`
	TipoDocumento     string `json:"tipo_documento"`
	InscricaoEstadual string `json:"inscricao_estadual"`
	Ativo             bool   `json:"ativo"`
}

type DfeVinculo struct {
	CertificadoID int    `json:"certificado_id" db:"certificado_id"`
	TipoDFE       string `json:"tipo_dfe" db:"tipo_dfe"`
	Ambiente      string `json:"ambiente" db:"ambiente"`
	Apelido       string `json:"apelido,omitempty" db:"apelido"`
}

type DfeVinculoWriteRequest struct {
	Vinculos []DfeVinculo `json:"vinculos"`
}

type DfeProdutorWriteRequest struct {
	Nome              string `json:"nome"`
	Documento         string `json:"documento"`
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
	DatasourceID      *int   `json:"datasource_id"`
}
