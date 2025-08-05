package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type GptService interface {
	Ask(ctx context.Context, prompt, text string) (string, error)
}

type gptService struct {
	apiKey   string
	apiUrl   string
	gptModel string
}

func NewGptService(apiKey, apiUrl, gptModel string) GptService {
	return &gptService{
		apiKey:   apiKey,
		apiUrl:   apiUrl,
		gptModel: gptModel,
	}
}

func (s *gptService) Ask(ctx context.Context, prompt, text string) (string, error) {
	// Correct request format for ChatGPT API (GPT-4 & GPT-3.5-turbo)
	requestBody, err := json.Marshal(map[string]interface{}{
		"model": s.gptModel,
		"messages": []map[string]interface{}{
			{"role": "system", "content": "You are a helpful assistant."},
			{"role": "user", "content": fmt.Sprintf(`%s : "%s"`, prompt, text)},
		},
		"max_tokens": 100,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", s.apiUrl, bytes.NewBuffer(requestBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Handle API response errors
	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read response body: %v", err)
		}
		return "", fmt.Errorf("failed to get response from ChatGPT API status(%s) and response(%s)", resp.Status, string(bodyBytes))
	}

	// Parse response JSON
	var responseBody map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		return "", err
	}

	// Extract response from "choices" array
	if choices, ok := responseBody["choices"].([]interface{}); ok && len(choices) > 0 {
		if choice, ok := choices[0].(map[string]interface{}); ok {
			if message, ok := choice["message"].(map[string]interface{}); ok {
				if responseText, ok := message["content"].(string); ok {
					return responseText, nil
				}
			}
		}
	}

	return "", errors.New("invalid response from ChatGPT API")
}
