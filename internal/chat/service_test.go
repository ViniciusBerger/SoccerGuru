package chat

import (
	"errors"
	"testing"
)

type mockAIResponder struct {
	response ChatResponse
	err      error
	called   bool
	received ChatMessage
}

func (m *mockAIResponder) GenerateReply(message ChatMessage) (ChatResponse, error) {
	m.called = true
	m.received = message

	return m.response, m.err
}

func TestChatService_SendMessage_ReturnsAIResponse(t *testing.T) {
	mockAI := &mockAIResponder{
		response: ChatResponse{
			Content: "Fake AI response",
		},
	}

	service := NewChatService(mockAI)

	response, err := service.SendMessage(ChatMessage{
		Content: "Hello",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.Content != "Fake AI response" {
		t.Fatalf("expected response content to be %q, got %q", "Fake AI response", response.Content)
	}

	if !mockAI.called {
		t.Fatal("expected AI responder to be called")
	}

	if mockAI.received.Content != "Hello" {
		t.Fatalf("expected AI responder to receive %q, got %q", "Hello", mockAI.received.Content)
	}
}

func TestChatService_SendMessage_ReturnsErrorForEmptyMessage(t *testing.T) {
	mockAI := &mockAIResponder{}

	service := NewChatService(mockAI)

	response, err := service.SendMessage(ChatMessage{
		Content: "   ",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if response.Content != "" {
		t.Fatalf("expected empty response, got %q", response.Content)
	}

	if mockAI.called {
		t.Fatal("expected AI responder not to be called")
	}
}

func TestChatService_SendMessage_ReturnsAIError(t *testing.T) {
	expectedErr := errors.New("AI failed")

	mockAI := &mockAIResponder{
		err: expectedErr,
	}

	service := NewChatService(mockAI)

	response, err := service.SendMessage(ChatMessage{
		Content: "Hello",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err != expectedErr {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if response.Content != "" {
		t.Fatalf("expected empty response, got %q", response.Content)
	}
}
