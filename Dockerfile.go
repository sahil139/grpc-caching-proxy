# Build stage
FROM golang:1.21-alpine AS builder

# Install protoc and required tools
RUN apk add --no-cache protobuf protobuf-dev make git

# Install Go protobuf plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0 \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

# Ensure Go bin is on PATH (usually already is in the base image)
ENV PATH="/go/bin:${PATH}"

# Set working directory
WORKDIR /app

# Copy go mod file (go.sum may not exist locally yet)
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Generate protobuf code
RUN make proto

# Ensure module dependencies are resolved (after proto generation introduces imports)
RUN go mod tidy

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/client cmd/client.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binaries from builder stage
COPY --from=builder /app/bin/server .
COPY --from=builder /app/bin/client .

# Expose ports
EXPOSE 50051 9090

# Run the server
CMD ["./server"]
