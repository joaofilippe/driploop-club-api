
# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
BINARY_NAME=bin/driploop
MAIN_PATH=./cmd/driploop

# Setup GOPATH and air binary
AIR_BINARY=$(GOPATH)/bin/air

all: test build

build:
	$(GOBUILD) -o $(BINARY_NAME) $(MAIN_PATH)

test:
	$(GOTEST) -v ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

run:
	APP_ENV=development $(GOCMD) run $(MAIN_PATH)/*.go server

dev:
	docker compose up -d db pgadmin
	docker compose up app

lint:
	golangci-lint run

tidy:
	$(GOCMD) mod tidy

deps:
	$(GOCMD) mod download

swagger:
	$(GOCMD) run github.com/swaggo/swag/cmd/swag@latest init -g cmd/driploop/main.go --parseDependency --parseInternal

help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build       Build the project binary"
	@echo "  test        Run unit tests"
	@echo "  clean       Clean build artifacts"
	@echo "  run         Run the application server"
	@echo "  dev         Run the application server with live reload (uses docker compose up)"
	@echo "  lint        Run golangci-lint"
	@echo "  tidy        Run go mod tidy"
	@echo "  deps        Download dependencies"
