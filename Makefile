BINARY := golangarch-lint
GOLANGCI_VERSION := v2.16.0

.PHONY: build install test lint

build:
	go build -o "$(BINARY)" ./cmd/golangarch-lint

install:
	go install ./cmd/golangarch-lint

test:
	bash scripts/tests-coverage.sh

lint: build
	GOLANGCI_VERSION="$(GOLANGCI_VERSION)" bash scripts/golangci-lint.sh
	bash scripts/golangarch-lint.sh
