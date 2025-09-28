.PHONY: build run test clean docker-build docker-run docker-stop migrate-up migrate-down

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
BINARY_NAME=star_blog
WORKER_BINARY=worker

# Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./
	$(GOBUILD) -o $(WORKER_BINARY) -v ./cmd/worker.go

# Run the application
run:
	$(GOBUILD) -o $(BINARY_NAME) -v ./
	./$(BINARY_NAME)

# Run the worker
run-worker:
	$(GOBUILD) -o $(WORKER_BINARY) -v ./cmd/worker.go
	./$(WORKER_BINARY)

# Test the application
test:
	$(GOTEST) -v ./...

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(WORKER_BINARY)

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Build Docker image
docker-build:
	docker-compose build

# Run with Docker Compose
docker-run:
	docker-compose up -d

# Stop Docker containers
docker-stop:
	docker-compose down

# View logs
docker-logs:
	docker-compose logs -f

# Database migration up
migrate-up:
	migrate -path migrations -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)" up

# Database migration down
migrate-down:
	migrate -path migrations -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)" down

# Create .env file from example
env:
	cp .env.example .env

# Install migration tool
install-migrate:
	curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz | tar xvz
	sudo mv migrate /usr/local/bin/

# Development setup
dev-setup: env deps
	@echo "Development environment setup complete"
	@echo "1. Update .env file with your configuration"
	@echo "2. Create your MySQL database"
	@echo "3. Run 'make migrate-up' to create tables"
	@echo "4. Run 'make run' to start the server"

# Production deployment
deploy: docker-build docker-run
	@echo "Production deployment complete"