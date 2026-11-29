package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/emount4/typing-generator/internal/exercise"
)

const validBody = `{"lang":"en","alphabet":["a","b"],"length":80,"target_bigrams":["ab"],"seed":0}`

func call(handler http.Handler, method, path, body, token, media string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("X-Internal-Token", token)
	request.Header.Set("Content-Type", media)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestHTTPContract(t *testing.T) {
	handler := NewHandler("test", time.Second, 8, exercise.Generate)
	cases := []struct {
		name, method, path, body, token, media string
		status                                 int
		code                                   string
	}{
		{"ok", "POST", "/generate", validBody, "test", "application/json; charset=utf-8", 200, ""},
		{"health", "GET", "/health", "", "", "", 200, ""},
		{"missing token", "POST", "/generate", validBody, "", "application/json", 403, "forbidden"},
		{"bad token", "POST", "/generate", validBody, "wrong", "application/json", 403, "forbidden"},
		{"method", "GET", "/generate", "", "test", "application/json", 405, "method_not_allowed"},
		{"health method", "POST", "/health", "", "", "", 405, "method_not_allowed"},
		{"media", "POST", "/generate", validBody, "test", "text/plain", 415, "unsupported_media_type"},
		{"broken JSON", "POST", "/generate", `{`, "test", "application/json", 400, "bad_request"},
		{"two objects", "POST", "/generate", validBody + validBody, "test", "application/json", 400, "bad_request"},
		{"root array", "POST", "/generate", `[]`, "test", "application/json", 400, "bad_request"},
		{"root null", "POST", "/generate", `null`, "test", "application/json", 400, "bad_request"},
		{"missing length", "POST", "/generate", `{"lang":"en","alphabet":["a"]}`, "test", "application/json", 400, "bad_request"},
		{"null seed", "POST", "/generate", strings.Replace(validBody, `"seed":0`, `"seed":null`, 1), "test", "application/json", 400, "bad_request"},
		{"string seed", "POST", "/generate", strings.Replace(validBody, `"seed":0`, `"seed":"0"`, 1), "test", "application/json", 400, "bad_request"},
		{"negative seed", "POST", "/generate", strings.Replace(validBody, `"seed":0`, `"seed":-1`, 1), "test", "application/json", 422, "invalid_parameters"},
		{"overflow seed", "POST", "/generate", strings.Replace(validBody, `"seed":0`, `"seed":4294967296`, 1), "test", "application/json", 422, "invalid_parameters"},
		{"invalid length", "POST", "/generate", strings.Replace(validBody, `"length":80`, `"length":0`, 1), "test", "application/json", 422, "invalid_parameters"},
		{"oversized", "POST", "/generate", strings.Repeat(" ", 16385), "test", "application/json", 413, "request_too_large"},
		{"unknown field", "POST", "/generate", strings.Replace(validBody, `"seed":0`, `"seed":0,"future":true`, 1), "test", "application/json", 200, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := call(handler, tc.method, tc.path, tc.body, tc.token, tc.media)
			if response.Code != tc.status {
				t.Fatalf("status=%d: %s", response.Code, response.Body)
			}
			if response.Header().Get("X-Request-ID") == "" {
				t.Fatal("нет request ID")
			}
			if tc.code != "" {
				var body struct {
					Error struct {
						Code string `json:"code"`
					} `json:"error"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Error.Code != tc.code {
					t.Fatalf("неверная ошибка: %s", response.Body)
				}
			}
		})
	}
}

func TestHTTPResult(t *testing.T) {
	handler := NewHandler("test", time.Second, 8, exercise.Generate)
	response := call(handler, "POST", "/generate", validBody, "test", "application/json")
	var result exercise.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Seed != 0 || result.Length != 80 || result.BigramFrequencies["ab"] <= 0 {
		t.Fatalf("неверный результат: %+v", result)
	}
}

func TestHTTPTimeoutAndBusy(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	handler := NewHandler("test", 100*time.Millisecond, 1, func(ctx context.Context, _ exercise.Request) (exercise.Result, error) {
		close(started)
		// Удерживаем слот до проверки перегрузки независимо от скорости машины.
		<-release
		<-ctx.Done()
		return exercise.Result{}, ctx.Err()
	})
	finished := make(chan *httptest.ResponseRecorder, 1)
	go func() { finished <- call(handler, "POST", "/generate", validBody, "test", "application/json") }()
	<-started
	busy := call(handler, "POST", "/generate", validBody, "test", "application/json")
	close(release)
	if busy.Code != 503 {
		t.Errorf("ожидается перегрузка: %d", busy.Code)
	}
	if response := <-finished; response.Code != 504 {
		t.Fatalf("ожидается таймаут: %d", response.Code)
	}
}
