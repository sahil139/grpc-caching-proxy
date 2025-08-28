package server

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/hashicorp/golang-lru/v2"
)

// CacheInterface defines the interface for cache operations
type CacheInterface interface {
	Get(ctx context.Context, key string) (*CacheEntry, bool)
	Set(ctx context.Context, key string, entry *CacheEntry) error
	Delete(ctx context.Context, key string) error
	Close() error
}

// CacheEntry represents a cached response with TTL
type CacheEntry struct {
	Response   *Response `json:"response"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// Response represents an HTTP response
type Response struct {
	StatusCode int32             `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       []byte            `json:"body"`
	Cached     bool              `json:"cached"`
}

// HybridCache implements hybrid caching with Redis + in-memory fallback
type HybridCache struct {
	redisClient *redis.Client
	memoryCache *lru.Cache[string, *CacheEntry]
	ttl         time.Duration
	redisEnabled bool
}

// NewHybridCache creates a new hybrid cache instance
func NewHybridCache(redisAddr, redisPassword string, redisDB int, cacheSize int, ttl time.Duration) (*HybridCache, error) {
	// Create Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
		PoolSize: 10,
	})

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	_, err := redisClient.Ping(ctx).Result()
	redisEnabled := err == nil
	
	if !redisEnabled {
		fmt.Printf("Redis connection failed: %v, falling back to in-memory cache\n", err)
	}

	// Create in-memory cache as fallback
	memoryCache, err := lru.New[string, *CacheEntry](cacheSize)
	if err != nil {
		return nil, fmt.Errorf("failed to create memory cache: %w", err)
	}

	return &HybridCache{
		redisClient:  redisClient,
		memoryCache:  memoryCache,
		ttl:          ttl,
		redisEnabled: redisEnabled,
	}, nil
}

// Get retrieves a value from cache
func (c *HybridCache) Get(ctx context.Context, key string) (*CacheEntry, bool) {
	// Try Redis first if available
	if c.redisEnabled {
		if entry, found := c.getFromRedis(ctx, key); found {
			return entry, true
		}
	}

	// Fallback to in-memory cache
	return c.getFromMemory(key)
}

// Set stores a value in cache
func (c *HybridCache) Set(ctx context.Context, key string, entry *CacheEntry) error {
	// Try Redis first if available
	if c.redisEnabled {
		if err := c.setInRedis(ctx, key, entry); err != nil {
			fmt.Printf("Redis set failed: %v, falling back to memory\n", err)
			c.redisEnabled = false
		} else {
			return nil
		}
	}

	// Fallback to in-memory cache
	return c.setInMemory(key, entry)
}

// Delete removes a value from cache
func (c *HybridCache) Delete(ctx context.Context, key string) error {
	// Try Redis first if available
	if c.redisEnabled {
		if err := c.deleteFromRedis(ctx, key); err != nil {
			fmt.Printf("Redis delete failed: %v, falling back to memory\n", err)
			c.redisEnabled = false
		}
	}

	// Always delete from memory as well
	c.deleteFromMemory(key)
	return nil
}

// Close closes the cache connections
func (c *HybridCache) Close() error {
	if c.redisClient != nil {
		return c.redisClient.Close()
	}
	return nil
}

// getRedisCacheSize returns the current Redis cache size
func (c *HybridCache) getRedisCacheSize() int {
	if !c.redisEnabled {
		return 0
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	
	// Get Redis database size
	size, err := c.redisClient.DBSize(ctx).Result()
	if err != nil {
		return 0
	}
	return int(size)
}

// getMemoryCacheSize returns the current in-memory cache size
func (c *HybridCache) getMemoryCacheSize() int {
	return c.memoryCache.Len()
}

// isRedisEnabled returns whether Redis is currently enabled
func (c *HybridCache) isRedisEnabled() bool {
	return c.redisEnabled
}

// refreshRedisStatus pings Redis and updates the internal enabled flag
func (c *HybridCache) refreshRedisStatus() {
	if c.redisClient == nil {
		c.redisEnabled = false
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	if err := c.redisClient.Ping(ctx).Err(); err != nil {
		c.redisEnabled = false
	} else {
		c.redisEnabled = true
	}
}

// getFromRedis retrieves a value from Redis
func (c *HybridCache) getFromRedis(ctx context.Context, key string) (*CacheEntry, bool) {
	data, err := c.redisClient.Get(ctx, key).Result()
	if err != nil {
		return nil, false
	}

	var entry CacheEntry
	if err := json.Unmarshal([]byte(data), &entry); err != nil {
		return nil, false
	}

	// Check if expired
	if time.Now().After(entry.ExpiresAt) {
		c.deleteFromRedis(ctx, key)
		return nil, false
	}

	return &entry, true
}

// setInRedis stores a value in Redis
func (c *HybridCache) setInRedis(ctx context.Context, key string, entry *CacheEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	// Use Redis TTL for expiration
	ttl := time.Until(entry.ExpiresAt)
	return c.redisClient.Set(ctx, key, data, ttl).Err()
}

// deleteFromRedis removes a value from Redis
func (c *HybridCache) deleteFromRedis(ctx context.Context, key string) error {
	return c.redisClient.Del(ctx, key).Err()
}

// getFromMemory retrieves a value from in-memory cache
func (c *HybridCache) getFromMemory(key string) (*CacheEntry, bool) {
	if entry, found := c.memoryCache.Get(key); found {
		if time.Now().Before(entry.ExpiresAt) {
			return entry, true
		}
		// Entry expired, remove it
		c.memoryCache.Remove(key)
	}
	return nil, false
}

// setInMemory stores a value in in-memory cache
func (c *HybridCache) setInMemory(key string, entry *CacheEntry) error {
	c.memoryCache.Add(key, entry)
	return nil
}

// deleteFromMemory removes a value from in-memory cache
func (c *HybridCache) deleteFromMemory(key string) {
	c.memoryCache.Remove(key)
}
