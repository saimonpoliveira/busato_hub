package apperrors

import (
	"errors"
	"strings"
)

const DefaultBlockedMessage = "Operação não permitida."

type OperationBlockedError struct {
	Message string
}

func (e *OperationBlockedError) Error() string {
	if msg := strings.TrimSpace(e.Message); msg != "" {
		return msg
	}
	return DefaultBlockedMessage
}

func NewOperationBlocked(message string) error {
	return &OperationBlockedError{Message: message}
}

func OperationBlockedMessage(err error) (string, bool) {
	var blocked *OperationBlockedError
	if errors.As(err, &blocked) {
		return blocked.Error(), true
	}
	return "", false
}
