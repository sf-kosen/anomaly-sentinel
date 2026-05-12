package features

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	urlPattern     = regexp.MustCompile(`https?://[^\s<>"']+`)
	mentionPattern = regexp.MustCompile(`<[@#!&]?[0-9]+>`)
	spacePattern   = regexp.MustCompile(`\s+`)
)

func NormalizeText(input string) string {
	text := strings.ToLower(input)
	text = urlPattern.ReplaceAllString(text, "<url>")
	text = mentionPattern.ReplaceAllString(text, "<mention>")
	text = collapseRepeatedSymbols(text, 2)
	text = spacePattern.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func collapseRepeatedSymbols(input string, maxRun int) string {
	if input == "" {
		return ""
	}
	var builder strings.Builder
	var previous rune
	run := 0
	for _, r := range input {
		if r == previous {
			run++
		} else {
			previous = r
			run = 1
		}
		if isSymbol(r) && run > maxRun {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func isSymbol(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsSpace(r)
}
