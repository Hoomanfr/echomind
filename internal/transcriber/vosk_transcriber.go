package transcriber

import (
	"context"
	"fmt"
	"io"
	"log"

	pb "github.com/hoomanfr/echomind/internal/remote/vosk"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// VoskTranscriber handles transcription via Vosk gRPC server
type VoskTranscriber struct {
	grpcClient pb.SttServiceClient // Updated to SttServiceClient
	conn       *grpc.ClientConn
	sampleRate int
}

// NewVoskTranscriber creates a new VoskTranscriber instance
func NewVoskTranscriber(voskAddress string, sampleRate int) (AudioTranscriber, error) {
	conn, err := grpc.NewClient(
		voskAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %v", err)
	}
	log.Printf("Connected to Vosk server at %s", voskAddress)

	return &VoskTranscriber{
		grpcClient: pb.NewSttServiceClient(conn), // Updated to NewSttServiceClient
		conn:       conn,
		sampleRate: sampleRate,
	}, nil
}

// Close cleans up the gRPC connection
func (v *VoskTranscriber) Close() error {
	if v.conn != nil {
		return v.conn.Close()
	}
	return nil
}

func (v *VoskTranscriber) Transcribe(ctx context.Context) (*string, error) {
	return nil, fmt.Errorf("transcribe method not supported by vosk transcriber")
}

func (v *VoskTranscriber) TranscribeStream(ctx context.Context, audioStream <-chan []byte) (<-chan string, error) {
	outputChan := make(chan string, 100)

	stream, err := v.grpcClient.StreamingRecognize(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to establish streaming recognize: %v", err)
	}

	// Send configuration at the start of the stream
	err = stream.Send(&pb.StreamingRecognitionRequest{
		StreamingRequest: &pb.StreamingRecognitionRequest_Config{
			Config: &pb.RecognitionConfig{
				Specification: &pb.RecognitionSpec{
					AudioEncoding:         pb.RecognitionSpec_LINEAR16_PCM,
					SampleRateHertz:       int64(v.sampleRate),
					LanguageCode:          "en-US",
					PartialResults:        true,
					SingleUtterance:       false,
					EnableWordTimeOffsets: false,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send recognition config: %v", err)
	}

	// Send audio chunks
	go func() {
		defer stream.CloseSend()
		for audio := range audioStream {
			err := stream.Send(&pb.StreamingRecognitionRequest{
				StreamingRequest: &pb.StreamingRecognitionRequest_AudioContent{
					AudioContent: audio,
				},
			})
			if err != nil {
				return
			}
		}
	}()

	// Receive transcription results
	go func() {
		defer close(outputChan)
		for {
			response, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					return
				}
				return
			}

			for _, chunk := range response.GetChunks() {
				if chunk.GetFinal() {
					for _, alt := range chunk.GetAlternatives() {
						if alt.GetText() != "" {
							outputChan <- alt.GetText()
						}
					}
				}
			}
		}
	}()

	return outputChan, nil
}
