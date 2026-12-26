package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/banprest/massage_cabinet_react/backend/internal/ratelimit"
)

func newTestLimiter() *ratelimit.RateLimiter {
	return ratelimit.New(5, time.Minute)
}

func TestLoginLimitIgnoresPort(t *testing.T) {
	limiter := ratelimit.New(1, time.Minute)

	calls := 0

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	})

	handler := limitLogin(next, limiter)

	tests := []struct {
		addr           string
		want           int
		wantRetryAfter bool
	}{
		// Первый запрос разрешён.
		{"192.0.2.1:51000", http.StatusNoContent, false},

		// Тот же IP, другой порт.
		// Лимит уже исчерпан.
		{"192.0.2.1:52000", http.StatusTooManyRequests, true},

		// Другой IP имеет собственный лимит.
		{"192.0.2.2:51000", http.StatusNoContent, false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = tt.addr
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		res := rec.Result()
		if err := res.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		value := res.Header.Get("Retry-After")
		duration, err := strconv.Atoi(value)

		if err != nil && tt.wantRetryAfter {
			t.Fatalf("invalid header: %v", err)
		}

		if value != "" && !tt.wantRetryAfter {
			t.Fatalf("unexpected Retry-After header: %q", value)
		}

		if (duration < 1 || duration > 60) && tt.wantRetryAfter {
			t.Fatalf("invalid duration: %d", duration)
		}

		if rec.Code != tt.want {
			t.Fatalf("%s: got %d, want %d", tt.addr, rec.Code, tt.want)
		}
	}
	if calls != 2 {
		t.Fatalf("next called %d times, want 2", calls)
	}
}

func TestLoginRateLimit(t *testing.T) {

	const path = "/api/v1/auth/login"
	sessions := scs.New()
	handler := NewHandler(fakePinger{}, "test", loginUserFinder{}, sessions, newTestLimiter())

	steps := []struct {
		fetchSite     string
		requestCounts int
		want          int
	}{
		{fetchSite: "cross-site", requestCounts: 1, want: http.StatusForbidden},
		{fetchSite: "same-origin", requestCounts: 5, want: http.StatusBadRequest},
		{fetchSite: "same-origin", requestCounts: 1, want: http.StatusTooManyRequests},
	}

	for _, step := range steps {
		headers := map[string]string{
			"Sec-Fetch-Site": step.fetchSite,
			"Content-Type":   "application/json",
		}

		for i := range step.requestCounts {
			rec := sendRequest(handler, http.MethodPost, path, nil, headers)
			// Выводим диагностическую информацию.
			t.Logf("%s request %d: status %d", step.fetchSite, i+1, rec.Code)

			if rec.Code != step.want {
				t.Fatalf("%s: got %d, want %d", step.fetchSite, rec.Code, step.want)
			}
		}
	}

	rec := sendRequest(
		handler,
		http.MethodGet,
		"/up",
		nil,
		nil,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("up: got %d, want 200", rec.Code)
	}
}
