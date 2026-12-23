package planapp

import "errors"

var (
	ErrNotFound   = errors.New("resource not found")
	ErrValidation = errors.New("invalid request")
	ErrForbidden  = errors.New("forbidden")
	ErrConflict   = errors.New("conflict")
)
