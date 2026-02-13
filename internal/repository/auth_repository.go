package repository

import (
	"context"
	"fmt"
	"time"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type authRepository struct {
	PG  *sqlx.DB
	RDB *redis.Client
}

// NewAuthRepository creates a new instance of AuthRepository.
func NewAuthRepository(pg *sqlx.DB, rdb *redis.Client) domain.AuthRepository {
	return &authRepository{
		PG:  pg,
		RDB: rdb,
	}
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
	if a.RDB == nil {
		return fmt.Errorf("redis client not initialized")
	}

	key := fmt.Sprintf("revoked_token:%s", refreshToken)
	ttl := 7 * 24 * time.Hour

	if err := a.RDB.Set(ctx, key, "revoked", ttl).Err(); err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	return nil
}
