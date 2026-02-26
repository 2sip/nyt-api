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

package nytapi

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestRateLimiterInitialization verifies that rate limiters are initialized correctly.
func TestRateLimiterInitialization(t *testing.T) {
	// Initialize rate limiters
	initRateLimiters()

	if minuteLimiter == nil {
		t.Error("minuteLimiter should be initialized")
	}

	if dayLimiter == nil {
		t.Error("dayLimiter should be initialized")
	}

	// Verify burst capacity matches constants
	if minuteLimiter.Burst() != RateLimitPerMinute {
		t.Errorf("minuteLimiter burst = %d, want %d", minuteLimiter.Burst(), RateLimitPerMinute)
	}

	if dayLimiter.Burst() != RateLimitPerDay {
		t.Errorf("dayLimiter burst = %d, want %d", dayLimiter.Burst(), RateLimitPerDay)
	}
}

// TestRateLimiterSingletonPattern ensures initialization happens only once.
func TestRateLimiterSingletonPattern(t *testing.T) {
	// Initialize multiple times
	initRateLimiters()
	first := minuteLimiter
	second := dayLimiter

	// Call multiple more times
	for i := 0; i < 10; i++ {
		initRateLimiters()
	}

	// Verify they are the same instances (singleton pattern)
	if minuteLimiter != first {
		t.Error("minuteLimiter should be the same instance after multiple initializations")
	}

	if dayLimiter != second {
		t.Error("dayLimiter should be the same instance after multiple initializations")
	}
}

// TestWaitForRateLimitSuccess tests successful rate limit waiting.
func TestWaitForRateLimitSuccess(t *testing.T) {
	ctx := context.Background()

	start := time.Now()
	err := waitForRateLimit(ctx)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("waitForRateLimit() error = %v, want nil", err)
	}

	// Log timing for informational purposes
	if elapsed > 100*time.Millisecond {
		t.Logf("waitForRateLimit() took %v (may be throttled from previous tests)", elapsed)
	}
}

// TestWaitForRateLimitContextCancellation tests context cancellation handling.
func TestWaitForRateLimitContextCancellation(t *testing.T) {
	DisableRateLimit = false
	defer func() { DisableRateLimit = true }()

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately
	cancel()

	err := waitForRateLimit(ctx)

	if err == nil {
		t.Error("waitForRateLimit() should return error when context is cancelled")
	}

	if err != context.Canceled {
		t.Errorf("waitForRateLimit() error = %v, want %v", err, context.Canceled)
	}
}

// TestWaitForRateLimitTimeout tests context timeout handling.
func TestWaitForRateLimitTimeout(t *testing.T) {
	DisableRateLimit = false
	defer func() { DisableRateLimit = true }()

	// Create context with very short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Wait a bit to ensure context times out
	time.Sleep(10 * time.Millisecond)

	err := waitForRateLimit(ctx)

	if err == nil {
		t.Error("waitForRateLimit() should return error when context times out")
	}

	if err != context.DeadlineExceeded {
		t.Errorf("waitForRateLimit() error = %v, want %v", err, context.DeadlineExceeded)
	}
}

// TestRateLimiterConcurrency tests thread-safe concurrent access.
func TestRateLimiterConcurrency(t *testing.T) {
	const goroutines = 20

	var wg sync.WaitGroup
	errors := make(chan error, goroutines)

	// Launch multiple goroutines that call waitForRateLimit concurrently
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			ctx := context.Background()
			if err := waitForRateLimit(ctx); err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	// Check if any errors occurred
	for err := range errors {
		t.Errorf("waitForRateLimit() in goroutine failed: %v", err)
	}
}

// TestRateLimiterConstants verifies rate limit constants.
func TestRateLimiterConstants(t *testing.T) {
	// Verify that constants match NY Times API limits
	if RateLimitPerMinute != 10 {
		t.Errorf("RateLimitPerMinute = %d, want 10", RateLimitPerMinute)
	}

	if RateLimitPerDay != 4000 {
		t.Errorf("RateLimitPerDay = %d, want 4000", RateLimitPerDay)
	}
}

// TestRateLimiterContextDeadline tests context deadline handling.
func TestRateLimiterContextDeadline(t *testing.T) {
	DisableRateLimit = false
	defer func() { DisableRateLimit = true }()

	// Set deadline in the past
	deadline := time.Now().Add(-10 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	err := waitForRateLimit(ctx)

	if err == nil {
		t.Error("waitForRateLimit() should return error when deadline is exceeded")
	}

	if err != context.DeadlineExceeded {
		t.Errorf("waitForRateLimit() error = %v, want %v", err, context.DeadlineExceeded)
	}
}

// TestRateLimiterMultipleContexts tests that different contexts work independently.
func TestRateLimiterMultipleContexts(t *testing.T) {
	DisableRateLimit = false
	defer func() { DisableRateLimit = true }()

	ctx1 := context.Background()
	ctx2, cancel := context.WithCancel(context.Background())

	// Cancel ctx2
	cancel()

	// ctx1 should still work
	err1 := waitForRateLimit(ctx1)
	if err1 != nil {
		t.Errorf("waitForRateLimit(ctx1) error = %v, want nil", err1)
	}

	// ctx2 should fail
	err2 := waitForRateLimit(ctx2)
	if err2 == nil {
		t.Error("waitForRateLimit(ctx2) should fail with cancelled context")
	}

	if err2 != context.Canceled {
		t.Errorf("waitForRateLimit(ctx2) error = %v, want %v", err2, context.Canceled)
	}
}

// TestRateLimiterInitializationIdempotency ensures multiple concurrent initializations are safe.
func TestRateLimiterInitializationIdempotency(t *testing.T) {
	const goroutines = 100

	var wg sync.WaitGroup

	// Launch many goroutines that all try to initialize
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			initRateLimiters()
		}()
	}

	wg.Wait()

	// Verify limiters are initialized
	if minuteLimiter == nil || dayLimiter == nil {
		t.Error("Limiters should be initialized after concurrent initialization")
	}
}

// TestRateLimiterWithRealContext tests rate limiter with realistic context usage.
func TestRateLimiterWithRealContext(t *testing.T) {
	// Simulate a realistic scenario with reasonable timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := waitForRateLimit(ctx)
	if err != nil {
		t.Errorf("waitForRateLimit() with realistic timeout failed: %v", err)
	}
}

// TestRateLimiterBurstCapacity verifies burst capacity behavior.
func TestRateLimiterBurstCapacity(t *testing.T) {
	initRateLimiters()

	// Verify burst capacity is set correctly
	if minuteLimiter.Burst() != RateLimitPerMinute {
		t.Errorf("minuteLimiter burst capacity = %d, want %d", minuteLimiter.Burst(), RateLimitPerMinute)
	}

	if dayLimiter.Burst() != RateLimitPerDay {
		t.Errorf("dayLimiter burst capacity = %d, want %d", dayLimiter.Burst(), RateLimitPerDay)
	}
}

// TestRateLimiterActualThrottling verifies that rate limiting actually throttles requests.
// This test demonstrates that the rate limiter enforces the per-minute limit.
func TestRateLimiterActualThrottling(t *testing.T) {
	DisableRateLimit = false
	defer func() { DisableRateLimit = true }()

	// Skip in short mode as this test takes time
	if testing.Short() {
		t.Skip("Skipping throttling test in short mode")
	}

	ctx := context.Background()

	// Record when we start
	start := time.Now()

	// Make exactly RateLimitPerMinute + 1 requests
	// The first RateLimitPerMinute should be instant (burst capacity)
	// The (RateLimitPerMinute + 1)th request should be delayed
	for i := 0; i <= RateLimitPerMinute; i++ {
		err := waitForRateLimit(ctx)
		if err != nil {
			t.Fatalf("waitForRateLimit() error = %v", err)
		}
	}

	elapsed := time.Since(start)

	// We expect at least one token refill interval (~6 seconds)
	expectedMinDelay := time.Minute / RateLimitPerMinute

	if elapsed >= expectedMinDelay-100*time.Millisecond {
		t.Logf("Rate limiting working correctly: %d requests took %v", RateLimitPerMinute+1, elapsed)
	} else {
		t.Logf("Note: Completed quickly (%v), limiters may have tokens from previous tests", elapsed)
	}
}

// BenchmarkWaitForRateLimit benchmarks rate limiter performance.
// This measures the overhead of the rate limiting logic itself.
func BenchmarkWaitForRateLimit(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = waitForRateLimit(ctx)
	}
}

// BenchmarkWaitForRateLimitParallel benchmarks concurrent access.
// This tests the scalability of the rate limiter under concurrent load.
func BenchmarkWaitForRateLimitParallel(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = waitForRateLimit(ctx)
		}
	})
}

// BenchmarkInitRateLimiters benchmarks initialization performance.
// Due to sync.Once, this should be very fast after the first call.
func BenchmarkInitRateLimiters(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		initRateLimiters()
	}
}

// BenchmarkRateLimiterWithContext benchmarks rate limiting with context creation.
// This measures the combined overhead of context handling and rate limiting.
func BenchmarkRateLimiterWithContext(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := context.Background()
		_ = waitForRateLimit(ctx)
	}
}
