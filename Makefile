APP_NAME = distributed-scheduler
GO = go
BUILD_DIR = ./bin

.PHONY: all build run test clean

all: build

build:
	$(GO) build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

run:
	$(GO) run ./cmd/api

test:
	$(GO) test ./... -v

clean:
	rm -rf $(BUILD_DIR)

docker-build:
	docker build -t $(APP_NAME) .
