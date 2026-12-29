package access

import "strings"

func normalizeUserID(userID string) string {
	return strings.ToUpper(strings.TrimSpace(userID))
}
