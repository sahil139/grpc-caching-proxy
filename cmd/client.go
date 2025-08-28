package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "caching-proxy/proto"
)

func main() {
	// Connect to gRPC server
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create client
	client := pb.NewProxyServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Example: GET request (will be cached)
	fmt.Println("=== Testing GET request (cache miss) ===")
	getReq := &pb.Request{
		Method: "GET",
		Url:    "https://httpbin.org/json",
		Body:   []byte{},
	}

	resp1, err := client.Get(ctx, getReq)
	if err != nil {
		log.Fatalf("Failed to call Get: %v", err)
	}
	fmt.Printf("Response Status: %d\n", resp1.StatusCode)
	fmt.Printf("Response Cached: %t\n", resp1.Cached)
	fmt.Printf("Response Body: %s\n", string(resp1.Body)[:100]) // Show first 100 chars

	// Example: GET request again (should hit cache)
	fmt.Println("\n=== Testing GET request (cache hit) ===")
	resp2, err := client.Get(ctx, getReq)
	if err != nil {
		log.Fatalf("Failed to call Get: %v", err)
	}
	fmt.Printf("Response Status: %d\n", resp2.StatusCode)
	fmt.Printf("Response Cached: %t\n", resp2.Cached)
	fmt.Printf("Response Body: %s\n", string(resp2.Body)[:100])

	// Example: POST request (will invalidate cache)
	fmt.Println("\n=== Testing POST request (invalidates cache) ===")
	postReq := &pb.Request{
		Method: "POST",
		Url:    "https://httpbin.org/post",
		Body:   []byte(`{"test": "data"}`),
	}

	resp3, err := client.Post(ctx, postReq)
	if err != nil {
		log.Fatalf("Failed to call Post: %v", err)
	}
	fmt.Printf("Response Status: %d\n", resp3.StatusCode)
	fmt.Printf("Response Cached: %t\n", resp3.Cached)
	fmt.Printf("Response Body: %s\n", string(resp3.Body)[:100])

	// Example: GET request after POST (should miss cache due to invalidation)
	fmt.Println("\n=== Testing GET request after POST (cache miss due to invalidation) ===")
	resp4, err := client.Get(ctx, getReq)
	if err != nil {
		log.Fatalf("Failed to call Get: %v", err)
	}
	fmt.Printf("Response Status: %d\n", resp4.StatusCode)
	fmt.Printf("Response Cached: %t\n", resp4.Cached)
	fmt.Printf("Response Body: %s\n", string(resp4.Body)[:100])

	fmt.Println("\n=== Test completed successfully! ===")
}
