Echomind is my personal desktop project, a Go application built with Fyne. It's designed for discovering, streaming, and transcribing audio using `PortAudio`, `FFmpeg`, `Vosk`, and OpenAI's `Whisper`. Additionally, it uses `ChatGPT` to perform actions on the transcribed text.

## Architecture

![Echomind Architecture](docs/echomind_architecture.jpg)

# run the following

open this folder in separated vscode window don't open it under golang directory.

```
> brew install pkg-config
> brew install portaudio
> go get github.com/gordonklaus/portaudio
> brew install ffmpeg
> brew install blackhole-2ch
```

In linux fedora run the following:

```
sudo dnf install gcc libXcursor-devel libXrandr-devel mesa-libGL-devel libXi-devel libXinerama-devel libXxf86vm-devel libxkbcommon-devel wayland-devel
```

# useful commands

```
# 16000 = 16kHz (sample rate)
# -ac 1 = 1 (channels count)
# -f s16le = 16-bit (audio format)
> ffmpeg -f s16le -ar 16000 -ac 1 -i all_system_audio.raw output_mono.wav
> ffplay output.wav
```

On mac:

* Create an Aggregate Device with your speaker + mic + BlackHole input.
* Create/Use a Multi-Output Device with BlackHole + your real speakers.
* In System Settings → Sound, pick the Multi-Output for output (so you hear everything + feed BlackHole).
* In System Settings → Sound → Input, choose that Aggregate Device as your Input.
* In your Go code, pick the Aggregate Device as input (so you get mic + system audio).
* You’ll likely have 3 input(-ac 3) channels 1 for blackhole 1 for speakers 1 for mic.

# Generate the vosk grpc client

<https://github.com/alphacep/vosk-server/blob/master/grpc/stt_service.proto>

checkout the `generate.go` file:

```
cd echomind
go generate ./...

You may need to run if there are compile errors in the generated .pb.go files:
go get all
go mod tidy
go get google.golang.org/grpc@v1.64.0
go mod tidy
```

# Building Vosk Docker compatible with Apple Silicon

<https://github.com/alphacep/vosk-server/blob/master/docker/Dockerfile.kaldi-grpc-en>

```
git clone https://github.com/alphacep/vosk-server.git
cp docker/Dockerfile.kaldi-grpc-en ../Dockerfile
```

Download the `vosk-model-en-us-0.42-gigaspeech` from `https://alphacephei.com/vosk/models` and put it next to the `Dockerfile` and rename the file to `vosk-model-en-us-gigaspeech` (checkout the `COPY` command inside the docker file content showed bellow).

Open the Dockerfile in an editor. Replace the Dockerfile content with the following:

```
# Force arm64 if alphacep/kaldi-en has a multi-arch build. If it doesn't,
# Docker will either fail or fall back to QEMU. But at least this sets
# your intent that you want arm64.
FROM --platform=linux/arm64/v8 alphacep/kaldi-en:latest

# Install the Python grpcio-tools, then recompile the stt_service.proto
# so Python stt_server.py can do gRPC.
RUN pip3 install grpcio-tools \
    && cd /opt/vosk-server/grpc \
    && python3 -m grpc_tools.protoc -I. --python_out=. --grpc_python_out=. stt_service.proto

# Copy your local model folder into /opt/vosk-model-en/model inside the container.
# Make sure the path on the left matches where your model folder is relative to this Dockerfile.
COPY vosk-model-en-us-gigaspeech/ /opt/vosk-model-en/model/

# Expose port 5001 for the gRPC service
EXPOSE 5001

# Switch working directory to the gRPC scripts
WORKDIR /opt/vosk-server/grpc

# Finally, start the stt_server.py using your model path
CMD [ "python3", "./stt_server.py", "/opt/vosk-model-en/model" ]
```

now go to terminal and run the following:

```
docker build --platform=linux/arm64/v8 \
    -t my-vosk-grpc-en .

docker run -p 5001:5001 my-vosk-grpc-en
```
