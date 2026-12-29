package pcadreq

import "strings"

// Status somente leitura (ITEM_SAVE em SILANGIT PCADREQ.STATUS).
var readonlyStatuses = map[string]struct{}{
	"F": {},
	"C": {},
	"E": {},
}

const BlockedEditReadonlyStatusMessage = "Requisição não pode ser alterada nesta situação."

func StatusBlocksEdit(status string) bool {
	code := strings.ToUpper(strings.TrimSpace(status))
	if code == "" {
		return false
	}
	_, blocked := readonlyStatuses[code]
	return blocked
}
