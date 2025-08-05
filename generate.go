package generate

//go:generate protoc --go_out=internal/remote/vosk --go_opt=paths=source_relative --go-grpc_out=internal/remote/vosk --go-grpc_opt=paths=source_relative -Ithird_party/proto/vosk third_party/proto/vosk/vosk_service.proto
