// Package text has small helpers for text shown to people.
package text

import "unicode/utf8"

// Truncate shortens s to at most n characters, ending in "…" if it was cut.
func Truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
