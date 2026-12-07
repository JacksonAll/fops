package fileops

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// FS is the small set of filesystem calls fileops needs. OSFS is the real
// implementation; tests wrap it to inject failures at any step.
type FS interface {
	Stat(name string) (fs.FileInfo, error)
	Lstat(name string) (fs.FileInfo, error)
	Open(name string) (io.ReadCloser, error)
	// CreateTemp creates a new, uniquely named file in dir whose name starts
	// with prefix. perm is filtered through the process umask, exactly as
	// for any newly created file.
	CreateTemp(dir, prefix string, perm fs.FileMode) (TempFile, error)
	Link(oldname, newname string) error
	Rename(oldname, newname string) error
	Remove(name string) error
	// SyncDir flushes a directory's entries (new names, renames) to disk.
	SyncDir(dir string) error
}

// TempFile is the writable file returned by FS.CreateTemp.
type TempFile interface {
	io.Writer
	Name() string
	Chmod(mode fs.FileMode) error
	Sync() error
	Close() error
}

// OSFS implements FS with the os package.
type OSFS struct{}

var _ FS = OSFS{}

// Stat calls os.Stat.
func (OSFS) Stat(name string) (fs.FileInfo, error) { return os.Stat(name) }

// Lstat calls os.Lstat.
func (OSFS) Lstat(name string) (fs.FileInfo, error) { return os.Lstat(name) }

// Open calls os.Open.
func (OSFS) Open(name string) (io.ReadCloser, error) {
	f, err := os.Open(name) //nolint:gosec // G304: opening user-supplied paths is the purpose of this tool.
	if err != nil {
		return nil, err // avoid returning a non-nil interface holding a nil *os.File
	}
	return f, nil
}

// CreateTemp creates a file named prefix + random suffix in dir with
// O_EXCL, retrying on the (astronomically unlikely) name collision.
//
// os.CreateTemp is not used because it always creates files with mode 0600;
// creating the file ourselves lets the kernel apply the user's umask to new
// files, like any other Unix tool.
func (OSFS) CreateTemp(dir, prefix string, perm fs.FileMode) (TempFile, error) {
	for range 100 {
		name := filepath.Join(dir, prefix+randomSuffix())
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm) //nolint:gosec // G304: name is derived from the user's destination path by design.
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return f, nil
	}
	return nil, &fs.PathError{Op: "createtemp", Path: filepath.Join(dir, prefix+"*"), Err: fs.ErrExist}
}

func randomSuffix() string {
	var b [8]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error on supported platforms
	return hex.EncodeToString(b[:])
}

// Link calls os.Link.
func (OSFS) Link(oldname, newname string) error { return os.Link(oldname, newname) }

// Rename calls os.Rename.
func (OSFS) Rename(oldname, newname string) error { return os.Rename(oldname, newname) }

// Remove calls os.Remove.
func (OSFS) Remove(name string) error { return os.Remove(name) }

// SyncDir opens dir and calls fsync on it.
func (OSFS) SyncDir(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // G304: dir is the parent of a user-supplied path.
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	return d.Sync()
}
