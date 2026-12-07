// Package integration tests the real fops binary end to end: each test
// runs the executable as a separate process, exactly as a user or script
// would, in a fresh temporary directory.
//
// By default TestMain builds the binary from ./cmd/fops. Set FOPS_BIN to
// test a prebuilt binary instead, such as a release artifact:
//
//	FOPS_BIN=/usr/bin/fops go test ./test/integration/...
package integration

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const testVersion = "0.0.0-integration"

var fopsBin string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	if bin := os.Getenv("FOPS_BIN"); bin != "" {
		fopsBin = bin
		return m.Run()
	}

	dir, err := os.MkdirTemp("", "fops-integration-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	fopsBin = filepath.Join(dir, "fops")
	build := exec.Command("go", "build",
		"-ldflags", "-X github.com/JacksonAll/fops/internal/version.Version="+testVersion,
		"-o", fopsBin, "../../cmd/fops")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building fops: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

type result struct {
	code           int
	stdout, stderr string
}

// fops runs the binary in dir with args.
func fops(t *testing.T, dir string, args ...string) result {
	t.Helper()
	cmd := exec.Command(fopsBin, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("running fops: %v", err)
	}
	return result{code: cmd.ProcessState.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}
}

func mustSucceed(t *testing.T, r result) {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("exit code %d, stderr: %s", r.code, r.stderr)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestWorkflow walks through every command the way a user would.
func TestWorkflow(t *testing.T) {
	dir := t.TempDir()
	path := func(name string) string { return filepath.Join(dir, name) }

	mustSucceed(t, fops(t, dir, "create", "empty.txt"))
	if got := readFile(t, path("empty.txt")); got != "" {
		t.Errorf("empty.txt = %q, want empty", got)
	}

	mustSucceed(t, fops(t, dir, "create", "hello.txt", "--text", "hello\n"))
	mustSucceed(t, fops(t, dir, "create", "world.txt", "--text", "world\n"))

	mustSucceed(t, fops(t, dir, "copy", "hello.txt", "hello-copy.txt"))
	if got := readFile(t, path("hello-copy.txt")); got != "hello\n" {
		t.Errorf("hello-copy.txt = %q", got)
	}

	mustSucceed(t, fops(t, dir, "combine", "hello.txt", "world.txt", "both.txt"))
	if got := readFile(t, path("both.txt")); got != "hello\nworld\n" {
		t.Errorf("both.txt = %q", got)
	}

	for _, name := range []string{"empty.txt", "hello.txt", "world.txt", "hello-copy.txt", "both.txt"} {
		mustSucceed(t, fops(t, dir, "delete", name))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("directory not empty after deleting everything: %v", entries)
	}
}

// TestExitCodes checks the documented exit codes, which scripts rely on.
func TestExitCodes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"success", []string{"copy", "a", "b"}, 0},
		{"operation error", []string{"delete", "."}, 1},
		{"usage error", []string{"copy", "a"}, 2},
		{"unknown command", []string{"move", "a", "b"}, 2},
		{"already exists", []string{"create", "a"}, 3},
		{"not found", []string{"copy", "missing", "c"}, 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fops(t, dir, tc.args...)
			if r.code != tc.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", r.code, tc.wantCode, r.stderr)
			}
			if tc.wantCode != 0 && !strings.HasPrefix(r.stderr, "fops: ") {
				t.Errorf("stderr = %q, want a 'fops: ' error message", r.stderr)
			}
		})
	}
}

func TestVersion(t *testing.T) {
	r := fops(t, t.TempDir(), "--version")
	mustSucceed(t, r)
	if !strings.HasPrefix(r.stdout, "fops ") {
		t.Errorf("--version = %q", r.stdout)
	}
	if os.Getenv("FOPS_BIN") == "" && !strings.Contains(r.stdout, testVersion) {
		t.Errorf("--version = %q, want the version injected with -ldflags (%s)", r.stdout, testVersion)
	}
}

func TestCopyPreservesMode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "script.sh")
	if err := os.WriteFile(src, []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(src, 0o755); err != nil {
		t.Fatal(err)
	}
	mustSucceed(t, fops(t, dir, "copy", "script.sh", "script-copy.sh"))

	info, err := os.Stat(filepath.Join(dir, "script-copy.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, want -rwxr-xr-x", info.Mode().Perm())
	}
}

// TestLargeFiles makes sure data is streamed correctly well past any
// internal buffer size.
func TestLargeFiles(t *testing.T) {
	dir := t.TempDir()
	a := bytes.Repeat([]byte("0123456789abcdef"), 1<<20) // 16 MiB
	b := bytes.Repeat([]byte{0x00, 0xff}, 1<<19)         // 1 MiB of binary data
	if err := os.WriteFile(filepath.Join(dir, "a"), a, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b"), b, 0o644); err != nil {
		t.Fatal(err)
	}

	mustSucceed(t, fops(t, dir, "combine", "a", "b", "out"))

	got, err := os.ReadFile(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, append(a, b...)) {
		t.Errorf("combined output (%d bytes) != a+b (%d bytes)", len(got), len(a)+len(b))
	}
}

func TestPathsWithSpacesAndUnicode(t *testing.T) {
	dir := t.TempDir()
	mustSucceed(t, fops(t, dir, "create", "my notes ✓.txt", "--text", "ok"))
	mustSucceed(t, fops(t, dir, "copy", "my notes ✓.txt", "copy of notes.txt"))
	if got := readFile(t, filepath.Join(dir, "copy of notes.txt")); got != "ok" {
		t.Errorf("copy = %q", got)
	}
}

func TestShellCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			r := fops(t, t.TempDir(), "completion", shell)
			mustSucceed(t, r)
			if !strings.Contains(r.stdout, "fops") {
				t.Errorf("completion script for %s does not mention fops", shell)
			}
		})
	}
}

func TestPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permission checks need a non-root Unix user")
	}
	dir := t.TempDir()
	ro := filepath.Join(dir, "readonly")
	if err := os.Mkdir(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })

	r := fops(t, dir, "create", "readonly/f")
	if r.code != 5 {
		t.Errorf("exit code = %d, want 5 (stderr: %q)", r.code, r.stderr)
	}
}
