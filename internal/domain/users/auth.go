package domain

import (
	"context"
	"time"
)

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type AuthResult struct {
	User   User       `json:"user"`
	Tokens AuthTokens `json:"tokens"`
}

type UserWithPassword struct {
	ID           UserID    `db:"id"`
	Username     string    `db:"username"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

type AuthRepository interface {
	FindByIdentifier(ctx context.Context, identifier string) (UserWithPassword, error)
	VerifyPassword(hash, password string) error
	RevokeRefreshToken(ctx context.Context, refreshToken string) error
}

type RespondUsecaseError string

var (
	ErrValidation     = RespondUsecaseError("Validation Error")
	ErrConflict       = RespondUsecaseError("Conflict")
	ErrNotFound       = RespondUsecaseError("Not Found")
	ErrUnauthorized   = RespondUsecaseError("Unauthorized")
	ErrNotImplemented = RespondUsecaseError("Not Implemented")
	ErrInternalServer = RespondUsecaseError("Internal Server Error")
)
