package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"test/internal/chat"
)

func TestClient_WriteAndReadMessage(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("failed to accept websocket: %v", err)
			return
		}
		defer conn.CloseNow()

		ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
		defer cancel()

		var message chat.ChatMessage

		err = wsjson.Read(ctx, conn, &message)
		if err != nil {
			t.Errorf("failed to read client message: %v", err)
			return
		}

		response := chat.ChatResponse{
			Content: "server received: " + message.Content,
		}

		err = wsjson.Write(ctx, conn, response)
		if err != nil {
			t.Errorf("failed to write server response: %v", err)
			return
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("failed to connect websocket client: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "test finished")

	err = chatWriter(conn, "hello")
	if err != nil {
		t.Fatalf("expected message to be written, got error: %v", err)
	}

	response, err := chatReader(conn)
	if err != nil {
		t.Fatalf("expected response to be read, got error: %v", err)
	}

	expected := "server received: hello"

	if response.Content != expected {
		t.Fatalf("expected %q, got %q", expected, response.Content)
	}
}
