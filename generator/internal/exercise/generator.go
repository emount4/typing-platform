package exercise

import (
	"context"
	"crypto/rand"

	"github.com/emount4/typing-generator/internal/corpus"
)

// Generate создаёт проверенное упражнение без разделяемого изменяемого состояния.
func Generate(ctx context.Context, request Request) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	normalized, err := request.NormalizeAndValidate()
	if err != nil {
		return Result{}, err
	}
	length := max(normalized.Length, 4*len(normalized.TargetBigrams)-1)
	if length > normalized.Length*11/10 {
		return Result{}, ErrConstraintsUnsatisfiable
	}
	seed, err := resolveSeed(normalized.Seed, rand.Reader)
	if err != nil {
		return Result{}, err
	}
	profile, err := corpus.Load(string(normalized.Lang))
	if err != nil {
		return Result{}, err
	}
	return generateVerified(ctx, normalized, length, seed, profile)
}

func generateVerified(ctx context.Context, request Request, length int, seed uint32, profile corpus.Profile) (Result, error) {
	random := newRandom(seed)
	for attempt := 0; attempt < 20; attempt++ {
		content, err := generateCandidate(ctx, request, length, random, profile)
		if err != nil {
			return Result{}, err
		}
		if err := verifyContent(request, content, profile); err != nil {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		return buildResult(content, request.TargetBigrams, seed), nil
	}
	return Result{}, ErrGenerationFailed
}
