package dto

type SPessoas struct {
	SPessoasCod  string `json:"spessoas_cod" db:"SPESSOAS_COD"`
	NomeFantasia string `json:"nome_fantasia" db:"NOME_FANTASIA"`
}

type SProduto struct {
	SProdutoCod string `json:"sproduto_cod" db:"SPRODUTO_COD"`
	Descricao   string `json:"descricao" db:"DESCRICAO"`
}
