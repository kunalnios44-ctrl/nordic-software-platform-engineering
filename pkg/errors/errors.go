package errors

import (
	stderrors "errors"
	"fmt"
)

var (
	ErrInvalidInput = stderrors.New("invalid input")
	ErrUnauthorized = stderrors.New("unauthorized")
	ErrForbidden    = stderrors.New("forbidden")
	ErrNotFound     = stderrors.New("not found")
	ErrInternal     = stderrors.New("internal error")
)

// Wrap adds context while preserving the wrapped error for errors.Is and errors.As.
// A nil error remains nil.
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	if message == "" {
		return err
	}
	return fmt.Errorf("%s: %w", message, err)
}
