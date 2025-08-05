package audio

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

type AudioRecorder interface {
	Start(context.Context, <-chan []byte) (<-chan bool, error)
}

type ffmpegAudioRecorder struct {
	rawFilePath string
	wavFilePath string
	channels    int
	sampleRate  int
	audioFormat string
}

func NewFfmpegAudioRecorder(rawFilePath, wavFilePath string, channels int, sampleRate int, audioFormat string) AudioRecorder {
	return &ffmpegAudioRecorder{
		rawFilePath: rawFilePath,
		wavFilePath: wavFilePath,
		channels:    channels,
		sampleRate:  sampleRate,
		audioFormat: audioFormat,
	}
}

func (p *ffmpegAudioRecorder) Start(ctx context.Context, ch <-chan []byte) (<-chan bool, error) {
	chDone := make(chan bool)

	outFile, err := os.Create(p.rawFilePath)
	if err != nil {
		return nil, err
	}

	go func() {
		defer close(chDone)
		defer outFile.Close()
		for {
			select {
			case <-ctx.Done():
				_, err := os.Stat(p.rawFilePath)
				if os.IsNotExist(err) {
					fmt.Println("raw file not found:", p.rawFilePath)
					return
				}
				args := []string{
					"-y",
					"-f", p.audioFormat,
					"-ar", strconv.Itoa(p.sampleRate),
					"-ac", strconv.Itoa(p.channels),
					"-i", p.rawFilePath,
					p.wavFilePath,
				}

				cmd := exec.Command("ffmpeg", args...)

				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr

				err = cmd.Run()
				if err != nil {
					fmt.Println("error running ffmpeg:", err)
				}
				chDone <- true
				return
			case data := <-ch:
				if _, err := outFile.Write(data); err != nil {
					fmt.Println("error writing to raw file:", err)
					return
				}
			}
		}
	}()
	return chDone, nil
}
