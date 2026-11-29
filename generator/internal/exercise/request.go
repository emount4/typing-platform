package exercise

import (
	"slices"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type Language string

const (
	Russian Language = "ru"
	English Language = "en"

	MinLength        = 20
	MaxLength        = 1000
	MaxTargetBigrams = 16
)

// Request содержит параметры генерации, без состояния пользователя или урока.
// Seed == nil означает выбор случайного seed; указатель на ноль задаёт явный seed.
// Наличие JSON-полей, null и ошибки типов проверит будущий HTTP-декодер.
type Request struct {
	Lang          Language `json:"lang"`
	Alphabet      []string `json:"alphabet"`
	Length        int      `json:"length"`
	TargetBigrams []string `json:"target_bigrams,omitempty"`
	Seed          *uint32  `json:"seed,omitempty"`
}

// NormalizeAndValidate возвращает нормализованную копию, не меняя исходные списки.
// В первой версии доступны только отдельные русские и английские буквы:
// после NFC-нормализации каждая разрешённая буква — одна руна и одна графема.
func (r Request) NormalizeAndValidate() (Request, error) {
	maxAlphabet := 0
	switch r.Lang {
	case Russian:
		maxAlphabet = 33
	case English:
		maxAlphabet = 26
	default:
		return Request{}, invalid("lang", "must be ru or en")
	}
	if r.Length < MinLength || r.Length > MaxLength {
		return Request{}, invalid("length", "must be between 20 and 1000")
	}
	if len(r.Alphabet) == 0 || len(r.Alphabet) > maxAlphabet {
		return Request{}, invalid("alphabet", "must contain a nonempty language-specific alphabet")
	}
	if len(r.TargetBigrams) > MaxTargetBigrams {
		return Request{}, invalid("target_bigrams", "must contain at most 16 bigrams")
	}

	alphabet := make([]string, 0, len(r.Alphabet))
	allowed := make(map[rune]bool, len(r.Alphabet))
	for _, item := range r.Alphabet {
		letter := norm.NFC.String(item)
		if !utf8.ValidString(letter) || utf8.RuneCountInString(letter) != 1 {
			return Request{}, invalid("alphabet", "each item must be one allowed lowercase letter")
		}
		char, _ := utf8.DecodeRuneInString(letter)
		valid := r.Lang == Russian && (char >= 'а' && char <= 'я' || char == 'ё') ||
			r.Lang == English && char >= 'a' && char <= 'z'
		if !valid {
			return Request{}, invalid("alphabet", "letter does not belong to the selected language")
		}
		if allowed[char] {
			return Request{}, invalid("alphabet", "duplicate letter after NFC normalization")
		}
		allowed[char] = true
		alphabet = append(alphabet, letter)
	}

	targets := make([]string, 0, len(r.TargetBigrams))
	seen := make(map[string]bool, len(r.TargetBigrams))
	for _, item := range r.TargetBigrams {
		bigram := norm.NFC.String(item)
		if !utf8.ValidString(bigram) || utf8.RuneCountInString(bigram) != 2 {
			return Request{}, invalid("target_bigrams", "each bigram must contain two letters")
		}
		for _, char := range bigram {
			if !allowed[char] {
				return Request{}, invalid("target_bigrams", "bigram contains a letter outside alphabet")
			}
		}
		if seen[bigram] {
			return Request{}, invalid("target_bigrams", "duplicate bigram after NFC normalization")
		}
		seen[bigram] = true
		targets = append(targets, bigram)
	}

	slices.Sort(alphabet)
	slices.Sort(targets)
	r.Alphabet = alphabet
	r.TargetBigrams = targets
	if r.Seed != nil {
		seed := *r.Seed
		r.Seed = &seed
	}
	return r, nil
}
