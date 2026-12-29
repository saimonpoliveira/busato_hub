package search

import "strings"

func IncludesText(search string, codeMaxLen int) bool {
	return strings.Contains(search, " ") || len(search) > codeMaxLen
}
