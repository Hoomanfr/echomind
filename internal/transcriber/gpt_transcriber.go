package transcriber

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

type AudioTranscriber interface {
	Transcribe(context.Context) (*string, error)
	TranscribeStream(context.Context, <-chan []byte) (<-chan string, error)
}

type openAiTranscriber struct {
	openAiKey     string
	wavFilePath   string
	whisperModel  string
	whisperApiUrl string
}

func NewOpenAiTranscriber(openAiKey string, wavFilePath string, whisperModel string, whisperApiUrl string) AudioTranscriber {
	return &openAiTranscriber{
		openAiKey:     openAiKey,
		wavFilePath:   wavFilePath,
		whisperModel:  whisperModel,
		whisperApiUrl: whisperApiUrl,
	}
}

func (o *openAiTranscriber) Transcribe(ctx context.Context) (*string, error) {
	file, err := os.Open(o.wavFilePath)
	if err != nil {
		fmt.Println("error opening wav file path")
		return nil, err
	}
	defer file.Close()

	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	part, err := writer.CreateFormFile("file", filepath.Base(o.wavFilePath))
	if err != nil {
		fmt.Println("error create from wav file")
		return nil, err
	}

	if _, err = io.Copy(part, file); err != nil {
		fmt.Println("error copy part to file")
		return nil, err
	}

	if err := writer.WriteField("model", o.whisperModel); err != nil {
		fmt.Println("error write field model")
		return nil, err
	}

	if err := writer.Close(); err != nil {
		fmt.Println("error close writer")
		return nil, err
	}

	req, err := http.NewRequest("POST", o.whisperApiUrl, &requestBody)
	if err != nil {
		fmt.Println("error post whisper")
		return nil, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+o.openAiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("error http client do call")
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("transcription request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error read response body")
		return nil, err
	}

	var result struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal(responseData, &result); err != nil {
		fmt.Println("error unmarshal response data")
		return nil, err
	}

	return &result.Text, nil
}

func (o *openAiTranscriber) TranscribeStream(ctx context.Context, audioStream <-chan []byte) (<-chan string, error) {
	return nil, fmt.Errorf("streaming transcription is not supported")
}
