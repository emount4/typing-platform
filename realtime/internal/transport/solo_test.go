package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/emount4/typing-realtime/internal/apiclient"
	"github.com/emount4/typing-realtime/internal/auth"
	"github.com/gorilla/websocket"
)

func TestMockSoloWebSocket(t *testing.T) {
	client := apiclient.NewMockAPIClient()
	router := SetupRouter(auth.NewJWTVerifier("test-secret"), client)
	RegisterMockRoutes(router, client)
	server := httptest.NewServer(router)
	defer server.Close()
	response, err := http.Get(server.URL + "/api/mock/text")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("mock text: %d", response.StatusCode)
	}

	// Two runs reproduce the frontend's reconnect-and-restart workflow.
	for run := 0; run < 2; run++ {
		conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		send := func(payload any) {
			t.Helper()
			if err := conn.WriteJSON(payload); err != nil {
				t.Fatal(err)
			}
		}
		read := func(expected string) map[string]any {
			t.Helper()
			var message map[string]any
			if err := conn.ReadJSON(&message); err != nil {
				t.Fatalf("waiting for %s: %v", expected, err)
			}
			if message["type"] != expected {
				t.Fatalf("want %s, got %v", expected, message)
			}
			return message
		}
		send(map[string]any{"type": "auth", "v": 1, "token": nil, "anon_id": "8f14e45f-ceea-467a-9f0a-1c3bd0a3f7d2"})
		send(map[string]any{"type": "session.start", "text_id": "mock-text", "mode": "solo"})
		read("session.started")
		text, _ := client.GetText(context.Background(), "mock-text")
		items := []map[string]any{{"char": "x", "t": 0}, {"char": "Backspace", "t": 100}}
		for i, char := range []rune(text.Content) {
			items = append(items, map[string]any{"char": string(char), "t": (i + 2) * 100})
		}
		send(map[string]any{"type": "keystroke.batch", "seq": 0, "items": items})
		progress := read("session.progress")
		if progress["completed"] != true {
			t.Fatalf("incomplete progress: %v", progress)
		}
		send(map[string]any{"type": "session.finish"})
		send(map[string]any{"type": "session.finish"})
		result := read("session.result")
		if result["errors"] != float64(1) {
			t.Fatalf("error count: %v", result)
		}
		saved := read("session.saved")
		if !strings.HasPrefix(saved["run_id"].(string), "mock-") {
			t.Fatalf("run_id: %v", saved)
		}
		conn.Close()
	}
}

func TestMockRouteIsOptIn(t *testing.T) {
	router := SetupRouter(auth.NewJWTVerifier("test-secret"), apiclient.NewMockAPIClient())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/mock/text", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("mock route exposed: %d", response.Code)
	}
}
