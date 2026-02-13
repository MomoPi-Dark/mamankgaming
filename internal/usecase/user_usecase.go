package usecase

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/MomoPi-Dark/boilerplate/internal/repository"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	UserRepository domain.UserRepository
}

func NewUserUseCase(pg *sqlx.DB) *UserUseCase {
	return &UserUseCase{
		UserRepository: repository.NewUserRepository(pg),
	}
}

// CreateUser: creates a new user
func (u *UserUseCase) CreateUser(ctx context.Context, user domain.UserCreate) error {
	if IsBlank(user.Username) {
		return NewValidationError("username", "username is required")
	}
	if IsBlank(user.Email) {
		return NewValidationError("email", "email is required")
	}
	if IsBlank(user.Password) {
		return NewValidationError("password", "password is required")
	}
	if !strings.Contains(user.Email, "@") {
		return NewValidationError("email", "email is invalid")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return WrapDatabase(err)
	}
	user.PasswordHash = string(hash)
	user.Password = ""

	if err := u.UserRepository.Create(ctx, user); err != nil {
		if IsUniqueViolation(err) {
			return WrapConflict(err)
		}
		return WrapDatabase(err)
	}

	return nil
}

// UpdateUser: updates an existing user
func (u *UserUseCase) UpdateUser(ctx context.Context, user domain.UserUpdate) error {
	if IsBlank(string(user.ID)) {
		return NewValidationError("id", "id is required")
	}
	if IsBlank(user.Username) {
		return NewValidationError("username", "username is required")
	}
	if IsBlank(user.Email) {
		return NewValidationError("email", "email is required")
	}
	if !strings.Contains(user.Email, "@") {
		return NewValidationError("email", "email is invalid")
	}

	if err := u.UserRepository.Update(ctx, user); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if IsUniqueViolation(err) {
			return WrapConflict(err)
		}
		return WrapDatabase(err)
	}

	return nil
}

// DeleteUser: deletes a user by ID
func (u *UserUseCase) DeleteUser(ctx context.Context, id domain.UserID) error {
	if IsBlank(string(id)) {
		return NewValidationError("id", "id is required")
	}

	if err := u.UserRepository.Delete(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return WrapDatabase(err)
	}

	return nil
}

// GetUserByID:	 retrieves a user by ID
func (u *UserUseCase) GetUserByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	if IsBlank(string(id)) {
		return domain.User{}, NewValidationError("id", "id is required")
	}

	user, err := u.UserRepository.FindUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, WrapDatabase(err)
	}

	return user, nil
}

// ListUsers: retrieves all users
func (u *UserUseCase) ListUsers(ctx context.Context) ([]domain.User, error) {
	users, err := u.UserRepository.Users(ctx)
	if err != nil {
		log.Print(err)
		return nil, WrapDatabase(err)
	}
	return users, nil
}
