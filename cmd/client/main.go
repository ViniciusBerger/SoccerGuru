package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"test/internal/chat"
)

func main() {
	// server side connection
	conn := setChatConnection()
	defer conn.Close(websocket.StatusNormalClosure, "client closed")

	// initiate client side chat
	startChat(conn)
}

// setup client connection with backend websocket
func setChatConnection() *websocket.Conn {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, "ws://localhost:8080/ws", nil)
	if err != nil {
		log.Fatal("failed to connect to websocket server:", err)
	}
	return conn
}

// execute chat writing. Receive input and connection and write message
func chatWriter(conn *websocket.Conn, input string) error {
	var message chat.ChatMessage
	writeCtx, cancelWrite := context.WithTimeout(context.Background(), time.Minute)
	defer cancelWrite()

	message = chat.ChatMessage{
		Content: input,
	}

	err := wsjson.Write(writeCtx, conn, message)
	if err != nil {
		return err
	}
	return nil
}

// execute chat reading. Receive connnection and manage response
func chatReader(conn *websocket.Conn) (chat.ChatResponse, error) {
	var response chat.ChatResponse
	readCtx, cancelRead := context.WithTimeout(context.Background(), time.Minute)
	defer cancelRead()

	err := wsjson.Read(readCtx, conn, &response)
	if err != nil {
		return chat.ChatResponse{}, err
	}

	return response, nil

}

// do all the processing for chat, receives connection and manage send/receive messages
func startChat(conn *websocket.Conn) {
	fmt.Println("Connected to SoccerGuru Go chat.")
	fmt.Println("Type a message and press Enter.")
	fmt.Println("Type 'exit' to quit.")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			fmt.Println("Closing client...")
			return
		}

		if input == "" {
			continue
		}

		err := chatWriter(conn, input)
		if err != nil {
			log.Println("failed to send message:", err)
			return
		}

		response, err := chatReader(conn)
		if err != nil {
			log.Println("failed to read message:", err)
			return
		}
		fmt.Println("AI:", response.Content)
	}

	if err := scanner.Err(); err != nil {
		log.Println("scanner error:", err)
	}
}
