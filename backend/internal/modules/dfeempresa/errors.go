package dfeempresa

import "errors"

var (
	ErrNomeObrigatorio         = errors.New("informe o nome")
	ErrUFInvalida              = errors.New("uf inválida")
	ErrCNPJInvalido            = errors.New("cnpj inválido")
	ErrCNPJDuplicado           = errors.New("cnpj já cadastrado")
	ErrCondominioCNPJ          = errors.New("condomínio rural não tem cnpj")
	ErrTipoInvalido            = errors.New("tipo de empresa inválido")
	ErrTipoImutavel            = errors.New("o tipo da empresa não pode ser alterado")
	ErrProdutorSoCondominio    = errors.New("produtores só existem em condomínio rural")
	ErrProdutorNome            = errors.New("informe o nome do produtor")
	ErrProdutorIE              = errors.New("informe a inscrição estadual")
	ErrProdutorDocumento       = errors.New("cpf ou cnpj do produtor inválido")
	ErrProdutorDuplicado       = errors.New("produtor já cadastrado neste condomínio")
	ErrCondominioComProdutores = errors.New("condomínio ainda possui produtores")
	ErrEmpresaNaoEncontrada    = errors.New("empresa não encontrada")
	ErrProdutorNaoEncontrado   = errors.New("produtor não encontrado")
	ErrCondominioSemVinculo    = errors.New("condomínio rural não recebe certificado; associe ao produtor")
	ErrVinculoInvalido         = errors.New("tipo de documento ou ambiente inválido")
	ErrVinculoDuplicado        = errors.New("há mais de um certificado para o mesmo documento e ambiente")
	ErrCertificadoInvalido     = errors.New("certificado inválido na grade")
	ErrBaseInvalida            = errors.New("a base DF-e precisa ser uma fonte SQL Server")
)

func isValidationError(err error) bool {
	return errors.Is(err, ErrNomeObrigatorio) ||
		errors.Is(err, ErrUFInvalida) ||
		errors.Is(err, ErrCNPJInvalido) ||
		errors.Is(err, ErrCNPJDuplicado) ||
		errors.Is(err, ErrCondominioCNPJ) ||
		errors.Is(err, ErrTipoInvalido) ||
		errors.Is(err, ErrTipoImutavel) ||
		errors.Is(err, ErrProdutorSoCondominio) ||
		errors.Is(err, ErrProdutorNome) ||
		errors.Is(err, ErrProdutorIE) ||
		errors.Is(err, ErrProdutorDocumento) ||
		errors.Is(err, ErrProdutorDuplicado) ||
		errors.Is(err, ErrCondominioComProdutores) ||
		errors.Is(err, ErrCondominioSemVinculo) ||
		errors.Is(err, ErrVinculoInvalido) ||
		errors.Is(err, ErrVinculoDuplicado) ||
		errors.Is(err, ErrCertificadoInvalido) ||
		errors.Is(err, ErrBaseInvalida)
}
