package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(_ context.Context) error {
	return f.err
}
func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantCode   int
		wantStatus HealthStatus
		wantDB     HealthDb
	}{
		{"database available", nil, http.StatusOK, HealthStatusOk, HealthDbOk},
		{"database unavailable", errors.New("db down"), http.StatusServiceUnavailable, HealthStatusError, HealthDbError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(fakePinger{err: tt.pingErr}, "test", nil, nil)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("HTTP status = %d, want %d; body = %s", rec.Code, tt.wantCode, rec.Body.String())
			}

			var body Health
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode health response: %v", err)
			}
			want := Health{Status: tt.wantStatus, Db: tt.wantDB, Version: "test"}
			if body != want {
				t.Errorf("health response = %+v, want %+v", body, want)
			}
		})
	}
}
