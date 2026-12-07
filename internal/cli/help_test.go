package cli

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files in testdata/")

// TestHelpGolden pins the exact --help output of every command. Help text
// is user-facing documentation, so any change to it should be deliberate
// and visible in code review. After an intended change, regenerate with:
//
//	go test ./internal/cli -run TestHelpGolden -update
func TestHelpGolden(t *testing.T) {
	commands := [][]string{
		{},
		{"create"},
		{"copy"},
		{"combine"},
		{"delete"},
	}
	for _, args := range commands {
		name := "fops"
		if len(args) > 0 {
			name += "_" + strings.Join(args, "_")
		}
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := run(t, append(args, "--help")...)
			if code != ExitOK || stderr != "" {
				t.Fatalf("exit code %d, stderr %q", code, stderr)
			}

			golden := filepath.Join("testdata", name+".golden")
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(stdout), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			if stdout != string(want) {
				t.Errorf("--help output differs from %s (run with -update if the change is intended)\n--- got ---\n%s\n--- want ---\n%s", golden, stdout, want)
			}
		})
	}
}
