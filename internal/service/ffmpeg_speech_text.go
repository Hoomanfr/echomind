package service

import (
	"context"
	"fmt"

	"github.com/hoomanfr/echomind/internal/audio"
	"github.com/hoomanfr/echomind/internal/transcriber"
)

type SpeechTextService interface {
	Process(ctx context.Context) (<-chan string, error)
}

type ffmpegSpeechTextService struct {
	deviceName    string
	sampleRate    int
	frameSize     int
	rawFilePath   string
	wavFilePath   string
	channels      int
	audioFormat   string
	openApiKey    string
	whisperModel  string
	whisperApiUrl string
}

func NewFfmpegSpeechTextService(deviceName string, sampleRate int, frameSize int, rawFilePath string, wavFilePath string, channels int, audioFormat string, openApiKey string, whisperModel string, whisperApiUrl string) SpeechTextService {
	return &ffmpegSpeechTextService{
		deviceName:    deviceName,
		sampleRate:    sampleRate,
		frameSize:     frameSize,
		rawFilePath:   rawFilePath,
		wavFilePath:   wavFilePath,
		channels:      channels,
		audioFormat:   audioFormat,
		openApiKey:    openApiKey,
		whisperModel:  whisperModel,
		whisperApiUrl: whisperApiUrl,
	}
}

func (s *ffmpegSpeechTextService) Process(ctx context.Context) (<-chan string, error) {
	audioStreamer := audio.NewPortAudioStreamer(s.deviceName, s.sampleRate, s.frameSize)
	audioStream, err := audioStreamer.Start(ctx)
	if err != nil {
		fmt.Println("Error starting audio stream:", err)
		return nil, err
	}
	audioRecorder := audio.NewFfmpegAudioRecorder(s.rawFilePath, s.wavFilePath, s.channels, s.sampleRate, s.audioFormat)
	audioRecording, err := audioRecorder.Start(ctx, audioStream)
	if err != nil {
		fmt.Println("error starting audio recording:", err)
		return nil, err
	}
	transcribeStream := make(chan string)
	go func() {
		defer close(transcribeStream)
		<-audioRecording
		audioTranscriber := transcriber.NewOpenAiTranscriber(s.openApiKey, s.wavFilePath, s.whisperModel, s.whisperApiUrl)
		txt, err := audioTranscriber.Transcribe(ctx)
		if err != nil {
			fmt.Println("error transcribing audio:", err)
			return
		}
		transcribeStream <- *txt
	}()

	return transcribeStream, nil
}
