APP     := rig
VERSION ?= $(shell git describe --tags --dirty 2>/dev/null || echo 0.1.0-dev)
LDFLAGS := -s -w -X rig/internal/version.Version=$(VERSION)

.PHONY: all build run test fmt vet tidy lint install clean

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/rig

run: build
	./bin/$(APP)

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/rig

clean:
	rm -rf bin
