.PHONY: build test lint install clean

build:
	go build -o bin/reikirays-pp-cli ./cmd/reikirays-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/reikirays-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/reikirays-pp-mcp ./cmd/reikirays-pp-mcp

install-mcp:
	go install ./cmd/reikirays-pp-mcp

build-all: build build-mcp
