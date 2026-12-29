package dashboards

import "errors"

var (
	ErrNomeObrigatorio       = errors.New("nome é obrigatório")
	ErrNomeMuitoLongo        = errors.New("nome deve ter no máximo 200 caracteres")
	ErrDescricaoMuitoLonga   = errors.New("descrição deve ter no máximo 500 caracteres")
	ErrDashboardInexistente  = errors.New("dashboard não encontrado")
	ErrCardObrigatorio       = errors.New("card é obrigatório")
	ErrCardInexistente       = errors.New("card informado não existe")
	ErrTituloMuitoLongo      = errors.New("título deve ter no máximo 200 caracteres")
	ErrPosicaoInvalida       = errors.New("posição e tamanho do widget não podem ser negativos")
	ErrSpanInvalido          = errors.New("largura e altura do widget devem ser pelo menos 1")
)
