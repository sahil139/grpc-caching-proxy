# 🚀 gRPC Caching Proxy Service

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://docker.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

A high-performance, production-ready caching proxy service built with **Go gRPC**, **Redis**, **FastAPI**, and **React**. Features intelligent caching with automatic invalidation, real-time monitoring, and a beautiful dashboard.

## ✨ Features

- **🚀 High-Performance**: Built with Go gRPC for maximum throughput
- **💾 Smart Caching**: LRU cache with configurable TTL and automatic invalidation
- **🔧 Control Plane**: FastAPI-based management interface for cache rules
- **📊 Real-time Monitoring**: Prometheus metrics + Grafana dashboards
- **🎨 Modern Dashboard**: React-based UI for monitoring and management
- **🐳 Docker Ready**: Complete containerized setup with docker-compose
- **📈 Metrics Collection**: Comprehensive request/cache performance tracking
- **🔄 Cache Invalidation**: Intelligent cache management for POST requests

## Features

- **gRPC Server**: Implements `ProxyService` with `Get` and `Post` methods
- **LRU Cache**: In-memory caching with configurable TTL (Time To Live)
- **Smart Caching**: GET requests are cached, POST requests invalidate cache
- **Thread-Safe**: Concurrent access with read-write mutex protection
- **Configurable**: Adjustable cache size, TTL, and server port
- **Comprehensive Testing**: Unit tests covering all major scenarios

## 🚀 Quick Start

### Option 1: Docker Compose (Recommended)
```bash
# Clone and start everything
git clone <your-repo-url>
cd caching-proxy
docker compose up -d

# Access services
Dashboard: http://localhost:3001
Grafana: http://localhost:3000 (admin/admin)
Prometheus: http://localhost:9091
Control Plane: http://localhost:8000/docs

# Test the system
docker compose exec go-proxy ./client
```

### Option 2: Local Development
```bash
# Prerequisites: Go 1.21+, Python 3.8+, Node.js 16+
make proto
make build
make run
```

## 🏗️ Architecture

```
Client → gRPC → ProxyService → Cache (LRU + TTL)
                    ↓
                HTTP Client → Backend API
```

### Request Flow

1. **GET Request**:
   - Check cache first
   - If hit: return cached response
   - If miss: forward to backend, cache result, return response

2. **POST Request**:
   - Forward directly to backend
   - Invalidate cache entry for the same URL

## Prerequisites

- Go 1.21 or later
- Protocol Buffers compiler (`protoc`)
- Go protobuf plugins

## Installation

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd caching-proxy
   ```

2. **Install dependencies**:
   ```bash
   go mod download
   go mod tidy
   ```

3. **Install protobuf plugins** (if not already installed):
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

## Quick Start

### 1. Generate Protobuf Code
```bash
make proto
```

### 2. Build the Project
```bash
make build
```

### 3. Start the Server
```bash
make run
```

The server will start on port 50051 by default.

### 4. Test with Client
In another terminal:
```bash
make client
```

## Configuration

The server supports the following command-line flags:

- `-port`: Server port (default: 50051)
- `-cache-size`: LRU cache size (default: 1000)
- `-ttl`: Cache TTL duration (default: 5m)

Example:
```bash
./bin/server -port 50052 -cache-size 500 -ttl 10m
```

## API Reference

### ProxyService

#### Get(Request) → Response
- **Purpose**: Retrieve cached response or forward request to backend
- **Caching**: Automatically caches successful responses
- **Returns**: HTTP response with `cached` flag indicating cache status

#### Post(Request) → Response
- **Purpose**: Forward request to backend and invalidate cache
- **Caching**: Invalidates cache entry for the same URL
- **Returns**: HTTP response from backend

### Message Types

#### Request
```protobuf
message Request {
  string method = 1;  // HTTP method (GET, POST, etc.)
  string url = 2;     // Target URL
  bytes body = 3;     // Request body
}
```

#### Response
```protobuf
message Response {
  int32 status_code = 1;           // HTTP status code
  map<string, string> headers = 2; // Response headers
  bytes body = 3;                  // Response body
  bool cached = 4;                 // Whether response was from cache
}
```

## Development

### Project Structure
```
.
├── cmd/
│   ├── main.go      # Server entry point
│   └── client.go    # Example client
├── server/
│   ├── server.go    # Main server implementation
│   └── server_test.go # Unit tests
├── proto/
│   └── proxy.proto  # Protocol buffer definitions
├── go.mod           # Go module file
├── Makefile         # Build automation
└── README.md        # This file
```

### Running Tests
```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

### Available Make Commands
- `make proto` - Generate protobuf code
- `make build` - Build the project
- `make test` - Run tests
- `make run` - Start the server
- `make client` - Run the client example
- `make clean` - Clean build artifacts
- `make help` - Show all available commands

## Testing

The project includes comprehensive unit tests covering:

-  Cache hit scenarios
-  Cache miss scenarios
-  Cache expiration
-  Cache invalidation on POST
-  Error handling
-  LRU cache size limits
-  Concurrent access safety

## Performance Considerations

- **Cache Size**: Adjust based on available memory and expected workload
- **TTL**: Balance between freshness and performance
- **HTTP Client Timeout**: Configurable timeout for backend requests
- **Concurrent Access**: Read-write mutex for thread-safe operations

## Error Handling

- Graceful handling of network failures
- Automatic cache cleanup for expired entries
- Proper error propagation to gRPC clients
- HTTP client timeout protection

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License.

## Example Usage

### Go Client
```go
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := pb.NewProxyServiceClient(conn)

// GET request (will be cached)
resp, err := client.Get(ctx, &pb.Request{
    Method: "GET",
    Url:    "https://api.example.com/data",
    Body:   []byte{},
})

// POST request (invalidates cache)
resp, err := client.Post(ctx, &pb.Request{
    Method: "POST",
    Url:    "https://api.example.com/data",
    Body:   []byte(`{"key": "value"}`),
})
```

### Using gRPC CLI tools
```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services
grpcurl -plaintext localhost:50051 list

# Call Get method
grpcurl -plaintext -d '{"method": "GET", "url": "https://httpbin.org/json"}' \
  localhost:50051 proxy.ProxyService/Get
```
