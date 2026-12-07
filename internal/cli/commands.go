package cli

import (
	"github.com/spf13/cobra"

	"github.com/JacksonAll/fops/internal/fileops"
)

// Each constructor below only parses arguments and flags and calls into
// fileops. Any error fileops returns is wrapped with runErr so ExitCode can
// tell it apart from a command-line parsing error.

const forceUsage = "overwrite the destination if it already exists"

func newCreateCmd(ops *fileops.Ops) *cobra.Command {
	var (
		text  string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "create <path>",
		Short: "Create a file, empty or containing the given text",
		Long: `Create a file at <path>. Without --text the file is empty.

The text is written exactly as given; no trailing newline is added.
An existing file is only replaced with --force.`,
		Example: `  fops create notes.txt
  fops create greeting.txt --text 'hello, world'
  fops create greeting.txt --text $'line one\nline two\n' --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runErr(ops.Create(args[0], []byte(text), fileops.Options{Force: force}))
		},
	}
	cmd.Flags().StringVarP(&text, "text", "t", "", "write `TEXT` to the new file")
	cmd.Flags().BoolVarP(&force, "force", "f", false, forceUsage)
	return cmd
}

func newCopyCmd(ops *fileops.Ops) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "copy <src> <dst>",
		Short: "Copy a file",
		Long: `Copy the file <src> to <dst>, preserving its permission bits.

<dst> is the full path of the new file; it may not be a directory.
An existing <dst> is only replaced with --force.`,
		Example: `  fops copy config.yaml config.yaml.bak
  fops copy build/fops /tmp/fops --force`,
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			return runErr(ops.Copy(args[0], args[1], fileops.Options{Force: force}))
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, forceUsage)
	return cmd
}

func newCombineCmd(ops *fileops.Ops) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "combine <a> <b> <out>",
		Short: "Combine two files into a third",
		Long: `Write the contents of <a> followed by the contents of <b> to <out>.

The bytes are concatenated exactly; no separator is inserted. <out> may not
be the same file as <a> or <b>. An existing <out> is only replaced with
--force.`,
		Example: `  fops combine header.txt body.txt page.txt
  fops combine part1.log part2.log full.log --force`,
		Args: cobra.ExactArgs(3),
		RunE: func(_ *cobra.Command, args []string) error {
			return runErr(ops.Combine(args[0], args[1], args[2], fileops.Options{Force: force}))
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, forceUsage)
	return cmd
}

func newDeleteCmd(ops *fileops.Ops) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "delete <path>",
		Short: "Delete a file",
		Long: `Delete the file at <path>. Directories are refused.

If <path> is a symbolic link, the link itself is removed, not its target.
With --force, a file that does not exist is not an error.`,
		Example: `  fops delete notes.txt
  fops delete maybe-missing.tmp --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runErr(ops.Delete(args[0], fileops.Options{Force: force}))
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "do not fail if the file does not exist")
	return cmd
}
