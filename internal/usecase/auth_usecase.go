package usecase

import (
	"context"
	"database/sql"
	"time"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/MomoPi-Dark/boilerplate/internal/repository"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type TokenGenerator interface {
	GenerateAccessToken(user domain.User, expiresIn time.Duration) (string, error)
	GenerateRefreshToken(user domain.User, expiresIn time.Duration) (string, error)
}

type AuthUseCase struct {
	AuthRepository domain.AuthRepository
	TokenGenerator TokenGenerator
	AccessTokenTTL time.Duration
	RefreshTokenTTL time.Duration
}

func NewAuthUseCase(pg *sqlx.DB, rdb *redis.Client, tokenGenerator TokenGenerator) *AuthUseCase {
	return &AuthUseCase{
		AuthRepository: repository.NewAuthRepository(pg, rdb),
		TokenGenerator: tokenGenerator,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 7 * 24 * time.Hour,
	}
}

func (a *AuthUseCase) Login(ctx context.Context, req domain.LoginRequest) (domain.AuthResult, error) {
	if IsBlank(req.Identifier) {
		return domain.AuthResult{}, NewValidationError("identifier", "identifier is required")
	}
	if IsBlank(req.Password) {
		return domain.AuthResult{}, NewValidationError("password", "password is required")
	}

	userWithPassword, err := a.AuthRepository.FindByIdentifier(ctx, req.Identifier)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AuthResult{}, ErrUnauthorized
		}
		return domain.AuthResult{}, WrapDatabase(err)
	}

	if err := a.AuthRepository.VerifyPassword(userWithPassword.PasswordHash, req.Password); err != nil {
		return domain.AuthResult{}, ErrUnauthorized
	}

	user := domain.User{
		ID:        userWithPassword.ID,
		Username:  userWithPassword.Username,
		Email:     userWithPassword.Email,
		CreatedAt: userWithPassword.CreatedAt,
	}

	if a.TokenGenerator == nil {
		return domain.AuthResult{}, ErrNotImplemented
	}

	accessToken, err := a.TokenGenerator.GenerateAccessToken(user, a.AccessTokenTTL)
	if err != nil {
		return domain.AuthResult{}, WrapDatabase(err)
	}

	refreshToken, err := a.TokenGenerator.GenerateRefreshToken(user, a.RefreshTokenTTL)
	if err != nil {
		return domain.AuthResult{}, WrapDatabase(err)
	}

	return domain.AuthResult{
		User: user,
		Tokens: domain.AuthTokens{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    int64(a.AccessTokenTTL.Seconds()),
		},
	}, nil
}

func (a *AuthUseCase) Logout(ctx context.Context, req domain.LogoutRequest) error {
	if IsBlank(req.RefreshToken) {
		return NewValidationError("refresh_token", "refresh token is required")
	}

	if err := a.AuthRepository.RevokeRefreshToken(ctx, req.RefreshToken); err != nil {
		return WrapDatabase(err)
	}

	return nil
}
