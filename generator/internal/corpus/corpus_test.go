package corpus

import "testing"

func TestProfiles(t *testing.T) {
	for lang, size := range map[string]int{"ru": 33, "en": 26} {
		profile, err := Load(lang)
		if err != nil || len(profile.Weights) != size {
			t.Fatalf("ресурсы %s: %v", lang, err)
		}
		if profile.Weight("?") != 1 {
			t.Fatal("нет равномерного fallback")
		}
		profile.Weights["a"] = 999
		fresh, err := Load(lang)
		if err != nil || fresh.Weight("a") == 999 {
			t.Fatal("ресурсы запросов разделяют состояние")
		}
	}
	if _, err := Load("de"); err == nil {
		t.Fatal("неизвестный язык принят")
	}
}

func TestFilter(t *testing.T) {
	profile, _ := Load("en")
	if !profile.IsBlocked("abc shit def") || profile.IsBlocked("abc def") {
		t.Fatal("фильтр не работает")
	}
}
