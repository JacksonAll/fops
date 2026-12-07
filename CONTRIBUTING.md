# Contributing

## Setup

You need Go 1.27+ and `make`. Optional, for the full pipeline:
[golangci-lint](https://golangci-lint.run/welcome/install/) v2,
[GoReleaser](https://goreleaser.com/install/) v2 (for `make deb`), and
Docker (for the install tests). If golangci-lint is not installed, `make lint`
runs its official Docker image instead.

```bash
git clone https://github.com/JacksonAll/fops.git && cd fops
make help     # list targets
make ci       # run everything CI runs
```

The exact tool versions are pinned in the [Makefile](Makefile)
(`GOLANGCI_LINT_VERSION`, `GORELEASER_VERSION`) and in `go.mod` (`toolchain`,
and `tool` entries for gotestsum and govulncheck).

## Workflow

1. Branch from `main` with a short, typed name: `feat/...`, `fix/...`,
   `test/...`, `docs/...`, `ci/...`, `build/...`.
2. Make small commits that each build and pass tests.
3. Run `make lint test test-integration` before pushing.
4. Open a pull request using the template. CI must pass. `main` is
   protected: no direct pushes, no force pushes, and every check is required.
5. Merge with a **merge commit** (squash and rebase merges are disabled) so
   the individual commits stay in history. The branch is deleted on merge.

## Commit messages

[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):

```
<type>(<optional scope>): <imperative summary, lower case, no period>

<body: what changed and why, wrapped at ~72 columns>
```

| Type | Use for |
|---|---|
| `feat` | user-visible functionality |
| `fix` | bug fixes |
| `test` | tests only |
| `docs` | documentation only |
| `build` | Makefile, GoReleaser, packaging, dependencies |
| `ci` | GitHub Actions workflows |
| `chore` | anything else (config, housekeeping) |

Scopes are package or area names: `fileops`, `cli`, `version`, `packaging`,
`lint`. The body explains *why*; the diff already shows *what*.

## Code guidelines

- File behavior belongs in `internal/fileops`; `internal/cli` only parses
  arguments and presents results. fileops must not import Cobra.
- All filesystem access in fileops goes through the `FS` interface, so the
  fault-injection tests cover it.
- Return `*fileops.Error` wrapping a sentinel; test errors with `errors.Is`,
  never by message.
- Exit codes are a public interface. Do not change existing values.
- `make fmt` formats code; `make lint` must report 0 issues. Any
  `//nolint` must name the linter and give a reason.

## Tests

- Unit tests: table-driven with `t.Run`, isolated with `t.TempDir()`.
- New behavior needs unit tests, and an integration test if it changes what
  a user sees. Coverage of `internal/` must stay at or above 85%
  (`make test` fails otherwise).
- Help text changes: update the golden files deliberately and review the
  diff:

  ```bash
  go test ./internal/cli -run TestHelpGolden -update
  ```

- Tests that depend on permissions must skip when running as root.
- Packaging changes: run `make deb test-deb` (Docker), ideally with
  `DEB_IMAGE=ubuntu:24.04` too.

## Releasing

Releases are cut from `main` by pushing a SemVer tag; the
[release workflow](.github/workflows/release.yml) does the rest.

1. In a PR, move the `[Unreleased]` entries in [CHANGELOG.md](CHANGELOG.md)
   under a new `## [X.Y.Z] - YYYY-MM-DD` heading and update the links at the
   bottom. Merge it.
2. Tag the merge commit and push the tag:

   ```bash
   git switch main && git pull
   git tag -a vX.Y.Z -m "fops X.Y.Z"
   git push origin vX.Y.Z
   ```

3. The workflow reruns the full CI pipeline on the tag, then builds, signs,
   and publishes the GitHub Release, and attaches the delivery tarball
   `fops-X.Y.Z.tar.gz`. A tag with a pre-release suffix (`v1.1.0-rc.1`) is
   published as a pre-release.

Version numbers follow [SemVer](https://semver.org/): breaking CLI changes
(including exit code changes) bump the major version.
