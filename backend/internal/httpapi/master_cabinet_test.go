package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func TestMasterCabinet(t *testing.T) {
	const path = "/api/v1/master/cabinet"
	const mePath = "/api/v1/auth/me"
	const logoutPath = "/api/v1/auth/logout"

	t.Run("guest", func(t *testing.T) {
		sessions := scs.New()

		mux := NewRouter(fakePinger{}, "test", loginUserFinder{}, sessions)
		handler := sessions.LoadAndSave(mux)

		req := httptest.NewRequest(http.MethodGet, path, nil)

		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("guest: got %d, want 401", rec.Code)
		}
	})

	tests := []struct {
		role string
		want int
	}{
		{
			role: "master",
			want: http.StatusOK,
		},
		{
			role: "admin",
			want: http.StatusOK,
		},
		{
			role: "client",
			want: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			handler, cookie, user := loginAs(t, tt.role)

			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("%s: got %d, want %d", tt.role, rec.Code, tt.want)
			}

			if rec.Code == http.StatusOK {
				var identity MeIdentity
				if err := json.Unmarshal(rec.Body.Bytes(), &identity); err != nil {
					t.Fatalf("decode identity: %v", err)
				}

				if identity.Id == nil {
					t.Fatalf("id nil")
				}
				if identity.Email == nil {
					t.Fatalf("email nil")
				}
				if identity.Role == nil {
					t.Fatalf("role nil")
				}
				if *identity.Id != user.ID {
					t.Fatalf("identity id: %d != user id: %d", *identity.Id, user.ID)
				}
				if *identity.Email != user.Email {
					t.Fatalf("identity email: %q != user email: %q", *identity.Email, user.Email)
				}
				if *identity.Role != user.Role {
					t.Fatalf("identity role: %q != user role: %q", *identity.Role, user.Role)
				}
			}
		})
	}
	t.Run("clientKeepsSession", func(t *testing.T) {
		handler, cookie, _ := loginAs(t, "client")

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("client got: %d, want: %d", rec.Code, http.StatusForbidden)
		}

		req = httptest.NewRequest(http.MethodGet, mePath, nil)
		req.AddCookie(cookie)
		rec = httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("client got: %d, want: %d", rec.Code, http.StatusOK)
		}
	})
	t.Run("masterAfterLogout", func(t *testing.T) {
		handler, cookie, _ := loginAs(t, "master")

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("cabinet before logout: got %d, want 200", rec.Code)
		}

		req = httptest.NewRequest(http.MethodPost, logoutPath, nil)
		req.AddCookie(cookie)
		rec = httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("logout: got %d, want 204", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		rec = httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("cabinet after logout: got %d, want 401", rec.Code)
		}
	})
}
