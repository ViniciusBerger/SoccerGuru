package ai

import (
	"fmt"
	"test/internal/chat"
)

type Fake_ai struct{}

func NewFakeAi() Fake_ai {
	return Fake_ai{}
}

func (gemini Fake_ai) GenerateReply(message chat.ChatMessage) (chat.ChatResponse, error) {
	return chat.ChatResponse{
		Content: fmt.Sprintf("Fake Ai response to : %s", message.Content),
	}, nil
}
