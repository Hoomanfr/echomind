package audio

import (
	"context"
	"fmt"

	portaudio "github.com/gordonklaus/portaudio"
)

type AudioStreamer interface {
	Start(context.Context) (<-chan []byte, error)
}

type portAudioStreamer struct {
	deviceName string
	sampleRate int
	frameSize  int
}

func NewPortAudioStreamer(deviceName string, sampleRate int, frameSize int) AudioStreamer {
	return &portAudioStreamer{
		deviceName: deviceName,
		sampleRate: sampleRate,
		frameSize:  frameSize,
	}
}

func (p *portAudioStreamer) Start(ctx context.Context) (<-chan []byte, error) {
	ch := make(chan []byte, 100) // Buffered channel

	go func() {
		defer close(ch)
		err := portaudio.Initialize()
		if err != nil {
			fmt.Println("error initializing portaudio:", err)
			return
		}
		defer portaudio.Terminate()

		devices, err := portaudio.Devices()
		if err != nil {
			fmt.Println("error getting devices:", err)
			return
		}
		var dev *portaudio.DeviceInfo
		for i, device := range devices {
			fmt.Printf("[%d] Name: %s | DefaultSampleRate: %f | InCh: %d | OutCh: %d\n",
				i, device.Name, device.DefaultSampleRate, device.MaxInputChannels, device.MaxOutputChannels)
			if device.Name == p.deviceName {
				dev = device
			}
		}
		if dev == nil {
			fmt.Printf("device %s not found in device list\n", p.deviceName)
			return
		}

		// Use all input channels from the aggregate device
		params := portaudio.StreamParameters{
			Input: portaudio.StreamDeviceParameters{
				Device:   dev,
				Channels: dev.MaxInputChannels,
				Latency:  dev.DefaultHighInputLatency,
			},
			SampleRate:      float64(p.sampleRate),
			FramesPerBuffer: p.frameSize,
		}

		// Buffer for all channels
		inBuf := make([]int16, int16(p.frameSize)*int16(dev.MaxInputChannels)) // e.g., 1536 samples for 3 channels
		monoBuf := make([]int16, int16(p.frameSize))                           // Mono output for Vosk

		stream, err := portaudio.OpenStream(params, inBuf)
		if err != nil {
			fmt.Println("error opening stream:", err)
			return
		}
		defer stream.Close()

		err = stream.Start()
		if err != nil {
			fmt.Println("error starting stream:", err)
			return
		}
		defer stream.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				if err := stream.Read(); err != nil {
					fmt.Println("error reading stream:", err)
					return
				}
				// Mix multi-channel audio into mono by averaging
				for i := 0; i < p.frameSize; i++ {
					var sum int32
					for ch := 0; ch < int(dev.MaxInputChannels); ch++ {
						sum += int32(inBuf[i*int(dev.MaxInputChannels)+ch])
					}
					monoBuf[i] = int16(sum / int32(dev.MaxInputChannels))
				}
				ch <- int16ToBytes(monoBuf)
			}
		}
	}()
	return ch, nil
}

func int16ToBytes(samples []int16) []byte {
	buf := make([]byte, len(samples)*2)
	for i, s := range samples {
		buf[2*i] = byte(s)
		buf[2*i+1] = byte(s >> 8)
	}
	return buf
}
