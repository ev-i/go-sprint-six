package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// checks if input string text or morse code and converts it
func ConvertString(input string) (string, error) {
	if input == "" {
		return "", errors.New("Empty input string")
	}
	if strings.ContainsAny(input, ".-") || strings.ContainsAny(input, "-.") {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}
