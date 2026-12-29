package scripts

import "errors"

var (
	ErrCodigoObrigatorio    = errors.New("código é obrigatório")
	ErrCodigoMuitoLongo     = errors.New("código deve ter no máximo 100 caracteres")
	ErrDescricaoObrigatoria = errors.New("descrição é obrigatória")
	ErrDescricaoMuitoLonga  = errors.New("descrição deve ter no máximo 100 caracteres")
	ErrTipoInvalido         = errors.New("tipo deve ser SQL ou Python")
	ErrScriptObrigatorio    = errors.New("script é obrigatório")
	ErrCodigoDuplicado      = errors.New("já existe um script com este código")
)
