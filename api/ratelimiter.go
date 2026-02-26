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

// Package nytapi provides a client for the New York Times Article Search API.
// It includes built-in rate limiting to automatically respect API limits.
package nytapi

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// RateLimitPerMinute is the maximum number of API calls allowed per minute.
	// The NY Times API allows 10 requests per minute.
	RateLimitPerMinute = 10

	// RateLimitPerDay is the maximum number of API calls allowed per day.
	// The NY Times API allows 4000 requests per day.
	RateLimitPerDay = 4000
)

var (
	// minuteLimiter enforces the per-minute rate limit using a token bucket algorithm.
	// It allows bursts up to RateLimitPerMinute and refills at a rate of 1 token every 6 seconds.
	minuteLimiter *rate.Limiter

	// dayLimiter enforces the per-day rate limit using a token bucket algorithm.
	// It allows bursts up to RateLimitPerDay and refills at a rate of 1 token every ~21.6 seconds.
	dayLimiter *rate.Limiter

	// limiterOnce ensures that the rate limiters are initialized exactly once,
	// making the initialization thread-safe.
	limiterOnce sync.Once

	// DisableRateLimit can be set to true to disable rate limiting (e.g. for testing).
	DisableRateLimit bool
)

// initRateLimiters initializes the global rate limiters.
// This function is called automatically before the first API request.
// It uses sync.Once to ensure initialization happens exactly once, even in concurrent scenarios.
//
// The minute limiter allows 10 requests per minute with a refill rate of 1 token every 6 seconds.
// The day limiter allows 4000 requests per day with a refill rate of 1 token every ~21.6 seconds.
func initRateLimiters() {
	limiterOnce.Do(func() {
		// Create minute limiter: 10 requests per minute
		// rate.Every calculates the interval between tokens: 60s / 10 = 6s per token
		minuteLimiter = rate.NewLimiter(rate.Every(time.Minute/RateLimitPerMinute), RateLimitPerMinute)

		// Create day limiter: 4000 requests per day
		// rate.Every calculates the interval between tokens: 86400s / 4000 ≈ 21.6s per token
		dayLimiter = rate.NewLimiter(rate.Every(24*time.Hour/RateLimitPerDay), RateLimitPerDay)
	})
}

// waitForRateLimit waits for available tokens from both the minute and day rate limiters.
// This function blocks until tokens are available from both limiters, ensuring that
// API requests respect both the per-minute and per-day rate limits.
//
// The function respects the provided context and will return immediately if:
//   - The context is cancelled
//   - The context's deadline is exceeded
//   - The context times out
//
// Parameters:
//   - ctx: Context for cancellation and timeout control
//
// Returns:
//   - nil if tokens were successfully acquired from both limiters
//   - error if the context was cancelled, timed out, or exceeded its deadline
//
// Example:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	if err := waitForRateLimit(ctx); err != nil {
//	    // Handle timeout or cancellation
//	}
func waitForRateLimit(ctx context.Context) error {
	if DisableRateLimit {
		return nil
	}

	// Initialize rate limiters if not already done (thread-safe)
	initRateLimiters()

	// Wait for a token from the minute limiter
	// This blocks if we've exceeded 10 requests in the last minute
	if err := minuteLimiter.Wait(ctx); err != nil {
		return err
	}

	// Wait for a token from the day limiter
	// This blocks if we've exceeded 4000 requests in the last 24 hours
	if err := dayLimiter.Wait(ctx); err != nil {
		return err
	}

	return nil
}
