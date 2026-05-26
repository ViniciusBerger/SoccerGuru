package chat

/*
* This represents use case behavior. Something like a service layer, but kept inside chat package
 */

// import errors and strings, because to change its behaviors we have to interact with its package not the implementation itself
import (
	"errors"
	"strings"
)

// create the data shape
type ChatService struct {
	aiResponder AiResponder
}

// instantiate the new service. This is equivalent to a constructor
func NewChatService(aiResponder AiResponder) ChatService {
	return ChatService{
		aiResponder: aiResponder,
	}
}

// send message function. Receives a ChatMessage data, and return a ChatResponse and an error
func (service ChatService) SendMessage(message ChatMessage) (ChatResponse, error) {
	if strings.TrimSpace(message.Content) == "" {
		return ChatResponse{}, errors.New("Message content is required")
	}

	response, err := service.aiResponder.GenerateReply(message)
	if err != nil {
		return ChatResponse{}, err
	}

	return response, nil
}
