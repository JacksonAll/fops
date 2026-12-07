# fops @VERSION@: reviewer guide

`fops` is a command-line tool to **create, copy, combine, and delete files**,
written in Go and delivered as a Debian package for amd64 and arm64.

This tarball is the complete submission. The repository is also public at
https://github.com/JacksonAll/fops, with the pull requests and CI runs that
built it.

Built from commit `@COMMIT@`.

## What is in here

| Path | What it is |
|---|---|
| `fops_@VERSION@_amd64.deb`, `fops_@VERSION@_arm64.deb` | the packages |
| `SHA256SUMS`, `SHA256SUMS.sigstore.json` | checksums, and their signature from the release pipeline |
| `try-in-docker.sh` | try fops in a throwaway Debian container |
| `source/` | the git repository: code, tests, docs, pipeline, and history |
| `ci-evidence/` | outputs of the release pipeline run |

## 1. Install (Debian or Ubuntu)

```bash
sha256sum -c --ignore-missing SHA256SUMS
sudo apt install ./fops_@VERSION@_$(dpkg --print-architecture).deb
```

The first line checks the packages against their checksums. The second
installs the one for this machine (amd64 or arm64). The `./` tells `apt` to
install this file rather than look for `fops` in its repositories.

Check it with `fops --version` and `man fops`. Remove it with
`sudo apt remove fops`.

If `apt` notes that the download "is performed unsandboxed as root", that is
harmless: its `_apt` user just cannot read your home directory.

**No Debian machine?** With Docker running, `./try-in-docker.sh` opens a
shell in a throwaway Debian container with fops installed.

### Try it

```bash
cd "$(mktemp -d)"
fops create a.txt --text 'hello, '
fops create b.txt --text 'world'
fops combine a.txt b.txt out.txt
cat out.txt                    # hello, world
fops copy out.txt out.bak
fops create out.txt            # refused: the file exists (exit code 3)
fops create out.txt --force    # allowed: replaces it with an empty file
fops delete a.txt
```

## 2. CI/CD evidence

`ci-evidence/` holds the outputs of the release pipeline run that built
these packages. Start with `pipeline-summary.md`.

| Path | Contents |
|---|---|
| `pipeline-summary.md` | run link, commit, each job's result and duration, test counts, coverage |
| `tests/` | JUnit reports (unit and integration) and `coverage.html` |
| `lint/`, `security/` | golangci-lint (including gosec) and govulncheck results |
| `install-tests/` | install, test, and removal logs on Debian 12, Debian 13, and Ubuntu 24.04, amd64 and arm64 |
| `sbom/` | SPDX software bill of materials for each binary |
| `provenance/` | signed build-provenance attestation |

## 3. Source

```bash
cd source
git log --graph --oneline     # one merge per pull request
```

Suggested reading order:

1. `README.md`: usage, build, test, and pipeline overview
2. `docs/REQUIREMENTS.md`: each requirement mapped to its code and tests
3. `docs/DESIGN.md`: decisions and trade-offs
4. `internal/fileops/ops.go`: the core logic
5. `Makefile`, then `.github/workflows/ci.yml` and `release.yml`: the pipeline

## 4. Reproduce the pipeline (optional)

From `source/`, with Go 1.27+, Docker, and GoReleaser v2:

```bash
make help     # list the targets
make ci       # lint, scan, test, build both .debs, install-test them in 6 containers
```

Each GitHub Actions job runs one of these `make` targets, so a local run
matches CI.
