package ratelimit

import (
	"sync"
	"time"
)

type visitorState struct {
	count       int
	windowStart time.Time
}

type RateLimiter struct {
	mu          sync.Mutex
	visitors    map[string]visitorState
	maxRequests int
	window      time.Duration
}

func New(maxRequests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		visitors:    make(map[string]visitorState),
		maxRequests: maxRequests,
		window:      window,
	}
}

func (l *RateLimiter) AllowWithRetry(ip string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	visitor, exists := l.visitors[ip]
	if !exists {
		l.visitors[ip] = visitorState{
			count:       1,
			windowStart: now,
		}
		return true, 0
	}
	end := visitor.windowStart.Add(l.window)
	if !now.Before(end) {
		l.visitors[ip] = visitorState{
			count:       1,
			windowStart: now,
		}
		return true, 0
	}
	if visitor.count >= l.maxRequests {
		remaining := end.Sub(now)
		return false, remaining
	}
	visitor.count++
	l.visitors[ip] = visitor

	return true, 0
}

func (l *RateLimiter) Allow(ip string, now time.Time) bool {
	allow, _ := l.AllowWithRetry(ip, now)
	return allow
}

func (l *RateLimiter) RemoveExpired(now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	removed := 0
	for ip, visitor := range l.visitors {
		end := visitor.windowStart.Add(l.window)
		if now.Before(end) {
			continue
		}
		delete(l.visitors, ip)
		removed++
	}
	return removed
}
