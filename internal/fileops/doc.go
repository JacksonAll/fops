// Package fileops implements the file operations behind the fops CLI:
// create, copy, combine, and delete.
//
// The package has no knowledge of the command line. It reports failures as
// *Error values that wrap sentinel errors (ErrExists, ErrIsDir, ...), so
// callers decide how to present them with errors.Is.
//
// # Safety guarantees
//
//   - Atomic writes. Output is written to a temporary file in the
//     destination directory, flushed with fsync, and only then moved into
//     place. A reader sees either the old file or the complete new one, and
//     a failed operation leaves no partial output behind.
//   - No silent overwrites. An existing destination is replaced only when
//     Options.Force is set. Without Force, the final step uses link(2),
//     which fails if the destination appeared in the meantime, so a file
//     created concurrently by another process is never clobbered.
//   - Directories are never accepted as inputs or outputs.
//
// All filesystem access goes through the FS interface so tests can inject
// faults (a failing write, fsync, or rename) and verify the guarantees above.
package fileops
