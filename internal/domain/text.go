package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// SanitizeText collapses whitespace, strips control characters and truncates
// the result to max runes.
func SanitizeText(s string, max int) string {
	if max <= 0 {
		return ""
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		r := []rune(s)
		s = strings.TrimSpace(string(r[:max]))
	}
	return s
}

// CleanName sanitizes a participant name, defaulting to "Anonymous".
func CleanName(s string) string {
	s = SanitizeText(s, 40)
	if s == "" {
		return "Anonymous"
	}
	return s
}
