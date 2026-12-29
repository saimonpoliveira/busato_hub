package stagingpireqpar

import (
	"strconv"
	"strings"
)

const documentoMaxLen = 20

func nextDocumento(documents []string) string {
	maxDoc := maxDocumento(documents)
	if maxDoc == "" {
		return ""
	}

	if !strings.Contains(maxDoc, "/") {
		return truncateDocumento(maxDoc + "/002")
	}

	slashIdx := strings.LastIndex(maxDoc, "/")
	prefix := maxDoc[:slashIdx+1]
	suffix := maxDoc[slashIdx+1:]

	width := len(suffix)
	if width == 0 {
		return truncateDocumento(maxDoc + "002")
	}

	num, err := strconv.Atoi(suffix)
	if err != nil {
		return truncateDocumento(maxDoc + "002")
	}

	nextSuffix := strconv.Itoa(num + 1)
	if len(nextSuffix) < width {
		nextSuffix = strings.Repeat("0", width-len(nextSuffix)) + nextSuffix
	}

	return truncateDocumento(prefix + nextSuffix)
}

func maxDocumento(documents []string) string {
	var maxDoc string
	for _, doc := range documents {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}
		if maxDoc == "" || doc > maxDoc {
			maxDoc = doc
		}
	}
	return maxDoc
}

func truncateDocumento(value string) string {
	if len(value) <= documentoMaxLen {
		return value
	}
	return value[:documentoMaxLen]
}
