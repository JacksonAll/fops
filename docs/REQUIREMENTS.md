# Requirements traceability

Each requirement from the challenge brief, where it is implemented, and how
it is verified.

## Functional requirements

| # | Requirement | Implementation | Verified by |
|---|---|---|---|
| F1 | Create a file, empty or with optional text | `fops create <path> [--text]`: [commands.go](../internal/cli/commands.go), `Ops.Create` in [ops.go](../internal/fileops/ops.go) | `TestCreate`, `TestCreateErrors` (unit); `TestCommands/create*` (CLI); `TestWorkflow` (integration); install test |
| F2 | Copy a file | `fops copy <src> <dst>`, `Ops.Copy` (preserves mode, refuses same file) | `TestCopy`, `TestCopyErrors`; `TestCommands/copy*`; `TestCopyPreservesMode`; install test |
| F3 | Combine two files into a third | `fops combine <a> <b> <out>`, `Ops.Combine` (refuses `out` = an input) | `TestCombine`, `TestCombineErrors`, `FuzzCombine`; `TestCommands/combine*`; `TestLargeFiles`; install test |
| F4 | Delete a file | `fops delete <path>`, `Ops.Delete` (refuses directories, removes symlinks not targets) | `TestDelete`; `TestCommands/delete*`; `TestWorkflow`; install test |

### Safety behavior (derived)

| # | Behavior | Implementation | Verified by |
|---|---|---|---|
| S1 | A failed write never leaves a partial or corrupted file | `writeAtomic`: temp file, fsync, rename/link | `TestWriteFaults` (8 fault points × new/replace) |
| S2 | Never overwrite without `--force`, including concurrent creation | `place` uses `link(2)` | `TestCreate/existing_without_force`, `TestConcurrentlyCreatedFileIsNotClobbered` |
| S3 | Directories and special files refused | `statSource`, `statTarget` | `TestCreateErrors`, `TestCopyErrors`, `TestCombineErrors`, `TestDelete` |
| S4 | Documented, stable exit codes | [exitcode.go](../internal/cli/exitcode.go) | `TestExitCodeClassification`, `TestCommands`, `TestExitCodes` (integration) |

## Engineering requirements

| # | Requirement | How it is met |
|---|---|---|
| E1 | Any language | Go 1.27; rationale in [DESIGN.md](DESIGN.md#language-and-dependencies) |
| E2 | Ideally a single portable executable | Static binary (`CGO_ENABLED=0`, no libc dependency); the install test checks it with `ldd` |
| E3 | Well thought out and organized, structured like a larger project | `cmd/` / `internal/cli` / `internal/fileops` / `internal/version` split, FS interface, [DESIGN.md](DESIGN.md) |
| E4 | Unit tests | `internal/fileops`, `internal/cli`, `internal/version`: table-driven, fault injection, fuzzing, golden files; coverage gate of 85% (currently ~97%) |
| E5 | Integration tests | [test/integration](../test/integration): the real binary as a subprocess; also run against the installed package on 3 distros × 2 architectures |
| E6 | Documentation | [README](../README.md), man page (`man fops`), `--help` for each command, [DESIGN](DESIGN.md), this file, [CONTRIBUTING](../CONTRIBUTING.md), [SECURITY](../SECURITY.md), [CHANGELOG](../CHANGELOG.md) |
| E7 | Anything else a well-maintained project needs | Linting (golangci-lint with gosec), vulnerability scanning (govulncheck), Dependabot, CODEOWNERS, PR template, protected `main`, conventional commits, SemVer, changelog, license |
| E8 | Clear instructions for testing, building, installing | README sections [Install](../README.md#install), [Build from source](../README.md#build-from-source), [Testing](../README.md#testing); `make help` |
| E9 | Final product is a single file | Delivery tarball `fops-<version>.tar.gz` built by the release pipeline (`make dist`); the `.deb` itself is also a single installable file |
| E10 | Installs on a Debian-based Linux system | `.deb` for amd64 and arm64, install-tested with `apt install` / `apt remove` on Debian 12, Debian 13, and Ubuntu 24.04 in CI |

## Grading focus

| Area | Evidence |
|---|---|
| CI/CD pipeline skills | [ci.yml](../.github/workflows/ci.yml) (lint, scan, test, package, install-test matrix), [release.yml](../.github/workflows/release.yml) (gated on the full CI run; signed, attested release; delivery tarball with CI evidence); every stage is a `make` target, reproducible with `make ci` |
| Version control | Conventional commits in small steps, one PR per feature, merge commits preserving history (`git log --graph`), protected `main`, SemVer tags, changelog |
| Core requirements | Tables above |
