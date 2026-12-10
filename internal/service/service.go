package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorseString(s string) bool {
	return len(strings.Trim(s, ".- ")) == 0
}

// Detects the string type (regular text or morse) and converts between them.
func ConvertBetweenMorseAndText(s string) string {
	if isMorseString(s) {
		return morse.ToText(s)
	}

	return morse.ToMorse(s)
}
