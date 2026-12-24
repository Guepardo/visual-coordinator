package planapp

import (
	"errors"
	"fmt"
)

func validationf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
}

// wrapValidation translates a domain validation failure into the application
// validation sentinel while preserving the original cause.
func wrapValidation(err error) error {
	if errors.Is(err, ErrValidation) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrValidation, err)
}

// Validationf builds a validation error carrying the standard sentinel.
func Validationf(format string, args ...any) error {
	return validationf(format, args...)
}

// Conflictf builds a conflict error carrying the standard sentinel.
func Conflictf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConflict, fmt.Sprintf(format, args...))
}

// Forbiddenf builds a forbidden error carrying the standard sentinel.
func Forbiddenf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrForbidden, fmt.Sprintf(format, args...))
}
