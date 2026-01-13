VERSION := $(shell git describe --tags --always --dirty)
COMMIT := $(shell git rev-parse --short HEAD)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X 'kbunny/cmd.Version=$(VERSION)' -X 'kbunny/cmd.Commit=$(COMMIT)' -X 'kbunny/cmd.Date=$(DATE)'

all: build

build:
	go build -ldflags="$(LDFLAGS)" -o bin/kbunny main.go

test:
	go test ./...

lint:
	go vet ./...

clean:
	rm -rf bin/

install: build
	mkdir -p ~/.local/bin
	cp bin/kbunny ~/.local/bin/kbunny
	chmod +x ~/.local/bin/kbunny
