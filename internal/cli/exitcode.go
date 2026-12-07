package cli

import (
	"errors"

	"github.com/JacksonAll/fops/internal/fileops"
)

// Exit codes. These are part of the public interface (documented in the
// README and the man page), so existing values must never change meaning.
const (
	ExitOK         = 0 // success
	ExitError      = 1 // operation failed (I/O error, directory given, same file, ...)
	ExitUsage      = 2 // bad command line: unknown command or flag, wrong number of arguments
	ExitExists     = 3 // destination already exists and --force was not given
	ExitNotFound   = 4 // a source or target file does not exist
	ExitPermission = 5 // permission denied
)

// opError marks an error that came from performing a file operation, as
// opposed to an error from parsing the command line. Any error that reaches
// Run without this marker was produced by Cobra itself (unknown command,
// bad flag, wrong argument count) and is therefore a usage error.
type opError struct{ err error }

func (e *opError) Error() string { return e.err.Error() }
func (e *opError) Unwrap() error { return e.err }

// runErr marks a non-nil error from fileops as an operation error.
func runErr(err error) error {
	if err == nil {
		return nil
	}
	return &opError{err: err}
}

// ExitCode maps an error returned by the command tree to a process exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var op *opError
	if !errors.As(err, &op) {
		return ExitUsage
	}
	switch {
	case errors.Is(err, fileops.ErrExists):
		return ExitExists
	case errors.Is(err, fileops.ErrNotFound):
		return ExitNotFound
	case errors.Is(err, fileops.ErrPermission):
		return ExitPermission
	default:
		return ExitError
	}
}
