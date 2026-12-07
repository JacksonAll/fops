package fileops

import (
	"errors"
	"io/fs"
)

// Sentinel errors. Test for them with errors.Is; they are wrapped in *Error
// together with the operation and path.
//
// ErrExists, ErrNotFound, and ErrPermission are aliases of the io/fs
// sentinels, so errors returned directly by the operating system (which
// match those) are classified the same way as errors produced here.
var (
	ErrExists     = fs.ErrExist
	ErrNotFound   = fs.ErrNotExist
	ErrPermission = fs.ErrPermission

	ErrIsDir      = errors.New("is a directory")
	ErrNotRegular = errors.New("not a regular file")
	ErrSameFile   = errors.New("input and output are the same file")
)

// Error records a failed operation and the path that caused it, in the
// style of fs.PathError: "copy notes.txt: file already exists".
type Error struct {
	Op   string // "create", "copy", "combine", or "delete"
	Path string // the path the user supplied, not an internal temp file
	Err  error  // the underlying cause; match it with errors.Is
}

func (e *Error) Error() string { return e.Op + " " + e.Path + ": " + e.Err.Error() }

// Unwrap lets errors.Is and errors.As see the underlying cause.
func (e *Error) Unwrap() error { return e.Err }

// newError labels err with op and path. If err is already an *Error it is
// returned unchanged, so the most specific label wins. If err is an
// *fs.PathError from the OS, its inner cause is kept but its path is
// replaced: the user should see their own path, not an internal temp file
// or the name of a syscall.
func newError(op, path string, err error) error {
	var e *Error
	if errors.As(err, &e) {
		return err
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return &Error{Op: op, Path: path, Err: err}
}
