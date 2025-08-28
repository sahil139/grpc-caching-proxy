.PHONY: proto build test run clean client

# Default target
all: proto build

# Generate protobuf Go code
proto:
	@echo "Generating protobuf code..."
	@mkdir -p proto
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/proxy.proto

# Build the project
build: proto
	@echo "Building project..."
	@go build -o bin/server cmd/main.go
	@go build -o bin/client cmd/client.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run the server
run: build
	@echo "Starting server..."
	@./bin/server

# Run the server with custom parameters
run-custom: build
	@echo "Starting server with custom parameters..."
	@./bin/server -port 50052 -cache-size 500 -default-ttl 10m

# Run the server with Redis
run-redis: build
	@echo "Starting server with Redis..."
	@./bin/server -redis-addr localhost:6379 -control-url http://localhost:8000

# Run the server with custom Redis configuration
run-redis-custom: build
	@echo "Starting server with custom Redis configuration..."
	@./bin/server -redis-addr localhost:6379 -redis-pass mypassword -redis-db 1 -control-url http://localhost:8000

# Run the client
client: build
	@echo "Running client..."
	@./bin/client

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Install protoc-gen-go and protoc-gen-go-grpc
install-protoc:
	@echo "Installing protoc plugins..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Control Plane commands
control-plane:
	@echo "Starting Python FastAPI control plane..."
	@cd control_plane && python -m uvicorn main:app --host 0.0.0.0 --port 8000 --reload

control-plane-install:
	@echo "Installing Python dependencies..."
	@cd control_plane && pip install -r requirements.txt

# Redis commands
redis-start:
	@echo "Starting Redis server..."
	@redis-server --daemonize yes

redis-stop:
	@echo "Stopping Redis server..."
	@redis-cli shutdown

redis-cli:
	@echo "Opening Redis CLI..."
	@redis-cli

# Docker Compose commands
docker-up:
	@echo "Starting all services with Docker Compose..."
	@docker-compose up -d

docker-down:
	@echo "Stopping all services..."
	@docker-compose down

docker-logs:
	@echo "Showing logs for all services..."
	@docker-compose logs -f

docker-build:
	@echo "Building all Docker images..."
	@docker-compose build

# Monitoring commands
prometheus-start:
	@echo "Starting Prometheus..."
	@docker run -d --name cache-proxy-prometheus \
		-p 9091:9090 \
		-v $(PWD)/monitoring/prometheus.yml:/etc/prometheus/prometheus.yml \
		prom/prometheus:latest

grafana-start:
	@echo "Starting Grafana..."
	@docker run -d --name cache-proxy-grafana \
		-p 3000:3000 \
		-e GF_SECURITY_ADMIN_PASSWORD=admin \
		grafana/grafana:latest

# Show help
help:
	@echo "Available targets:"
	@echo "  proto          - Generate protobuf Go code"
	@echo "  build          - Build the project"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  run            - Start the server"
	@echo "  run-custom     - Start server with custom parameters"
	@echo "  run-redis      - Start server with Redis"
	@echo "  run-redis-custom - Start server with custom Redis config"
	@echo "  client         - Run the client example"
	@echo "  control-plane  - Start Python FastAPI control plane"
	@echo "  control-plane-install - Install Python dependencies"
	@echo "  redis-start    - Start Redis server"
	@echo "  redis-stop     - Stop Redis server"
	@echo "  redis-cli      - Open Redis CLI"
	@echo "  docker-up      - Start all services with Docker Compose"
	@echo "  docker-down    - Stop all services"
	@echo "  docker-logs    - Show logs for all services"
	@echo "  docker-build   - Build all Docker images"
	@echo "  prometheus-start - Start Prometheus monitoring"
	@echo "  grafana-start  - Start Grafana dashboard"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Install dependencies"
	@echo "  install-protoc - Install protobuf plugins"
	@echo "  help           - Show this help message"
