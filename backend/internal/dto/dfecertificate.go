package dto

type DfeCertificate struct {
	ID       int    `json:"id" db:"id"`
	Apelido  string `json:"apelido" db:"apelido"`
	FileName string `json:"file_name" db:"file_name"`
}

type DfeCertificateWriteRequest struct {
	Apelido     string `json:"apelido"`
	FileName    string `json:"file_name"`
	FileContent string `json:"file_content"`
	Senha       string `json:"senha"`
}
