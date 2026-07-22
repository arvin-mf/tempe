package generator

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func formatPascalCase(s string) string {
	c := cases.Title(language.English)

	words := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '_' || r == '-'
	})

	var result strings.Builder
	for _, w := range words {
		result.WriteString(c.String(strings.ToLower(w)))
	}

	return result.String()
}

func formatCamelCase(pascal string) string {
	if pascal == "" {
		return ""
	}

	return strings.ToLower(pascal[:1]) + pascal[1:]
}
