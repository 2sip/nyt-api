// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

// Package cache provides a thread-safe LRU (Least Recently Used) cache
// with TTL (Time To Live) support for caching API responses.
package cache

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"
)

// CacheEntry represents a single cached item with expiration time
type CacheEntry struct {
	Key        string
	Value      interface{}
	ExpiresAt  time.Time
	AccessedAt time.Time
}

// IsExpired checks if the cache entry has expired
func (e *CacheEntry) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// LRUCache is a thread-safe LRU cache with TTL support
type LRUCache struct {
	mu        sync.RWMutex
	maxSize   int
	ttl       time.Duration
	items     map[string]*list.Element
	list      *list.List
	hits      uint64
	misses    uint64
	evictions uint64
	stopClean chan struct{}
	cleanDone chan struct{}
}

// CacheStats represents cache statistics
type CacheStats struct {
	Size      int     `json:"size"`
	MaxSize   int     `json:"max_size"`
	Hits      uint64  `json:"hits"`
	Misses    uint64  `json:"misses"`
	Evictions uint64  `json:"evictions"`
	HitRate   float64 `json:"hit_rate"`
}

// NewLRUCache creates a new LRU cache with the specified maximum size and TTL
func NewLRUCache(maxSize int, ttl time.Duration) *LRUCache {
	if maxSize <= 0 {
		maxSize = 100 // default size
	}
	if ttl <= 0 {
		ttl = 1 * time.Hour // default TTL
	}

	cache := &LRUCache{
		maxSize:   maxSize,
		ttl:       ttl,
		items:     make(map[string]*list.Element),
		list:      list.New(),
		stopClean: make(chan struct{}),
		cleanDone: make(chan struct{}),
	}

	// Start background goroutine to clean expired entries
	go cache.cleanupExpired()

	return cache
}

// GenerateKey generates a cache key by hashing the input parameters
func GenerateKey(params interface{}) string {
	// Convert params to JSON for consistent hashing
	data, err := json.Marshal(params)
	if err != nil {
		// Fallback to string representation if JSON fails
		return ""
	}

	// Create SHA-256 hash
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// Get retrieves a value from the cache
// Returns the value and true if found and not expired, nil and false otherwise
func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	element, exists := c.items[key]
	if !exists {
		c.misses++
		return nil, false
	}

	entry := element.Value.(*CacheEntry)

	// Check if expired
	if entry.IsExpired() {
		c.removeElement(element)
		c.misses++
		return nil, false
	}

	// Move to front (most recently used)
	c.list.MoveToFront(element)
	entry.AccessedAt = time.Now()
	c.hits++

	return entry.Value, true
}

// Set adds or updates a value in the cache
func (c *LRUCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if key already exists
	if element, exists := c.items[key]; exists {
		// Update existing entry
		c.list.MoveToFront(element)
		entry := element.Value.(*CacheEntry)
		entry.Value = value
		entry.ExpiresAt = time.Now().Add(c.ttl)
		entry.AccessedAt = time.Now()
		return
	}

	// Create new entry
	entry := &CacheEntry{
		Key:        key,
		Value:      value,
		ExpiresAt:  time.Now().Add(c.ttl),
		AccessedAt: time.Now(),
	}

	// Add to front of list
	element := c.list.PushFront(entry)
	c.items[key] = element

	// Evict if over capacity
	if c.list.Len() > c.maxSize {
		c.evictOldest()
	}
}

// Delete removes a specific key from the cache
func (c *LRUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element, exists := c.items[key]; exists {
		c.removeElement(element)
		return true
	}
	return false
}

// Clear removes all entries from the cache
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.list.Init()
}

// Size returns the current number of items in the cache
func (c *LRUCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.list.Len()
}

// Stats returns cache statistics
func (c *LRUCache) Stats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	total := c.hits + c.misses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(c.hits) / float64(total)
	}

	return CacheStats{
		Size:      c.list.Len(),
		MaxSize:   c.maxSize,
		Hits:      c.hits,
		Misses:    c.misses,
		Evictions: c.evictions,
		HitRate:   hitRate,
	}
}

// Close stops the background cleanup goroutine
func (c *LRUCache) Close() {
	close(c.stopClean)
	<-c.cleanDone
}

// evictOldest removes the least recently used item
func (c *LRUCache) evictOldest() {
	element := c.list.Back()
	if element != nil {
		c.removeElement(element)
		c.evictions++
	}
}

// removeElement removes an element from both the list and map
func (c *LRUCache) removeElement(element *list.Element) {
	entry := element.Value.(*CacheEntry)
	delete(c.items, entry.Key)
	c.list.Remove(element)
}

// cleanupExpired periodically removes expired entries
func (c *LRUCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	defer close(c.cleanDone)

	for {
		select {
		case <-ticker.C:
			c.removeExpiredEntries()
		case <-c.stopClean:
			return
		}
	}
}

// removeExpiredEntries scans and removes all expired entries
func (c *LRUCache) removeExpiredEntries() {
	c.mu.Lock()
	defer c.mu.Unlock()

	var toRemove []*list.Element

	// Find all expired entries
	for element := c.list.Front(); element != nil; element = element.Next() {
		entry := element.Value.(*CacheEntry)
		if entry.IsExpired() {
			toRemove = append(toRemove, element)
		}
	}

	// Remove expired entries
	for _, element := range toRemove {
		c.removeElement(element)
	}
}
