package dataview

import "errors"

var (
	ErrNomeObrigatorio     = errors.New("nome é obrigatório")
	ErrNomeMuitoLongo      = errors.New("nome deve ter no máximo 200 caracteres")
	ErrDescricaoMuitoLonga = errors.New("descrição deve ter no máximo 500 caracteres")
	ErrTipoInvalido        = errors.New("tipo deve ser um dos suportados: SQL_QUERY, PIPELINE, PYTHON, REST ou CSV")
	ErrFonteObrigatoria    = errors.New("fonte de dados é obrigatória para este tipo de visão")
	ErrScriptObrigatorio   = errors.New("script é obrigatório para visões do tipo SQL_QUERY e PYTHON")
	ErrEndpointObrigatorio = errors.New("endpoint é obrigatório para visões do tipo REST")
	ErrMetodoInvalido      = errors.New("método HTTP deve ser GET, POST, PUT, PATCH ou DELETE")
	ErrVisaoInexistente    = errors.New("visão de dados não encontrada")
	ErrFonteInexistente    = errors.New("fonte de dados informada não existe")
	ErrScriptInexistente   = errors.New("script informado não existe")

	ErrExecucaoNaoSuportada = errors.New("apenas visões SQL_QUERY e PIPELINE podem ser executadas neste momento")
	ErrScriptNaoSQL         = errors.New("é necessário um script do tipo SQL")
	ErrScriptVazio          = errors.New("o script vinculado está vazio")

	ErrPipelineVazio                 = errors.New("pipeline sem etapas ativas")
	ErrPipelineSemResultado          = errors.New("pipeline não produziu conjunto de resultado")
	ErrPipelineSaidaObrigatoria      = errors.New("nome do conjunto de saída é obrigatório")
	ErrPipelineConjuntoInexistente   = errors.New("conjunto de dados não encontrado no pipeline")
	ErrPipelineSemFonte              = errors.New("informe a fonte de dados na etapa SQL ou em uma EXTRACT anterior")
	ErrPipelineEtapaNaoSuportada     = errors.New("tipo de etapa não suportado na execução")
	ErrPipelineUnionColunas          = errors.New("os conjuntos da UNION precisam ter o mesmo número de colunas")
	ErrPipelineJoinSemChave          = errors.New("etapa JOIN precisa de pelo menos uma condição de igualdade")
	ErrPipelineJoinOperador          = errors.New("etapa JOIN só aceita condições EQ")
	ErrPipelineJoinValor             = errors.New("etapa JOIN exige value_kind FIELD nas chaves")
	ErrPipelineColunaInexistente     = errors.New("coluna não encontrada no conjunto")
	ErrPipelineExpressaoInvalida     = errors.New("expressão inválida")
	ErrPipelineIdentificadorInvalido = errors.New("identificador SQL inválido")
	ErrPipelineExtractSemColunas     = errors.New("etapa EXTRACT sem colunas de origem válidas")

	ErrEtapaNomeObrigatorio   = errors.New("nome da etapa é obrigatório")
	ErrEtapaNomeMuitoLongo    = errors.New("nome da etapa deve ter no máximo 200 caracteres")
	ErrEtapaTipoInvalido      = errors.New("tipo da etapa deve ser EXTRACT, SQL, TRANSFORM, FILTER, JOIN, UNION ou LOAD")
	ErrEtapaFonteObrigatoria  = errors.New("fonte de dados é obrigatória para etapas EXTRACT e LOAD")
	ErrEtapaScriptObrigatorio = errors.New("script é obrigatório para etapas do tipo SQL")
	ErrEtapaForaDePipeline    = errors.New("apenas visões do tipo PIPELINE aceitam etapas")

	ErrEtapaTabelaObrigatoria  = errors.New("tabela é obrigatória para etapas EXTRACT e LOAD")
	ErrEtapaEntradaObrigatoria = errors.New("conjunto de entrada é obrigatório para etapas TRANSFORM, FILTER, JOIN, UNION e LOAD")
	ErrEtapaDireitaObrigatoria = errors.New("conjunto da direita é obrigatório para etapas JOIN e UNION")
	ErrEtapaJuncaoInvalida     = errors.New("tipo de junção deve ser INNER, LEFT, RIGHT ou FULL")
	ErrEtapaCombinacaoInvalida = errors.New("combinação das condições deve ser ALL ou ANY")
	ErrEtapaUniaoInvalida      = errors.New("modo de união deve ser ALL ou DISTINCT")
	ErrEtapaGravacaoInvalida   = errors.New("modo de gravação deve ser APPEND, REPLACE ou UPSERT")
	ErrEtapaJanelaInvalida     = errors.New("janela em dias não pode ser negativa")

	ErrEtapaInexistente         = errors.New("etapa não encontrada")
	ErrEtapaSemColunas          = errors.New("apenas etapas EXTRACT, TRANSFORM e LOAD aceitam colunas")
	ErrEtapaSemCondicoes        = errors.New("apenas etapas FILTER e JOIN aceitam condições")
	ErrColunaOrigemObrigatoria  = errors.New("informe a coluna de origem ou uma expressão")
	ErrColunaTipoInvalido       = errors.New("tipo de dado deve ser TEXT, INTEGER, DECIMAL, DATE, DATETIME ou BOOLEAN")
	ErrCondicaoCampoObrigatorio = errors.New("campo da condição é obrigatório")
	ErrCondicaoOperadorInvalido = errors.New(
		"operador deve ser EQ, NE, GT, GE, LT, LE, IN, NOT_IN, LIKE, IS_NULL ou IS_NOT_NULL",
	)
	ErrCondicaoNaturezaInvalida = errors.New("natureza do valor deve ser LITERAL ou FIELD")
	ErrCondicaoValorObrigatorio = errors.New("valor é obrigatório para este operador")
)
