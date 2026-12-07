// Command fops creates, copies, combines, and deletes files.
//
// This file is intentionally tiny: all behavior lives in internal/cli and
// internal/fileops so it can be tested without building a binary.
package main

import (
	"os"

	"github.com/JacksonAll/fops/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
