# Extended gRPC Caching Proxy Service

A high-performance caching proxy service built with Go and gRPC, featuring **Redis backend cache**, **hybrid caching mode**, and a **Python FastAPI Control Plane** for dynamic cache rule management.

## 🚀 New Features

### Redis Integration
- **Hybrid Caching**: Redis as primary cache with in-memory LRU fallback
- **Automatic Fallback**: Seamlessly switches to in-memory cache if Redis is unavailable
- **Configurable Redis**: Support for Redis authentication, database selection, and connection pooling

### Control Plane Service
- **FastAPI-based**: Modern Python web framework for cache rule management
- **Dynamic Rules**: Real-time cache rule updates without service restart
- **SQLite Persistence**: Rules stored in SQLite database for persistence
- **Pattern Matching**: Regex-based URL pattern matching for flexible rule configuration

### Enhanced Caching Logic
- **Method-Aware Invalidation**: Automatic cache invalidation on POST/PUT requests
- **Dynamic TTL**: Per-URL TTL configuration based on control plane rules
- **Smart Invalidation**: Cache entries automatically invalidated when backend data changes

## 🏗️ Architecture

```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐
│   Client    │───▶│  gRPC Proxy  │───▶│   Redis    │
│             │    │   Service    │    │   Cache    │
└─────────────┘    └──────────────┘    └─────────────┘
                           │
                           ▼
                   ┌──────────────┐    ┌─────────────┐
                   │ In-Memory    │    │  FastAPI    │
                   │ LRU Cache    │    │  Control    │
                   │ (Fallback)   │    │   Plane     │
                   └──────────────┘    └─────────────┘
                                              │
                                              ▼
                                       ┌─────────────┐
                                       │   SQLite    │
                                       │   Rules     │
                                       │  Database   │
                                       └─────────────┘
```

## 📋 Prerequisites

### Go Service
- Go 1.21 or later
- Redis server (optional, falls back to in-memory)
- Protocol Buffers compiler (`protoc`)

### Control Plane
- Python 3.8 or later
- pip package manager

## 🛠️ Installation

### 1. Clone and Setup Go Service
```bash
git clone <repository-url>
cd caching-proxy

# Install Go dependencies
make deps

# Install protobuf plugins
make install-protoc
```

### 2. Setup Control Plane
```bash
# Install Python dependencies
make control-plane-install
```

### 3. Start Redis (Optional)
```bash
# Start Redis server
make redis-start

# Or manually
redis-server --daemonize yes
```

## 🚀 Quick Start

### 1. Start Control Plane
```bash
make control-plane
```
The control plane will be available at `http://localhost:8000`
- API Documentation: `http://localhost:8000/docs`
- Health Check: `http://localhost:8000/health`

### 2. Generate Protobuf Code
```bash
make proto
```

### 3. Build and Run Go Service
```bash
# Build the project
make build

# Run with Redis
make run-redis

# Or run with custom configuration
make run-redis-custom
```

### 4. Test the System
```bash
# In another terminal
make client
```

## ⚙️ Configuration

### Go Service Flags
```bash
./bin/server \
  -port 50051 \
  -redis-addr localhost:6379 \
  -redis-pass mypassword \
  -redis-db 0 \
  -cache-size 1000 \
  -default-ttl 5m \
  -control-url http://localhost:8000
```

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | 50051 | gRPC server port |
| `-redis-addr` | localhost:6379 | Redis server address |
| `-redis-pass` | "" | Redis password |
| `-redis-db` | 0 | Redis database number |
| `-cache-size` | 1000 | In-memory cache size |
| `-default-ttl` | 5m | Default cache TTL |
| `-control-url` | http://localhost:8000 | Control plane URL |

### Control Plane Configuration
The control plane uses SQLite by default. You can configure it via environment variables:
```bash
export DATABASE_URL="sqlite:///./cache_rules.db"
```

## 📊 Cache Rules Management

### Creating Cache Rules
```bash
# Create a rule for all GET requests to /api/users
curl -X POST "http://localhost:8000/rules" \
  -H "Content-Type: application/json" \
  -d '{
    "url_pattern": "/api/users.*",
    "ttl": 300,
    "method": "GET"
  }'

# Create a rule for all methods to /api/data
curl -X POST "http://localhost:8000/rules" \
  -H "Content-Type: application/json" \
  -d '{
    "url_pattern": "/api/data.*",
    "ttl": 600,
    "method": "*"
  }'
```

### Managing Rules
```bash
# List all rules
curl "http://localhost:8000/rules"

# Get specific rule
curl "http://localhost:8000/rules/1"

# Update rule
curl -X PUT "http://localhost:8000/rules/1" \
  -H "Content-Type: application/json" \
  -d '{"ttl": 900}'

# Delete rule
curl -X DELETE "http://localhost:8000/rules/1"
```

## 🔄 How It Works

### 1. Cache Rule Fetching
- Go service fetches rules from control plane every 30 seconds
- Rules are compiled into regex patterns for efficient matching
- TTL is dynamically determined based on URL pattern and HTTP method

### 2. Request Processing
- **GET Request**: Check cache → if miss, forward to backend → cache response with dynamic TTL
- **POST/PUT Request**: Forward to backend → automatically invalidate cache for same URL

### 3. Hybrid Caching
- **Primary**: Redis cache with TTL-based expiration
- **Fallback**: In-memory LRU cache if Redis is unavailable
- **Automatic**: Seamless switching between Redis and memory cache

### 4. Cache Invalidation
- Automatic invalidation on POST/PUT requests
- Pattern-based invalidation for related URLs
- TTL-based expiration for all cached entries

## 🧪 Testing

### Run Go Tests
```bash
make test
make test-coverage
```

### Test Control Plane
```bash
# Start control plane
make control-plane

# In another terminal, test endpoints
curl "http://localhost:8000/health"
curl "http://localhost:8000/rules"
```

### Test Complete System
```bash
# Terminal 1: Start control plane
make control-plane

# Terminal 2: Start Redis
make redis-start

# Terminal 3: Start Go service
make run-redis

# Terminal 4: Test client
make client
```

## 📈 Performance Considerations

### Redis Configuration
- **Connection Pool**: Configurable pool size (default: 10)
- **Timeout**: 5-second connection timeout with automatic fallback
- **TTL**: Redis-native TTL for automatic expiration

### Memory Management
- **LRU Eviction**: Automatic eviction when cache is full
- **Pattern Compilation**: Regex patterns compiled once and reused
- **Concurrent Access**: Thread-safe operations with read-write mutexes

### Control Plane
- **Rule Caching**: Rules cached in Go service for 30 seconds
- **Efficient Updates**: Only changed rules trigger updates
- **Database Indexing**: SQLite indexes on URL patterns and methods

## 🚨 Error Handling

### Redis Failures
- Automatic fallback to in-memory cache
- Graceful degradation without service interruption
- Automatic retry when Redis becomes available

### Control Plane Failures
- Service continues with last known rules
- Automatic retry every 30 seconds
- Fallback to default TTL if no rules available

### Network Failures
- HTTP client timeouts (30 seconds)
- Graceful error propagation to gRPC clients
- Automatic cache cleanup for failed requests

## 🔧 Development

### Project Structure
```
.
├── cmd/                    # Go executables
│   ├── main.go           # Server entry point
│   └── client.go         # Example client
├── server/                # Go server implementation
│   ├── server.go         # Main server logic
│   ├── cache.go          # Cache interface & implementations
│   ├── rules.go          # Rules management
│   └── server_test.go    # Unit tests
├── control_plane/         # Python FastAPI service
│   ├── main.py           # FastAPI application
│   ├── models.py         # SQLAlchemy models
│   ├── crud.py           # Database operations
│   ├── database.py       # Database configuration
│   └── requirements.txt  # Python dependencies
├── proto/                 # Protocol buffer definitions
├── go.mod                 # Go module file
├── Makefile               # Build automation
└── README_EXTENDED.md     # This file
```

### Adding New Cache Rules
1. Use the control plane API to create rules
2. Rules are automatically fetched by Go service
3. No service restart required

### Extending Cache Logic
1. Modify `server/cache.go` for new cache backends
2. Update `server/rules.go` for new rule types
3. Extend `server/server.go` for new HTTP methods

## 📚 API Reference

### Control Plane Endpoints
- `POST /rules` - Create cache rule
- `GET /rules` - List all rules
- `GET /rules/{id}` - Get specific rule
- `PUT /rules/{id}` - Update rule
- `DELETE /rules/{id}` - Delete rule
- `GET /rules/pattern/{pattern}` - Get rules by URL pattern
- `GET /rules/method/{method}` - Get rules by HTTP method

### gRPC Service
- `Get(Request) → Response` - Cached GET request
- `Post(Request) → Response` - POST request with cache invalidation

## 🐛 Troubleshooting

### Common Issues

1. **Redis Connection Failed**
   - Check Redis server status: `make redis-cli`
   - Service will automatically fall back to in-memory cache

2. **Control Plane Unreachable**
   - Check if FastAPI service is running: `curl http://localhost:8000/health`
   - Go service will use default TTL until connection restored

3. **Cache Rules Not Applied**
   - Verify rule creation: `curl http://localhost:8000/rules`
   - Check Go service logs for rule fetch errors

4. **High Memory Usage**
   - Adjust cache size: `-cache-size` flag
   - Monitor Redis memory usage: `redis-cli info memory`

### Debug Commands
```bash
# Check Redis status
make redis-cli
> info server
> info memory

# Check control plane
curl "http://localhost:8000/health"
curl "http://localhost:8000/rules"

# Monitor Go service
make run-redis
# Watch logs for cache hits/misses and rule updates
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🔗 Related

- [Go gRPC](https://grpc.io/docs/languages/go/)
- [Redis](https://redis.io/)
- [FastAPI](https://fastapi.tiangolo.com/)
- [SQLAlchemy](https://www.sqlalchemy.org/)
- [golang-lru](https://github.com/hashicorp/golang-lru)
