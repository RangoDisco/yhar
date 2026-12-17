package common

import "strings"

// EscapeLucene is not really needed ? IDK, but it escapes reserved characters.
func EscapeLucene(value string) string {
	var b strings.Builder
	const reserved = `+-!(){}[]^"~*?:\/&|`

	for _, r := range value {
		if strings.ContainsRune(reserved, r) {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
