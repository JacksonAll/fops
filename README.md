# fops

[![CI](https://github.com/JacksonAll/fops/actions/workflows/ci.yml/badge.svg)](https://github.com/JacksonAll/fops/actions/workflows/ci.yml)
[![Release](https://github.com/JacksonAll/fops/actions/workflows/release.yml/badge.svg)](https://github.com/JacksonAll/fops/actions/workflows/release.yml)

`fops` is a small, safe command-line tool for working with files: **create**,
**copy**, **combine**, and **delete**. It is a single static Go binary,
packaged as a `.deb` for Debian-based Linux on amd64 and arm64.

```console
$ fops create greeting.txt --text 'hello, '
$ fops create name.txt --text 'world'
$ fops combine greeting.txt name.txt message.txt
$ cat message.txt
hello, world
$ fops copy message.txt message.bak
$ fops delete greeting.txt
$ fops create message.txt
fops: create message.txt: file already exists
Use --force to overwrite it.
$ echo $?
3
```

- **Atomic writes.** Output goes to a temporary file in the destination
  directory, is flushed with `fsync`, and is then moved into place. Other
  programs see the old file or the complete new one, never a partial file,
  and a failed command leaves nothing behind.
- **No accidental overwrites.** An existing file is replaced only with
  `--force`. Even the race where another process creates the file while
  fops is writing is handled (see [DESIGN.md](docs/DESIGN.md#no-overwrite-without---force)).
- **Script-friendly.** Silent on success, errors on stderr, and
  [documented exit codes](#exit-codes).

## Contents

- [Install](#install)
- [Usage](#usage)
- [Build from source](#build-from-source)
- [Testing](#testing)
- [CI/CD](#cicd)
- [Project layout](#project-layout)
- [Further documentation](#further-documentation)

## Install

### Debian, Ubuntu, and other Debian-based systems

Download the `.deb` for your architecture and its checksums from the
[latest release](https://github.com/JacksonAll/fops/releases/latest), then:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo apt install ./fops_1.0.0_$(dpkg --print-architecture).deb
fops --version
man fops
```

The `./` matters: without it, `apt` looks for a package named `fops` in the
online repositories instead of installing the local file. If `apt` prints
*"Download is performed unsandboxed as root..."*, that notice is harmless:
it only means the `_apt` user cannot read a file in your home directory.

The package installs:

| Path | Contents |
|---|---|
| `/usr/bin/fops` | the static binary (no runtime dependencies) |
| `/usr/share/man/man1/fops.1.gz` | man page |
| `/usr/share/bash-completion/completions/fops` | bash completion |
| `/usr/share/zsh/vendor-completions/_fops` | zsh completion |
| `/usr/share/fish/vendor_completions.d/fops.fish` | fish completion |
| `/usr/share/doc/fops/` | copyright and changelog |

To uninstall: `sudo apt remove fops`.

### Verifying a release

Every release publishes `SHA256SUMS`, a Sigstore signature bundle for it,
SBOMs, and a signed build-provenance attestation. See
[SECURITY.md](SECURITY.md#verifying-releases) for the commands.

### Other Linux systems

Each release also ships `fops_<version>_linux_<arch>.tar.gz` containing the
static binary, man page, and license. Extract it and put `fops` on your `PATH`.

### Trying it on macOS (or anywhere with Docker)

```bash
./scripts/try-in-docker.sh dist/    # or the directory holding the .deb files
```

This opens a shell in a throwaway Debian container with fops installed.
The arm64 package runs natively on Apple Silicon.

## Usage

```
fops create  <path> [--text TEXT] [--force]
fops copy    <src> <dst> [--force]
fops combine <a> <b> <out> [--force]
fops delete  <path> [--force]
fops --version | --help
```

| Command | What it does |
|---|---|
| `create <path>` | Create an empty file, or one containing `--text` (written exactly as given; no newline is added). |
| `copy <src> <dst>` | Copy a file, preserving its permission bits. `<dst>` is the new file's path, not a directory. |
| `combine <a> <b> <out>` | Write `a` followed by `b` to `out`. `out` may not be the same file as either input. |
| `delete <path>` | Delete a file. Directories are refused. A symlink is removed itself, not its target. |

`-f, --force` lets `create`, `copy`, and `combine` replace an existing
destination (keeping its permissions) and makes `delete` succeed if the file
is already gone. `fops <command> --help` and `man fops` have the details.
`fops completion bash|zsh|fish` prints a completion script.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | operation failed (I/O error, directory given, input and output are the same file) |
| 2 | usage error (unknown command or flag, wrong number of arguments) |
| 3 | destination already exists and `--force` was not given |
| 4 | file or directory not found |
| 5 | permission denied |

## Build from source

Requirements: Go 1.27+ (the `go` command downloads the exact pinned
toolchain automatically) and `make`.

```bash
git clone https://github.com/JacksonAll/fops.git && cd fops
make build          # static binary for this machine: bin/fops
make build-linux    # bin/fops-linux-amd64, bin/fops-linux-arm64
```

To build the `.deb` packages you also need
[GoReleaser](https://goreleaser.com/install/) v2 (or Docker, which `make`
uses as a fallback):

```bash
make deb            # dist/fops_<version>_{amd64,arm64}.deb, tarballs, SHA256SUMS
make release-check  # verify dist/ against SHA256SUMS and list the artifacts
```

Run `make help` to list every target.

## Testing

```bash
make test               # unit tests: race detector, coverage gate (85%), JUnit report
make test-integration   # builds the binary and runs it end to end
make fuzz               # fuzz combine (FUZZTIME=30s by default)
make lint               # golangci-lint, including gosec
make vuln               # govulncheck
make test-deb           # install the .deb in a clean container and test it (needs Docker)
make ci                 # the whole CI pipeline, locally, in order
```

`make test-deb` defaults to `debian:bookworm` and your machine's
architecture; override with `DEB_IMAGE=ubuntu:24.04 DEB_ARCH=amd64`.

Reports land in `reports/`: JUnit XML, `coverage.html`, lint and
vulnerability results, and install-test logs.

| Level | Where | What it proves |
|---|---|---|
| Unit | `internal/fileops` | Each operation, every error class (`errors.Is`), file modes and umask, permission errors, and **fault injection** at every write step showing a failure never leaves a partial file. A fuzz test checks `combine` output is always `a + b`. |
| Unit | `internal/cli` | The command tree runs in-process: exit codes, stdout/stderr, and resulting files. Golden files pin the `--help` text. |
| Integration | `test/integration` | The real binary runs as a separate process. The same suite runs against the installed `/usr/bin/fops` during install tests. |
| Package | `scripts/deb-smoke-test.sh` | `apt install` on clean Debian 12, Debian 13, and Ubuntu 24.04 (amd64 and arm64): static binary, commands, integration suite, man page, completions, `apt remove`. |

## CI/CD

The pipeline is defined in the Makefile; GitHub Actions only calls `make`
targets, so every stage can be reproduced locally with the same command.

**Every pull request and push to `main`** ([ci.yml](.github/workflows/ci.yml)):

```
lint ─┐
vuln ─┼─► package (.deb amd64/arm64) ─► install-test (3 distros × 2 arches)
test ─┤
integration ─┘
```

`main` is protected: changes land only through pull requests with all checks
passing, and merges keep each PR's individual commits.

**Every `v*` tag** ([release.yml](.github/workflows/release.yml)) reruns the
full CI pipeline on the tagged commit, then GoReleaser builds and publishes
the GitHub Release: `.deb` packages, tarballs, `SHA256SUMS`, a keyless
Sigstore signature, SBOMs, and a build-provenance attestation. A final job
assembles the single-file delivery tarball, including the CI evidence
(test reports, coverage, scan results, install logs, pipeline summary).

Actions are pinned to commit SHAs, tool versions are pinned in the Makefile
and `go.mod`, and Dependabot proposes updates weekly. See
[CONTRIBUTING.md](CONTRIBUTING.md#releasing) for how to cut a release.

## Project layout

```
cmd/fops/            entrypoint (calls cli.Run and exits)
internal/fileops/    the file operations; no CLI code; all I/O through a small FS interface
internal/cli/        Cobra commands, help text, error-to-exit-code mapping
internal/version/    version, commit, and date injected at build time
test/integration/    end-to-end tests of the built binary
man/                 fops(1) man page source
packaging/           Debian copyright file and delivery-tarball templates
scripts/             coverage gate, package assets, install test, release helpers
docs/                design decisions and requirements traceability
.github/             CI and release workflows, Dependabot, PR template
```

## Further documentation

- [docs/DESIGN.md](docs/DESIGN.md): design decisions and trade-offs
- [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md): each requirement and where it is met and tested
- [CONTRIBUTING.md](CONTRIBUTING.md): development workflow, commit conventions, releasing
- [SECURITY.md](SECURITY.md): reporting vulnerabilities and verifying releases
- [CHANGELOG.md](CHANGELOG.md)

## License

[MIT](LICENSE)
