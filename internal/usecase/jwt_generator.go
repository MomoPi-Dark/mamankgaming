package usecase

import (
	"errors"
	"time"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/golang-jwt/jwt/v5"
)

type JWTGenerator struct {
	AccessSecret  []byte
	RefreshSecret []byte
	Issuer        string
}

func NewJWTGenerator(accessSecret, refreshSecret, issuer string) *JWTGenerator {
	return &JWTGenerator{
		AccessSecret:  []byte(accessSecret),
		RefreshSecret: []byte(refreshSecret),
		Issuer:        issuer,
	}
}

type tokenClaims struct {
	Username  string `json:"username"`
	Email     string `json:"email"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func (g *JWTGenerator) GenerateAccessToken(user domain.User, expiresIn time.Duration) (string, error) {
	return g.generateToken(user, expiresIn, g.AccessSecret, "access")
}

func (g *JWTGenerator) GenerateRefreshToken(user domain.User, expiresIn time.Duration) (string, error) {
	return g.generateToken(user, expiresIn, g.RefreshSecret, "refresh")
}

func (g *JWTGenerator) generateToken(user domain.User, expiresIn time.Duration, secret []byte, tokenType string) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("token secret is empty")
	}

	now := time.Now()
	claims := tokenClaims{
		Username:  user.Username,
		Email:     user.Email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        string(user.ID),
			Issuer:    g.Issuer,
			Subject:   string(user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
			Audience:  []string{"user"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
