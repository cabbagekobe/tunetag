// Package textnum parses the numeric text fields shared by every
// tag format (track / disc numbers and years) with one set of rules.
package textnum

import (
	"strconv"
	"strings"
)

// Atoi returns the value of s with surrounding spaces removed, or 0
// unless what remains is made of ASCII digits only and fits in an int.
func Atoi(s string) int {
	s = strings.TrimSpace(s)
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// Slashed parses "n" or "n/total". Each side is parsed with Atoi.
func Slashed(s string) (n, total int) {
	num, tot, _ := strings.Cut(s, "/")
	return Atoi(num), Atoi(tot)
}

// Year returns the leading four-digit year of s ("2004" or
// "2004-05-06"), or 0 when s does not start with four digits.
// Surrounding spaces are ignored.
func Year(s string) int {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return 0
	}
	y := 0
	for _, c := range []byte(s[:4]) {
		if c < '0' || c > '9' {
			return 0
		}
		y = y*10 + int(c-'0')
	}
	return y
}

// NumTotal combines a number field that may be "n/total" with a
// separate total field (Vorbis TRACKNUMBER + TRACKTOTAL). A non-zero
// total field wins over the total embedded in the number field.
func NumTotal(num, total string) (n, t int) {
	n, t = Slashed(num)
	if v := Atoi(total); v != 0 {
		t = v
	}
	return n, t
}
