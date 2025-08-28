package server

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// Cache metrics
	CacheHitCount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hit_count",
			Help: "Total number of cache hits",
		},
		[]string{"cache_type", "url_pattern"},
	)

	CacheMissCount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_miss_count",
			Help: "Total number of cache misses",
		},
		[]string{"cache_type", "url_pattern"},
	)

	CacheSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cache_size",
			Help: "Current number of items in cache",
		},
		[]string{"cache_type"},
	)

	// Request metrics
	RequestLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "request_latency_seconds",
			Help:    "Request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "url_pattern", "status_code"},
	)

	RequestCount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "request_count_total",
			Help: "Total number of requests",
		},
		[]string{"method", "url_pattern", "status_code"},
	)

	// Redis metrics
	RedisConnectionStatus = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "redis_connection_status",
			Help: "Redis connection status (1 = connected, 0 = disconnected)",
		},
	)

	// Rules metrics
	RulesCount = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "cache_rules_count",
			Help: "Total number of active cache rules",
		},
	)

	RulesLastUpdate = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "cache_rules_last_update_timestamp",
			Help: "Timestamp of last rules update",
		},
	)
)

// MetricsRecorder provides methods to record various metrics
type MetricsRecorder struct{}

// NewMetricsRecorder creates a new metrics recorder
func NewMetricsRecorder() *MetricsRecorder {
	return &MetricsRecorder{}
}

// RecordCacheHit records a cache hit
func (m *MetricsRecorder) RecordCacheHit(cacheType, urlPattern string) {
	CacheHitCount.WithLabelValues(cacheType, urlPattern).Inc()
}

// RecordCacheMiss records a cache miss
func (m *MetricsRecorder) RecordCacheMiss(cacheType, urlPattern string) {
	CacheMissCount.WithLabelValues(cacheType, urlPattern).Inc()
}

// RecordRequestLatency records request latency
func (m *MetricsRecorder) RecordRequestLatency(method, urlPattern string, statusCode int, duration time.Duration) {
	RequestLatency.WithLabelValues(method, urlPattern, string(rune(statusCode))).Observe(duration.Seconds())
}

// RecordRequestCount records a request (compatibility alias)
func (m *MetricsRecorder) RecordRequestCount(method, urlPattern string, statusCode int) {
	RequestCount.WithLabelValues(method, urlPattern, string(rune(statusCode))).Inc()
}

// RecordRequest records a request
func (m *MetricsRecorder) RecordRequest(method, urlPattern string, statusCode int) {
	RequestCount.WithLabelValues(method, urlPattern, string(rune(statusCode))).Inc()
}

// UpdateCacheSize updates the cache size metric
func (m *MetricsRecorder) UpdateCacheSize(cacheType string, size int) {
	CacheSize.WithLabelValues(cacheType).Set(float64(size))
}

// UpdateRedisStatus updates the Redis connection status
func (m *MetricsRecorder) UpdateRedisStatus(connected bool) {
	if connected {
		RedisConnectionStatus.Set(1)
	} else {
		RedisConnectionStatus.Set(0)
	}
}

// UpdateRulesCount updates the rules count metric
func (m *MetricsRecorder) UpdateRulesCount(count int) {
	RulesCount.Set(float64(count))
}

// UpdateRulesLastUpdate updates the last rules update timestamp
func (m *MetricsRecorder) UpdateRulesLastUpdate() {
	RulesLastUpdate.Set(float64(time.Now().Unix()))
}
