# Design

This document records the main design decisions in fops, the alternatives
considered, and the trade-offs accepted. It is meant to be read alongside the
code; file references point to where each decision is implemented.

## Goals

1. Do four simple things (create, copy, combine, delete) **safely**: never
   lose or corrupt data, never overwrite by accident.
2. Ship as **a single file** that installs cleanly on Debian-based Linux.
3. Be organized like a larger project: clear module boundaries, tests at
   every level, a reproducible pipeline, and documentation.

Non-goals: recursive or directory operations, cross-platform Windows
support, and preserving ownership/ACLs/xattrs.

## Language and dependencies

**Go**, built with `CGO_ENABLED=0`, produces one statically linked binary
with no runtime dependencies. The same binary runs on every Debian and
Ubuntu release regardless of their libc version, which keeps the package
trivially portable and the `.deb` free of `Depends:` entries. Cross-compiling
amd64 and arm64 from one machine is built in.

Alternatives: Python or a shell script would need an interpreter on the
target and are harder to make atomic and well-tested; Rust would work equally
well but has a slower build and a steeper learning curve for maintainers.

**Cobra** is the only runtime dependency. It is the de facto standard Go
CLI library (kubectl, gh, Hugo), and gives subcommands, help text, flag
parsing, and shell completion for free. The standard `flag` package would
need hand-written subcommand dispatch and completion scripts.

## Architecture

```
cmd/fops/main.go ──► internal/cli ──► internal/fileops ──► FS interface ──► os
                          │
                          └──► internal/version
```

- **`cmd/fops`** is three lines: `os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))`.
  Keeping `main` trivial means everything else is testable.
- **`internal/cli`** owns everything user-facing: argument parsing, help
  text, messages, exit codes. `Run` returns an exit code instead of calling
  `os.Exit`, so tests drive the whole CLI in-process.
- **`internal/fileops`** owns the behavior and knows nothing about Cobra or
  terminals. It could be reused by another front end (an API, a TUI).
- **`internal/`** prevents other modules from importing these packages, so
  their APIs can change freely.

## Atomic writes

Implemented in `writeAtomic` in [ops.go](../internal/fileops/ops.go).

Writing directly to the destination would leave a truncated file if the
process is killed, the disk fills up, or the source has a read error
halfway through. Instead, every write:

1. creates a temporary file **in the destination directory**
   (`.<name>.fops-<random>`). Same directory means same filesystem, which
   `rename(2)` and `link(2)` require;
2. writes the content, sets the mode, calls `fsync`, and closes it;
3. moves it into place (see below);
4. calls `fsync` on the directory so the new directory entry itself
   survives a power cut.

The temp file is removed on every exit path. A crash between steps 1 and 3
can leave a hidden `.fops-` file behind, but never a damaged destination;
the distinctive name makes leftovers easy to identify.

The directory `fsync` is best-effort: by that point the file is complete and
in place, so failing the command would be misleading. This is tested
(`TestSyncDirFailureIsNotFatal`).

## No overwrite without `--force`

The simple approach is "check whether the destination exists, then
rename". That has a race (time-of-check to time-of-use): another process can
create the file between the check and the rename, and `rename(2)` silently
replaces it.

fops uses **`link(2)` for the final step when not forcing**. `link` creates
the new name only if it does not already exist, atomically, and fails with
`EEXIST` otherwise. The temp name is then removed. With `--force`, fops uses
`rename(2)`, which atomically replaces the old file. It is tested by
`TestConcurrentlyCreatedFileIsNotClobbered`, which creates the destination
at exactly the point of the race.

Some filesystems (FAT, some network mounts) do not support hard links and
return `EPERM` or `ENOTSUP`. Only for those errors does fops fall back to
`rename`, accepting the small race window. Any other error is returned.
(An earlier version fell back on *any* link error; the fault-injection tests
caught that it would then overwrite a file after an I/O error.)

Linux's `renameat2(RENAME_NOREPLACE)` would avoid the extra link step, but
it is Linux-specific, unsupported on some filesystems, and needs
`golang.org/x/sys`. `link` is portable POSIX.

## File modes

| Case | Resulting mode | Why |
|---|---|---|
| New file (`create`, `combine`) | `0666` minus the umask (usually `0644`) | Same as `touch` or shell redirection; respects the user's umask. |
| `copy` | the source's permission bits, exactly | A copied script stays executable; a private key stays `0600`. |
| Replacing with `--force` | the replaced file's permission bits | Overwriting content should not silently change who can read it. |

Go's `os.CreateTemp` always uses `0600`, so fops creates its temp files
itself with `O_CREATE|O_EXCL` and a random suffix
([fs.go](../internal/fileops/fs.go)). This lets the kernel apply the umask
to new files. Ownership, ACLs, and extended attributes are not preserved;
the file is created by the user running fops.

## Input validation

- Directories are refused as inputs and outputs (`ErrIsDir`). `copy a dir/`
  meaning "copy into dir" is a convenience fops deliberately leaves out:
  it would make the destination path ambiguous.
- Devices, FIFOs, and sockets are refused (`ErrNotRegular`); reading
  `/dev/zero` would never finish.
- `combine` refuses an output that is the same file as an input, and `copy`
  refuses copying a file onto itself (`ErrSameFile`). Writing the output
  would destroy the input. The check uses `os.SameFile` (device and inode),
  so it also catches symlinks, hard links, and paths like `./a` vs `a`.
  `combine a a out` is allowed.
- Symlinks are followed for inputs. `delete` removes a symlink itself,
  never its target, like `rm`. A symlink at the destination of `--force` is
  replaced by a regular file rather than written through.

## Errors and exit codes

fileops returns `*fileops.Error{Op, Path, Err}`, modeled on `fs.PathError`.
`Err` is a sentinel (`ErrExists`, `ErrNotFound`, `ErrIsDir`,
`ErrNotRegular`, `ErrSameFile`, `ErrPermission`) or an OS error. Callers and
tests use `errors.Is`; nothing matches on message text. `ErrExists`,
`ErrNotFound`, and `ErrPermission` are aliases of the `io/fs` sentinels, so
raw OS errors are classified the same way.

`Path` is always the path the user typed, never the internal temp file, and
read errors name the input that failed, not the output.

The CLI marks errors that come from fileops. Anything unmarked came from
Cobra's parsing, so it is a usage error. This avoids parsing Cobra's
messages to tell the two apart. Exit codes:

| Code | Meaning | Why it is separate |
|---|---|---|
| 0 | success | |
| 1 | operation failed | catch-all, like most Unix tools |
| 2 | usage error | convention (`grep`, `bash` builtins) |
| 3 | already exists | the most common recoverable case in scripts |
| 4 | not found | lets scripts distinguish "nothing to do" from failure |
| 5 | permission denied | usually needs a different fix (sudo, chmod) |

The values are a public interface: documented in `--help`, the man page, and
the README, and checked by the integration tests.

## Output

fops prints nothing on success, like `cp` and `rm`, so it composes in
scripts. Errors go to stderr as `fops: <op> <path>: <reason>`, plus a hint
for usage errors and existing files.

`create --text` writes the text exactly, without adding a newline.
Silently adding one would make it impossible to create a file without a
trailing newline; `--text $'line\n'` adds one explicitly.

## Testing strategy

- **The FS interface** exists for testing. `faultFS` wraps the real
  filesystem and fails exactly one step (create, read, write, chmod, fsync,
  close, link, rename). Each test asserts the destination is unchanged and no
  temp file remains. Faking the whole filesystem in memory was rejected:
  real temp directories test real behavior (modes, umask, links) with
  little extra cost.
- **Table-driven tests** with `t.Run` subtests, `t.TempDir()` for isolation,
  and `errors.Is` for every error assertion.
- **Fuzzing** checks the one invariant that matters most for `combine`.
- **Golden files** pin `--help` output, because help text is documentation
  and changes to it should be reviewed.
- **Integration tests** run the real binary as a subprocess. `FOPS_BIN`
  lets the same suite test an installed package, so the release artifact
  itself is tested, not just the source.
- Permission tests skip when run as root (root bypasses permission checks).

## Packaging

GoReleaser builds both architectures and nfpm produces the `.deb`, from one
declarative file ([.goreleaser.yaml](../.goreleaser.yaml)). The alternative,
`dpkg-buildpackage` with a `debian/` directory, is the native Debian way but
needs a Debian build environment, is much more boilerplate for a single
static binary, and would not also produce tarballs, checksums, signatures,
and SBOMs.

- Man page and changelog are gzipped with `gzip -9n` (`-n` drops the
  timestamp), as Debian policy requires.
- Completions are generated by fops itself at package time, so they always
  match the binary.
- Build timestamps come from the commit, and `-trimpath` removes local
  paths: the same commit builds the same bytes.
- Untagged builds get a SemVer pre-release version (`0.0.1-dev.<sha>`), which
  nfpm writes as `0.0.1~dev.<sha>` so Debian sorts it before `0.0.1`.

## CI/CD

- **The Makefile is the pipeline.** Each CI job runs one `make` target, so
  any failure reproduces locally with the same command (`make ci` runs them
  all), and moving from GitHub Actions to GitLab CI or Jenkins means
  rewriting only thin YAML wrappers.
- **Install tests use clean containers**, not the CI runner, so they prove
  the package installs on a fresh system with nothing pre-installed. arm64
  runs on native arm64 runners rather than under QEMU, which is faster and
  tests real hardware.
- **Releases rerun the whole CI pipeline** (`release.yml` calls `ci.yml`), so
  a tag can never publish artifacts that did not pass every check.
- **Supply chain:** actions pinned to full commit SHAs, workflow permissions
  read-only by default, tool versions pinned in one place, Dependabot for
  updates, `govulncheck` and `gosec` on every change, and releases signed
  with keyless Sigstore signing, with SBOMs and SLSA build provenance.
- **Merge commits, not squash.** Each PR keeps its small, conventional
  commits, and the merge commit groups them, so `git log --graph` shows both
  the high-level history and the individual steps.

## Known limitations

- Linux and macOS only (POSIX `link`/`rename` semantics, umask tests).
- Ownership, ACLs, and extended attributes are not preserved.
- `copy` and `combine` stream through userspace; very large files are fine
  but not as fast as `copy_file_range`/reflink-aware tools.
- On filesystems without hard links, the no-overwrite guarantee has a small
  race window (see above).
- A crash mid-write can leave a hidden `.<name>.fops-<random>` temp file.
