package exercise

import (
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
)

// resolveSeed сохраняет явно заданное значение, включая ноль.
// Для отсутствующего seed вызывающий код передаст crypto/rand.Reader.
// Отдельный источник позволяет проверить сбой чтения без подмены глобального RNG.
func resolveSeed(seed *uint32, entropy io.Reader) (uint32, error) {
	if seed != nil {
		return *seed, nil
	}
	var data [4]byte
	if _, err := io.ReadFull(entropy, data[:]); err != nil {
		return 0, fmt.Errorf("не удалось получить случайный seed: %w", err)
	}
	return binary.LittleEndian.Uint32(data[:]), nil
}

// newRandom создаёт независимый PRNG для одного запроса.
// Пара инициализации PCG (uint64(seed), 0) — часть воспроизводимости drill-v1.
func newRandom(seed uint32) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), 0))
}
