.PHONY: run build test vet fmt

BINARY := bedrock-training

run:
	go run .

build:
	CGO_ENABLED=0 go build -trimpath -o bin/$(BINARY) .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...
