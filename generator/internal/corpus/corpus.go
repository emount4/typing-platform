package corpus

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

//go:embed data/ru/profile.json data/en/profile.json
var resources embed.FS

// Profile содержит отдельную копию ресурсов для одного запроса.
// Веса — эвристика для упражнений, а не измеренные частоты языка.
type Profile struct {
	Weights map[string]int `json:"weights"`
	Blocked []string       `json:"blocked"`
}

func Load(lang string) (Profile, error) {
	if lang != "ru" && lang != "en" {
		return Profile{}, fmt.Errorf("неподдерживаемый язык: %s", lang)
	}
	data, err := resources.ReadFile("data/" + lang + "/profile.json")
	if err != nil {
		return Profile{}, err
	}
	var profile Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		return Profile{}, err
	}
	if len(profile.Weights) == 0 || len(profile.Blocked) == 0 {
		return Profile{}, fmt.Errorf("пустые языковые ресурсы: %s", lang)
	}
	for letter, weight := range profile.Weights {
		if utf8.RuneCountInString(letter) != 1 || weight <= 0 || weight > 100 {
			return Profile{}, fmt.Errorf("неверный вес буквы: %q", letter)
		}
	}
	for _, word := range profile.Blocked {
		if word == "" || strings.ContainsAny(word, " \t\n\r") {
			return Profile{}, fmt.Errorf("неверная запись фильтра: %q", word)
		}
	}
	return profile, nil
}

func (p Profile) Weight(letter string) int {
	if weight := p.Weights[letter]; weight > 0 {
		return weight
	}
	return 1
}

func (p Profile) IsBlocked(text string) bool {
	for _, group := range strings.Fields(text) {
		for _, blocked := range p.Blocked {
			if strings.Contains(group, blocked) {
				return true
			}
		}
	}
	return false
}
