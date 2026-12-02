package dfeconsulta

import "errors"

var (
	ErrSemBase       = errors.New("defina a base DF-e no cadastro da empresa")
	ErrTabelaAusente = errors.New("a base não tem a tabela CIMPNFE")
)
