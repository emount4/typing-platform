package exercise

import (
	"github.com/emount4/typing-generator/internal/corpus"
	"testing"
)

func TestVerifyRejectsInvalidCandidates(t *testing.T) {
	request := Request{Lang: English, Alphabet: []string{"a"}, Length: 20}
	valid := "aaa aaa aaa aaa aaaa"
	if err := verifyContent(request, valid, corpus.Profile{}); err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"", " " + valid, valid + " ", "aaa  aaa aaa aaa aaa", "aaa aaa aaa aaa aaab", "aaa\naaa aaa aaa aaaa", "aaaaaaaaaaaaaaaaaaaa"} {
		if err := verifyContent(request, content, corpus.Profile{}); err == nil {
			t.Fatalf("неверный текст принят: %q", content)
		}
	}
	request.TargetBigrams = []string{"ab"}
	if err := verifyContent(request, valid, corpus.Profile{}); err == nil {
		t.Fatal("принят текст без цели")
	}
	request.TargetBigrams = nil
	if err := verifyContent(request, valid, corpus.Profile{Blocked: []string{"aaa"}}); err == nil {
		t.Fatal("фильтр не сработал")
	}
}
