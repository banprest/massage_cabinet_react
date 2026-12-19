package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (h apiHandler) requireUser(
	next StrictHandlerFunc,
	operationID string,
) StrictHandlerFunc {
	var unauthorized, serverError any

	switch operationID {
	case "Login", "Logout", "GetHealth":
		return next

	case "GetMe":
		unauthorized = GetMe401Response{}
		serverError = GetMe500Response{}

	case "GetMasterCabinet":
		unauthorized = GetMasterCabinet401Response{}
		serverError = GetMasterCabinet500Response{}

	default:
		return func(context.Context, http.ResponseWriter, *http.Request, any) (any, error) {
			return nil, errors.New("access rule is missing")
		}
	}

	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		id := h.sessions.GetInt64(ctx, sessionUserIDKey)

		if id == 0 {
			return unauthorized, nil
		}

		user, err := h.users.FindIdentityById(ctx, id)

		if errors.Is(err, pgx.ErrNoRows) {
			return unauthorized, nil
		}

		if err != nil {
			return serverError, nil
		}

		userCtx := withIdentity(ctx, user)

		return next(userCtx, w, r, request)
	}
}
