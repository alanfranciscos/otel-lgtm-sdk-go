.PHONY: build test lint example tidy

build:
	go build -v ./...

test:
	go test -v -race ./...

lint:
	golangci-lint run

example:
	go run examples/gin/main.go

tidy:
	go mod tidy
