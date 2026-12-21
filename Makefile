GO ?= go
# If someone has go 1.18, they might run:
# GO=/usr/lib/go-1.26/bin/go make run-server

.PHONY: install build run-server

install:
	$(GO) mod download

build:
	$(GO) build -o bin/server ./sources/server

run-server:
	$(GO) run ./sources/server

lint:
	
clean:
	