// Package trim builds the short human readable previews that the gateway
// writes into delivery logs and audit records.
package trim

import (
	"strings"
	"unicode"
)

// Ellipsis marks a preview that had to be shortened.
const Ellipsis = "…"

// Preview returns a shortened form of s that is at most n characters long,
// followed by Ellipsis when something had to be cut off. A non positive n
// yields an empty preview.
func Preview(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + Ellipsis
}

// Collapse squeezes every run of whitespace into a single space and trims
// the result, so that a multi line body renders on one log line.
func Collapse(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		space = false
		sb.WriteRune(r)
	}
	return sb.String()
}

// Summary renders "topic: body" with the body collapsed and shortened to n
// characters.
func Summary(topic, body string, n int) string {
	return topic + ": " + Preview(Collapse(body), n)
}

// Pad right pads s with spaces so that it occupies width characters. Strings
// longer than width are shortened, the ellipsis counting towards the width.
func Pad(s string, width int) string {
	if width <= 0 {
		return ""
	}
	n := RuneLen(s)
	if n > width {
		return Preview(s, width-1)
	}
	return s + strings.Repeat(" ", width-n)
}

// RuneLen reports the number of characters in s.
func RuneLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
