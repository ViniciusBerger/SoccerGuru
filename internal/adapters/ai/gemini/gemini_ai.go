package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"test/internal/chat"
)

type GeminiAi struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGeminiAI(apiKey string, model string) GeminiAi {
	return GeminiAi{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{
			Timeout: time.Minute,
		},
	}
}

func (g GeminiAi) GenerateReply(message chat.ChatMessage) (chat.ChatResponse, error) {

	// format to Gemini request JSON body
	body, err := formatToRequestBody(message)
	if err != nil {
		return chat.ChatResponse{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// delegate managing request to reply function.
	res, err := g.reply(ctx, body)
	if err != nil {
		return chat.ChatResponse{}, err
	}
	defer res.Body.Close()

	// format gemini response into chat response
	chatResponse, err := formatToChatResponse(res)
	if err != nil {
		return chat.ChatResponse{}, err
	}

	return chatResponse, nil
}

func (g GeminiAi) reply(ctx context.Context, body []byte) (*http.Response, error) {
	// gemini url setup
	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent",
		g.model,
	)

	// set request, attach body and check for error
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	// set request header
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)

	// send request
	res, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}

	// check if response is successfull, if not print the error and return
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("gemini request failed with status: %s body: %s", res.Status, string(bodyBytes))
	}

	if res.StatusCode == http.StatusTooManyRequests {
		return nil, errors.New("gemini rate limit exceeded: wait and try again")
	}

	return res, nil
}

// this function format from gemini json response to a application data shape
func formatToChatResponse(res *http.Response) (chat.ChatResponse, error) {
	var geminiResponse geminiResponse

	// decode response
	err := json.NewDecoder(res.Body).Decode(&geminiResponse)
	if err != nil {
		return chat.ChatResponse{}, err
	}
	// check if response isnt empty
	if len(geminiResponse.Candidates) == 0 || len(geminiResponse.Candidates[0].Content.Parts) == 0 {
		return chat.ChatResponse{}, fmt.Errorf("failed to format gemini response: %w", err)
	}

	var builder strings.Builder

	for _, part := range geminiResponse.Candidates[0].Content.Parts {
		builder.WriteString(part.Text)
	}

	content := strings.TrimSpace(builder.String())
	if content == "" {
		return chat.ChatResponse{}, errors.New("gemini returned empty response")
	}
	// if all good return core response
	return chat.ChatResponse{
		Content: content,
	}, nil
}

// format to adapter JSON request body.
func formatToRequestBody(message chat.ChatMessage) ([]byte, error) {
	// format to gemini required json response.
	requestBody := geminiRequest{
		SystemInstruction: geminiContent{
			Parts: []geminiPart{
				{
					Text: soccerGuruSystemInstruction,
				},
			},
		},
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						Text: message.Content,
					},
				},
			},
		},
		GenerationConfig: geminiGenerationConfig{
			Temperature:     0.7,
			MaxOutputTokens: 500,
		},
	}

	// json.Marshal converts from Go to JSON bytes. Returns []byte
	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	return body, nil
}
