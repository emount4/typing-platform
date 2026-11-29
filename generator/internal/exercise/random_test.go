package exercise

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestResolveExplicitSeedDoesNotReadEntropy(t *testing.T) {
	for _, value := range []uint32{0, 42, ^uint32(0)} {
		seed, err := resolveSeed(&value, nil)
		if err != nil || seed != value {
			t.Fatalf("seed=%d, ошибка=%v; ожидается %d", seed, err, value)
		}
	}
}

func TestResolveSeedFromEntropy(t *testing.T) {
	seed, err := resolveSeed(nil, bytes.NewReader([]byte{0x78, 0x56, 0x34, 0x12}))
	if err != nil || seed != 0x12345678 {
		t.Fatalf("seed=%x, ошибка=%v", seed, err)
	}
}

func TestResolveSeedRejectsIncompleteEntropy(t *testing.T) {
	_, err := resolveSeed(nil, bytes.NewReader([]byte{1, 2}))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("ожидается ошибка неполного чтения, получено: %v", err)
	}
}

func TestRandomSequencesAreIndependent(t *testing.T) {
	for _, seed := range []uint32{0, 42, ^uint32(0)} {
		first := newRandom(seed)
		second := newRandom(seed)
		unrelated := newRandom(seed + 1)
		for i := 0; i < 100; i++ {
			unrelated.Uint64()
			if first.Uint64() != second.Uint64() {
				t.Fatalf("последовательности разошлись: seed=%d, шаг=%d", seed, i)
			}
		}
	}
}
