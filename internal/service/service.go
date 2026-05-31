package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func CheckCode(text string) (string, error) {

	if text == "" {
		return "", fmt.Errorf("Empty text: %s", text)
	}

	newText := strings.ReplaceAll(text, "-", "")
	newText = strings.ReplaceAll(newText, ".", "")
	newText = strings.ReplaceAll(newText, " ", "")

	if newText == "" {
		return morse.ToText(text), nil
	}

	return morse.ToMorse(text), nil
}
