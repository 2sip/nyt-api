// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// This file is part of nyt-api.
//
// nyt-api is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// nyt-api is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with nyt-api. If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestWorkerPoolConcurrency tests that the worker pool handles concurrent operations
func TestWorkerPoolConcurrency(t *testing.T) {
	pool := NewWorkerPool(5)
	
	const goroutines = 20
	const operationsPerGoroutine = 10
	
	var wg sync.WaitGroup
	completed := make(chan struct{}, goroutines*operationsPerGoroutine)
	
	start := time.Now()
	
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				ctx := context.Background()
				if err := pool.Acquire(ctx); err != nil {
					t.Errorf("Failed to acquire worker: %v", err)
					return
				}
				
				// Simulate work
				time.Sleep(10 * time.Millisecond)
				
				pool.Release()
				completed <- struct{}{}
			}
		}()
	}
	
	wg.Wait()
	close(completed)
	
	// Verify all operations completed
	count := 0
	for range completed {
		count++
	}
	
	expected := goroutines * operationsPerGoroutine
	if count != expected {
		t.Errorf("Expected %d operations, got %d", expected, count)
	}
	
	duration := time.Since(start)
	t.Logf("Completed %d concurrent operations in %v", count, duration)
}

// TestWorkerPoolContextCancellation tests context cancellation
func TestWorkerPoolContextCancellation(t *testing.T) {
	pool := NewWorkerPool(1)
	
	// Fill the pool
	ctx1 := context.Background()
	if err := pool.Acquire(ctx1); err != nil {
		t.Fatalf("Failed to acquire worker: %v", err)
	}
	
	// Try to acquire with cancelled context
	ctx2, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately
	
	err := pool.Acquire(ctx2)
	if err == nil {
		t.Error("Expected error when acquiring with cancelled context")
	}
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled, got %v", err)
	}
	
	// Release and verify we can acquire again
	pool.Release()
	ctx3 := context.Background()
	if err := pool.Acquire(ctx3); err != nil {
		t.Errorf("Failed to acquire after release: %v", err)
	}
	pool.Release()
}

// TestStatsTracker tests thread-safe statistics tracking
func TestStatsTracker(t *testing.T) {
	tracker := &StatsTracker{}
	
	const goroutines = 10
	const operationsPerGoroutine = 100
	
	var wg sync.WaitGroup
	
	// Concurrent increments
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				tracker.IncrementTotalRequests()
				if j%2 == 0 {
					tracker.IncrementSuccessfulRequests()
					tracker.IncrementCacheHit()
				} else {
					tracker.IncrementFailedRequests()
					tracker.IncrementCacheMiss()
				}
			}
		}()
	}
	
	wg.Wait()
	
	// Verify counts
	total, success, failed, hits, misses := tracker.GetStats()
	
	expectedTotal := int64(goroutines * operationsPerGoroutine)
	if total != expectedTotal {
		t.Errorf("Expected %d total requests, got %d", expectedTotal, total)
	}
	
	expectedSuccess := int64(goroutines * operationsPerGoroutine / 2)
	if success != expectedSuccess {
		t.Errorf("Expected %d successful requests, got %d", expectedSuccess, success)
	}
	
	if failed != expectedSuccess {
		t.Errorf("Expected %d failed requests, got %d", expectedSuccess, failed)
	}
	
	if hits != expectedSuccess {
		t.Errorf("Expected %d cache hits, got %d", expectedSuccess, hits)
	}
	
	if misses != expectedSuccess {
		t.Errorf("Expected %d cache misses, got %d", expectedSuccess, misses)
	}
}

// TestStatsTrackerConcurrentReads tests concurrent read access
func TestStatsTrackerConcurrentReads(t *testing.T) {
	tracker := &StatsTracker{}
	
	// Set some initial values
	for i := 0; i < 100; i++ {
		tracker.IncrementTotalRequests()
		tracker.IncrementSuccessfulRequests()
	}
	
	const readers = 10
	var wg sync.WaitGroup
	
	// Concurrent reads
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				total, success, _, _, _ := tracker.GetStats()
				if total != 100 || success != 100 {
					t.Errorf("Inconsistent read: total=%d, success=%d", total, success)
				}
			}
		}()
	}
	
	wg.Wait()
}

// BenchmarkWorkerPoolAcquireRelease benchmarks worker pool operations
func BenchmarkWorkerPoolAcquireRelease(b *testing.B) {
	pool := NewWorkerPool(10)
	ctx := context.Background()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Acquire(ctx)
		pool.Release()
	}
}

// BenchmarkStatsTrackerIncrement benchmarks stats increment operations
func BenchmarkStatsTrackerIncrement(b *testing.B) {
	tracker := &StatsTracker{}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tracker.IncrementTotalRequests()
	}
}

// BenchmarkStatsTrackerReadParallel benchmarks concurrent reads
func BenchmarkStatsTrackerReadParallel(b *testing.B) {
	tracker := &StatsTracker{}
	tracker.IncrementTotalRequests()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tracker.GetStats()
		}
	})
}
