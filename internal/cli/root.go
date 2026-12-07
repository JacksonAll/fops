// Package cli builds the fops command tree and maps errors to exit codes.
//
// It owns everything user-facing: argument parsing, help text, messages and
// exit codes. The actual file operations live in internal/fileops, which has
// no knowledge of Cobra or of the terminal.
package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/JacksonAll/fops/internal/version"
)

// Run executes fops with the given arguments (without the program name) and
// returns the process exit code. It never calls os.Exit, so tests can drive
// the full CLI in-process.
func Run(args []string, stdout, stderr io.Writer) int {
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	cmd, err := root.ExecuteC()
	if err == nil {
		return ExitOK
	}

	code := ExitCode(err)
	fmt.Fprintf(stderr, "fops: %v\n", err)
	if code == ExitUsage {
		fmt.Fprintf(stderr, "Run '%s --help' for usage.\n", cmd.CommandPath())
	}
	return code
}

// NewRootCommand returns the top-level `fops` command with all subcommands
// attached.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "fops",
		Short: "Create, copy, combine, and delete files",
		Long: `fops is a small, safe command-line tool for working with files.

Every write is atomic: data goes to a temporary file in the destination
directory, is flushed to disk, and is then renamed into place. Readers never
see a half-written file, and a failed command leaves no partial output.
Existing files are never overwritten unless --force is given.`,
		Version: version.Get().String(),

		// Errors and usage are printed once, by Run, in a consistent format.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("fops {{.Version}}\n")
	return root
}
