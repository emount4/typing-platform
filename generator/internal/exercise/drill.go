package exercise

import (
	"context"
	"math/rand/v2"
	"strings"

	"github.com/emount4/typing-generator/internal/corpus"
)

// generateCandidate выделяет каждой обязательной биграмме отдельную группу.
// Такой план консервативен: перекрывающиеся цели не объединяются.
// Запрос и бюджет длины должны быть проверены вызывающим Generate.
func generateCandidate(ctx context.Context, request Request, length int, random *rand.Rand, profile corpus.Profile) (string, error) {
	minGroups := (length + 7) / 7
	minGroups = max(minGroups, len(request.TargetBigrams))
	maxGroups := (length + 1) / 4
	count := minGroups + random.IntN(maxGroups-minGroups+1)
	sizes := make([]int, count)
	for i := range sizes {
		sizes[i] = 3
	}
	remaining := length - (count - 1) - count*3
	for remaining > 0 {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		available := make([]int, 0, count)
		for i, size := range sizes {
			if size < 6 {
				available = append(available, i)
			}
		}
		sizes[available[random.IntN(len(available))]]++
		remaining--
	}

	targets := make(map[int]string, len(request.TargetBigrams))
	order := random.Perm(count)
	for i, target := range request.TargetBigrams {
		targets[order[i]] = target
	}
	weights := make([]int, len(request.Alphabet))
	totalWeight := 0
	for i, letter := range request.Alphabet {
		totalWeight += profile.Weight(letter)
		weights[i] = totalWeight
	}
	chooseLetter := func() rune {
		value := random.IntN(totalWeight)
		for i, weight := range weights {
			if value < weight {
				return []rune(request.Alphabet[i])[0]
			}
		}
		panic("недостижимое значение веса")
	}
	groups := make([]string, count)
	for i, size := range sizes {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		group := make([]rune, 0, size)
		for len(group) < size {
			// При наличии целей повышаем вероятность их появления и в свободных местах.
			if len(request.TargetBigrams) > 0 && size-len(group) >= 2 && random.IntN(4) == 0 {
				group = append(group, []rune(request.TargetBigrams[random.IntN(len(request.TargetBigrams))])...)
			} else {
				group = append(group, chooseLetter())
			}
		}
		if target, ok := targets[i]; ok {
			position := random.IntN(size - 1)
			copy(group[position:position+2], []rune(target))
		}
		groups[i] = string(group)
	}
	return strings.Join(groups, " "), nil
}
