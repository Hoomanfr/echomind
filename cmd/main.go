package main

import (
	"context"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/hoomanfr/echomind/internal/llm"
	"github.com/hoomanfr/echomind/internal/service"
)

const (
	rawFilePath     = "all_system_audio.raw"
	wavFilePath     = "output.wav"
	channels        = 1
	sampleRate      = 16000
	frameSize       = 640
	audioFormat     = "s16le"
	deviceName      = "Aggregate Device"
	whisperModel    = "whisper-1"
	whisperApiUrl   = "https://api.openai.com/v1/audio/transcriptions"
	chatGptApiUrl   = "https://api.openai.com/v1/chat/completions"
	gptModel        = "gpt-4"
	ollamaApiUrl    = "http://localhost:11434/api/chat"
	ollamaGptModel  = "codegeex4"
	summarizePrompt = "Summarize the following text"
	findAnswer      = "can you summarize this"
	voskAddress     = "0.0.0.0:5001"
)

func main() {
	var ctx context.Context
	var cancel context.CancelFunc
	var gptService llm.GptService
	var speechToTextSrv service.SpeechTextService
	openAiKey := os.Getenv("OPENAI_API_KEY")
	a := app.New()
	w := a.NewWindow("Echo Mind")
	w.SetMaster()
	w.SetCloseIntercept(func() {
		if cancel != nil {
			cancel()
		}
		w.Close()
	})

	transcribeLabel := widget.NewLabel("")
	transcribeLabel.Wrapping = fyne.TextWrapWord
	answerLabel := widget.NewLabel("")
	answerLabel.Wrapping = fyne.TextWrapWord

	center := container.NewGridWithColumns(2, transcribeLabel, answerLabel)
	infoLabel := widget.NewLabel("")

	start := widget.NewButton("Start", func() {
		infoLabel.SetText("Listening...")
		ctx, cancel = context.WithCancel(context.Background())
		transcriptionStream, err := speechToTextSrv.Process(ctx)
		if err != nil {
			transcribeLabel.SetText("Error starting transcription: " + err.Error())
			return
		}
		go func() {
			for transcribe := range transcriptionStream {
				if len(transcribe) > 0 {
					transcribeLabel.SetText(transcribe)
					answer, err := gptService.Ask(ctx, findAnswer, transcribe)
					if err != nil {
						answerLabel.SetText("Error asking GPT: " + err.Error())
						return
					}
					if len(answer) > 0 {
						answerLabel.SetText(answer)
					} else {
						answerLabel.SetText("No answer found")
					}
				}
			}
		}()
	})

	stop := widget.NewButton("Stop", func() {
		if cancel != nil {
			cancel()
		}
		infoLabel.SetText("Stopped")
	})

	clear := widget.NewButton("Clear", func() {
		transcribeLabel.SetText("")
		answerLabel.SetText("")
		infoLabel.SetText("")
	})

	gptOptions := []string{"Ollama", "GPT"}
	gptRadio := widget.NewRadioGroup(gptOptions, func(selected string) {
		if selected == "Ollama" {
			gptService = llm.NewOllamaService(ollamaApiUrl, ollamaGptModel)
		} else if selected == "GPT" {
			gptService = llm.NewGptService(openAiKey, chatGptApiUrl, gptModel)
		}
	})
	gptRadio.SetSelected("Ollama")

	speechToTextOptions := []string{"ffmpeg", "vosk"}
	speechToTextRadio := widget.NewRadioGroup(speechToTextOptions, func(selected string) {
		if selected == "ffmpeg" {
			speechToTextSrv = service.NewFfmpegSpeechTextService(deviceName, sampleRate, frameSize, rawFilePath, wavFilePath, channels, audioFormat, openAiKey, whisperModel, whisperApiUrl)
		} else if selected == "vosk" {
			speechToTextSrv = service.NewVoskSpeechTextService(deviceName, sampleRate, frameSize, voskAddress)
		}
	})
	speechToTextRadio.SetSelected("vosk")

	bottomButtons := container.NewHBox(start, stop, clear, gptRadio, speechToTextRadio)
	layout := container.NewBorder(infoLabel, bottomButtons, nil, nil, center)

	w.SetContent(layout)
	w.Resize(fyne.NewSize(800, 700))
	w.ShowAndRun()
}
