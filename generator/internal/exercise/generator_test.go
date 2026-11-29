package exercise

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/emount4/typing-generator/internal/corpus"
)

func exampleRequest() Request {
	seed := uint32(42)
	return Request{Lang: Russian, Alphabet: []string{"ф", "ы", "в", "а", "о", "л", "д", "ж"}, Length: 80,
		TargetBigrams: []string{"ыв", "лд"}, Seed: &seed}
}

func TestGenerateInvariants(t *testing.T) {
	for _, language := range []Language{Russian, English} {
		for _, length := range []int{20, 21, 22, 63, 80, 180, 1000} {
			for seed := uint32(0); seed < 50; seed++ {
				request := exampleRequest()
				request.Lang, request.Length, request.Seed = language, length, &seed
				if language == English {
					request.Alphabet = []string{"a", "b", "e", "t"}
					request.TargetBigrams = []string{"ab", "et"}
				}
				result, err := Generate(context.Background(), request)
				if err != nil {
					t.Fatalf("язык=%s длина=%d seed=%d: %v", language, length, seed, err)
				}
				profile, _ := corpus.Load(string(language))
				if err := verifyContent(request, result.Content, profile); err != nil {
					t.Fatal(err)
				}
				if result.Seed != seed || result.GeneratorVersion != Version {
					t.Fatalf("неверные метаданные: %+v", result)
				}
				if !reflect.DeepEqual(result, buildResult(result.Content, request.TargetBigrams, seed)) {
					t.Fatal("неверные метаданные текста")
				}
			}
		}
	}
}

func TestGenerateSingleLetterAndOverlaps(t *testing.T) {
	seed := uint32(0)
	for _, letter := range []string{"a", "ё"} {
		language := English
		if letter == "ё" {
			language = Russian
		}
		result, err := Generate(context.Background(), Request{Lang: language, Alphabet: []string{letter}, Length: 20, TargetBigrams: []string{letter + letter}, Seed: &seed})
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, group := range strings.Fields(result.Content) {
			count += len([]rune(group)) - 1
		}
		if count <= 0 || result.BigramFrequencies[letter+letter] == 0 {
			t.Fatal("пересекающиеся связки не посчитаны")
		}
	}
	result := buildResult("aaaa", []string{"aa", "ab"}, 0)
	if result.BigramFrequencies["aa"] != 1 || result.BigramFrequencies["ab"] != 0 {
		t.Fatal(result)
	}
}

func TestGenerateReplaysSelectedSeed(t *testing.T) {
	request := exampleRequest()
	request.Seed = nil
	first, err := Generate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.Seed = &first.Seed
	second, err := Generate(context.Background(), request)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("повтор с seed не совпал: %v", err)
	}
}

func TestGenerateIgnoresInputOrderAndNormalizes(t *testing.T) {
	seed := uint32(0)
	first := Request{Lang: Russian, Alphabet: []string{"ё", "а", "й"}, Length: 80, TargetBigrams: []string{"ёй", "аа"}, Seed: &seed}
	second := first
	second.Alphabet = []string{"и\u0306", "а", "е\u0308"}
	second.TargetBigrams = []string{"аа", "е\u0308и\u0306"}
	a, err := Generate(context.Background(), first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(context.Background(), second)
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("нормализованные запросы дали разный текст: %v", err)
	}
}

func TestGenerateConstraints(t *testing.T) {
	request := exampleRequest()
	request.Lang, request.Alphabet = English, []string{"a", "b", "c", "d"}
	request.TargetBigrams = nil
	for _, a := range request.Alphabet {
		for _, b := range request.Alphabet {
			request.TargetBigrams = append(request.TargetBigrams, a+b)
		}
	}
	request.Length = 20
	if _, err := Generate(context.Background(), request); !errors.Is(err, ErrConstraintsUnsatisfiable) {
		t.Fatal(err)
	}
	request.Length = 58
	result, err := Generate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.Length != 63 {
		t.Fatalf("ожидается расширение в пределах 10%%, получено %d", result.Length)
	}
}

func TestGenerateFilterExhaustion(t *testing.T) {
	seed := uint32(0)
	request := Request{Lang: English, Alphabet: []string{"a"}, Length: 20, Seed: &seed}
	_, err := generateVerified(context.Background(), request, 20, 0, corpus.Profile{Blocked: []string{"a"}})
	if !errors.Is(err, ErrGenerationFailed) {
		t.Fatalf("фильтр должен отклонить все кандидаты: %v", err)
	}
}

func TestGenerateParallel(t *testing.T) {
	request := exampleRequest()
	want, err := Generate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for i := 0; i < 32; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			got, err := Generate(context.Background(), request)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("параллельная генерация отличается: %v", err)
			}
		}()
	}
	group.Wait()
}

func TestGenerateCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := Generate(ctx, exampleRequest())
	if !errors.Is(err, context.Canceled) || result.Content != "" {
		t.Fatalf("неверная отмена: %+v %v", result, err)
	}
}

func TestContractResponseMetadata(t *testing.T) {
	data, err := os.ReadFile("../../docs/examples/generator.response.json")
	if err != nil {
		t.Fatal(err)
	}
	var response Result
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	got := buildResult(response.Content, []string{"ыв", "лд"}, response.Seed)
	if !reflect.DeepEqual(got, response) {
		t.Fatalf("пример ответа не соответствует тексту: %+v", got)
	}
}

func TestGoldenDrillV1(t *testing.T) {
	data, err := os.ReadFile("../../docs/examples/generator.request.json")
	if err != nil {
		t.Fatal(err)
	}
	var request Request
	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("../../testdata/drill-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var want Result
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	got, err := Generate(context.Background(), request)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("эталон drill-v1 изменился: %+v, %v", got, err)
	}
}

func FuzzGenerate(f *testing.F) {
	f.Add(uint32(42), uint16(80), true)
	f.Add(uint32(0), uint16(1000), false)
	f.Fuzz(func(t *testing.T, seed uint32, size uint16, russian bool) {
		request := Request{Lang: English, Alphabet: []string{"a", "b", "c"}, Length: 20 + int(size)%981, TargetBigrams: []string{"aa", "bc"}, Seed: &seed}
		if russian {
			request.Lang = Russian
			request.Alphabet = []string{"а", "ё", "й"}
			request.TargetBigrams = []string{"аа", "ёй"}
		}
		result, err := Generate(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		profile, _ := corpus.Load(string(request.Lang))
		if err := verifyContent(request, result.Content, profile); err != nil {
			t.Fatal(err)
		}
	})
}

func BenchmarkGenerate(b *testing.B) {
	for _, length := range []int{80, 180, 1000} {
		b.Run(strconv.Itoa(length), func(b *testing.B) {
			request := exampleRequest()
			request.Length = length
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Generate(context.Background(), request); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestTargetBiasAcrossSeeds(t *testing.T) {
	baseline, targeted := 0.0, 0.0
	for seed := uint32(0); seed < 100; seed++ {
		request := Request{Lang: English, Alphabet: []string{"a", "b", "c", "d"}, Length: 180, Seed: &seed}
		plain, err := Generate(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		baseline += buildResult(plain.Content, []string{"ab"}, seed).BigramFrequencies["ab"]
		request.TargetBigrams = []string{"ab"}
		biased, err := Generate(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		targeted += biased.BigramFrequencies["ab"]
	}
	if targeted <= baseline {
		t.Fatalf("целевая связка не стала чаще: %f <= %f", targeted, baseline)
	}
}
