package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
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

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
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
	if got := ExitCode(&opError{errors.New("disk full")}); got != ExitError {
		t.Errorf("operation error: got %d, want %d", got, ExitError)
	}
}
