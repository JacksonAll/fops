package fileops

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// newFilePerm is the mode requested for brand-new files before the umask is
// applied; with the usual umask of 022 the result is 0644.
const newFilePerm fs.FileMode = 0o666

// tempInfix marks fops temp files so a leftover one (after a power cut,
// say) is recognizable: ".<name>.fops-<random>".
const tempInfix = ".fops-"

// Options control how an operation treats existing files.
type Options struct {
	// Force allows create, copy, and combine to replace an existing
	// destination file, and makes delete succeed if the file is already
	// gone. It never allows replacing a directory.
	Force bool
}

// Ops performs file operations against an FS.
type Ops struct {
	fs FS
}

// New returns an Ops that uses fsys for all filesystem access.
func New(fsys FS) *Ops { return &Ops{fs: fsys} }

// Default returns an Ops backed by the real filesystem.
func Default() *Ops { return New(OSFS{}) }

// Create creates the file at path containing data (which may be empty).
func (o *Ops) Create(path string, data []byte, opts Options) error {
	const op = "create"
	target, err := o.statTarget(op, path)
	if err != nil {
		return err
	}
	if target != nil && !opts.Force {
		return &Error{Op: op, Path: path, Err: ErrExists}
	}
	return o.writeAtomic(op, path, outputFor(target), func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// Copy copies the regular file src to dst, preserving src's permission bits.
func (o *Ops) Copy(src, dst string, opts Options) error {
	const op = "copy"
	srcInfo, err := o.statSource(op, src)
	if err != nil {
		return err
	}
	target, err := o.statTarget(op, dst)
	if err != nil {
		return err
	}
	if target != nil {
		if os.SameFile(srcInfo, target) {
			return &Error{Op: op, Path: dst, Err: ErrSameFile}
		}
		if !opts.Force {
			return &Error{Op: op, Path: dst, Err: ErrExists}
		}
	}
	// Unlike cp(1) without -p, the source mode is kept exactly, ignoring
	// the umask: a copy of an executable script stays executable.
	out := outputSpec{perm: srcInfo.Mode().Perm(), exact: true, replace: target != nil}
	return o.writeAtomic(op, dst, out, func(w io.Writer) error {
		return o.appendFile(w, op, src)
	})
}

// Combine writes the contents of a followed by the contents of b to out.
// out must not be the same file as a or b: writing it would destroy an
// input. a and b may be the same file.
func (o *Ops) Combine(a, b, out string, opts Options) error {
	const op = "combine"
	aInfo, err := o.statSource(op, a)
	if err != nil {
		return err
	}
	bInfo, err := o.statSource(op, b)
	if err != nil {
		return err
	}
	target, err := o.statTarget(op, out)
	if err != nil {
		return err
	}
	if target != nil {
		if os.SameFile(aInfo, target) || os.SameFile(bInfo, target) {
			return &Error{Op: op, Path: out, Err: ErrSameFile}
		}
		if !opts.Force {
			return &Error{Op: op, Path: out, Err: ErrExists}
		}
	}
	return o.writeAtomic(op, out, outputFor(target), func(w io.Writer) error {
		if err := o.appendFile(w, op, a); err != nil {
			return err
		}
		return o.appendFile(w, op, b)
	})
}

// Delete removes the file at path. Directories are refused. A symbolic
// link is removed itself; its target is left alone. With Force, a missing
// file is not an error.
func (o *Ops) Delete(path string, opts Options) error {
	const op = "delete"
	info, err := o.fs.Lstat(path)
	if err != nil {
		if opts.Force && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return newError(op, path, err)
	}
	if info.IsDir() {
		return &Error{Op: op, Path: path, Err: ErrIsDir}
	}
	if err := o.fs.Remove(path); err != nil {
		if opts.Force && errors.Is(err, fs.ErrNotExist) {
			return nil // removed by someone else in the meantime
		}
		return newError(op, path, err)
	}
	return nil
}

// statSource checks that path exists and is a regular file (following
// symbolic links) and returns its FileInfo.
func (o *Ops) statSource(op, path string) (fs.FileInfo, error) {
	info, err := o.fs.Stat(path)
	if err != nil {
		return nil, newError(op, path, err)
	}
	if info.IsDir() {
		return nil, &Error{Op: op, Path: path, Err: ErrIsDir}
	}
	if !info.Mode().IsRegular() {
		return nil, &Error{Op: op, Path: path, Err: ErrNotRegular}
	}
	return info, nil
}

// statTarget inspects a destination path. It returns (nil, nil) if nothing
// exists there yet, the existing file's FileInfo if it is a regular file,
// and an error for directories, devices, and other special files, which
// fops never replaces.
func (o *Ops) statTarget(op, path string) (fs.FileInfo, error) {
	info, err := o.fs.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, newError(op, path, err)
	case info.IsDir():
		return nil, &Error{Op: op, Path: path, Err: ErrIsDir}
	case !info.Mode().IsRegular():
		return nil, &Error{Op: op, Path: path, Err: ErrNotRegular}
	}
	return info, nil
}

// appendFile streams the contents of path into w. Read errors are labeled
// with path so the message names the input that failed, not the output.
func (o *Ops) appendFile(w io.Writer, op, path string) error {
	f, err := o.fs.Open(path)
	if err != nil {
		return newError(op, path, err)
	}
	defer func() { _ = f.Close() }()
	_, err = io.Copy(w, labeledReader{r: f, op: op, path: path})
	return err
}

type labeledReader struct {
	r        io.Reader
	op, path string
}

func (l labeledReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = newError(l.op, l.path, err)
	}
	return n, err
}

// outputSpec describes the file writeAtomic should produce.
type outputSpec struct {
	perm fs.FileMode
	// exact applies perm with chmod after creation, bypassing the umask.
	// It is set when preserving an existing mode.
	exact bool
	// replace allows an existing destination to be replaced. It is true
	// only when the destination existed when checked and Force was given.
	replace bool
}

// outputFor keeps the mode of a file being replaced, and otherwise uses
// the default for new files (subject to the umask).
func outputFor(existing fs.FileInfo) outputSpec {
	if existing != nil {
		return outputSpec{perm: existing.Mode().Perm(), exact: true, replace: true}
	}
	return outputSpec{perm: newFilePerm}
}

// writeAtomic creates dst with the content produced by fill, such that dst
// either does not change or ends up complete; it is never left partially
// written. The steps are:
//
//  1. create a temp file next to dst (same directory, so same filesystem,
//     which rename and link require)
//  2. fill it, set its mode, fsync it, close it
//  3. move it into place: rename(2) when replacing an existing file is
//     allowed, link(2) otherwise, which fails if dst exists
//  4. fsync the directory so the new name itself survives a crash
//
// The temp file is removed on every path out of this function.
func (o *Ops) writeAtomic(op, dst string, out outputSpec, fill func(io.Writer) error) (err error) {
	dir, base := filepath.Split(dst)
	if dir == "" {
		dir = "."
	}

	tmp, err := o.fs.CreateTemp(dir, "."+base+tempInfix, out.perm)
	if err != nil {
		return newError(op, dst, err)
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
		// After a successful rename the temp name no longer exists and this
		// is a harmless no-op; after a link it removes the extra name.
		_ = o.fs.Remove(tmpName)
		if err != nil {
			err = newError(op, dst, err)
		}
	}()

	if err := fill(tmp); err != nil {
		return err
	}
	if out.exact {
		if err := tmp.Chmod(out.perm); err != nil {
			return err
		}
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	closed = true
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := o.place(tmpName, dst, out.replace); err != nil {
		return err
	}
	// Best effort: the data is already in place and complete, so a failure
	// here only weakens durability across a crash. Reporting it as a failed
	// command would be misleading.
	_ = o.fs.SyncDir(dir)
	return nil
}

// place moves the finished temp file to dst.
func (o *Ops) place(tmpName, dst string, replace bool) error {
	if replace {
		// rename(2) atomically swaps the old file for the new one.
		return o.fs.Rename(tmpName, dst)
	}
	// dst did not exist when checked. link(2) fails with EEXIST if it has
	// appeared since, so a file created concurrently is never clobbered.
	err := o.fs.Link(tmpName, dst)
	if err != nil && linkUnsupported(err) {
		// Some filesystems (FAT, some network mounts) do not support hard
		// links. Fall back to a plain rename, accepting a tiny race window.
		return o.fs.Rename(tmpName, dst)
	}
	return err
}

// linkUnsupported reports whether a link(2) error means the filesystem has
// no hard links, as opposed to a real failure such as EEXIST or EIO.
func linkUnsupported(err error) bool {
	return errors.Is(err, syscall.EPERM) || errors.Is(err, errors.ErrUnsupported)
}
