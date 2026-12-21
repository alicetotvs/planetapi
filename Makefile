.PHONY: build
build:
	go build -o planetapi ./cmd

# Install with: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
lint:
	golangci-lint run ./...