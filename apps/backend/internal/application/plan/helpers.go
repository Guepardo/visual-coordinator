package planapp

import "fmt"

func validationf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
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
