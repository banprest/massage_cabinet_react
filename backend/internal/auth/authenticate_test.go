package auth

import (
	"context"
	"errors"
	"testing"
)

type fakeUserFinder struct {
	user User
	err  error
}

func (f fakeUserFinder) FindByEmail(_ context.Context, _ string) (User, error) {
	return f.user, f.err
}

func TestAuthenticateOK(t *testing.T) {
	const password = "test-password"
	const wrongPassword = "wrong-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	users := fakeUserFinder{user: User{
		ID: 1, Email: "demo@example.test", PasswordHash: hash, Role: "master",
	}}

	got, err := Authenticate(context.Background(), users, "demo@example.test", password)
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{ID: 1, Email: "demo@example.test", Role: "master"}
	if got != want {
		t.Errorf("identity = %+v, want %+v", got, want)
	}

	t.Run("wrong password", func(t *testing.T) {
		got, err := Authenticate(context.Background(), users, "demo@example.test", wrongPassword)
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
		}

		if got != (Identity{}) {
			t.Errorf("Identity = %+v, want empty Identity", got)
		}
	})
}
