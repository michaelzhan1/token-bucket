GO := go

SRC := $(shell find . -name '*.go')

.PHONY: all
all: run

run:
	$(GO) run ./cmd/main/main.go