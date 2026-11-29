package exercise

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
)

func TestNormalizeAndValidate(t *testing.T) {
	zero := uint32(0)
	request := Request{
		Lang: Russian, Alphabet: []string{"я", "е\u0308", "а"}, Length: MinLength,
		TargetBigrams: []string{"яа", "е\u0308а"}, Seed: &zero,
	}
	normalized, err := request.NormalizeAndValidate()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(normalized.Alphabet, []string{"а", "я", "ё"}) {
		t.Fatalf("alphabet: %v", normalized.Alphabet)
	}
	if !reflect.DeepEqual(normalized.TargetBigrams, []string{"яа", "ёа"}) {
		t.Fatalf("targets: %v", normalized.TargetBigrams)
	}
	if request.Alphabet[1] != "е\u0308" || request.TargetBigrams[1] != "е\u0308а" {
		t.Fatal("normalization mutated input lists")
	}
	if normalized.Seed == nil || *normalized.Seed != 0 {
		t.Fatal("explicit zero seed was lost")
	}
	*normalized.Seed = 42
	if *request.Seed != 0 {
		t.Fatal("result aliases input seed")
	}
}

func TestInvalidRequest(t *testing.T) {
	cases := []struct {
		name    string
		request Request
		field   string
	}{
		{"language", Request{Lang: "de", Alphabet: []string{"a"}, Length: 80}, "lang"},
		{"short", Request{Lang: English, Alphabet: []string{"a"}, Length: 19}, "length"},
		{"long", Request{Lang: English, Alphabet: []string{"a"}, Length: 1001}, "length"},
		{"empty", Request{Lang: English, Length: 80}, "alphabet"},
		{"uppercase", Request{Lang: English, Alphabet: []string{"A"}, Length: 80}, "alphabet"},
		{"foreign", Request{Lang: English, Alphabet: []string{"а"}, Length: 80}, "alphabet"},
		{"space", Request{Lang: English, Alphabet: []string{" "}, Length: 80}, "alphabet"},
		{"multiple letters", Request{Lang: English, Alphabet: []string{"ab"}, Length: 80}, "alphabet"},
		{"duplicate NFC", Request{Lang: Russian, Alphabet: []string{"ё", "е\u0308"}, Length: 80}, "alphabet"},
		{"target outside alphabet", Request{Lang: English, Alphabet: []string{"a"}, Length: 80, TargetBigrams: []string{"ab"}}, "target_bigrams"},
		{"short target", Request{Lang: English, Alphabet: []string{"a"}, Length: 80, TargetBigrams: []string{"a"}}, "target_bigrams"},
		{"duplicate target", Request{Lang: English, Alphabet: []string{"a"}, Length: 80, TargetBigrams: []string{"aa", "aa"}}, "target_bigrams"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.request.NormalizeAndValidate()
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Field != tc.field {
				t.Fatalf("want validation error for %s, got %v", tc.field, err)
			}
		})
	}
}

func TestRequestContractExample(t *testing.T) {
	data, err := os.ReadFile("../../docs/examples/generator.request.json")
	if err != nil {
		t.Fatal(err)
	}
	var request Request
	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatal(err)
	}
	normalized, err := request.NormalizeAndValidate()
	if err != nil {
		t.Fatal(err)
	}
	if normalized.Seed == nil || *normalized.Seed != 1755110531 {
		t.Fatal("example seed was lost")
	}
}

func TestSingleLetterBoundaries(t *testing.T) {
	for _, length := range []int{MinLength, MaxLength} {
		request := Request{Lang: English, Alphabet: []string{"a"}, Length: length}
		normalized, err := request.NormalizeAndValidate()
		if err != nil {
			t.Fatal(err)
		}
		if normalized.Seed != nil || len(normalized.TargetBigrams) != 0 {
			t.Fatalf("unexpected optional values: %+v", normalized)
		}
	}
}
