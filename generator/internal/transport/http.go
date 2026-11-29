package transport

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/emount4/typing-generator/internal/exercise"
)

type GenerateFunc func(context.Context, exercise.Request) (exercise.Result, error)

// NewHandler собирает HTTP-оболочку; ядро передаётся явно для проверки таймаутов и перегрузки.
func NewHandler(token string, timeout time.Duration, concurrent int, generate GenerateFunc) http.Handler {
	if strings.TrimSpace(token) == "" || timeout <= 0 || concurrent < 1 || generate == nil {
		panic("неверные параметры HTTP-оболочки")
	}
	semaphore := make(chan struct{}, concurrent)
	expected := sha256.Sum256([]byte(token))
	var sequence atomic.Uint64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		id := strconv.FormatUint(sequence.Add(1), 10)
		w.Header().Set("X-Request-ID", id)
		if r.URL.Path == "/health" {
			if r.Method != http.MethodGet {
				methodError(w, "GET")
				return
			}
			writeJSON(w, 200, map[string]string{"status": "ok", "service": "typing-generator"})
			return
		}
		if r.URL.Path != "/generate" {
			writeError(w, 404, "not_found", "маршрут не найден", "")
			return
		}
		actual := sha256.Sum256([]byte(r.Header.Get("X-Internal-Token")))
		if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			writeError(w, 403, "forbidden", "доступ запрещён", "")
			return
		}
		if r.Method != http.MethodPost {
			methodError(w, "POST")
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" {
			writeError(w, 415, "unsupported_media_type", "ожидается application/json", "")
			return
		}
		request, err := decodeRequest(w, r)
		if err != nil {
			var validation *exercise.ValidationError
			var tooLarge *http.MaxBytesError
			switch {
			case errors.As(err, &tooLarge):
				writeError(w, 413, "request_too_large", "тело больше 16 КиБ", "")
			case errors.As(err, &validation):
				writeError(w, 422, "invalid_parameters", validation.Message, validation.Field)
			default:
				writeError(w, 400, "bad_request", "неверный JSON, тип или обязательное поле", "")
			}
			return
		}
		select {
		case semaphore <- struct{}{}:
			defer func() { <-semaphore }()
		default:
			writeError(w, 503, "generator_busy", "генератор занят", "")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		result, err := generate(ctx, request)
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			var validation *exercise.ValidationError
			status, code, field := 500, "generation_failed", ""
			message := "не удалось создать упражнение"
			switch {
			case errors.As(err, &validation):
				status, code, field, message = 422, "invalid_parameters", validation.Field, validation.Message
			case errors.Is(err, exercise.ErrConstraintsUnsatisfiable):
				status, code, message = 422, "constraints_unsatisfiable", err.Error()
			case errors.Is(err, context.DeadlineExceeded):
				status, code, message = 504, "generation_timeout", "истёк лимит генерации"
			case errors.Is(err, context.Canceled):
				return
			}
			log.Printf("request_id=%s status=%d duration=%s", id, status, time.Since(started))
			writeError(w, status, code, message, field)
			return
		}
		log.Printf("request_id=%s status=200 duration=%s version=%s seed=%d", id, time.Since(started), result.GeneratorVersion, result.Seed)
		writeJSON(w, 200, result)
	})
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (exercise.Request, error) {
	defer r.Body.Close()
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*1024))
	if err != nil {
		return exercise.Request{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return exercise.Request{}, err
	}
	if fields == nil {
		return exercise.Request{}, errors.New("ожидается объект")
	}
	for _, key := range []string{"lang", "alphabet", "length"} {
		if _, ok := fields[key]; !ok {
			return exercise.Request{}, errors.New("нет обязательного поля")
		}
	}
	for _, key := range []string{"lang", "alphabet", "length", "target_bigrams", "seed"} {
		if raw, ok := fields[key]; ok && strings.TrimSpace(string(raw)) == "null" {
			return exercise.Request{}, errors.New("null недопустим")
		}
	}
	var seed *uint32
	if raw, ok := fields["seed"]; ok {
		decoder := json.NewDecoder(strings.NewReader(string(raw)))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return exercise.Request{}, err
		}
		number, ok := value.(json.Number)
		if !ok {
			return exercise.Request{}, errors.New("seed должен быть целым числом")
		}
		if strings.ContainsAny(number.String(), ".eE") {
			return exercise.Request{}, errors.New("seed должен быть целым числом")
		}
		parsed, err := strconv.ParseUint(number.String(), 10, 32)
		if err != nil {
			return exercise.Request{}, &exercise.ValidationError{Field: "seed", Message: "seed должен быть от 0 до 4294967295"}
		}
		seedValue := uint32(parsed)
		seed = &seedValue
	}
	delete(fields, "seed")
	data, err = json.Marshal(fields)
	if err != nil {
		return exercise.Request{}, err
	}
	var request exercise.Request
	if err := json.Unmarshal(data, &request); err != nil {
		return exercise.Request{}, err
	}
	request.Seed = seed
	return request, nil
}

func methodError(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeError(w, 405, "method_not_allowed", "метод не поддерживается", "")
}

func writeError(w http.ResponseWriter, status int, code, message, field string) {
	type detail struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Field   string `json:"field,omitempty"`
	}
	writeJSON(w, status, struct {
		Error detail `json:"error"`
	}{detail{code, message, field}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
