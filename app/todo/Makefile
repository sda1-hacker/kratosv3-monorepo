VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "v1.0.0")

.PHONY: config ent wire build all

config:
	buf generate --template buf.gen.config.yaml

ent:
	go generate ./internal/data/ent

wire:
	wire ./cmd/todo

build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/todo ./cmd/todo

all: config ent wire
