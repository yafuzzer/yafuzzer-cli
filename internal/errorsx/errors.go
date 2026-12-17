// Package errorsx defines stable command exit codes.
package errorsx

import (
	"context"
	"errors"
	"fmt"
	"os"
)

type Error struct {
	Code int
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }
func New(code int, format string, args ...any) error {
	return &Error{code, fmt.Errorf(format, args...)}
}
func Code(err error) int {
	var e *Error
	switch {
	case err == nil:
		return 0
	case errors.Is(err, context.Canceled):
		return 130
	case errors.Is(err, os.ErrPermission):
		return 5
	case errors.As(err, &e):
		return e.Code
	default:
		return 1
	}
}
