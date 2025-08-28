package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// CacheRule represents a caching rule
type CacheRule struct {
	ID          int       `json:"id"`
	URLPattern  string    `json:"url_pattern"`
	TTL         int       `json:"ttl"` // TTL in seconds
	Method      string    `json:"method"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RulesManager manages cache rules and fetches them from control plane
type RulesManager struct {
	rules       map[int]*CacheRule
	patterns    map[int]*regexp.Regexp
	controlURL  string
	httpClient  *http.Client
	mu          sync.RWMutex
	stopChan    chan struct{}
}

// NewRulesManager creates a new rules manager
func NewRulesManager(controlURL string) *RulesManager {
	return &RulesManager{
		rules:      make(map[int]*CacheRule),
		patterns:   make(map[int]*regexp.Regexp),
		controlURL: controlURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		stopChan: make(chan struct{}),
	}
}

// Start starts the rules manager background goroutine
func (rm *RulesManager) Start() {
	go rm.fetchRulesLoop()
}

// Stop stops the rules manager
func (rm *RulesManager) Stop() {
	close(rm.stopChan)
}

// GetTTLForURL returns the TTL for a given URL and method
func (rm *RulesManager) GetTTLForURL(url, method string) time.Duration {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	for id, pattern := range rm.patterns {
		if rule, exists := rm.rules[id]; exists {
			if pattern.MatchString(url) && (rule.Method == method || rule.Method == "*") {
				return time.Duration(rule.TTL) * time.Second
			}
		}
	}

	// Default TTL if no rule matches
	return 5 * time.Minute
}

// fetchRulesLoop continuously fetches rules from control plane
func (rm *RulesManager) fetchRulesLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Fetch rules immediately on start
	rm.fetchRules()

	for {
		select {
		case <-ticker.C:
			rm.fetchRules()
		case <-rm.stopChan:
			return
		}
	}
}

// fetchRules fetches rules from the control plane
func (rm *RulesManager) fetchRules() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", rm.controlURL+"/rules", nil)
	if err != nil {
		fmt.Printf("Failed to create request: %v\n", err)
		return
	}

	resp, err := rm.httpClient.Do(req)
	if err != nil {
		fmt.Printf("Failed to fetch rules: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Control plane returned status: %d\n", resp.StatusCode)
		return
	}

	var rules []CacheRule
	if err := json.NewDecoder(resp.Body).Decode(&rules); err != nil {
		fmt.Printf("Failed to decode rules: %v\n", err)
		return
	}

	rm.updateRules(rules)
}

// updateRules updates the internal rules cache
func (rm *RulesManager) updateRules(rules []CacheRule) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Clear existing rules
	rm.rules = make(map[int]*CacheRule)
	rm.patterns = make(map[int]*regexp.Regexp)

	// Add new rules
	for _, rule := range rules {
		rm.rules[rule.ID] = &rule
		
		// Compile regex pattern
		if pattern, err := regexp.Compile(rule.URLPattern); err == nil {
			rm.patterns[rule.ID] = pattern
		} else {
			fmt.Printf("Failed to compile pattern %s: %v\n", rule.URLPattern, err)
		}
	}

	fmt.Printf("Updated %d cache rules\n", len(rules))
}

// GetRulesCount returns the current number of rules
func (rm *RulesManager) GetRulesCount() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return len(rm.rules)
}
