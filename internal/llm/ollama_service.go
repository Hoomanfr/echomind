package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ollamaService struct {
	apiUrl   string
	gptModel string
}

func NewOllamaService(apiUrl, gptModel string) GptService {
	return &ollamaService{
		apiUrl:   apiUrl,
		gptModel: gptModel,
	}
}

type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type OllamaResponse struct {
	Model   string  `json:"model"`
	Message Message `json:"message"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (s *ollamaService) Ask(ctx context.Context, prompt, text string) (string, error) {
	reqModel := OllamaRequest{
		Model: s.gptModel,
		Messages: []Message{
			{Role: "user", Content: fmt.Sprintf(`%s : "%s"`, prompt, text)},
		},
		Stream: false,
	}
	reqJson, err := json.Marshal(reqModel)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", s.apiUrl, bytes.NewBuffer(reqJson))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read response body: %v", err)
		}
		return "", fmt.Errorf("failed to get response from ollama api status(%s) and response(%s)", resp.Status, string(bodyBytes))
	}

	var responseModel OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseModel); err != nil {
		return "", err
	}

	return responseModel.Message.Content, nil
}
