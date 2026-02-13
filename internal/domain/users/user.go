package domain

import (
	"context"
	"time"
)

// UserID represents a unique identifier for a user.
type UserID string

// User represents a user entity in the system.
type User struct {
	ID        UserID    `db:"id" json:"id"`
	Username  string    `db:"username" json:"username"`
	Email     string    `db:"email" json:"email"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// UserCreate represents the data required to create a new user.
type UserCreate struct {
	Username string `db:"username" json:"username"`
	Email    string `db:"email" json:"email"`
	Password string `db:"-" json:"password"`
	PasswordHash string `db:"password_hash" json:"-"`
}

// UserUpdate represents the data required to update an existing user.
type UserUpdate struct {
	ID       UserID `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Email    string `db:"email" json:"email"`
}

// UserRepository defines the interface for user data operations.
type UserRepository interface {
	// CRUD Operations
	Create(ctx context.Context, user UserCreate) error
	Update(ctx context.Context, user UserUpdate) error
	Delete(ctx context.Context, id UserID) error

	// Read Operations
	FindUserByID(ctx context.Context, id UserID) (User, error)
	Users(ctx context.Context) ([]User, error)
}
