export GO111MODULE=on

ifeq (,$(shell go env GOBIN))
	GOBIN=$(shell go env GOPATH)/bin
else
	GOBIN=$(shell go env GOBIN)
endif

BINARY := dpilot
PKG := ./cmd/dpilot
OUT_DIR := bin

# Discover VCS info and build metadata. Values can be overridden by environment.
GIT_COMMIT := $(shell git rev-parse --short=7 HEAD 2>/dev/null || echo unknown)
GIT_BRANCH := $(shell git symbolic-ref --short -q HEAD 2>/dev/null || git rev-parse --short=7 HEAD 2>/dev/null || echo unknown)
# BIN_VERSION can be provided via environment (e.g. VERSION=1.2.3). Fallback to git describe or 'dev'.
BIN_VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
# Build date in UTC with the format YYYYMMDDhhmmss (e.g. 20251229155230)
BUILD_DATE := $(shell date -u +%Y%m%d%H%M%S)

# LDFLAGS target the package variables in github.com/sohu-mptc/dpilot/server/pkg/utils/version
LDFLAGS := -X github.com/sohu-mptc/dpilot/server/pkg/utils/version.gitCommit=$(GIT_COMMIT) \
	-X github.com/sohu-mptc/dpilot/server/pkg/utils/version.gitBranch=$(GIT_BRANCH) \
	-X github.com/sohu-mptc/dpilot/server/pkg/utils/version.buildDate=$(BUILD_DATE) \
	-X github.com/sohu-mptc/dpilot/server/pkg/utils/version.binName=$(BINARY) \
	-X github.com/sohu-mptc/dpilot/server/pkg/utils/version.binVersion=$(BIN_VERSION)

.DEFAULT_GOAL := help

.PHONY: help build install fmt vet lint test coverage tidy vendor mod-download release clean all

help:
	@echo "Makefile targets:"
	@echo "  help           Show this help"
	@echo "  build          Build $(BINARY) into $(OUT_DIR)/"
	@echo "  install        go install the main package"
	@echo "  fmt            Run go fmt on the codebase"
	@echo "  vet            Run go vet"
	@echo "  lint           Run golangci-lint if installed (skips otherwise)"
	@echo "  test           Run unit tests (and vet)"
	@echo "  coverage       Generate coverage report (cover.out -> cover.html)"
	@echo "  tidy           Run go mod tidy"
	@echo "  vendor         Create vendor folder (go mod vendor)"
	@echo "  mod-download   Download modules (go mod download)"
	@echo "  release        Cross-build for common platforms (linux/darwin/windows)"
	@echo "  clean          Remove build artifacts"

all: build

# Build the main binary.
build: mod-download fmt vet
	@mkdir -p $(OUT_DIR)
	@echo "Building $(BINARY)"
	go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/$(BINARY) $(PKG)

install: fmt vet
	go install $(PKG)

fmt:
	@echo "Running go fmt"
	gofmt -s -w .

vet:
	@echo "Running go vet"
	go vet ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not found, skipping lint (install it for stricter checks)"; exit 0; }
	golangci-lint run ./...

test: vet
	@echo "Running tests"
	go test ./... -coverprofile cover.out

coverage: test
	@if [ -f cover.out ]; then \
		go tool cover -html=cover.out -o cover.html && echo "Coverage report: cover.html"; \
	else \
		echo "No cover.out found; run make test first"; \
	fi

# Ensure modules are downloaded
mod-download:
	go mod download

tidy:
	go mod tidy

vendor:
	go mod vendor

# Simple cross-build helper (not exhaustive)
release: tidy
	@echo "Building release binaries"
	mkdir -p $(OUT_DIR)/release
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/release/$(BINARY)-linux-amd64 $(PKG)
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/release/$(BINARY)-darwin-amd64 $(PKG)
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/release/$(BINARY)-windows-amd64.exe $(PKG)

clean:
	rm -rf $(OUT_DIR) cover.out cover.html vendor

# Backwards compatibility: old target name
os: build
