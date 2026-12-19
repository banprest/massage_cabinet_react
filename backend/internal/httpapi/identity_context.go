package httpapi

import (
	"context"

	"github.com/banprest/massage_cabinet_react/backend/internal/auth"
)

type identityKey struct{}

func withIdentity(
	ctx context.Context,
	user auth.Identity,
) context.Context {
	return context.WithValue(ctx, identityKey{}, user)
}

func identityFromContext(
	ctx context.Context,
) (auth.Identity, bool) {
	user, ok := ctx.Value(identityKey{}).(auth.Identity)

	return user, ok
}
