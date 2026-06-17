.PHONY: proto build run tidy

PROTO_DIR   := proto
OUT_DIR     := pb

proto:
	@which protoc > /dev/null || (echo "protoc not found, run: brew install protobuf" && exit 1)
	@which protoc-gen-go > /dev/null || go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
	@which protoc-gen-go-grpc > /dev/null || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0
	mkdir -p $(OUT_DIR)
	protoc \
		--go_out=. \
		--go_opt=module=github.com/agaraman0/github-search \
		--go-grpc_out=. \
		--go-grpc_opt=module=github.com/agaraman0/github-search \
		$(PROTO_DIR)/search.proto

tidy:
	go mod tidy

build: proto tidy
	go build ./...

run:
	go run ./cmd/server
