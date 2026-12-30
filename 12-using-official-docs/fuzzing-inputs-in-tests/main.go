package main

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

func main() {
	input := "The quick brown fox jumped over the lazy dog."

	rev, revErr := Reverse(input)
	doubleRev, doubleRevErr := Reverse(rev)

	fmt.Printf("Original: %q\n", input)
	fmt.Printf("Reversed: %q, error: %v\n", rev, revErr)
	fmt.Printf("Reversed again: %q, error: %v\n", doubleRev, doubleRevErr)
}

func Reverse(str string) (string, error) {
	if !utf8.ValidString(str) {
		return "", errors.New("Input is not a valid UTF-8")
	}

	r := []rune(str)

	for i, j := 0, len(r)-1; i < len(r)/2; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}

	return string(r), nil
}
