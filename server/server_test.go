package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "caching-proxy/proto"
)

func TestNewProxyServer(t *testing.T) {
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)
	assert.NotNil(t, server)
	assert.Equal(t, 5*time.Minute, server.ttl)
}

func TestProxyServer_Get_CacheMiss(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer ts.Close()

	// Create proxy server
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)

	// Test GET request
	req := &pb.Request{
		Method: "GET",
		Url:    ts.URL,
		Body:   []byte{},
	}

	ctx := context.Background()
	resp, err := server.Get(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, int32(http.StatusOK), resp.StatusCode)
	assert.Equal(t, `{"message": "test"}`, string(resp.Body))
	assert.False(t, resp.Cached)
	assert.Equal(t, "application/json", resp.Headers["Content-Type"])
}

func TestProxyServer_Get_CacheHit(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer ts.Close()

	// Create proxy server
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)

	// First request - should cache
	req := &pb.Request{
		Method: "GET",
		Url:    ts.URL,
		Body:   []byte{},
	}

	ctx := context.Background()
	resp1, err := server.Get(ctx, req)
	require.NoError(t, err)
	assert.False(t, resp1.Cached)

	// Second request - should hit cache
	resp2, err := server.Get(ctx, req)
	require.NoError(t, err)
	assert.True(t, resp2.Cached)
	assert.Equal(t, resp1.StatusCode, resp2.StatusCode)
	assert.Equal(t, resp1.Body, resp2.Body)
}

func TestProxyServer_Get_CacheExpired(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer ts.Close()

	// Create proxy server with very short TTL
	server, err := NewProxyServer(100, 1*time.Millisecond)
	require.NoError(t, err)

	// First request - should cache
	req := &pb.Request{
		Method: "GET",
		Url:    ts.URL,
		Body:   []byte{},
	}

	ctx := context.Background()
	resp1, err := server.Get(ctx, req)
	require.NoError(t, err)
	assert.False(t, resp1.Cached)

	// Wait for cache to expire
	time.Sleep(10 * time.Millisecond)

	// Second request - should miss cache due to expiration
	resp2, err := server.Get(ctx, req)
	require.NoError(t, err)
	assert.False(t, resp2.Cached)
}

func TestProxyServer_Post_InvalidatesCache(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer ts.Close()

	// Create proxy server
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)

	// First, cache a GET response
	getReq := &pb.Request{
		Method: "GET",
		Url:    ts.URL,
		Body:   []byte{},
	}

	ctx := context.Background()
	resp1, err := server.Get(ctx, getReq)
	require.NoError(t, err)
	assert.False(t, resp1.Cached)

	// Verify it's cached
	resp2, err := server.Get(ctx, getReq)
	require.NoError(t, err)
	assert.True(t, resp2.Cached)

	// Now POST to the same URL - should invalidate cache
	postReq := &pb.Request{
		Method: "POST",
		Url:    ts.URL,
		Body:   []byte(`{"data": "new"}`),
	}

	resp3, err := server.Post(ctx, postReq)
	require.NoError(t, err)
	assert.False(t, resp3.Cached)

	// Verify cache is invalidated
	resp4, err := server.Get(ctx, getReq)
	require.NoError(t, err)
	assert.False(t, resp4.Cached)
}

func TestProxyServer_Post_ForwardsRequest(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read request body
		body, _ := io.ReadAll(r.Body)
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"received": "` + string(body) + `"}`))
	}))
	defer ts.Close()

	// Create proxy server
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)

	// Test POST request
	req := &pb.Request{
		Method: "POST",
		Url:    ts.URL,
		Body:   []byte(`{"test": "data"}`),
	}

	ctx := context.Background()
	resp, err := server.Post(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, int32(http.StatusCreated), resp.StatusCode)
	assert.Contains(t, string(resp.Body), `{"test": "data"}`)
	assert.False(t, resp.Cached)
}

func TestProxyServer_Get_ErrorHandling(t *testing.T) {
	// Create proxy server
	server, err := NewProxyServer(100, 5*time.Minute)
	require.NoError(t, err)

	// Test with invalid URL
	req := &pb.Request{
		Method: "GET",
		Url:    "http://invalid-url-that-does-not-exist.com",
		Body:   []byte{},
	}

	ctx := context.Background()
	resp, err := server.Get(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestProxyServer_CacheSizeLimit(t *testing.T) {
	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer ts.Close()

	// Create proxy server with small cache size
	server, err := NewProxyServer(2, 5*time.Minute)
	require.NoError(t, err)

	// Make 3 requests to different URLs
	urls := []string{
		ts.URL + "/1",
		ts.URL + "/2",
		ts.URL + "/3",
	}

	for i, url := range urls {
		req := &pb.Request{
			Method: "GET",
			Url:    url,
			Body:   []byte{},
		}

		ctx := context.Background()
		resp, err := server.Get(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, int32(http.StatusOK), resp.StatusCode)

		// Verify cache hit for current request
		resp2, err := server.Get(ctx, req)
		require.NoError(t, err)
		assert.True(t, resp2.Cached)

		// If this is the third request, the first one should be evicted
		if i == 2 {
			req1 := &pb.Request{
				Method: "GET",
				Url:    urls[0],
				Body:   []byte{},
			}
			resp3, err := server.Get(ctx, req1)
			require.NoError(t, err)
			assert.False(t, resp3.Cached) // Should miss cache due to eviction
		}
	}
}
