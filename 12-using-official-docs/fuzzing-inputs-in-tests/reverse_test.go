package main

import (
	"testing"
	"unicode/utf8"
)

func FuzzReverse(f *testing.F) {
	tests := []string{"Hello, world!", " ", "!12345"}

	for _, tt := range tests {
		f.Add(tt)
	}

	f.Fuzz(func(t *testing.T, original string) {
		rev, err := Reverse(original)

		if err != nil {
			return
		}

		doubleRev, err := Reverse(rev)
		if err != nil {
			return
		}

		t.Logf("Number of runes: original=%d, rev=%d, double reverse=%d", utf8.RuneCountInString(original), utf8.RuneCountInString(rev), utf8.RuneCountInString(doubleRev))

		if original != doubleRev {
			t.Errorf("Before: %q, after: %q", original, doubleRev)
		}
		if utf8.ValidString(original) && !utf8.ValidString(rev) {
			t.Errorf("Reverse produced invalid UTF-8 string %q", rev)
		}
	})
}
