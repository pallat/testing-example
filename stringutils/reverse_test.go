package stringutils

import (
	"testing"
	"unicode/utf8"
)

func FuzzReverse(f *testing.F) {
	// Seed corpus with some basic ASCII
	f.Add("hello")
	f.Add("world")

	f.Fuzz(func(t *testing.T, s string) {
		rev := Reverse(s)
		revRev := Reverse(rev)

		// Property 1: Double reverse should equal original
		if s != revRev {
			t.Errorf("Before: %q, but after double reverse: %q", s, revRev)
		}

		// Property 2: Reversing a valid UTF-8 string should still be valid UTF-8
		if utf8.ValidString(s) && !utf8.ValidString(rev) {
			t.Errorf("Reverse of valid UTF-8 string %q is invalid UTF-8: %q", s, rev)
		}
	})
}
