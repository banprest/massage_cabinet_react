package httpapi

import (
	"context"
	"errors"
	"strings"

	"github.com/alexedwards/scs/v2"
	"github.com/banprest/massage_cabinet_react/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

const sessionUserIDKey = "user_id"

type authUsers interface {
	auth.UserFinder
	FindIdentityById(ctx context.Context, id int64) (auth.Identity, error)
}

type apiHandler struct {
	healthHandler
	users    authUsers
	sessions *scs.SessionManager
}

func (h apiHandler) Login(ctx context.Context, request LoginRequestObject) (LoginResponseObject, error) {
	if request.Body == nil {
		return Login400Response{}, nil
	}
	email := strings.TrimSpace(request.Body.Email)
	password := request.Body.Password
	if email == "" || password == "" {
		return Login400Response{}, nil
	}
	identity, err := auth.Authenticate(ctx, h.users, email, password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		return Login401Response{}, nil
	}
	if err != nil {
		return Login500Response{}, nil
	}

	err = h.sessions.RenewToken(ctx)
	if err != nil {
		return Login500Response{}, nil
	}
	h.sessions.Put(ctx, "user_id", identity.ID)
	return Login204Response{}, nil
}

func (h apiHandler) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	id := h.sessions.GetInt64(ctx, sessionUserIDKey)
	if id == 0 {
		return GetMe401Response{}, nil
	}

	identity, err := h.users.FindIdentityById(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return GetMe401Response{}, nil
	}
	if err != nil {
		return GetMe500Response{}, nil
	}
	return GetMe200JSONResponse{Id: &identity.ID, Email: &identity.Email, Role: &identity.Role}, nil
}

func (h apiHandler) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	if err := h.sessions.Destroy(ctx); err != nil {
		return Logout500Response{}, nil
	}

	return Logout204Response{}, nil
}
