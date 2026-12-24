.PHONY: all vet test install build

all: install vet build test

installdeps:
	go mod download

build:
	go build  ./...

test:
	go test -v -race ./...

vet:
	go vet ./...

mod-verify:
	go mod verify
