package dfecertificate

import "errors"

var (
	ErrApelidoObrigatorio = errors.New("apelido é obrigatório")
	ErrApelidoMuitoLongo  = errors.New("apelido deve ter no máximo 100 caracteres")
	ErrArquivoObrigatorio = errors.New("arquivo é obrigatório")
	ErrArquivoInvalido    = errors.New("arquivo inválido")
	ErrArquivoMuitoGrande = errors.New("arquivo deve ter no máximo 2 MB")
	ErrSenhaObrigatoria   = errors.New("senha é obrigatória")
	ErrSenhaMuitoLonga    = errors.New("senha deve ter no máximo 200 caracteres")
	ErrCertificadoEmUso   = errors.New("certificado vinculado a uma empresa ou produtor")
)

func isValidationError(err error) bool {
	return errors.Is(err, ErrApelidoObrigatorio) ||
		errors.Is(err, ErrApelidoMuitoLongo) ||
		errors.Is(err, ErrArquivoObrigatorio) ||
		errors.Is(err, ErrArquivoInvalido) ||
		errors.Is(err, ErrArquivoMuitoGrande) ||
		errors.Is(err, ErrSenhaObrigatoria) ||
		errors.Is(err, ErrSenhaMuitoLonga) ||
		errors.Is(err, ErrCertificadoEmUso)
}
