package ws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"test/internal/adapters/ai"
	"test/internal/chat"
)

func TestHandler_HandleConnection_ReturnsFakeAIResponse(t *testing.T) {
	fakeAI := ai.NewFakeAi()
	chatService := chat.NewChatService(fakeAI)
	handler := NewHandler(chatService)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", handler.HandleConnection)

	server := httptest.NewServer(mux)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("expected websocket connection, got error: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "test finished")

	message := chat.ChatMessage{
		Content: "hello",
	}

	err = wsjson.Write(ctx, conn, message)
	if err != nil {
		t.Fatalf("expected message to be sent, got error: %v", err)
	}

	var response chat.ChatResponse

	err = wsjson.Read(ctx, conn, &response)
	if err != nil {
		t.Fatalf("expected response from websocket, got error: %v", err)
	}

	expected := "Fake Ai response to : hello"

	if response.Content != expected {
		t.Fatalf("expected response %q, got %q", expected, response.Content)
	}
}
