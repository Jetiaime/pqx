VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

.PHONY: build test lint generate install release

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pqx ./cmd/pqx

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

generate:
	go run testdata/generate.go

install:
	go install -ldflags "-X main.version=$(VERSION)" ./cmd/pqx

release:
	goreleaser release --clean
