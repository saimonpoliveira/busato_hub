package access

const (
	HomeScreenID      = 1
	HomeScreenCode    = "/"
	EstoqueScreenID   = 18
	EstoqueScreenCode = "/estoque/consulta-multi-empresa"
)

func ensureDefaultScreenAccess(screenIDs []int, screenCodes []string) ([]int, []string) {
	ids := make([]int, 0, len(screenIDs)+1)
	codes := make([]string, 0, len(screenCodes)+1)
	for i, id := range screenIDs {
		code := ""
		if i < len(screenCodes) {
			code = screenCodes[i]
		}
		if id == HomeScreenID || code == HomeScreenCode {
			continue
		}
		ids = append(ids, id)
		codes = append(codes, code)
	}
	if !containsInt(ids, EstoqueScreenID) && !containsString(codes, EstoqueScreenCode) {
		ids = append(ids, EstoqueScreenID)
		codes = append(codes, EstoqueScreenCode)
	}
	return ids, codes
}

func containsInt(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
