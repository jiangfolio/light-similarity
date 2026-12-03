.PHONY: build build-cli test tidy run proto

APP=light-similarity
BIN_DIR=bin

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP) .

build-cli:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP)-cli ./cmd/light-similarity

test:
	go test ./...

tidy:
	go mod tidy

run: build
	./$(BIN_DIR)/$(APP) -f etc/similarity.yaml

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pb/similarity.proto
