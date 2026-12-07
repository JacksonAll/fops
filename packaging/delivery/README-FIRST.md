# fops @VERSION@: reviewer guide

`fops` is a command-line tool to **create, copy, combine, and delete files**,
written in Go and delivered as a Debian package for amd64 and arm64.

This tarball is the complete submission. The repository is also public at
https://github.com/JacksonAll/fops, where the pull requests and CI runs that
built it can be browsed.

Built from commit `@COMMIT@`.

## What is in here

| Path | What it is |
|---|---|
| `fops_@VERSION@_amd64.deb`, `fops_@VERSION@_arm64.deb` | the installable packages |
| `SHA256SUMS` | checksums for the packages (and the other release files) |
| `SHA256SUMS.sigstore.json` | Sigstore signature of `SHA256SUMS`, made by the release pipeline |
| `try-in-docker.sh` | try fops in a throwaway Debian container (macOS or any OS with Docker) |
| `source/` | the full git repository: code, tests, docs, pipeline, and history |
| `ci-evidence/` | outputs of the release pipeline run (see below) |

## 1. Install on Debian or Ubuntu (about 1 minute)

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo apt install ./fops_@VERSION@_$(dpkg --print-architecture).deb
fops --version
man fops
```

- Keep the `./`: without it, `apt` searches the online repositories for a
  package called `fops` instead of installing this file.
- `apt` may print *"Download is performed unsandboxed as root as file ...
  couldn't be accessed by user '_apt'"*. That is harmless: the `_apt` user
  just cannot read your home directory.

Try it:

```bash
cd "$(mktemp -d)"
fops create hello.txt --text 'hello, '
fops create world.txt --text 'world'
fops combine hello.txt world.txt greeting.txt && cat greeting.txt; echo
fops copy greeting.txt backup.txt
fops create greeting.txt; echo "exit code: $?"    # refuses to overwrite: 3
fops delete hello.txt
fops --help
```

Remove it: `sudo apt remove fops`

**On macOS (or without a Debian machine):** with Docker running,
`./try-in-docker.sh` opens a shell in a clean Debian container with fops
installed. The arm64 package runs natively on Apple Silicon.

## 2. Look at the CI/CD evidence (about 2 minutes)

`ci-evidence/` was produced by the release pipeline that built these
packages:

| Path | Contents |
|---|---|
| `pipeline-summary.md` | **start here**: run link, commit, every job's result and duration, test counts, coverage |
| `tests/` | JUnit reports (unit and integration), `coverage.html` |
| `lint/`, `security/` | golangci-lint (including gosec) and govulncheck results |
| `install-tests/` | logs of `apt install`, tests, and `apt remove` on Debian 12, Debian 13, and Ubuntu 24.04, amd64 and arm64 |
| `sbom/` | SPDX software bill of materials for each binary |
| `provenance/` | signed SLSA build-provenance attestation |

## 3. Read the source (about 2 minutes)

```bash
cd source
git log --graph --oneline     # one merge per pull request, small conventional commits inside
```

Suggested reading order:

1. `README.md`: usage, build, test, and pipeline overview
2. `docs/REQUIREMENTS.md`: each requirement mapped to its code and tests
3. `docs/DESIGN.md`: decisions and trade-offs (atomic writes, race-free no-overwrite, exit codes)
4. `internal/fileops/ops.go`: the core logic
5. `Makefile`, then `.github/workflows/ci.yml` and `release.yml`: the pipeline

## 4. Reproduce the pipeline (optional)

From `source/`, with Go 1.27+, Docker, and GoReleaser v2 installed:

```bash
make help     # every target
make ci       # lint, vulnerability scan, unit + integration tests,
              # build both .debs, install-test them in 6 containers
```

Each GitHub Actions job runs one of these `make` targets, so a local run
matches CI.
