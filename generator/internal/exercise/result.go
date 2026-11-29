package exercise

import (
	"math"
	"slices"
)

const Version = "drill-v1"

// Result содержит результат успешной генерации. Метаданные рассчитываются
// по окончательному проверенному тексту, а не по промежуточным счётчикам.
type Result struct {
	Content           string             `json:"content"`
	Length            int                `json:"length"`
	AlphabetUsed      []string           `json:"alphabet_used"`
	BigramFrequencies map[string]float64 `json:"bigram_frequencies"`
	Seed              uint32             `json:"seed"`
	GeneratorVersion  string             `json:"generator_version"`
}

// buildResult считает пересекающиеся пары по фактическому итоговому тексту.
func buildResult(content string, targets []string, seed uint32) Result {
	runes := []rune(content)
	unique := make(map[rune]bool)
	for _, char := range runes {
		unique[char] = true
	}
	alphabet := make([]string, 0, len(unique))
	for char := range unique {
		alphabet = append(alphabet, string(char))
	}
	slices.Sort(alphabet)
	frequencies := make(map[string]float64, len(targets))
	for _, target := range targets {
		count := 0
		for i := 0; i+1 < len(runes); i++ {
			if string(runes[i:i+2]) == target {
				count++
			}
		}
		frequency := 0.0
		if len(runes) > 1 {
			frequency = float64(count) / float64(len(runes)-1)
		}
		frequencies[target] = math.Round(frequency*1e6) / 1e6
	}
	return Result{Content: content, Length: len(runes), AlphabetUsed: alphabet,
		BigramFrequencies: frequencies, Seed: seed, GeneratorVersion: Version}
}
