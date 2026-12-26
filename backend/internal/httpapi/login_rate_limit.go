package httpapi

import (
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/banprest/massage_cabinet_react/backend/internal/ratelimit"
)

func peerIP(remoteAddr string) (string, error) {
	peer, err := netip.ParseAddrPort(remoteAddr)

	if err != nil {
		return "", err
	}
	ip := peer.Addr()
	normalizedIP := ip.Unmap()

	return normalizedIP.String(), nil
}

func limitLogin(next http.Handler, limiter *ratelimit.RateLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/auth/login" {
			next.ServeHTTP(w, r)
			return
		}
		ip, err := peerIP(r.RemoteAddr)

		if err != nil {
			http.Error(w, "invalid peer address", http.StatusInternalServerError)
			return
		}

		allowed, duration := limiter.AllowWithRetry(ip, time.Now())
		if !allowed {
			seconds := duration.Seconds()
			stringDuration := strconv.Itoa(int(math.Ceil(seconds)))
			w.Header().Set("Retry-After", stringDuration)
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
