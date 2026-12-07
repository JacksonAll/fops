package fileops

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestCreate(t *testing.T) {
	tests := []struct {
		name     string
		existing *string // content of a pre-existing file, nil for none
		data     string
		force    bool
		want     string
		wantErr  error
	}{
		{name: "empty file", data: "", want: ""},
		{name: "with text", data: "hello\n", want: "hello\n"},
		{name: "binary data", data: "\x00\xff\x01", want: "\x00\xff\x01"},
		{name: "existing without force", existing: ptr("old"), data: "new", want: "old", wantErr: ErrExists},
		{name: "existing with force", existing: ptr("old"), data: "new", force: true, want: "new"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "f.txt")
			if tc.existing != nil {
				writeFile(t, dir, "f.txt", *tc.existing, 0o644)
			}

			err := Default().Create(p, []byte(tc.data), Options{Force: tc.force})

			if tc.wantErr != nil {
				assertErr(t, err, tc.wantErr, "create")
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := readFile(t, p); got != tc.want {
				t.Errorf("content = %q, want %q", got, tc.want)
			}
			assertNoTempFiles(t, dir)
		})
	}
}

func TestCreateRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := Default().Create("rel.txt", []byte("x"), Options{}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, "rel.txt"); got != "x" {
		t.Errorf("content = %q, want %q", got, "x")
	}
}

func TestCreateNewFileHonorsUmask(t *testing.T) {
	old := syscall.Umask(0o027)
	defer syscall.Umask(old)

	p := filepath.Join(t.TempDir(), "f")
	if err := Default().Create(p, nil, Options{}); err != nil {
		t.Fatal(err)
	}
	assertMode(t, p, 0o640) // 0666 &^ 0027
}

func TestCreateForceKeepsExistingMode(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "script.sh", "old", 0o750)
	if err := Default().Create(p, []byte("new"), Options{Force: true}); err != nil {
		t.Fatal(err)
	}
	assertMode(t, p, 0o750)
}

func TestCreateErrors(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		path    string
		force   bool
		wantErr error
	}{
		{"directory", dir, false, ErrIsDir},
		{"directory with force", dir, true, ErrIsDir},
		{"missing parent directory", filepath.Join(dir, "nope", "f"), false, ErrNotFound},
		{"special file", os.DevNull, true, ErrNotRegular},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Default().Create(tc.path, []byte("x"), Options{Force: tc.force})
			assertErr(t, err, tc.wantErr, "create")
		})
	}
}

func TestCopy(t *testing.T) {
	tests := []struct {
		name     string
		mode     fs.FileMode
		existing *string
		force    bool
		wantErr  error
		want     string
	}{
		{name: "new destination", mode: 0o644, want: "source data"},
		{name: "preserves executable mode", mode: 0o755, want: "source data"},
		{name: "preserves restrictive mode", mode: 0o600, want: "source data"},
		{name: "existing without force", mode: 0o644, existing: ptr("keep"), wantErr: ErrExists, want: "keep"},
		{name: "existing with force", mode: 0o644, existing: ptr("replace me"), force: true, want: "source data"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := writeFile(t, dir, "src", "source data", tc.mode)
			dst := filepath.Join(dir, "dst")
			if tc.existing != nil {
				writeFile(t, dir, "dst", *tc.existing, 0o644)
			}

			err := Default().Copy(src, dst, Options{Force: tc.force})

			if tc.wantErr != nil {
				assertErr(t, err, tc.wantErr, "copy")
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assertMode(t, dst, tc.mode)
			}
			if got := readFile(t, dst); got != tc.want {
				t.Errorf("dst content = %q, want %q", got, tc.want)
			}
			if got := readFile(t, src); got != "source data" {
				t.Errorf("src was modified: %q", got)
			}
			assertNoTempFiles(t, dir)
		})
	}
}

func TestCopyErrors(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src", "data", 0o644)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(src, link); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		src, dst string
		force    bool
		wantErr  error
	}{
		{"missing source", filepath.Join(dir, "nope"), filepath.Join(dir, "out"), false, ErrNotFound},
		{"source is a directory", dir, filepath.Join(dir, "out"), false, ErrIsDir},
		{"source is not a regular file", os.DevNull, filepath.Join(dir, "out"), false, ErrNotRegular},
		{"destination is a directory", src, dir, true, ErrIsDir},
		{"same path", src, src, true, ErrSameFile},
		{"same file through a symlink", src, link, true, ErrSameFile},
		{"same file without force", src, src, false, ErrSameFile},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Default().Copy(tc.src, tc.dst, Options{Force: tc.force})
			assertErr(t, err, tc.wantErr, "copy")
		})
	}
	if got := readFile(t, src); got != "data" {
		t.Errorf("source changed: %q", got)
	}
}

func TestCombine(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a", "first\n", 0o644)
	b := writeFile(t, dir, "b", "second\n", 0o644)
	empty := writeFile(t, dir, "empty", "", 0o644)

	tests := []struct {
		name string
		a, b string
		want string
	}{
		{"two files", a, b, "first\nsecond\n"},
		{"reversed order", b, a, "second\nfirst\n"},
		{"same input twice", a, a, "first\nfirst\n"},
		{"empty first", empty, b, "second\n"},
		{"empty second", a, empty, "first\n"},
		{"both empty", empty, empty, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			if err := Default().Combine(tc.a, tc.b, out, Options{}); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, out); got != tc.want {
				t.Errorf("out = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCombineExistingOutput(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a", "A", 0o644)
	b := writeFile(t, dir, "b", "B", 0o644)
	out := writeFile(t, dir, "out", "old", 0o600)

	err := Default().Combine(a, b, out, Options{})
	assertErr(t, err, ErrExists, "combine")
	if got := readFile(t, out); got != "old" {
		t.Errorf("out changed without --force: %q", got)
	}

	if err := Default().Combine(a, b, out, Options{Force: true}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, out); got != "AB" {
		t.Errorf("out = %q, want %q", got, "AB")
	}
	assertMode(t, out, 0o600)
	assertNoTempFiles(t, dir)
}

func TestCombineErrors(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a", "A", 0o644)
	b := writeFile(t, dir, "b", "B", 0o644)
	out := filepath.Join(dir, "out")

	tests := []struct {
		name      string
		a, b, out string
		wantErr   error
	}{
		{"output is first input", a, b, a, ErrSameFile},
		{"output is second input", a, b, b, ErrSameFile},
		{"missing first input", filepath.Join(dir, "x"), b, out, ErrNotFound},
		{"missing second input", a, filepath.Join(dir, "x"), out, ErrNotFound},
		{"input is a directory", a, dir, out, ErrIsDir},
		{"output is a directory", a, b, dir, ErrIsDir},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Default().Combine(tc.a, tc.b, tc.out, Options{Force: true})
			assertErr(t, err, tc.wantErr, "combine")
		})
	}
	if readFile(t, a) != "A" || readFile(t, b) != "B" {
		t.Error("inputs were modified")
	}
	assertNotExist(t, out)
}

func TestDelete(t *testing.T) {
	t.Run("regular file", func(t *testing.T) {
		p := writeFile(t, t.TempDir(), "f", "x", 0o644)
		if err := Default().Delete(p, Options{}); err != nil {
			t.Fatal(err)
		}
		assertNotExist(t, p)
	})

	t.Run("symlink removes the link, not the target", func(t *testing.T) {
		dir := t.TempDir()
		target := writeFile(t, dir, "target", "x", 0o644)
		link := filepath.Join(dir, "link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := Default().Delete(link, Options{}); err != nil {
			t.Fatal(err)
		}
		assertNotExist(t, link)
		if readFile(t, target) != "x" {
			t.Error("symlink target was affected")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		err := Default().Delete(filepath.Join(t.TempDir(), "nope"), Options{})
		assertErr(t, err, ErrNotFound, "delete")
	})

	t.Run("missing file with force", func(t *testing.T) {
		if err := Default().Delete(filepath.Join(t.TempDir(), "nope"), Options{Force: true}); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("directory is refused even with force", func(t *testing.T) {
		dir := t.TempDir()
		err := Default().Delete(dir, Options{Force: true})
		assertErr(t, err, ErrIsDir, "delete")
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("directory was removed: %v", err)
		}
	})
}

func TestPermissionErrors(t *testing.T) {
	skipIfRoot(t)

	t.Run("unreadable source", func(t *testing.T) {
		dir := t.TempDir()
		src := writeFile(t, dir, "src", "secret", 0o000)
		err := Default().Copy(src, filepath.Join(dir, "dst"), Options{})
		assertErr(t, err, ErrPermission, "copy")
		assertNotExist(t, filepath.Join(dir, "dst"))
		assertNoTempFiles(t, dir)
	})

	t.Run("read-only source can be copied", func(t *testing.T) {
		dir := t.TempDir()
		src := writeFile(t, dir, "src", "data", 0o444)
		dst := filepath.Join(dir, "dst")
		if err := Default().Copy(src, dst, Options{}); err != nil {
			t.Fatal(err)
		}
		assertMode(t, dst, 0o444)
	})

	unwritableDir := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		return dir
	}

	t.Run("create in unwritable directory", func(t *testing.T) {
		dir := unwritableDir(t)
		err := Default().Create(filepath.Join(dir, "f"), []byte("x"), Options{})
		assertErr(t, err, ErrPermission, "create")
	})

	t.Run("delete in unwritable directory", func(t *testing.T) {
		dir := t.TempDir()
		p := writeFile(t, dir, "f", "x", 0o644)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		err := Default().Delete(p, Options{})
		assertErr(t, err, ErrPermission, "delete")
	})
}

func TestErrorMessage(t *testing.T) {
	err := &Error{Op: "copy", Path: "notes.txt", Err: ErrExists}
	if got, want := err.Error(), "copy notes.txt: file already exists"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, fs.ErrExist) {
		t.Error("ErrExists should match fs.ErrExist")
	}
}

func ptr(s string) *string { return &s }
