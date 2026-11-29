package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port              string
	InternalToken     string
	GenerationTimeout time.Duration
	MaxConcurrent     int
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return Config{}, fmt.Errorf("PORT должен быть от 1 до 65535")
	}
	token := os.Getenv("INTERNAL_TOKEN")
	if strings.TrimSpace(token) == "" {
		return Config{}, fmt.Errorf("INTERNAL_TOKEN обязателен")
	}
	timeout, err := positiveInt("GENERATION_TIMEOUT_MS", 1000, 2000)
	if err != nil {
		return Config{}, err
	}
	concurrent, err := positiveInt("MAX_CONCURRENT_GENERATIONS", 8, 128)
	if err != nil {
		return Config{}, err
	}
	return Config{Port: port, InternalToken: token, GenerationTimeout: time.Duration(timeout) * time.Millisecond, MaxConcurrent: concurrent}, nil
}

func positiveInt(name string, fallback, maximum int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 || number > maximum {
		return 0, fmt.Errorf("%s должен быть от 1 до %d", name, maximum)
	}
	return number, nil
}
