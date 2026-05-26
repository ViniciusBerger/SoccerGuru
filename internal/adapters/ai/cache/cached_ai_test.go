package cache

import (
	"errors"
	"testing"
	"time"

	"test/internal/chat"
)

type mockAIResponder struct {
	response  chat.ChatResponse
	err       error
	callCount int
}

func (m *mockAIResponder) GenerateReply(message chat.ChatMessage) (chat.ChatResponse, error) {
	m.callCount++

	if m.err != nil {
		return chat.ChatResponse{}, m.err
	}

	return m.response, nil
}

func TestCachedAIResponder_GenerateReply_ReturnsFromNextOnCacheMiss(t *testing.T) {
	mockAI := &mockAIResponder{
		response: chat.ChatResponse{
			Content: "Pelé is the greatest ever.",
		},
	}

	cachedAI := NewCachedAIResponder(mockAI, time.Hour)

	response, err := cachedAI.GenerateReply(chat.ChatMessage{
		Content: "Who is the best player ever?",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.Content != "Pelé is the greatest ever." {
		t.Fatalf("expected response %q, got %q", "Pelé is the greatest ever.", response.Content)
	}

	if mockAI.callCount != 1 {
		t.Fatalf("expected next AI to be called once, got %d", mockAI.callCount)
	}
}

func TestCachedAIResponder_GenerateReply_ReturnsCachedResponseOnSecondCall(t *testing.T) {
	mockAI := &mockAIResponder{
		response: chat.ChatResponse{
			Content: "Pelé is the greatest ever.",
		},
	}

	cachedAI := NewCachedAIResponder(mockAI, time.Hour)

	message := chat.ChatMessage{
		Content: "Who is the best player ever?",
	}

	firstResponse, err := cachedAI.GenerateReply(message)
	if err != nil {
		t.Fatalf("expected no error on first call, got %v", err)
	}

	secondResponse, err := cachedAI.GenerateReply(message)
	if err != nil {
		t.Fatalf("expected no error on second call, got %v", err)
	}

	if firstResponse.Content != secondResponse.Content {
		t.Fatalf("expected cached response %q, got %q", firstResponse.Content, secondResponse.Content)
	}

	if mockAI.callCount != 1 {
		t.Fatalf("expected next AI to be called once because second response should come from cache, got %d", mockAI.callCount)
	}
}

func TestCachedAIResponder_GenerateReply_NormalizesCacheKey(t *testing.T) {
	mockAI := &mockAIResponder{
		response: chat.ChatResponse{
			Content: "Pelé is the greatest ever.",
		},
	}

	cachedAI := NewCachedAIResponder(mockAI, time.Hour)

	_, err := cachedAI.GenerateReply(chat.ChatMessage{
		Content: "  WHO IS THE BEST PLAYER EVER?  ",
	})
	if err != nil {
		t.Fatalf("expected no error on first call, got %v", err)
	}

	_, err = cachedAI.GenerateReply(chat.ChatMessage{
		Content: "who is the best player ever?",
	})
	if err != nil {
		t.Fatalf("expected no error on second call, got %v", err)
	}

	if mockAI.callCount != 1 {
		t.Fatalf("expected normalized messages to share same cache key, got %d calls", mockAI.callCount)
	}
}

func TestCachedAIResponder_GenerateReply_DoesNotCacheErrors(t *testing.T) {
	expectedErr := errors.New("gemini failed")

	mockAI := &mockAIResponder{
		err: expectedErr,
	}

	cachedAI := NewCachedAIResponder(mockAI, time.Hour)

	_, err := cachedAI.GenerateReply(chat.ChatMessage{
		Content: "Who is the best player ever?",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err != expectedErr {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	_, err = cachedAI.GenerateReply(chat.ChatMessage{
		Content: "Who is the best player ever?",
	})

	if err == nil {
		t.Fatal("expected error again, got nil")
	}

	if mockAI.callCount != 2 {
		t.Fatalf("expected next AI to be called twice because errors should not be cached, got %d", mockAI.callCount)
	}
}

func TestCachedAIResponder_GenerateReply_ExpiredCacheCallsNextAgain(t *testing.T) {
	mockAI := &mockAIResponder{
		response: chat.ChatResponse{
			Content: "First response",
		},
	}

	cachedAI := NewCachedAIResponder(mockAI, time.Millisecond)

	message := chat.ChatMessage{
		Content: "Who is the best player ever?",
	}

	_, err := cachedAI.GenerateReply(message)
	if err != nil {
		t.Fatalf("expected no error on first call, got %v", err)
	}

	time.Sleep(2 * time.Millisecond)

	mockAI.response = chat.ChatResponse{
		Content: "Second response",
	}

	response, err := cachedAI.GenerateReply(message)
	if err != nil {
		t.Fatalf("expected no error after cache expiration, got %v", err)
	}

	if response.Content != "Second response" {
		t.Fatalf("expected response after expiration %q, got %q", "Second response", response.Content)
	}

	if mockAI.callCount != 2 {
		t.Fatalf("expected next AI to be called twice after cache expiration, got %d", mockAI.callCount)
	}
}
