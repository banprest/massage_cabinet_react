package ratelimit

import (
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	limiter := New(2, time.Minute)

	start := time.Now()
	const ip = "192.0.2.1"
	if !limiter.Allow(ip, start) {
		t.Fatal("first request denied")
	}

	if !limiter.Allow(ip, start.Add(time.Second)) {
		t.Fatal("second request denied")
	}
	if limiter.Allow(ip, start.Add(2*time.Second)) {
		t.Fatal("third request allowed")
	}
}

func TestAllowFixedWindow(t *testing.T) {
	limiter := New(2, time.Minute)

	start := time.Now()
	const ip = "192.0.2.1"
	if !limiter.Allow(ip, start) {
		t.Fatal("first request denied")
	}
	if !limiter.Allow(ip, start.Add(30*time.Second)) {
		t.Fatal("second request denied")
	}
	if !limiter.Allow(ip, start.Add(60*time.Second)) {
		t.Fatal("third request denied")
	}
}

func TestAllowNewWindow(t *testing.T) {
	limiter := New(1, time.Minute)

	start := time.Now()
	const ip = "192.0.2.1"
	if !limiter.Allow(ip, start) {
		t.Fatal("first request denied")
	}
	if limiter.Allow(ip, start.Add(30*time.Second)) {
		t.Fatal("second request allowed")
	}
	if !limiter.Allow(ip, start.Add(60*time.Second)) {
		t.Fatal("third request denied")
	}
	if limiter.Allow(ip, start.Add(61*time.Second)) {
		t.Fatal("fourth request allowed")
	}
}

func TestAllowIndependentIPs(t *testing.T) {
	limiter := New(1, time.Minute)

	start := time.Now()
	const firstIP = "192.0.2.1"
	const secondIP = "192.0.2.2"
	if !limiter.Allow(firstIP, start) {
		t.Fatal("firstIP first request denied")
	}
	if limiter.Allow(firstIP, start.Add(30*time.Second)) {
		t.Fatal("firstIP second request allowed")
	}
	if !limiter.Allow(secondIP, start) {
		t.Fatal("secondIP first request denied")
	}
	if limiter.Allow(secondIP, start.Add(30*time.Second)) {
		t.Fatal("secondIP second request allowed")
	}
	if limiter.Allow(firstIP, start.Add(31*time.Second)) {
		t.Fatal("firstIP third request allowed")
	}
}

func TestRemoveExpired(t *testing.T) {
	limiter := New(1, time.Minute)
	start := time.Now()
	const firstIP = "192.0.2.1"
	const secondIP = "192.0.2.2"

	if !limiter.Allow(firstIP, start) {
		t.Fatal("first IP denied during setup")
	}

	if !limiter.Allow(secondIP, start.Add(30*time.Second)) {
		t.Fatal("second IP denied during setup")
	}

	now := start.Add(time.Minute)

	removed := limiter.RemoveExpired(now)
	if removed != 1 {
		t.Fatalf("removed: got %d, want 1", removed)
	}

	if _, exists := limiter.visitors[firstIP]; exists {
		t.Fatal("expired entry still present")
	}

	if limiter.Allow(secondIP, now) {
		t.Fatal("active limit lost")
	}
	removed = limiter.RemoveExpired(now)

	if removed != 0 {
		t.Fatalf("second cleanup: got %d, want 0", removed)
	}
}

func TestTimeAllow(t *testing.T) {
	limiter := New(1, time.Minute)

	start := time.Now()
	const ip = "192.0.2.1"

	steps := []struct {
		time       time.Duration
		want       bool
		wantSecond time.Duration
	}{
		{time: time.Second, want: true, wantSecond: 0},
		{time: 10 * time.Second, want: false, wantSecond: 51 * time.Second},
		{time: 40 * time.Second, want: false, wantSecond: 21 * time.Second},
		{time: 59*time.Second + 900*time.Millisecond, want: false, wantSecond: time.Second + 100*time.Millisecond},
		{time: 61 * time.Second, want: true, wantSecond: 0},
	}
	for _, step := range steps {
		allow, duration := limiter.AllowWithRetry(ip, start.Add(step.time))
		if allow != step.want {
			t.Fatalf("allow %v != want %v", allow, step.want)
		}
		if duration != step.wantSecond {
			t.Fatalf("duration %v != wantSecond %v", duration, step.wantSecond)
		}
	}
}
