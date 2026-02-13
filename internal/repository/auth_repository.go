package repository

import (
	"context"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type authRepository struct {
	PG *sqlx.DB
}

// NewAuthRepository creates a new instance of AuthRepository.
func NewAuthRepository(pg *sqlx.DB) domain.AuthRepository {
	return &authRepository{PG: pg}
}

func (a *authRepository) FindByIdentifier(ctx context.Context, identifier string) (domain.UserWithPassword, error) {
	const query = `SELECT id, username, email, password_hash, created_at FROM users WHERE username = $1 OR email = $1 LIMIT 1`
	var user domain.UserWithPassword
	err := a.PG.GetContext(ctx, &user, query, identifier)
	return user, err
}

func (a *authRepository) VerifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (a *authRepository) RevokeRefreshToken(ctx context.Context, refreshToken string) error {
	return nil
}
