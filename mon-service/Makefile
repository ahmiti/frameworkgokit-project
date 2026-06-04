.PHONY: dev test build docker

dev:
	go run cmd/server/main.go

test:
	go test -race ./...

build:
	go build -o bin/server cmd/server/main.go

docker:
	docker build -t $(shell basename $(CURDIR)):latest .
