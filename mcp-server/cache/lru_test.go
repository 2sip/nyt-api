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

package cache

import (
	"sync"
	"testing"
	"time"
)

// TestLRUCacheBasicOperations tests basic Get/Set operations
func TestLRUCacheBasicOperations(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Hour)
	defer cache.Close()

	// Test Set and Get
	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	// Verify values
	if val, ok := cache.Get("key1"); !ok || val != "value1" {
		t.Errorf("Expected value1, got %v, ok=%v", val, ok)
	}

	if val, ok := cache.Get("key2"); !ok || val != "value2" {
		t.Errorf("Expected value2, got %v, ok=%v", val, ok)
	}

	// Test non-existent key
	if _, ok := cache.Get("nonexistent"); ok {
		t.Error("Expected false for non-existent key")
	}

	// Verify size
	if size := cache.Size(); size != 3 {
		t.Errorf("Expected size 3, got %d", size)
	}
}

// TestLRUCacheEviction tests LRU eviction when cache is full
func TestLRUCacheEviction(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Hour)
	defer cache.Close()

	// Fill cache to capacity
	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	// Add one more item - should evict key1 (least recently used)
	cache.Set("key4", "value4")

	// key1 should be evicted
	if _, ok := cache.Get("key1"); ok {
		t.Error("key1 should have been evicted")
	}

	// Other keys should still exist
	if _, ok := cache.Get("key2"); !ok {
		t.Error("key2 should still exist")
	}
	if _, ok := cache.Get("key3"); !ok {
		t.Error("key3 should still exist")
	}
	if _, ok := cache.Get("key4"); !ok {
		t.Error("key4 should exist")
	}

	// Size should be 3
	if size := cache.Size(); size != 3 {
		t.Errorf("Expected size 3, got %d", size)
	}
}

// TestLRUCacheLRUOrder tests that LRU order is maintained
func TestLRUCacheLRUOrder(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Hour)
	defer cache.Close()

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	// Access key1 to move it to front
	cache.Get("key1")

	// Add key4 - should evict key2 (now least recently used)
	cache.Set("key4", "value4")

	// key2 should be evicted
	if _, ok := cache.Get("key2"); ok {
		t.Error("key2 should have been evicted (was least recently used)")
	}

	// key1 should still exist (was recently accessed)
	if _, ok := cache.Get("key1"); !ok {
		t.Error("key1 should still exist (was recently accessed)")
	}
}

// TestLRUCacheTTL tests TTL expiration
func TestLRUCacheTTL(t *testing.T) {
	// Use very short TTL for testing
	cache := NewLRUCache(10, 100*time.Millisecond)
	defer cache.Close()

	cache.Set("key1", "value1")

	// Should exist immediately
	if _, ok := cache.Get("key1"); !ok {
		t.Error("key1 should exist immediately after setting")
	}

	// Wait for TTL to expire
	time.Sleep(150 * time.Millisecond)

	// Should be expired
	if _, ok := cache.Get("key1"); ok {
		t.Error("key1 should be expired after TTL")
	}
}

// TestLRUCacheUpdate tests updating existing keys
func TestLRUCacheUpdate(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Hour)
	defer cache.Close()

	cache.Set("key1", "value1")

	// Update same key
	cache.Set("key1", "value2")

	// Should have updated value
	if val, ok := cache.Get("key1"); !ok || val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}

	// Size should still be 1
	if size := cache.Size(); size != 1 {
		t.Errorf("Expected size 1, got %d", size)
	}
}

// TestLRUCacheConcurrency tests thread-safe concurrent operations
func TestLRUCacheConcurrency(t *testing.T) {
	cache := NewLRUCache(100, 1*time.Hour)
	defer cache.Close()

	const goroutines = 10
	const operations = 100

	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operations; j++ {
				key := string(rune('a' + (id*operations+j)%26))
				cache.Set(key, id*operations+j)
			}
		}(i)
	}

	// Concurrent reads
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operations; j++ {
				key := string(rune('a' + (id*operations+j)%26))
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	// No crashes means test passed
}

// TestLRUCacheDelete tests deleting entries
func TestLRUCacheDelete(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Hour)
	defer cache.Close()

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	// Delete key1
	if !cache.Delete("key1") {
		t.Error("Delete should return true for existing key")
	}

	// Verify deleted
	if _, ok := cache.Get("key1"); ok {
		t.Error("key1 should be deleted")
	}

	// key2 should still exist
	if _, ok := cache.Get("key2"); !ok {
		t.Error("key2 should still exist")
	}

	// Delete non-existent key
	if cache.Delete("nonexistent") {
		t.Error("Delete should return false for non-existent key")
	}
}

// TestLRUCacheClear tests clearing the cache
func TestLRUCacheClear(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Hour)
	defer cache.Close()

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	cache.Clear()

	// All keys should be gone
	if _, ok := cache.Get("key1"); ok {
		t.Error("key1 should be cleared")
	}
	if _, ok := cache.Get("key2"); ok {
		t.Error("key2 should be cleared")
	}
	if _, ok := cache.Get("key3"); ok {
		t.Error("key3 should be cleared")
	}

	// Size should be 0
	if size := cache.Size(); size != 0 {
		t.Errorf("Expected size 0 after clear, got %d", size)
	}
}

// TestLRUCacheStats tests statistics tracking
func TestLRUCacheStats(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Hour)
	defer cache.Close()

	cache.Set("key1", "value1")

	// Hit
	cache.Get("key1")

	// Miss
	cache.Get("nonexistent")

	stats := cache.Stats()

	if stats.Hits != 1 {
		t.Errorf("Expected 1 hit, got %d", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("Expected 1 miss, got %d", stats.Misses)
	}
	if stats.HitRate != 0.5 {
		t.Errorf("Expected hit rate 0.5, got %f", stats.HitRate)
	}
	if stats.Size != 1 {
		t.Errorf("Expected size 1, got %d", stats.Size)
	}
	if stats.MaxSize != 10 {
		t.Errorf("Expected max size 10, got %d", stats.MaxSize)
	}
}

// TestGenerateKey tests cache key generation
func TestGenerateKey(t *testing.T) {
	// Same input should generate same key
	key1 := GenerateKey(map[string]interface{}{"query": "test", "page": 1})
	key2 := GenerateKey(map[string]interface{}{"query": "test", "page": 1})

	if key1 != key2 {
		t.Error("Same input should generate same key")
	}

	// Different input should generate different keys
	key3 := GenerateKey(map[string]interface{}{"query": "different", "page": 1})

	if key1 == key3 {
		t.Error("Different input should generate different keys")
	}

	// Key should not be empty for valid input
	if key1 == "" {
		t.Error("Key should not be empty")
	}
}

// TestLRUCacheExpiredCleaning tests automatic cleanup of expired entries
func TestLRUCacheExpiredCleaning(t *testing.T) {
	// Use short TTL and trigger manual cleanup
	cache := NewLRUCache(10, 100*time.Millisecond)
	defer cache.Close()

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Manually trigger cleanup
	cache.removeExpiredEntries()

	// Both should be cleaned up
	if size := cache.Size(); size != 0 {
		t.Errorf("Expected size 0 after cleanup, got %d", size)
	}
}

// BenchmarkLRUCacheSet benchmarks Set operations
func BenchmarkLRUCacheSet(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Hour)
	defer cache.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set(string(rune(i%1000)), i)
	}
}

// BenchmarkLRUCacheGet benchmarks Get operations
func BenchmarkLRUCacheGet(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Hour)
	defer cache.Close()

	// Pre-populate cache
	for i := 0; i < 100; i++ {
		cache.Set(string(rune(i)), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(string(rune(i % 100)))
	}
}

// BenchmarkLRUCacheConcurrent benchmarks concurrent operations
func BenchmarkLRUCacheConcurrent(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Hour)
	defer cache.Close()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%2 == 0 {
				cache.Set(string(rune(i%100)), i)
			} else {
				cache.Get(string(rune(i % 100)))
			}
			i++
		}
	})
}
