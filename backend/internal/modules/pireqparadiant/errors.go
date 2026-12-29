package pireqparadiant

import "errors"

var (
	ErrParcelaInvalida                     = errors.New("parcela não pertence à requisição informada")
	ErrDuplicado                           = errors.New("já existe vínculo com esta parcela, pessoa e adiantamento")
	ErrVlrVinculadoExcedeParcela           = errors.New("valor vinculado não pode ser maior que o valor da parcela")
	ErrVlrVinculadoExcedePagto             = errors.New("soma de valores vinculados do adiantamento não pode superar o valor pago do adiantamento")
	ErrDescontoVinculadoExcedeValor        = errors.New("desconto vinculado não pode ser maior que o valor vinculado")
	ErrDescontoVinculadoExcedeAdiantamento = errors.New("soma dos descontos vinculados do adiantamento não pode superar o desconto total do adiantamento")
)
