package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestAllowConcurrent(t *testing.T) {
	limiter := New(1, time.Minute)
	const ip = "192.0.2.1"
	now := time.Now()
	var wg sync.WaitGroup
	var first, second bool

	wg.Go(func() {
		first = limiter.Allow(ip, now)
	})

	wg.Go(func() {
		second = limiter.Allow(ip, now)
	})

	wg.Wait()

	if first == second {
		t.Fatalf("want exactly one allowed: first=%t second=%t", first, second)
	}
}

func TestAllowConcurrentBurst(t *testing.T) {
	const requestCount = 20
	const limit = 5
	const ip = "192.0.2.1"

	limiter := New(limit, time.Minute)
	now := time.Now()

	allowed := countAllowedConcurrent(limiter, ip, now, requestCount)

	if allowed != limit {
		t.Fatalf("allowed requests: got %d, want %d", allowed, limit)
	}
	if limiter.Allow(ip, now) {
		t.Fatal("extra request allowed")
	}
}

func TestAllowConcurrentLastSlot(t *testing.T) {
	const requestCount = 20
	const limit = 5
	const ip = "192.0.2.1"

	limiter := New(limit, time.Minute)
	now := time.Now()

	for req := range limit - 1 {
		if !limiter.Allow(ip, now) {
			t.Fatalf("setup: request %d denied", req+1)
		}
	}

	allowed := countAllowedConcurrent(limiter, ip, now, requestCount)

	if allowed != 1 {
		t.Fatalf("allowed requests: got %d, want %d", allowed, 1)
	}
}

func countAllowedConcurrent(
	limiter *RateLimiter,
	ip string,
	now time.Time,
	requestCount int,
) int {
	var wg sync.WaitGroup
	results := make([]bool, requestCount)
	for i := range requestCount {
		wg.Go(func() {
			results[i] = limiter.Allow(ip, now)
		})
	}
	wg.Wait()

	allowed := 0

	for _, result := range results {
		if result {
			allowed++
		}
	}
	return allowed
}
