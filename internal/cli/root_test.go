package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/JacksonAll/fops/internal/fileops"
)

// run executes the CLI in-process and returns exit code, stdout and stderr.
func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersionFlag(t *testing.T) {
	code, stdout, stderr := run(t, "--version")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stderr: %s)", code, ExitOK, stderr)
	}
	if !strings.HasPrefix(stdout, "fops ") {
		t.Errorf("stdout = %q, want prefix %q", stdout, "fops ")
	}
}

func TestNoArgsPrintsHelp(t *testing.T) {
	code, stdout, _ := run(t)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	if !strings.Contains(stdout, "Available Commands:") {
		t.Errorf("stdout does not list commands:\n%s", stdout)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"unknown command", []string{"frobnicate"}},
		{"unknown flag", []string{"--no-such-flag"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := run(t, tc.args...)
			if code != ExitUsage {
				t.Errorf("exit code = %d, want %d", code, ExitUsage)
			}
			if !strings.HasPrefix(stderr, "fops: ") {
				t.Errorf("stderr = %q, want prefix %q", stderr, "fops: ")
			}
			if !strings.Contains(stderr, "--help") {
				t.Errorf("stderr = %q, want a --help hint", stderr)
			}
		})
	}
}

func TestExitCodeClassification(t *testing.T) {
	if got := ExitCode(nil); got != ExitOK {
		t.Errorf("ExitCode(nil) = %d, want %d", got, ExitOK)
	}
	if got := ExitCode(errors.New("bad flag")); got != ExitUsage {
		t.Errorf("unmarked error: got %d, want %d", got, ExitUsage)
	}
	tests := []struct {
		err  error
		want int
	}{
		{errors.New("disk full"), ExitError},
		{fileops.ErrIsDir, ExitError},
		{fileops.ErrSameFile, ExitError},
		{fileops.ErrExists, ExitExists},
		{fileops.ErrNotFound, ExitNotFound},
		{fileops.ErrPermission, ExitPermission},
		{&fileops.Error{Op: "copy", Path: "x", Err: fileops.ErrExists}, ExitExists},
	}
	for _, tc := range tests {
		if got := ExitCode(runErr(tc.err)); got != tc.want {
			t.Errorf("ExitCode(runErr(%v)) = %d, want %d", tc.err, got, tc.want)
		}
	}
	if runErr(nil) != nil {
		t.Error("runErr(nil) should be nil")
	}
}
