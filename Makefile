.PHONY: all vet test install build

all: install vet build test

install:
	go mod download

build:
	go build  ./...

test:
	go test -v -race ./...

vet:
	go vet ./...

mod-verify:
	go mod verify
