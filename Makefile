# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=api-server
BINARY_UNIX=$(BINARY_NAME)_unix

# Build
build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

# Test
test:
	$(GOTEST) -v ./...

# Clean
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run
run:
	./$(BINARY_NAME) serve

# Serve with custom port
serve:
	./$(BINARY_NAME) serve -p 8080

# Dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Cross compilation
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v .

# Docker build
docker-build:
	docker build -t $(BINARY_NAME) .

# Lint
lint:
	golangci-lint run

# Format
fmt:
	gofmt -w .

# Generate
generate:
	go generate ./...

# Show version
version:
	./$(BINARY_NAME) version

# Install
install:
	$(GOBUILD) -o $(GOPATH)/bin/$(BINARY_NAME) -v .

.PHONY: build test clean run serve deps build-linux docker-build lint fmt generate version install