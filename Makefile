.PHONY: run build mcp

GOEXE := $(shell go env GOEXE)
MCP_DIR ?= $(CURDIR)/.daily

run:
	go run . $(ARGS)

build:
	go build .

mcp: build
	go run ./cmd/install-mcp -binary "$(CURDIR)/daily-vim$(GOEXE)" -dir "$(MCP_DIR)"
