package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(t *testing.T, url string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, "test", nil, nil)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestUp(t *testing.T) {
	recorder := get(t, "/up")
	if recorder.Code != http.StatusOK {
		t.Errorf("status code != up. Status code return: %d", recorder.Code)
	}

	if recorder.Body.String() != "ok" {
		t.Errorf("body != ok body return: %s", recorder.Body.String())
	}
}
