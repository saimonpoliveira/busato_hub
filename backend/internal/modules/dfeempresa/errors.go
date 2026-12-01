package dfeempresa

import "errors"

var (
	ErrNomeObrigatorio = errors.New("informe o nome")
	ErrUFInvalida      = errors.New("uf inválida")
	ErrCNPJInvalido    = errors.New("cnpj inválido")
	ErrCNPJDuplicado   = errors.New("cnpj já cadastrado")
	ErrCondominioCNPJ  = errors.New("condomínio rural não tem cnpj")
	ErrTipoInvalido    = errors.New("tipo de empresa inválido")
	ErrTipoImutavel    = errors.New("o tipo da empresa não pode ser alterado")
)

func isValidationError(err error) bool {
	return errors.Is(err, ErrNomeObrigatorio) ||
		errors.Is(err, ErrUFInvalida) ||
		errors.Is(err, ErrCNPJInvalido) ||
		errors.Is(err, ErrCNPJDuplicado) ||
		errors.Is(err, ErrCondominioCNPJ) ||
		errors.Is(err, ErrTipoInvalido) ||
		errors.Is(err, ErrTipoImutavel)
}
