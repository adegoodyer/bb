package cmdutil

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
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

// NoResultsError means a listing found nothing. As in gh it exits 0, and the
// message is printed to stderr only when stdout is a terminal.
type NoResultsError struct{ message string }

func NewNoResultsError(message string) NoResultsError { return NoResultsError{message: message} }
func (e NoResultsError) Error() string                { return e.message }

// ErrPending exits 8, as gh does when checks are still running.
var ErrPending = errors.New("checks pending")

// ExactArgs is cobra.ExactArgs with gh's FlagError message for a missing argument.
func ExactArgs(n int, missing string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n {
			return FlagErrorf("%s", missing)
		}
		return cobra.ExactArgs(n)(cmd, args)
	}
}
