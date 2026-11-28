package modules

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

func initial(s string) string {
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(s))
	if r == utf8.RuneError {
		return "X" // empty or invalid input
	}
	return strings.ToUpper(string(r))
}

func ID(fname string) string {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand failing means the system is badly broken
	}
	return initial(fname)  + hex.EncodeToString(b)
}