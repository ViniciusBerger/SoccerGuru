package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	cacheadapter "test/internal/adapters/ai/cache"
	geminiadapter "test/internal/adapters/ai/gemini"
	"test/internal/adapters/ws"

	"test/internal/chat"
	"test/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	server := buildServer(cfg)

	log.Println("server running on http://localhost:" + cfg.Port)

	err = http.ListenAndServe(":"+cfg.Port, server)
	if err != nil {
		log.Fatal("server failed:", err)
	}
}

func buildServer(cfg config.Config) http.Handler {
	geminiAI := geminiadapter.NewGeminiAI(cfg.ModelApiKey, cfg.AIModel)
	cachedAI := cacheadapter.NewCachedAIResponder(geminiAI, 24*time.Hour)

	chatService := chat.NewChatService(cachedAI)
	wsHandler := ws.NewHandler(chatService)
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	mux.HandleFunc("/ws", wsHandler.HandleConnection)

	return mux
}
