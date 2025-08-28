package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"caching-proxy/server"
	pb "caching-proxy/proto"
)

func main() {
	var (
		port        = flag.Int("port", 50051, "The server port")
		metricsPort = flag.Int("metrics-port", 9090, "The metrics HTTP server port")
		redisAddr   = flag.String("redis-addr", "localhost:6379", "Redis server address")
		redisPass   = flag.String("redis-pass", "", "Redis password")
		redisDB     = flag.Int("redis-db", 0, "Redis database number")
		cacheSize   = flag.Int("cache-size", 1000, "LRU cache size")
		defaultTTL  = flag.Duration("default-ttl", 5*time.Minute, "Default cache TTL duration")
		controlURL  = flag.String("control-url", "http://localhost:8000", "Control plane URL")
	)
	flag.Parse()

	// Create proxy server
	proxyServer, err := server.NewProxyServer(*redisAddr, *redisPass, *redisDB, *cacheSize, *defaultTTL, *controlURL)
	if err != nil {
		log.Fatalf("Failed to create proxy server: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register services
	pb.RegisterProxyServiceServer(grpcServer, proxyServer)
	
	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Listen on port
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("Starting gRPC caching proxy server on port %d", *port)
	log.Printf("Starting metrics server on port %d", *metricsPort)
	log.Printf("Redis: %s, Cache size: %d, Default TTL: %v", *redisAddr, *cacheSize, *defaultTTL)
	log.Printf("Control plane: %s", *controlURL)

	// Start the proxy server
	proxyServer.Start()

	// Start metrics HTTP server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		})
		
		metricsAddr := fmt.Sprintf(":%d", *metricsPort)
		log.Printf("Metrics server listening on %s", metricsAddr)
		if err := http.ListenAndServe(metricsAddr, nil); err != nil {
			log.Fatalf("Failed to start metrics server: %v", err)
		}
	}()

	// Start gRPC server
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
