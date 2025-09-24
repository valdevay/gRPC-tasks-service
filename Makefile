.PHONY: build run clean test

# Build the application
build:
	go build -o bin/tasks-service ./cmd/server

# Run the application
run:
	go run ./cmd/server

# Run with environment variables
run-env:
	export $$(cat config.env | xargs) && go run ./cmd/server

# Clean build artifacts
clean:
	rm -rf bin/

# Run tests
test:
	go test ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Generate protobuf files (if needed)
proto:
	protoc --go_out=. --go-grpc_out=. proto/proto/tasks/task.proto
	protoc --go_out=. --go-grpc_out=. proto/proto/users/user.proto
