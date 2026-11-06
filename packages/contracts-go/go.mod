module github.com/Skirja/findme-jobfinding/packages/contracts-go

go 1.27.3

require google.golang.org/protobuf v1.36.12

require google.golang.org/grpc/cmd/protoc-gen-go-grpc v1.6.2 // indirect

tool (
	google.golang.org/grpc/cmd/protoc-gen-go-grpc
	google.golang.org/protobuf/cmd/protoc-gen-go
)
