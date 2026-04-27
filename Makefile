.PHONY: run swagger build test lint

run:
	go run ./cmd/server

swagger:
	swag init -g cmd/server/main.go -o ./swagger

build:
	go build -o bin/mongo-admin ./cmd/server

test:
	go test ./...

lint:
	golangci-lint run
