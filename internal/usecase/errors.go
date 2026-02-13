package usecase

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrDatabase   = errors.New("database error")
	ErrUnauthorized = errors.New("unauthorized")
	ErrNotImplemented = errors.New("not implemented")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (e ValidationError) Unwrap() error {
	return ErrValidation
}

func NewValidationError(field, message string) error {
	return ValidationError{Field: field, Message: message}
}

func WrapConflict(err error) error {
	return fmt.Errorf("%w: %s", ErrConflict, "user already exists")
}

func WrapDatabase(err error) error {
	return fmt.Errorf("%w: %s", ErrDatabase, "database operation failed")
}

func IsUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}
