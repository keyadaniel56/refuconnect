.PHONY: run build test tidy fmt

run:
	/usr/local/go/bin/go run ./cmd/api

build:
	/usr/local/go/bin/go build -o bin/api ./cmd/api

test:
	/usr/local/go/bin/go test ./...

tidy:
	/usr/local/go/bin/go mod tidy

fmt:
	/usr/local/go/bin/go fmt ./...
