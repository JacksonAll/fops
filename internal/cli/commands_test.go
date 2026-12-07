package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests drive the full command tree in-process (argument parsing,
// fileops, error printing, exit codes) against real files in a temp dir.

func mustWrite(t *testing.T, p, content string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCommands(t *testing.T) {
	type check func(t *testing.T, dir string)

	fileIs := func(name, want string) check {
		return func(t *testing.T, dir string) {
			t.Helper()
			if got := mustRead(t, filepath.Join(dir, name)); got != want {
				t.Errorf("%s = %q, want %q", name, got, want)
			}
		}
	}
	absent := func(name string) check {
		return func(t *testing.T, dir string) {
			t.Helper()
			if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				t.Errorf("%s should not exist (err=%v)", name, err)
			}
		}
	}

	tests := []struct {
		name       string
		setup      map[string]string // files to create before running
		args       []string          // relative paths resolve inside the temp dir
		wantCode   int
		wantStderr string // substring; empty means stderr must be empty
		checks     []check
	}{
		// create
		{name: "create empty", args: []string{"create", "a"}, wantCode: ExitOK, checks: []check{fileIs("a", "")}},
		{name: "create with text", args: []string{"create", "a", "--text", "hi\n"}, checks: []check{fileIs("a", "hi\n")}},
		{name: "create with short flags", setup: map[string]string{"a": "old"}, args: []string{"create", "a", "-t", "new", "-f"}, checks: []check{fileIs("a", "new")}},
		{name: "create existing", setup: map[string]string{"a": "old"}, args: []string{"create", "a", "--text", "new"}, wantCode: ExitExists, wantStderr: "fops: create a: file already exists\nUse --force to overwrite it.\n", checks: []check{fileIs("a", "old")}},
		{name: "create in missing dir", args: []string{"create", "nope/a"}, wantCode: ExitNotFound, wantStderr: "create nope/a:"},
		{name: "create on a directory", args: []string{"create", "."}, wantCode: ExitError, wantStderr: "is a directory"},
		{name: "create without path", args: []string{"create"}, wantCode: ExitUsage, wantStderr: "Run 'fops create --help' for usage."},

		// copy
		{name: "copy", setup: map[string]string{"a": "data"}, args: []string{"copy", "a", "b"}, checks: []check{fileIs("b", "data"), fileIs("a", "data")}},
		{name: "copy existing", setup: map[string]string{"a": "new", "b": "old"}, args: []string{"copy", "a", "b"}, wantCode: ExitExists, wantStderr: "already exists", checks: []check{fileIs("b", "old")}},
		{name: "copy force", setup: map[string]string{"a": "new", "b": "old"}, args: []string{"copy", "--force", "a", "b"}, checks: []check{fileIs("b", "new")}},
		{name: "copy missing source", args: []string{"copy", "nope", "b"}, wantCode: ExitNotFound, wantStderr: "copy nope:", checks: []check{absent("b")}},
		{name: "copy onto itself", setup: map[string]string{"a": "x"}, args: []string{"copy", "-f", "a", "a"}, wantCode: ExitError, wantStderr: "same file"},
		{name: "copy one arg", args: []string{"copy", "a"}, wantCode: ExitUsage, wantStderr: "accepts 2 arg(s)"},

		// combine
		{name: "combine", setup: map[string]string{"a": "A\n", "b": "B\n"}, args: []string{"combine", "a", "b", "c"}, checks: []check{fileIs("c", "A\nB\n")}},
		{name: "combine into input", setup: map[string]string{"a": "A", "b": "B"}, args: []string{"combine", "a", "b", "a", "--force"}, wantCode: ExitError, wantStderr: "same file", checks: []check{fileIs("a", "A")}},
		{name: "combine existing", setup: map[string]string{"a": "A", "b": "B", "c": "C"}, args: []string{"combine", "a", "b", "c"}, wantCode: ExitExists, checks: []check{fileIs("c", "C")}, wantStderr: "already exists"},
		{name: "combine missing input", setup: map[string]string{"a": "A"}, args: []string{"combine", "a", "nope", "c"}, wantCode: ExitNotFound, wantStderr: "combine nope:", checks: []check{absent("c")}},
		{name: "combine two args", args: []string{"combine", "a", "b"}, wantCode: ExitUsage, wantStderr: "accepts 3 arg(s)"},

		// delete
		{name: "delete", setup: map[string]string{"a": "x"}, args: []string{"delete", "a"}, checks: []check{absent("a")}},
		{name: "delete missing", args: []string{"delete", "a"}, wantCode: ExitNotFound, wantStderr: "delete a:"},
		{name: "delete missing with force", args: []string{"delete", "-f", "a"}},
		{name: "delete directory", args: []string{"delete", "."}, wantCode: ExitError, wantStderr: "is a directory"},

		// usage
		{name: "unknown command", args: []string{"frobnicate"}, wantCode: ExitUsage, wantStderr: `unknown command "frobnicate"`},
		{name: "unknown flag", args: []string{"create", "a", "--bogus"}, wantCode: ExitUsage, wantStderr: "unknown flag: --bogus", checks: []check{absent("a")}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			for name, content := range tc.setup {
				mustWrite(t, name, content)
			}

			code, stdout, stderr := run(t, tc.args...)

			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", code, tc.wantCode, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want it empty: fops is silent on success", stdout)
			}
			switch {
			case tc.wantStderr == "" && stderr != "":
				t.Errorf("stderr = %q, want it empty", stderr)
			case !strings.Contains(stderr, tc.wantStderr):
				t.Errorf("stderr = %q, want it to contain %q", stderr, tc.wantStderr)
			}
			for _, c := range tc.checks {
				c(t, dir)
			}
		})
	}
}

func TestPermissionDeniedExitCode(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "secret")
	mustWrite(t, src, "x")
	if err := os.Chmod(src, 0o000); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := run(t, "copy", src, filepath.Join(dir, "out"))
	if code != ExitPermission {
		t.Errorf("exit code = %d, want %d (stderr: %q)", code, ExitPermission, stderr)
	}
}
