package fileops

import (
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"syscall"
	"testing"
)

// faultFS wraps the real filesystem and fails one chosen step. It proves
// that whatever step fails, the destination is left untouched and no temp
// file is left behind.
type faultFS struct {
	OSFS
	fail     string // which step fails: see the cases in TestWriteFaults
	injected error
}

func (f *faultFS) err(step string) error {
	if f.fail == step {
		return f.injected
	}
	return nil
}

func (f *faultFS) CreateTemp(dir, prefix string, perm fs.FileMode) (TempFile, error) {
	if err := f.err("createtemp"); err != nil {
		return nil, err
	}
	t, err := f.OSFS.CreateTemp(dir, prefix, perm)
	if err != nil {
		return nil, err
	}
	return &faultFile{TempFile: t, fs: f}, nil
}

func (f *faultFS) Open(name string) (io.ReadCloser, error) {
	r, err := f.OSFS.Open(name)
	if err != nil {
		return nil, err
	}
	if f.fail == "read" {
		return failingReader{err: f.injected}, nil
	}
	return r, nil
}

func (f *faultFS) Link(oldname, newname string) error {
	if err := f.err("link"); err != nil {
		return err
	}
	return f.OSFS.Link(oldname, newname)
}

func (f *faultFS) Rename(oldname, newname string) error {
	if err := f.err("rename"); err != nil {
		return err
	}
	return f.OSFS.Rename(oldname, newname)
}

func (f *faultFS) SyncDir(dir string) error {
	if err := f.err("syncdir"); err != nil {
		return err
	}
	return f.OSFS.SyncDir(dir)
}

type faultFile struct {
	TempFile
	fs *faultFS
}

// Write writes half of p and then fails, so a non-atomic implementation
// would leave a truncated file behind.
func (f *faultFile) Write(p []byte) (int, error) {
	if f.fs.fail != "write" {
		return f.TempFile.Write(p)
	}
	n, _ := f.TempFile.Write(p[:len(p)/2])
	return n, f.fs.injected
}

func (f *faultFile) Chmod(mode fs.FileMode) error {
	if err := f.fs.err("chmod"); err != nil {
		return err
	}
	return f.TempFile.Chmod(mode)
}

func (f *faultFile) Sync() error {
	if err := f.fs.err("sync"); err != nil {
		return err
	}
	return f.TempFile.Sync()
}

func (f *faultFile) Close() error {
	err := f.TempFile.Close()
	if ferr := f.fs.err("close"); ferr != nil {
		return ferr
	}
	return err
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }
func (failingReader) Close() error               { return nil }

func TestWriteFaults(t *testing.T) {
	injected := syscall.EIO
	steps := []string{"createtemp", "read", "write", "chmod", "sync", "close", "link", "rename"}

	for _, step := range steps {
		for _, force := range []bool{false, true} {
			name := step
			if force {
				name += "/replacing existing file"
			}
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				src := writeFile(t, dir, "src", "new content that is long enough to split", 0o755)
				dst := filepath.Join(dir, "dst")
				if force {
					writeFile(t, dir, "dst", "original", 0o644)
				}
				ops := New(&faultFS{fail: step, injected: injected})

				err := ops.Copy(src, dst, Options{Force: force})

				// "link" is only used for new files and "rename" only when
				// replacing; the other step succeeds and so must the copy.
				unused := (step == "link" && force) || (step == "rename" && !force)
				if unused {
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					return
				}
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if !errors.Is(err, injected) {
					t.Errorf("err = %v, want it to wrap %v", err, injected)
				}
				var e *Error
				if !errors.As(err, &e) || e.Op != "copy" {
					t.Errorf("err = %#v, want *Error with Op copy", err)
				}
				if force {
					if got := readFile(t, dst); got != "original" {
						t.Errorf("dst = %q, want the original content untouched", got)
					}
				} else {
					assertNotExist(t, dst)
				}
				assertNoTempFiles(t, dir)
			})
		}
	}
}

func TestReadErrorNamesTheSourceFile(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a", "A", 0o644)
	b := writeFile(t, dir, "b", "B", 0o644)
	ops := New(&faultFS{fail: "read", injected: syscall.EIO})

	err := ops.Combine(a, b, filepath.Join(dir, "out"), Options{})

	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if e.Path != a {
		t.Errorf("error names %q, want the failing input %q", e.Path, a)
	}
}

// A failed directory fsync happens after the file is complete and in
// place, so it must not turn a successful operation into a failure.
func TestSyncDirFailureIsNotFatal(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "f")
	ops := New(&faultFS{fail: "syncdir", injected: syscall.EINVAL})
	if err := ops.Create(dst, []byte("x"), Options{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if readFile(t, dst) != "x" {
		t.Error("file not written")
	}
}

// linkUnsupportedFS simulates a filesystem without hard links (FAT, some
// network mounts), where link(2) fails with EPERM.
type linkUnsupportedFS struct{ OSFS }

func (linkUnsupportedFS) Link(string, string) error { return syscall.EPERM }

func TestFallbackWhenHardLinksUnsupported(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "f")
	if err := New(linkUnsupportedFS{}).Create(dst, []byte("x"), Options{}); err != nil {
		t.Fatal(err)
	}
	if readFile(t, dst) != "x" {
		t.Error("file not written")
	}
	assertNoTempFiles(t, dir)
}

// raceFS creates the destination between fops' existence check and the
// final step, simulating another process racing to create the same file.
type raceFS struct {
	OSFS
	dst string
}

func (r raceFS) Link(oldname, newname string) error {
	if err := writeRaw(r.dst, "written by someone else"); err != nil {
		return err
	}
	return r.OSFS.Link(oldname, newname)
}

func writeRaw(p, s string) error {
	f, err := OSFS{}.CreateTemp(filepath.Dir(p), "race", 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write([]byte(s)); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return OSFS{}.Rename(f.Name(), p)
}

func TestConcurrentlyCreatedFileIsNotClobbered(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "f")

	err := New(raceFS{dst: dst}).Create(dst, []byte("from fops"), Options{})

	assertErr(t, err, ErrExists, "create")
	if got := readFile(t, dst); got != "written by someone else" {
		t.Errorf("dst = %q, the other writer's file was clobbered", got)
	}
	assertNoTempFiles(t, dir)
}
