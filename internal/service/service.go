package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", errors.New("переданы пустые данные")
	}
	isText := strings.IndexFunc(input, func(r rune) bool {
		return r != '.' && r != '-' && !unicode.IsSpace(r)
	}) != -1
	if isText {
		return morse.ToMorse(input), nil
	}
	return morse.ToText(input), nil
}
