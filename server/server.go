package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	pb "caching-proxy/proto"
)

// ProxyServer implements the ProxyService
type ProxyServer struct {
	pb.UnimplementedProxyServiceServer
	cache        CacheInterface
	rulesManager *RulesManager
	client       *http.Client
	metrics      *MetricsRecorder
	mu           sync.RWMutex
}

// NewProxyServer creates a new proxy server instance
func NewProxyServer(redisAddr, redisPassword string, redisDB int, cacheSize int, defaultTTL time.Duration, controlURL string) (*ProxyServer, error) {
	// Create hybrid cache
	cache, err := NewHybridCache(redisAddr, redisPassword, redisDB, cacheSize, defaultTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to create cache: %w", err)
	}

	// Create rules manager
	rulesManager := NewRulesManager(controlURL)

	// Create metrics recorder
	metrics := NewMetricsRecorder()

	return &ProxyServer{
		cache:        cache,
		rulesManager: rulesManager,
		metrics:      metrics,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Get handles GET requests with caching
func (s *ProxyServer) Get(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	start := time.Now()
	
	// Check cache first
	if cached, found := s.getFromCache(ctx, req.Url); found {
		// Record cache hit
		s.metrics.RecordCacheHit("hybrid", s.getURLPattern(req.Url))
		s.metrics.RecordRequestCount("GET", s.getURLPattern(req.Url), int(cached.StatusCode))
		s.metrics.RecordRequestLatency("GET", s.getURLPattern(req.Url), int(cached.StatusCode), time.Since(start))
		return cached, nil
	}

	// Record cache miss
	s.metrics.RecordCacheMiss("hybrid", s.getURLPattern(req.Url))

	// Cache miss - forward to backend
	response, err := s.forwardRequest(req)
	if err != nil {
		s.metrics.RecordRequestCount("GET", s.getURLPattern(req.Url), 500)
		s.metrics.RecordRequestLatency("GET", s.getURLPattern(req.Url), 500, time.Since(start))
		return nil, err
	}

	// Cache the response with dynamic TTL
	s.cacheResponse(ctx, req.Url, response, req.Method)

	// Record successful request
	s.metrics.RecordRequestCount("GET", s.getURLPattern(req.Url), int(response.StatusCode))
	s.metrics.RecordRequestLatency("GET", s.getURLPattern(req.Url), int(response.StatusCode), time.Since(start))

	return response, nil
}

// Post handles POST requests and invalidates cache
func (s *ProxyServer) Post(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	start := time.Now()
	
	// Forward to backend directly
	response, err := s.forwardRequest(req)
	if err != nil {
		s.metrics.RecordRequestCount("POST", s.getURLPattern(req.Url), 500)
		s.metrics.RecordRequestLatency("POST", s.getURLPattern(req.Url), 500, time.Since(start))
		return nil, err
	}

	// Invalidate cache entry if it exists
	s.invalidateCache(ctx, req.Url)

	// Record successful request
	s.metrics.RecordRequestCount("POST", s.getURLPattern(req.Url), int(response.StatusCode))
	s.metrics.RecordRequestLatency("POST", s.getURLPattern(req.Url), int(response.StatusCode), time.Since(start))

	return response, nil
}

// getFromCache retrieves a response from cache if it exists and is not expired
func (s *ProxyServer) getFromCache(ctx context.Context, url string) (*pb.Response, bool) {
	entry, found := s.cache.Get(ctx, url)
	if !found {
		return nil, false
	}

	// Return cached response with cached flag set to true
	cachedResponse := &pb.Response{
		StatusCode: entry.Response.StatusCode,
		Headers:    entry.Response.Headers,
		Body:       entry.Response.Body,
		Cached:     true,
	}
	return cachedResponse, true
}

// cacheResponse stores a response in the cache with dynamic TTL
func (s *ProxyServer) cacheResponse(ctx context.Context, url string, response *pb.Response, method string) {
	// Get TTL from rules manager
	ttl := s.rulesManager.GetTTLForURL(url, method)
	
	entry := &CacheEntry{
		Response: &Response{
			StatusCode: response.StatusCode,
			Headers:    response.Headers,
			Body:       response.Body,
			Cached:     false,
		},
		ExpiresAt: time.Now().Add(ttl),
	}
	
	s.cache.Set(ctx, url, entry)
}

// invalidateCache removes a cache entry for the given URL
func (s *ProxyServer) invalidateCache(ctx context.Context, url string) {
	s.cache.Delete(ctx, url)
}

// forwardRequest forwards the request to the backend API
func (s *ProxyServer) forwardRequest(req *pb.Request) (*pb.Response, error) {
	// Create HTTP request
	httpReq, err := http.NewRequest(req.Method, req.Url, bytes.NewReader(req.Body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Execute request
	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Convert headers
	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	// Create response
	response := &pb.Response{
		StatusCode: int32(resp.StatusCode),
		Headers:    headers,
		Body:       body,
		Cached:     false,
	}

	return response, nil
}

// Start starts the proxy server
func (s *ProxyServer) Start() {
	s.rulesManager.Start()
	
	// Start metrics update goroutine
	go s.updateMetricsLoop()
}

// Stop stops the proxy server
func (s *ProxyServer) Stop() {
	s.rulesManager.Stop()
	s.cache.Close()
}

// updateMetricsLoop periodically updates metrics
func (s *ProxyServer) updateMetricsLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.updateMetrics()
		}
	}
}

// updateMetrics updates various metrics
func (s *ProxyServer) updateMetrics() {
	// Update cache size metrics
	if hybridCache, ok := s.cache.(*HybridCache); ok {
		// refresh redis connectivity
		hybridCache.refreshRedisStatus()
		s.metrics.UpdateCacheSize("redis", hybridCache.getRedisCacheSize())
		s.metrics.UpdateCacheSize("memory", hybridCache.getMemoryCacheSize())
		s.metrics.UpdateRedisStatus(hybridCache.isRedisEnabled())
	}
	
	// Update rules metrics
	s.metrics.UpdateRulesCount(s.rulesManager.GetRulesCount())
	s.metrics.UpdateRulesLastUpdate()
}

// getURLPattern extracts a simplified URL pattern for metrics
func (s *ProxyServer) getURLPattern(url string) string {
	// Extract domain and first path segment for grouping
	if len(url) > 0 {
		// Simple pattern extraction - you can enhance this
		return "api/*"
	}
	return "unknown"
}
