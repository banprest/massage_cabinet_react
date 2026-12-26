package ratelimit

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		defer cancel()
		limiter := New(1, time.Minute)
		const ip = "192.0.2.1"

		if !limiter.Allow(ip, time.Now()) {
			t.Fatal("initial request denied")
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			limiter.RunCleanup(ctx, time.Minute)
		}()

		synctest.Wait()
		time.Sleep(59 * time.Second)
		synctest.Wait()

		limiter.mu.Lock()
		_, exists := limiter.visitors[ip]
		limiter.mu.Unlock()

		if !exists {
			t.Fatal("entry removed too early")
		}

		time.Sleep(time.Second)
		synctest.Wait()

		limiter.mu.Lock()
		_, exists = limiter.visitors[ip]
		limiter.mu.Unlock()

		if exists {
			t.Fatal("expired entry still present")
		}
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("cleanup did not stop after cancellation")
		}
	})
}

func TestRunCleanupStopsBeforeFirstTick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		limiter := New(1, time.Minute)
		const ip = "192.0.2.1"

		if !limiter.Allow(ip, time.Now()) {
			t.Fatal("initial request denied")
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			limiter.RunCleanup(ctx, time.Hour)
		}()
		synctest.Wait()

		select {
		case <-done:
			t.Fatal("cleanup stopped before cancellation")
		default:
		}

		cancel()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("cleanup did not stop after cancellation")
		}
	})
}
