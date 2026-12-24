BINDIR ?= $(if $(shell go env GOBIN),$(shell go env GOBIN),$(shell go env GOPATH)/bin)
BINARY := iv-language-issues

.PHONY: all installdeps vet build test install mod-verify release release-this-version

all: installdeps vet build test

installdeps:
	go mod download

build:
	go build ./...

install:
	mkdir -p "$(BINDIR)"
	go build -o "$(BINDIR)/$(BINARY)" ./cmd/iv-language-issues

test:
	go test -v -race ./...

vet:
	go vet ./...

mod-verify:
	go mod verify

release release-this-version:
	./scripts/release-this-version.sh
