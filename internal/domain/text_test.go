package domain

import (
	"testing"
	"unicode/utf8"
)

func FuzzSanitizeText(f *testing.F) {
	f.Add("  hello   world  ", 10)
	f.Add("tab\tand\nnewline", 40)
	f.Add("emoji \U0001f600 test", 5)
	f.Fuzz(func(t *testing.T, s string, max int) {
		if max < 0 {
			max = 0
		}
		out := SanitizeText(s, max)
		if got := utf8.RuneCountInString(out); got > max {
			t.Fatalf("SanitizeText(%q, %d) = %q has %d runes", s, max, out, got)
		}
	})
}
