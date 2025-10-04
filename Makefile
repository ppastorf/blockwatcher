BINARY_NAME=blockwatcher
MAIN_PATH=cmd/blockwatcher/main.go
PORT?=8080
NODES_CONFIG_DIR=config/nodes

.PHONY: *

build:
	go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

run:
	PORT=$(PORT) NODES_CONFIG_DIR=$(NODES_CONFIG_DIR) go run $(MAIN_PATH)

build-run: build
	PORT=$(PORT) NODES_CONFIG_DIR=$(NODES_CONFIG_DIR) ./bin/$(BINARY_NAME)

docker-build:
	docker build . -t $(BINARY_NAME) -f Dockerfile

docker-run:
	docker run -p $(PORT):$(PORT) -v ./$(NODES_CONFIG_DIR):/root/config/nodes $(BINARY_NAME)

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/*
	@echo "Clean complete"

dependencies:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed"