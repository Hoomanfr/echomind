package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoomanfr/echomind/internal/audio"
	"github.com/hoomanfr/echomind/internal/transcriber"
)

type voskSpeechTextService struct {
	deviceName  string
	sampleRate  int
	frameSize   int
	voskAddress string
}

func NewVoskSpeechTextService(deviceName string, sampleRate, frameSize int, voskAddress string) SpeechTextService {
	return &voskSpeechTextService{
		deviceName:  deviceName,
		sampleRate:  sampleRate,
		frameSize:   frameSize,
		voskAddress: voskAddress,
	}
}

func (s *voskSpeechTextService) Process(ctx context.Context) (<-chan string, error) {
	audioStreamer := audio.NewPortAudioStreamer(s.deviceName, s.sampleRate, s.frameSize)
	audioStream, err := audioStreamer.Start(ctx)
	if err != nil {
		return nil, err
	}
	audioRecorder, err := transcriber.NewVoskTranscriber(s.voskAddress, s.sampleRate)
	if err != nil {
		return nil, err
	}
	audioRecording, err := audioRecorder.TranscribeStream(ctx, audioStream)
	if err != nil {
		return nil, err
	}
	transcribeStream := make(chan string)
	var buffer strings.Builder
	go func() {
		defer close(transcribeStream)
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Context done, stopping transcription")
				transcribeStream <- buffer.String()
				return
			case txt, ok := <-audioRecording:
				if !ok {
					fmt.Println("Audio recording channel closed")
					transcribeStream <- buffer.String()
					return
				}
				buffer.WriteString(txt)
				buffer.WriteString(" ")
			}
		}
	}()
	return transcribeStream, nil
}
