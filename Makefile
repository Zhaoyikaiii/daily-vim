.PHONY: run build mcp recorder

GOEXE := $(shell go env GOEXE)
MCP_DIR ?= $(CURDIR)/.daily

run:
	go run . $(ARGS)

build:
	go build .

mcp: build
	go run ./cmd/install-mcp -binary "$(CURDIR)/daily-vim$(GOEXE)" -dir "$(MCP_DIR)"

recorder: build
	test "$$(go env GOOS)" = darwin
	mkdir -p ".daily/bin/Daily Vim Recorder.app/Contents/MacOS"
	cp tools/recorder/Info.plist ".daily/bin/Daily Vim Recorder.app/Contents/Info.plist"
	xcrun swiftc -parse-as-library -swift-version 5 -O tools/recorder/Recorder.swift -o ".daily/bin/Daily Vim Recorder.app/Contents/MacOS/DailyVimRecorder"
	codesign --force --sign - --identifier dev.daily-vim.recorder ".daily/bin/Daily Vim Recorder.app"
