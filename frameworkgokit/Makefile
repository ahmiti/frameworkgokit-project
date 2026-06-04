.PHONY: test lint build install

test:
	go test -race -coverprofile=coverage.out ./...

lint:
	golangci-lint run

build:
	go build -o bin/frameworkgokit ./...

install:
	go install ./...

mod:
	go mod tidy
	go mod download
