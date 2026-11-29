package config

import "testing"

func TestLoad(t *testing.T) {
	for _, key := range []string{"PORT", "INTERNAL_TOKEN", "GENERATION_TIMEOUT_MS", "MAX_CONCURRENT_GENERATIONS"} {
		t.Setenv(key, "")
	}
	if _, err := Load(); err == nil {
		t.Fatal("нет проверки обязательного токена")
	}
	t.Setenv("INTERNAL_TOKEN", "test")
	cfg, err := Load()
	if err != nil || cfg.Port != "8090" || cfg.MaxConcurrent != 8 {
		t.Fatalf("конфигурация: %+v %v", cfg, err)
	}
	for _, tc := range []struct{ key, value string }{{"PORT", "0"}, {"GENERATION_TIMEOUT_MS", "2001"}, {"MAX_CONCURRENT_GENERATIONS", "-1"}} {
		t.Run(tc.key, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil {
				t.Fatal("неверное значение принято")
			}
		})
	}
}
