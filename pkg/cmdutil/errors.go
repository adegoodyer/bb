package cmdutil

import (
	"errors"
	"fmt"
)

// ErrSilent exits 1 without printing anything further.
var ErrSilent = errors.New("silent error")

// ErrCancel exits 2 (user cancelled a prompt).
var ErrCancel = errors.New("cancelled")

// AuthError exits 4.
type AuthError struct{ err error }

func NewAuthError(err error) *AuthError { return &AuthError{err: err} }
func (e *AuthError) Error() string      { return e.err.Error() }
func (e *AuthError) Unwrap() error      { return e.err }

// FlagError is a usage error; the command's usage is printed after it.
type FlagError struct{ err error }

func FlagErrorf(format string, args ...any) *FlagError {
	return &FlagError{err: fmt.Errorf(format, args...)}
}
func (e *FlagError) Error() string { return e.err.Error() }
func (e *FlagError) Unwrap() error { return e.err }

// MutuallyExclusive returns a FlagError when more than one condition is true.
func MutuallyExclusive(message string, conditions ...bool) error {
	n := 0
	for _, c := range conditions {
		if c {
			n++
		}
	}
	if n > 1 {
		return FlagErrorf("%s", message)
	}
	return nil
}
