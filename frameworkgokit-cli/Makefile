.PHONY: build install test

build:
	go build -o frameworkgokit .

install:
	go install

test:
	go test -v ./...

lint:
	golangci-lint run
