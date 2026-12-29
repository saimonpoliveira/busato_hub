package sqlquery

import "errors"

var (
	ErrSQLObrigatorio    = errors.New("informe o comando SQL")
	ErrFonteNaoInformada = errors.New("informe a fonte de dados")
	ErrConexao           = errors.New("não foi possível conectar na fonte de dados")
	// ErrConsultaInvalida embala a mensagem do banco de origem: erro de sintaxe, objeto
	// inexistente, permissão negada.
	ErrConsultaInvalida   = errors.New("comando rejeitado pela fonte de dados")
	ErrSchemaNaoSuportado = errors.New("listagem de objetos ainda não disponível para este tipo de fonte de dados")
)
