package card

import "errors"

var (
	ErrNomeObrigatorio     = errors.New("nome é obrigatório")
	ErrNomeMuitoLongo      = errors.New("nome deve ter no máximo 200 caracteres")
	ErrDescricaoMuitoLonga = errors.New("descrição deve ter no máximo 500 caracteres")
	ErrTipoInvalido        = errors.New("tipo deve ser METRIC, TABLE, CHART, LIST ou PIVOT")
	ErrVisaoInexistente    = errors.New("visão de dados informada não existe")
	ErrGraficoInvalido     = errors.New("tipo de gráfico deve ser BAR, BAR_STACKED, LINE ou PIE")
	ErrAgregacaoInvalida   = errors.New("agregação deve ser SUM, COUNT, AVG, MAX ou MIN")
	ErrCampoGraficoLongo   = errors.New("nome da coluna do gráfico deve ter no máximo 100 caracteres")
	ErrSeriesDemais        = errors.New("informe no máximo 8 colunas de valor")
)
