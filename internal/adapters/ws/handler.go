package ws

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"test/internal/chat"
)

type Handler struct {
	chatService chat.ChatService
}

// instantiate method
func NewHandler(chatService chat.ChatService) Handler {
	return Handler{
		chatService: chatService,
	}
}

func (h Handler) HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("websocket accept error:", err)
		return
	}

	defer conn.CloseNow() // close connection at the end when function returns

	for {
		message, error := reader(r.Context(), conn)
		if error != nil {
			return
		}

		response, err := h.chatService.SendMessage(message)
		if err != nil {
			log.Println("chat service error:", err)

			errorResponse := chat.ChatResponse{
				Content: "AI error: " + err.Error(),
			}

			writeErr := writer(r.Context(), errorResponse, conn)
			if writeErr != nil {
				log.Println("failed to write error response:", writeErr)
				return
			}

			continue
		}

		err = writer(r.Context(), response, conn)
		if err != nil {
			return
		}
	}
}

func reader(r context.Context, conn *websocket.Conn) (chat.ChatMessage, error) {
	var message chat.ChatMessage

	ctx, cancel := context.WithTimeout(r, time.Minute)
	defer cancel()

	//&message as argument so we have access to the original empty spot for message.
	err := wsjson.Read(ctx, conn, &message)
	if err != nil {
		log.Println("websocket read error:", err)
		return chat.ChatMessage{}, err
	}

	return message, nil
}

func writer(r context.Context, response chat.ChatResponse, conn *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(r, time.Minute)
	defer cancel()

	err := wsjson.Write(ctx, conn, response)
	if err != nil {
		log.Println("websocket write error:", err)
		return err
	}
	return nil
}
