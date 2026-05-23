package main

import (
	"fmt"
	"log"
	"net/http"

	"test/cmd/internal/adapters/ai"
	"test/cmd/internal/adapters/ws"

	"test/cmd/internal/chat"
)

type User struct {
	Name string
}

func greet(u User) string {
	return fmt.Sprintf("Hi %s, how are you? ", u.Name)
}

func main() {
	fake_ai := ai.NewFakeAi()
	chatService := chat.NewChatService(fake_ai)
	ws := ws.NewHandler(chatService)

	// message := chat.ChatMessage{
	// 	Content: "Hi, Hello fake Ai chat",
	// }

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	http.HandleFunc("/ws", ws.HandleConnection)
	log.Println("server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("server failed:", err)
	}
}
