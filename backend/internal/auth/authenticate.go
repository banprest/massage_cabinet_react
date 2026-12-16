package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type UserFinder interface {
	FindByEmail(ctx context.Context, email string) (User, error)
}

type Identity struct {
	ID    int64
	Email string
	Role  string
}

var ErrInvalidCredentials = errors.New("invalid credentials")

func Authenticate(ctx context.Context, users UserFinder, email, password string) (Identity, error) {
	user, err := users.FindByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, ErrInvalidCredentials
	}
	if err != nil {
		return Identity{}, fmt.Errorf("find user: %w", err)
	}

	match, err := VerifyPassword(password, user.PasswordHash)

	if err != nil {
		return Identity{}, fmt.Errorf("verify password: %w", err)
	}
	if !match {
		return Identity{}, ErrInvalidCredentials
	}

	return Identity{ID: user.ID, Email: user.Email, Role: user.Role}, nil
}
