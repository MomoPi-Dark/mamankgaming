package repository

import (
	"context"
	"database/sql"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	PG *sqlx.DB
}

// NewUserRepository creates a new instance of UserRepository.
func NewUserRepository(pg *sqlx.DB) domain.UserRepository {
	return &userRepository{PG: pg}
}

// Create implements [UserRepository].
func (u *userRepository) Create(ctx context.Context, user domain.UserCreate) error {
	const query = `INSERT INTO users (username, email, password_hash) VALUES (:username, :email, :password_hash)`
	_, err := u.PG.NamedExecContext(ctx, query, user)
	return err
}

// Delete implements [UserRepository].
func (u *userRepository) Delete(ctx context.Context, id domain.UserID) error {
	const query = `DELETE FROM users WHERE id = $1`
	result, err := u.PG.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return err
}

// Update implements [UserRepository].
func (u *userRepository) Update(ctx context.Context, user domain.UserUpdate) error {
	const query = `UPDATE users SET username = :username, email = :email WHERE id = :id`
	result, err := u.PG.NamedExecContext(ctx, query, user)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return err
}

// FindUserByID implements [UserRepository].
func (u *userRepository) FindUserByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	const query = `SELECT id, username, email, created_at FROM users WHERE id = $1`
	var user domain.User
	err := u.PG.GetContext(ctx, &user, query, id)
	return user, err
}

// Users implements [UserRepository].
func (u *userRepository) Users(ctx context.Context) ([]domain.User, error) {
	const query = `SELECT id, username, email, created_at FROM users`
	var users []domain.User
	err := u.PG.SelectContext(ctx, &users, query)
	return users, err
}
