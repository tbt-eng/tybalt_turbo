package utilities

import (
	"strings"
	"unicode"
)

// NormalizeScopeOfServices returns a Scope of Services as it is stored, on a
// purchase order or a project request. Staff line the text up with spaces in a
// fixed-width box, and it prints as typed, so only blank lines at the start
// and whitespace at the end are dropped. Text of only whitespace is blank.
func NormalizeScopeOfServices(scope string) string {
	scope = strings.TrimRightFunc(scope, unicode.IsSpace)
	for {
		line, rest, found := strings.Cut(scope, "\n")
		if !found || strings.TrimSpace(line) != "" {
			break
		}
		scope = rest
	}
	if strings.TrimSpace(scope) == "" {
		return ""
	}
	return scope
}
