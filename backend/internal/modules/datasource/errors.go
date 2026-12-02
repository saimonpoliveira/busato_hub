package datasource

import "errors"

var (
	ErrNomeObrigatorio        = errors.New("nome é obrigatório")
	ErrTipoInvalido           = errors.New("tipo deve ser um dos suportados: SQLite, PostgreSQL, SQL Server, Oracle, Firebird, Arquivo CSV, Arquivo Excel ou JSON")
	ErrPropriedadeObrigatoria = errors.New("propriedade é obrigatória")
	ErrPropriedadeDuplicada   = errors.New("já existe esta propriedade na fonte de dados")
	ErrFonteInexistente       = errors.New("fonte de dados não encontrada")
	ErrPropriedadeDoModelo    = errors.New("propriedade padrão do tipo da fonte de dados não pode ser excluída")
	ErrTesteNaoSuportado      = errors.New("teste ainda não disponível para este tipo de fonte de dados")
	ErrPropriedadeSemValor    = errors.New("propriedade obrigatória sem valor")
	ErrDriverIndisponivel     = errors.New("driver ainda não disponível para este tipo de fonte de dados")
	ErrTipoNaoSQL             = errors.New("a fonte de dados não é um banco SQL")
	ErrFonteEmUso             = errors.New("fonte de dados em uso por uma empresa do Monitor DF-e")
)
