package main

import (
	"log"
	"sync"
	"sync/atomic"
	"time"
)

const cacheTTL = 5 * time.Minute

// CacheEntry stores cached data with its expiration time.
type CacheEntry struct {
	data       interface{}
	expiration time.Time
}

// Cache provides thread-safe in-memory caching with TTL and statistics tracking.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
	hits    int64 // Atomic counter for cache hits
	misses  int64 // Atomic counter for cache misses
}

// NewCache creates a new cache instance.
func NewCache() *Cache {
	c := &Cache{
		entries: make(map[string]*CacheEntry),
	}

	go c.cleanupExpiredEntries()

	log.Printf("[INFO] Cache initialized with TTL=%v", cacheTTL)
	return c
}

// cleanupExpiredEntries periodically removes expired cache entries.
func (c *Cache) cleanupExpiredEntries() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		removed := 0
		for key, entry := range c.entries {
			if now.After(entry.expiration) {
				delete(c.entries, key)
				removed++
			}
		}
		c.mu.Unlock()

		if removed > 0 {
			log.Printf("[DEBUG] Cache cleanup: removed %d expired entries", removed)
		}
	}
}

// Get retrieves a value from the cache if it exists and hasn't expired.
// Returns the cached value and true if found and valid, nil and false otherwise.
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	entry, exists := c.entries[key]
	c.mu.RUnlock()

	if !exists {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	if time.Now().After(entry.expiration) {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	atomic.AddInt64(&c.hits, 1)
	return entry.data, true
}

// Set stores a value in the cache with the default TTL.
func (c *Cache) Set(key string, data interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = &CacheEntry{
		data:       data,
		expiration: time.Now().Add(cacheTTL),
	}
}

// Invalidate removes a single entry from the cache.
func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.entries, key)
}

// InvalidatePattern removes all cache entries whose keys start with the given pattern.
func (c *Cache) InvalidatePattern(pattern string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key := range c.entries {
		if len(key) >= len(pattern) && key[:len(pattern)] == pattern {
			delete(c.entries, key)
		}
	}
}

// InvalidateAll clears the entire cache.
func (c *Cache) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*CacheEntry)
}

// GetStats returns current cache performance metrics.
func (c *Cache) GetStats() CacheStats {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)

	c.mu.RLock()
	activeEntries := 0
	now := time.Now()
	for _, entry := range c.entries {
		if now.Before(entry.expiration) {
			activeEntries++
		}
	}
	totalEntries := len(c.entries)
	c.mu.RUnlock()

	total := hits + misses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(hits) / float64(total) * 100
	}

	return CacheStats{
		Hits:          hits,
		Misses:        misses,
		HitRate:       hitRate,
		ActiveEntries: activeEntries,
		TotalEntries:  totalEntries,
	}
}

// CacheStats provides cache performance metrics.
type CacheStats struct {
	Hits          int64   `json:"hits"`          // Total successful cache lookups
	Misses        int64   `json:"misses"`        // Total cache misses
	HitRate       float64 `json:"hitRate"`       // Hit rate as a percentage
	ActiveEntries int     `json:"activeEntries"` // Number of non-expired entries
	TotalEntries  int     `json:"totalEntries"`  // Total entries (including expired)
}
