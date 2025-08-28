#!/bin/bash

# Demo script for the Extended gRPC Caching Proxy Service
# This script demonstrates the complete system with Redis and Control Plane

set -e

echo "🚀 Extended gRPC Caching Proxy Service Demo"
echo "=============================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if required tools are installed
check_requirements() {
    print_status "Checking requirements..."
    
    # Check Go
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go 1.21+"
        exit 1
    fi
    
    # Check Python
    if ! command -v python3 &> /dev/null; then
        print_error "Python3 is not installed. Please install Python 3.8+"
        exit 1
    fi
    
    # Check Redis
    if ! command -v redis-server &> /dev/null; then
        print_warning "Redis is not installed. The service will use in-memory cache only."
        REDIS_AVAILABLE=false
    else
        REDIS_AVAILABLE=true
        print_success "Redis found"
    fi
    
    # Check protoc
    if ! command -v protoc &> /dev/null; then
        print_warning "protoc is not installed. Please install Protocol Buffers compiler"
        exit 1
    fi
    
    print_success "Requirements check completed"
}

# Install dependencies
install_dependencies() {
    print_status "Installing dependencies..."
    
    # Install Go dependencies
    print_status "Installing Go dependencies..."
    make deps
    
    # Install Python dependencies
    print_status "Installing Python dependencies..."
    make control-plane-install
    
    # Install protobuf plugins
    print_status "Installing protobuf plugins..."
    make install-protoc
    
    print_success "Dependencies installed"
}

# Build the project
build_project() {
    print_status "Building the project..."
    make build
    print_success "Project built successfully"
}

# Start Redis (if available)
start_redis() {
    if [ "$REDIS_AVAILABLE" = true ]; then
        print_status "Starting Redis server..."
        make redis-start
        sleep 2
        
        # Test Redis connection
        if redis-cli ping &> /dev/null; then
            print_success "Redis started successfully"
        else
            print_warning "Redis failed to start, continuing with in-memory cache"
            REDIS_AVAILABLE=false
        fi
    else
        print_warning "Redis not available, using in-memory cache only"
    fi
}

# Start Control Plane
start_control_plane() {
    print_status "Starting Control Plane service..."
    
    # Start control plane in background
    cd control_plane
    python -m uvicorn main:app --host 0.0.0.0 --port 8000 --reload > ../control_plane.log 2>&1 &
    CONTROL_PLANE_PID=$!
    cd ..
    
    # Wait for control plane to start
    print_status "Waiting for Control Plane to start..."
    for i in {1..30}; do
        if curl -s http://localhost:8000/health &> /dev/null; then
            print_success "Control Plane started successfully"
            break
        fi
        if [ $i -eq 30 ]; then
            print_error "Control Plane failed to start"
            exit 1
        fi
        sleep 1
    done
}

# Create sample cache rules
create_sample_rules() {
    print_status "Creating sample cache rules..."
    
    # Rule 1: Cache user data for 5 minutes
    curl -s -X POST "http://localhost:8000/rules" \
        -H "Content-Type: application/json" \
        -d '{"url_pattern": "/api/users.*", "ttl": 300, "method": "GET"}' > /dev/null
    
    # Rule 2: Cache product data for 10 minutes
    curl -s -X POST "http://localhost:8000/rules" \
        -H "Content-Type: application/json" \
        -d '{"url_pattern": "/api/products.*", "ttl": 600, "method": "GET"}' > /dev/null
    
    # Rule 3: Cache all data endpoints for 2 minutes
    curl -s -X POST "http://localhost:8000/rules" \
        -H "Content-Type: application/json" \
        -d '{"url_pattern": "/api/data.*", "ttl": 120, "method": "*"}' > /dev/null
    
    print_success "Sample cache rules created"
    
    # Show the rules
    print_status "Current cache rules:"
    curl -s "http://localhost:8000/rules" | python3 -m json.tool
}

# Start Go Service
start_go_service() {
    print_status "Starting Go gRPC service..."
    
    if [ "$REDIS_AVAILABLE" = true ]; then
        # Start with Redis
        ./bin/server -redis-addr localhost:6379 -control-url http://localhost:8000 > go_service.log 2>&1 &
    else
        # Start with in-memory cache only
        ./bin/server -control-url http://localhost:8000 > go_service.log 2>&1 &
    fi
    
    GO_SERVICE_PID=$!
    
    # Wait for service to start
    print_status "Waiting for Go service to start..."
    sleep 3
    
    print_success "Go service started"
}

# Test the system
test_system() {
    print_status "Testing the system..."
    
    # Wait a bit for rules to be fetched
    sleep 5
    
    # Test client
    print_status "Running test client..."
    ./bin/client
    
    print_success "System test completed"
}

# Show system status
show_status() {
    echo ""
    echo "📊 System Status"
    echo "================"
    
    # Control Plane status
    if curl -s http://localhost:8000/health &> /dev/null; then
        echo -e "Control Plane: ${GREEN}RUNNING${NC} (http://localhost:8000)"
        echo "  - API Docs: http://localhost:8000/docs"
        echo "  - Health: http://localhost:8000/health"
    else
        echo -e "Control Plane: ${RED}STOPPED${NC}"
    fi
    
    # Redis status
    if [ "$REDIS_AVAILABLE" = true ] && redis-cli ping &> /dev/null; then
        echo -e "Redis: ${GREEN}RUNNING${NC} (localhost:6379)"
    else
        echo -e "Redis: ${YELLOW}NOT AVAILABLE${NC} (using in-memory cache)"
    fi
    
    # Go service status
    if ps -p $GO_SERVICE_PID > /dev/null 2>&1; then
        echo -e "Go Service: ${GREEN}RUNNING${NC} (localhost:50051)"
    else
        echo -e "Go Service: ${RED}STOPPED${NC}"
    fi
    
    echo ""
    echo "Cache Rules:"
    curl -s "http://localhost:8000/rules" | python3 -c "
import json, sys
rules = json.load(sys.stdin)
for rule in rules:
    print(f'  - {rule[\"url_pattern\"]} (TTL: {rule[\"ttl\"]}s, Method: {rule[\"method\"]})')
"
}

# Cleanup function
cleanup() {
    print_status "Cleaning up..."
    
    # Stop Go service
    if [ ! -z "$GO_SERVICE_PID" ]; then
        kill $GO_SERVICE_PID 2>/dev/null || true
    fi
    
    # Stop Control Plane
    if [ ! -z "$CONTROL_PLANE_PID" ]; then
        kill $CONTROL_PLANE_PID 2>/dev/null || true
    fi
    
    # Stop Redis
    if [ "$REDIS_AVAILABLE" = true ]; then
        make redis-stop 2>/dev/null || true
    fi
    
    print_success "Cleanup completed"
}

# Main execution
main() {
    # Set up cleanup on script exit
    trap cleanup EXIT
    
    print_status "Starting demo..."
    
    check_requirements
    install_dependencies
    build_project
    start_redis
    start_control_plane
    create_sample_rules
    start_go_service
    test_system
    show_status
    
    echo ""
    print_success "Demo completed successfully!"
    echo ""
    echo "The system is now running. You can:"
    echo "  - View API docs: http://localhost:8000/docs"
    echo "  - Check cache rules: curl http://localhost:8000/rules"
    echo "  - Test the proxy: ./bin/client"
    echo ""
    echo "Press Ctrl+C to stop all services"
    
    # Wait for user to stop
    wait
}

# Run main function
main "$@"
