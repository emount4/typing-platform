package exercise

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/emount4/typing-generator/internal/corpus"
)

// verifyContent проверяет готовый текст независимо от сборки кандидата.
func verifyContent(request Request, content string, profile corpus.Profile) error {
	length := utf8.RuneCountInString(content)
	if !utf8.ValidString(content) || !norm.NFC.IsNormalString(content) ||
		length < (request.Length*9+9)/10 || length > request.Length*11/10 {
		return fmt.Errorf("неверная длина или нормализация текста")
	}
	if strings.TrimSpace(content) != content || strings.Contains(content, "  ") {
		return fmt.Errorf("неверные пробелы")
	}
	allowed := strings.Join(request.Alphabet, "")
	for _, char := range content {
		if char != ' ' && !strings.ContainsRune(allowed, char) {
			return fmt.Errorf("посторонний символ %q", char)
		}
	}
	for _, group := range strings.Split(content, " ") {
		if size := utf8.RuneCountInString(group); size < 3 || size > 6 {
			return fmt.Errorf("неверная длина группы")
		}
	}
	for _, target := range request.TargetBigrams {
		if !strings.Contains(content, target) {
			return fmt.Errorf("нет целевой связки %q", target)
		}
	}
	if profile.IsBlocked(content) {
		return fmt.Errorf("текст не прошёл фильтр")
	}
	return nil
}
