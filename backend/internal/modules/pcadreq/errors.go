package pcadreq

import (
	"errors"
	"strings"

	"github.com/busato/hub/backend/internal/apperrors"
)

var ErrNotFound = errors.New("registro não encontrado")

const DefaultDeleteBlockedMessage = "Registro não pode ser excluído."

const DeleteBlockedParcelaVinculadaMessage = "Não é possível excluir requisição com parcela com valor vinculado."

func NewDeleteBlocked(message string) error {
	if strings.TrimSpace(message) == "" {
		message = DefaultDeleteBlockedMessage
	}
	return apperrors.NewOperationBlocked(message)
}

func DeleteBlockedMessage(err error) (string, bool) {
	return apperrors.OperationBlockedMessage(err)
}
