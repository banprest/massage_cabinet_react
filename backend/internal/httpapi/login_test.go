package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/banprest/massage_cabinet_react/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

type loginUserFinder struct {
	user auth.User
}

func (f loginUserFinder) FindByEmail(_ context.Context, email string) (auth.User, error) {
	if email != f.user.Email {
		return auth.User{}, pgx.ErrNoRows
	}
	return f.user, nil
}

func (f loginUserFinder) FindIdentityById(_ context.Context, id int64) (auth.Identity, error) {
	// Имитируем поиск по ID среди одного подготовленного пользователя.
	if id != f.user.ID {
		return auth.Identity{}, pgx.ErrNoRows
	}

	return auth.Identity{
		ID:    f.user.ID,
		Email: f.user.Email,
		Role:  f.user.Role,
	}, nil
}

func TestLoginFailures(t *testing.T) {
	// Готовим пользователя с хешем верного пароля.
	// Оба сценария будут отправлять его email.
	hash, err := auth.HashPassword("test-password")
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	users := loginUserFinder{user: auth.User{
		ID:           42,
		Email:        "demo@example.test",
		PasswordHash: hash,
		Role:         "master",
	}}

	// В каждом сценарии меняются только JSON и ожидаемый статус.
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "wrong password",
			body:       `{"email":"demo@example.test","password":"wrong-password"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "empty password",
			body:       `{"email":"demo@example.test","password":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong email",
			body:       `{"email":"wrong-email@example.test","password":"test-password"}`,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		// tt — текущий сценарий. t.Run даёт ему своё имя и свой t.
		t.Run(tt.name, func(t *testing.T) {
			// Для каждого сценария создаём пустое хранилище сессий.
			sessions := scs.New()
			mux := NewRouter(fakePinger{}, "test", users, sessions)
			handler := sessions.LoadAndSave(mux)

			// Собираем POST с JSON текущего сценария, без входящей cookie.
			req := httptest.NewRequest(
				http.MethodPost, "/api/v1/auth/login", strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			// Читаем записанный ответ и закрываем его тело в конце подтеста.
			res := rec.Result()
			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			// При отказе cookie с именем нашей сессии не должно быть вовсе.
			// Даже cookie с пустым Value здесь была бы неожиданной.
			for _, cookie := range res.Cookies() {
				if cookie.Name == sessions.Cookie.Name {
					t.Fatalf("unexpected %q session cookie", cookie.Name)
				}
			}
		})
	}
}

func TestAuthSessionLifecycle(t *testing.T) {
	// Здесь ты создаёшь users, sessions и mux.
	hash, err := auth.HashPassword("test-password")
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	authUser := auth.User{
		ID:           42,
		Email:        "demo@example.test",
		PasswordHash: hash,
		Role:         "master",
	}
	users := loginUserFinder{user: authUser}
	sessions := scs.New()
	mux := NewRouter(fakePinger{}, "test", users, sessions)
	handler := sessions.LoadAndSave(mux)

	// 1. Собираем первый запрос. loginReq — то, что получит сервер.
	loginReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(`{"email":"demo@example.test","password":"test-password"}`),
	)
	loginReq.Header.Set("Content-Type", "application/json")

	// loginRec — место, куда обработчик запишет ответ.
	// ServeHTTP принимает сначала запись ответа, затем входящий запрос.
	loginRec := httptest.NewRecorder()
	handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusNoContent {
		t.Fatalf("login status = %d, want 204", loginRec.Code)
	}

	// 2. Читаем ответ первого запроса и берём из него cookie.
	loginRes := loginRec.Result()
	defer func() { _ = loginRes.Body.Close() }()

	// Пока cookie не найдена, sessionCookie равна nil.
	var sessionCookie *http.Cookie
	for _, cookie := range loginRes.Cookies() {
		if cookie.Name == sessions.Cookie.Name && cookie.Value != "" {
			sessionCookie = cookie
			break // Нашли нужную cookie, дальше список смотреть не нужно.
		}
	}
	if sessionCookie == nil {
		t.Fatal("login did not return a session cookie")
	}

	// 3. Собираем второй запрос. У GET в этом тесте нет тела, поэтому nil.
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(sessionCookie) // Переносим cookie из ответа login в новый запрос.

	// Второму запросу нужен свой recorder, чтобы прочитать именно его ответ.
	meRec := httptest.NewRecorder()
	handler.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me status = %d, want 200", meRec.Code)
	}
	body := meRec.Body.Bytes()
	var gotUser MeIdentity
	if err := json.Unmarshal(body, &gotUser); err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if gotUser.Email == nil {
		t.Fatal("email is missing")
	}
	if gotUser.Id == nil {
		t.Fatal("id is missing")
	}
	if gotUser.Role == nil {
		t.Fatal("role is missing")
	}
	if *gotUser.Email != authUser.Email {
		t.Fatalf("incorrect email got: %s, want: %s", *gotUser.Email, authUser.Email)
	}
	if *gotUser.Id != authUser.ID {
		t.Fatalf("incorrect id got: %d, want: %d", *gotUser.Id, authUser.ID)
	}
	if *gotUser.Role != authUser.Role {
		t.Fatalf("incorrect role got: %s, want: %s", *gotUser.Role, authUser.Role)
	}
	// 4. Отправляем logout с той же cookie.
	// Сервер по её токену поймёт, какую сессию завершить.
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)

	// Отдельный recorder запишет ответ именно на logout.
	logoutRec := httptest.NewRecorder()
	handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", logoutRec.Code)
	}

	// 5. После выхода снова отправляем исходную cookie из login.
	// Так мы проверяем, что сервер больше не принимает старый токен.
	meAfterLogoutReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meAfterLogoutReq.AddCookie(sessionCookie)

	meAfterLogoutRec := httptest.NewRecorder()
	handler.ServeHTTP(meAfterLogoutRec, meAfterLogoutReq)
	if meAfterLogoutRec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want 401", meAfterLogoutRec.Code)
	}

	logoutReq = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)

	logoutRec = httptest.NewRecorder()
	handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("second logout status = %d, want 204", logoutRec.Code)
	}
}
