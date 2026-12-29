# SPDX-License-Identifier: GPL-2.0-only

VERSION ?= $(shell git describe --tags --dirty 2>/dev/null || echo v0.0.1-dev)
COMMIT  ?= $(shell git rev-parse HEAD 2>/dev/null || echo unknown)
LDFLAGS := -X github.com/seanmcadam/octovpn/internal/version.Version=$(VERSION) \
	-X github.com/seanmcadam/octovpn/internal/version.Commit=$(COMMIT)

.PHONY: build test vet fmt generate

build:
	go build -ldflags "$(LDFLAGS)" -o octovpn ./cmd/octovpn
	go build -ldflags "$(LDFLAGS)" -o octovpncfg ./cmd/octovpncfg
	go build -ldflags "$(LDFLAGS)" -o octovpn-peer ./cmd/octovpn-peer

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

generate:
	go generate ./internal/msgcode
