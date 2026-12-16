package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         string
}

type Store struct {
	pool *pgxpool.Pool
}

func (s Store) FindByEmail(ctx context.Context, email string) (User, error) {
	const query = `SELECT id, email, password_hash, role
	FROM users
	WHERE lower(email) = lower(btrim($1::text))`

	var user User
	row := s.pool.QueryRow(ctx, query, email)
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role); err != nil {
		return User{}, err
	}
	return user, nil
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s Store) FindIdentityById(ctx context.Context, id int64) (Identity, error) {
	const query = `SELECT id, email, role
	FROM users
	WHERE id = $1`

	var identity Identity
	row := s.pool.QueryRow(ctx, query, id)
	if err := row.Scan(&identity.ID, &identity.Email, &identity.Role); err != nil {
		return Identity{}, err
	}
	return identity, nil
}
