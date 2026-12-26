package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func sendRequest(
	handler http.Handler,
	method, path string,
	cookie *http.Cookie,
	headers map[string]string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestCrossSiteLogout(t *testing.T) {
	handler, cookie, _ := loginAs(t, "master")
	headers := map[string]string{
		"Sec-Fetch-Site": "cross-site",
	}
	rec := sendRequest(handler, http.MethodPost, "/api/v1/auth/logout", cookie, headers)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site logout: got %d, want 403", rec.Code)
	}
	rec = sendRequest(handler, http.MethodGet, "/api/v1/auth/me", cookie, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cross-site me: got %d, want 200", rec.Code)
	}
}

func TestSameOriginLogout(t *testing.T) {
	handler, cookie, _ := loginAs(t, "master")
	headers := map[string]string{
		"Sec-Fetch-Site": "same-origin",
	}
	rec := sendRequest(handler, http.MethodPost, "/api/v1/auth/logout", cookie, headers)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("same-origin logout: got %d, want 204", rec.Code)
	}
	rec = sendRequest(handler, http.MethodGet, "/api/v1/auth/me", cookie, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("same-origin me: got %d, want 401", rec.Code)
	}
}

func TestLogoutOrigin(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		want   int
	}{
		{name: "matching origin", origin: "http://localhost:5173", want: http.StatusNoContent},
		{name: "different port", origin: "http://localhost:3000", want: http.StatusForbidden},
		{name: "missing origin", origin: "", want: http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, cookie, _ := loginAs(t, "master")
			var headers map[string]string
			if tt.origin != "" {
				headers = map[string]string{
					"Origin": tt.origin,
				}
			}
			rec := sendRequest(handler, http.MethodPost, "http://localhost:5173/api/v1/auth/logout", cookie, headers)
			if rec.Code != tt.want {
				t.Fatalf("%s: got %d, want %d", tt.name, rec.Code, tt.want)
			}
		})
	}
}

func TestCrossSiteRead(t *testing.T) {
	const path = "/api/v1/master/cabinet"

	t.Run("master", func(t *testing.T) {
		handler, cookie, _ := loginAs(t, "master")
		headers := map[string]string{
			"Sec-Fetch-Site": "cross-site",
		}
		rec := sendRequest(handler, http.MethodGet, path, cookie, headers)
		if rec.Code != http.StatusOK {
			t.Fatalf("cabinet: got %d want 200", rec.Code)
		}
		if rec.Body.Len() == 0 {
			t.Fatal("empty cabinet response")
		}
	})
	t.Run("client", func(t *testing.T) {
		handler, cookie, _ := loginAs(t, "client")
		headers := map[string]string{
			"Sec-Fetch-Site": "cross-site",
		}
		rec := sendRequest(handler, http.MethodGet, path, cookie, headers)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("cabinet: got %d want 403", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Fatal("not empty cabinet response")
		}
	})

	t.Run("guest", func(t *testing.T) {
		sessions := scs.New()
		handler := NewHandler(fakePinger{}, "test", loginUserFinder{}, sessions, newTestLimiter())
		headers := map[string]string{
			"Sec-Fetch-Site": "cross-site",
		}
		rec := sendRequest(handler, http.MethodGet, path, nil, headers)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("cabinet: got %d want 401", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Fatal("not empty cabinet response")
		}
	})
}

func TestSameSiteLogout(t *testing.T) {
	handler, cookie, _ := loginAs(t, "master")

	headers := map[string]string{
		"Sec-Fetch-Site": "same-site",
	}
	rec := sendRequest(handler, http.MethodPost, "/api/v1/auth/logout", cookie, headers)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("logout: got %d want 403", rec.Code)
	}
	rec = sendRequest(handler, http.MethodGet, "/api/v1/auth/me", cookie, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("me: got %d want 200", rec.Code)
	}
}

func TestLoginCSRFOrder(t *testing.T) {
	const path = "/api/v1/auth/login"
	tests := []struct {
		fetchSite string
		want      int
	}{
		{fetchSite: "cross-site", want: http.StatusForbidden},
		{fetchSite: "same-origin", want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.fetchSite, func(t *testing.T) {
			sessions := scs.New()
			handler := NewHandler(fakePinger{}, "test", loginUserFinder{}, sessions, newTestLimiter())
			headers := map[string]string{
				"Sec-Fetch-Site": tt.fetchSite,
				"Content-Type":   "application/json",
			}
			rec := sendRequest(handler, http.MethodPost, path, nil, headers)
			if rec.Code != tt.want {
				t.Fatalf("%s: got %d, want %d", tt.fetchSite, rec.Code, tt.want)
			}
		})
	}
}
