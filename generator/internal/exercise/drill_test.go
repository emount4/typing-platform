package exercise

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/emount4/typing-generator/internal/corpus"
)

func TestDrillContentInvariants(t *testing.T) {
	cases := []struct {
		name     string
		alphabet []string
	}{
		{"одна буква", []string{"a"}},
		{"английский", []string{"a", "b", "c"}},
		{"русский", []string{"а", "ж", "ё"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allowed := strings.Join(tc.alphabet, "")
			// Перебираем все длины, чтобы проверить и пограничные остатки групп.
			for length := MinLength; length <= MaxLength; length++ {
				text, err := generateCandidate(context.Background(), Request{Alphabet: tc.alphabet}, length, newRandom(uint32(length)), corpus.Profile{})
				if err != nil {
					t.Fatal(err)
				}
				if utf8.RuneCountInString(text) != length {
					t.Fatalf("ожидается длина %d, получено %d", length, utf8.RuneCountInString(text))
				}
				if strings.TrimSpace(text) != text || strings.Contains(text, "  ") {
					t.Fatalf("неверные пробелы при длине %d: %q", length, text)
				}
				for _, group := range strings.Split(text, " ") {
					if size := utf8.RuneCountInString(group); size < 3 || size > 6 {
						t.Fatalf("размер группы %d при длине %d", size, length)
					}
					for _, char := range group {
						if !strings.ContainsRune(allowed, char) {
							t.Fatalf("посторонняя буква %q", char)
						}
					}
				}
			}
		})
	}
}

func TestDrillIsReproducible(t *testing.T) {
	alphabet := []string{"а", "б", "в", "ё"}
	for _, seed := range []uint32{0, 42, ^uint32(0)} {
		first, err := generateCandidate(context.Background(), Request{Alphabet: alphabet}, 180, newRandom(seed), corpus.Profile{})
		if err != nil {
			t.Fatal(err)
		}
		second, err := generateCandidate(context.Background(), Request{Alphabet: alphabet}, 180, newRandom(seed), corpus.Profile{})
		if err != nil {
			t.Fatal(err)
		}
		if first != second {
			t.Fatalf("разный текст при одинаковом seed=%d", seed)
		}
	}
}

func TestDrillHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	text, err := generateCandidate(ctx, Request{Alphabet: []string{"a"}}, MinLength, newRandom(0), corpus.Profile{})
	if !errors.Is(err, context.Canceled) || text != "" {
		t.Fatalf("ожидается отмена без текста, получено %q, %v", text, err)
	}
}
